package core

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// renameFile is a seam for deterministic tests of Windows sharing semantics.
var renameFile = os.Rename

// replaceFileAtomic replaces path with tmpName in one step. os.Rename maps to
// MoveFileEx(MOVEFILE_REPLACE_EXISTING) on Windows, so the destination is never
// absent: the previous rename-away/rename-in sequence lost the file when the
// process or the PC stopped between the two calls. Antivirus, indexers and
// history readers can hold the destination for a moment, hence the retries.
func replaceFileAtomic(tmpName, path string) error {
	var err error
	for attempt := 1; attempt <= 8; attempt++ {
		if err = renameFile(tmpName, path); err == nil {
			_ = os.Remove(path + ".replacebak")
			return nil
		}
		if errors.Is(err, os.ErrNotExist) {
			return err
		}
		time.Sleep(time.Duration(attempt) * 15 * time.Millisecond)
	}
	return err
}

// readFileRetry waits for short-lived locks instead of treating a busy file as
// an empty configuration that the next Save would then overwrite.
func readFileRetry(path string) ([]byte, error) {
	var b []byte
	var err error
	for attempt := 1; attempt <= 10; attempt++ {
		if b, err = os.ReadFile(path); err == nil || errors.Is(err, os.ErrNotExist) {
			return b, err
		}
		time.Sleep(time.Duration(attempt) * 20 * time.Millisecond)
	}
	return nil, err
}

// recoverInterruptedReplace restores a file left aside by builds that used the
// two-step replacement. A missing file alone is NOT recovered from .bak:
// RESET_DASHBOARD_ACCESS.cmd removes settings.json on purpose.
func recoverInterruptedReplace(path string) bool {
	aside := path + ".replacebak"
	b, err := os.ReadFile(aside)
	if err != nil || !json.Valid(b) {
		return false
	}
	return renameFile(aside, path) == nil
}

const maxHistoryTailScan = 8 << 20

// repairHistoryTail makes an append-only JSONL file writable again after a
// crash or power loss left an incomplete last record. Complete records are
// never touched; the damaged fragment is preserved beside the history file.
func repairHistoryTail(f *os.File, size int64, path string) (int64, error) {
	const block = 64 * 1024
	tailStart := int64(0)
	buf := make([]byte, block)
	for end := size; end > 0; {
		start := max(end-block, 0)
		n, err := f.ReadAt(buf[:end-start], start)
		if err != nil && err != io.EOF {
			return 0, err
		}
		if i := bytes.LastIndexByte(buf[:n], '\n'); i >= 0 {
			tailStart = start + int64(i) + 1
			break
		}
		end = start
		if size-end > maxHistoryTailScan {
			return 0, fmt.Errorf("history incomplete tail oltre %d MB: %s", maxHistoryTailScan>>20, path)
		}
	}
	tail := make([]byte, size-tailStart)
	if _, err := f.ReadAt(tail, tailStart); err != nil && err != io.EOF {
		return 0, err
	}
	var point HistoryPoint
	if json.Unmarshal(tail, &point) == nil && !point.Time.IsZero() {
		// The record is complete, only its line terminator is missing.
		if _, err := f.WriteAt([]byte{'\n'}, size); err != nil {
			return 0, err
		}
		return size + 1, f.Sync()
	}
	aside := fmt.Sprintf("%s.tail.%s.corrupt", path, time.Now().Format("20060102_150405"))
	if err := os.WriteFile(aside, tail, 0600); err != nil {
		return 0, err
	}
	if err := f.Truncate(tailStart); err != nil {
		return 0, err
	}
	return tailStart, f.Sync()
}

// historyLineTime reads the first complete record starting at or after offset
// and returns its line start and timestamp. Unreadable lines are skipped.
func historyLineTime(f *os.File, offset, size int64) (start int64, at time.Time, ok bool, err error) {
	r := bufio.NewReaderSize(io.NewSectionReader(f, offset, size-offset), 32*1024)
	pos := offset
	if offset > 0 {
		// Align to the next line unless offset already is a line start.
		var prev [1]byte
		if _, err = f.ReadAt(prev[:], offset-1); err != nil {
			return 0, at, false, err
		}
		if prev[0] != '\n' {
			skipped, e := r.ReadBytes('\n')
			pos += int64(len(skipped))
			if e != nil {
				return size, at, false, nil
			}
		}
	}
	for {
		line, e := r.ReadBytes('\n')
		var rec struct {
			Time time.Time `json:"time"`
		}
		if json.Unmarshal(line, &rec) == nil && !rec.Time.IsZero() {
			return pos, rec.Time, true, nil
		}
		pos += int64(len(line))
		if e != nil {
			return size, at, false, nil
		}
	}
}

// historyExpiredOffset returns the offset of the first record not older than
// cutoff. The file is chronological, so a binary search replaces the previous
// JSON decode of every retained record.
func historyExpiredOffset(f *os.File, size int64, cutoff time.Time) (int64, error) {
	lo, hi := int64(0), size
	for lo < hi {
		mid := lo + (hi-lo)/2
		start, at, ok, err := historyLineTime(f, mid, size)
		if err != nil {
			return 0, err
		}
		if !ok || !at.Before(cutoff) {
			hi = mid
			continue
		}
		// The record at start is expired: resume after its first byte.
		lo = max(start+1, mid+1)
	}
	start, _, ok, err := historyLineTime(f, lo, size)
	if err != nil {
		return 0, err
	}
	if !ok {
		return size, nil
	}
	return start, nil
}

func countLines(r io.Reader) (n int, err error) {
	buf := make([]byte, 256*1024)
	for {
		k, e := r.Read(buf)
		n += bytes.Count(buf[:k], []byte{'\n'})
		if e == io.EOF {
			return n, nil
		}
		if e != nil {
			return n, e
		}
	}
}

func compactHistoryJSONL(path string, cutoff time.Time) (kept int, removed int, err error) {
	return compactHistoryFile(path, cutoff, "")
}

// compactHistoryFile removes the records older than cutoff. With archiveDir set,
// they are first copied there and synced. The source handle is closed before
// the replacement: Go opens files on Windows without FILE_SHARE_DELETE, so a
// rename over a still open file always fails with a sharing violation.
func compactHistoryFile(path string, cutoff time.Time, archiveDir string) (kept int, removed int, err error) {
	in, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, 0, nil
		}
		return 0, 0, err
	}
	closed := false
	closeIn := func() {
		if !closed {
			closed = true
			_ = in.Close()
		}
	}
	defer closeIn()
	info, err := in.Stat()
	if err != nil {
		return 0, 0, err
	}
	size := info.Size()
	_, first, ok, err := historyLineTime(in, 0, size)
	if err != nil {
		return 0, 0, err
	}
	if ok && !first.Before(cutoff) {
		return 0, 0, nil // nothing expired: no rewrite, no disk traffic
	}
	offset, err := historyExpiredOffset(in, size, cutoff)
	if err != nil || offset == 0 {
		return 0, 0, err
	}
	if removed, err = countLines(io.NewSectionReader(in, 0, offset)); err != nil {
		return 0, 0, err
	}
	if archiveDir != "" {
		// Named after its first record: retrying an interrupted pass rewrites
		// the same archive, while a later pass never overwrites it.
		name := fmt.Sprintf("%s.%s.jsonl", strings.TrimSuffix(filepath.Base(path), ".jsonl"), first.UTC().Format("20060102T150405"))
		if err = writeArchive(filepath.Join(archiveDir, name), io.NewSectionReader(in, 0, offset)); err != nil {
			return 0, 0, fmt.Errorf("archivio storico: %w", err)
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".history-compact-*.tmp")
	if err != nil {
		return 0, 0, err
	}
	tmpName := tmp.Name()
	committed := false
	defer func() {
		_ = tmp.Close()
		if !committed {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err = io.Copy(tmp, io.NewSectionReader(in, offset, size-offset)); err != nil {
		return 0, 0, err
	}
	if kept, err = countLines(io.NewSectionReader(in, offset, size-offset)); err != nil {
		return 0, 0, err
	}
	if err = tmp.Sync(); err != nil {
		return 0, 0, err
	}
	if err = tmp.Close(); err != nil {
		return 0, 0, err
	}
	closeIn()
	if err = replaceFileAtomic(tmpName, path); err != nil {
		return kept, 0, err
	}
	committed = true
	return kept, removed, nil
}

func writeArchive(path string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = io.Copy(f, r); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

func (s *AppState) historyArchiveDir() string { return filepath.Join(s.dataDir, "history", "archive") }

func (s *AppState) historyArchiveMarker() string {
	return filepath.Join(s.dataDir, "history", ".retention_archive_done")
}

// compactHistoryPass enforces the configured retention, one file at a time.
// slack avoids rewriting every file for a few expired minutes.
//
// Retention never worked on Windows in earlier builds, so the first pass moves
// expired records to history/archive instead of deleting them.
func (s *AppState) compactHistoryPass(slack time.Duration) {
	s.mu.RLock()
	enabled := s.settings.SaveLatencyHistory && s.settings.CompactOldHistory
	cutoff := time.Now().Add(-time.Duration(s.settings.HistoryRetentionDays)*24*time.Hour - slack)
	ids := make([]string, 0, len(s.monitors))
	for id := range s.monitors {
		ids = append(ids, id)
	}
	s.mu.RUnlock()
	if !enabled {
		return
	}
	_, markerErr := os.Stat(s.historyArchiveMarker())
	archiving := errors.Is(markerErr, os.ErrNotExist)
	archiveDir := ""
	if archiving {
		archiveDir = s.historyArchiveDir()
	}
	var removedTotal uint64
	var firstError error
	for _, id := range ids {
		// The writer waits for one file at most, never for the whole pass.
		s.historyIOMu.Lock()
		_, removed, err := compactHistoryFile(s.historyStreamFile(id), cutoff, archiveDir)
		s.historyIOMu.Unlock()
		if err != nil && firstError == nil {
			firstError = err
		}
		removedTotal += uint64(removed)
	}
	if archiving && firstError == nil {
		_ = os.WriteFile(s.historyArchiveMarker(), []byte(time.Now().Format(time.RFC3339)+"\n"), 0600)
	}
	if removedTotal == 0 && firstError == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if removedTotal > 0 {
		s.historyCompacted += removedTotal
		s.lastHistoryCompaction = time.Now()
		note := "eliminati"
		if archiving {
			note = "spostati in data/history/archive"
		}
		s.log("INFO", "History", "", "", "RETENTION", "Retention storico %d giorni: %d campioni scaduti %s", s.settings.HistoryRetentionDays, removedTotal, note)
	}
	if firstError != nil {
		s.log("WARN", "History", "", "", "RETENTION", "Retention storico incompleta, nuovo tentativo al prossimo ciclo: %v", firstError)
	}
}

func retentionSlack(days int) time.Duration {
	return max(24*time.Hour, time.Duration(days)*24*time.Hour/5)
}

func removeStaleTemps(dir string, olderThan time.Duration) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasPrefix(n, ".") || !strings.HasSuffix(n, ".tmp") {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > olderThan {
			_ = os.Remove(filepath.Join(dir, n))
		}
	}
}

// saveEventsIfChanged persists the event list between configuration saves, so
// a power loss cannot erase every event recorded since the last one.
func (s *AppState) saveEventsIfChanged() error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.mu.RLock()
	revision := s.eventsRevision
	if revision == s.eventsSavedRevision {
		s.mu.RUnlock()
		return nil
	}
	events := append([]Event(nil), s.events...)
	s.mu.RUnlock()
	if err := writeJSONAtomic(filepath.Join(s.dataDir, "events.json"), events); err != nil {
		return err
	}
	s.mu.Lock()
	s.eventsSavedRevision = revision
	s.mu.Unlock()
	return nil
}

// startStorageMaintenance runs outside startup: compaction used to decode every
// retained record before the dashboard could open.
func (s *AppState) startStorageMaintenance() {
	go func() {
		defer s.recoverWorker("Storage maintenance")
		removeStaleTemps(s.historyDir(), time.Hour)
		removeStaleTemps(s.dataDir, time.Hour)
		events := time.NewTicker(5 * time.Minute)
		defer events.Stop()
		nextRetention := time.Now().Add(10 * time.Minute)
		for now := range events.C {
			_ = s.saveEventsIfChanged()
			if now.After(nextRetention) {
				s.compactHistoryPass(retentionSlack(s.Settings().HistoryRetentionDays))
				nextRetention = time.Now().Add(6 * time.Hour)
			}
		}
	}()
}
