package core

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAppendBoundedHistoryNeverExceedsLimit(t *testing.T) {
	const limit = 120
	rows := make([]HistoryPoint, 0, limit)
	for i := 0; i < 5000; i++ {
		rows = appendBoundedHistory(rows, HistoryPoint{Time: time.Unix(int64(i), 0), Latency: int64(i)}, limit)
	}
	if len(rows) != limit || cap(rows) != limit {
		t.Fatalf("bounded history len/cap=%d/%d want %d/%d", len(rows), cap(rows), limit, limit)
	}
	if rows[0].Latency != 5000-limit || rows[len(rows)-1].Latency != 4999 {
		t.Fatalf("unexpected retained range: first=%d last=%d", rows[0].Latency, rows[len(rows)-1].Latency)
	}
}

func TestIncrementalHistoryFlushWritesOnlyPendingPoints(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.settings.SaveLatencyHistory = true
	for i := 0; i < 7; i++ {
		s.queueHistoryPointLocked("monitor-a", HistoryPoint{Time: time.Now().Add(time.Duration(i) * time.Second), MonitorID: "monitor-a", Latency: int64(i + 1), Status: stateUP})
	}
	s.mu.Unlock()
	if err := s.FlushLatencyHistory(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	path := s.historyStreamFile("monitor-a")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open JSONL: %v", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	count := 0
	for scanner.Scan() {
		count++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 7 {
		t.Fatalf("JSONL lines=%d want 7", count)
	}
	s.mu.RLock()
	pending := len(s.pendingHistory)
	s.mu.RUnlock()
	if pending != 0 {
		t.Fatalf("pending maps=%d want 0", pending)
	}
}

func TestLegacyHistoryMigrationKeepsRollbackAndLoadsBoundedTail(t *testing.T) {
	dir := t.TempDir()
	cfg := MonitorConfig{ID: "m-legacy", Name: "Legacy", Host: "192.0.2.10", IntervalMs: 5000, TimeoutMs: 1000, PacketSize: 32, Enabled: true}
	settings := defaultSettings()
	settings.InMemoryHistoryPoints = 120
	settings.HistoryRetentionDays = 30
	writeFixture := func(path string, value any) {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(filepath.Join(dir, "settings.json"), settings)
	writeFixture(filepath.Join(dir, "monitors.json"), []MonitorConfig{cfg})
	points := make([]HistoryPoint, 0, 600)
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 600; i++ {
		points = append(points, HistoryPoint{Time: base.Add(time.Duration(i) * time.Second), MonitorID: cfg.ID, Latency: int64(i), Status: stateUP})
	}
	legacy := filepath.Join(dir, "history", "monitors", safeFileName(cfg.ID)+"_history.json")
	writeFixture(legacy, points)

	s := NewAppState(dir)
	snap := s.MonitorSnapshot(cfg.ID)
	if snap.ID == "" {
		t.Fatal("monitor not loaded")
	}
	s.mu.RLock()
	resident := len(s.monitors[cfg.ID].history)
	s.mu.RUnlock()
	if resident != 120 {
		t.Fatalf("resident points=%d want 120", resident)
	}
	if _, err := os.Stat(s.historyStreamFile(cfg.ID)); err != nil {
		t.Fatalf("JSONL migration missing: %v", err)
	}
	if _, err := os.Stat(legacy + ".v7.0.6.rollback.bak"); err != nil {
		t.Fatalf("rollback history missing: %v", err)
	}
}

func TestCompactHistoryJSONLRemovesExpiredRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(f)
	_ = enc.Encode(HistoryPoint{Time: time.Now().Add(-48 * time.Hour), Latency: 1})
	_ = enc.Encode(HistoryPoint{Time: time.Now(), Latency: 2})
	_ = f.Close()
	kept, removed, err := compactHistoryJSONL(path, time.Now().Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if kept != 1 || removed != 1 {
		t.Fatalf("kept/removed=%d/%d want 1/1", kept, removed)
	}
}

func TestApplicationHealthReturnsBoundedRuntimeCounters(t *testing.T) {
	s := NewAppState(t.TempDir())
	h := s.ApplicationHealth()
	for _, key := range []string{"processPrivateBytes", "heapInuseBytes", "goroutines", "residentHistoryPoints", "pendingHistoryPoints", "memoryState", "diskFreeBytes"} {
		if _, ok := h[key]; !ok {
			t.Fatalf("missing health key %s", key)
		}
	}
}

func TestPendingHistoryQueueIsBoundedDuringStorageFailure(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.settings.SaveLatencyHistory = true
	s.settings.InMemoryHistoryPoints = 120
	limit := pendingHistoryLimitFor(s.settings, 1)
	for i := 0; i < limit+250; i++ {
		s.queueHistoryPointLocked("monitor-a", HistoryPoint{Time: time.Unix(int64(i), 0), MonitorID: "monitor-a", Latency: int64(i)})
	}
	rows := append([]HistoryPoint(nil), s.pendingHistory["monitor-a"]...)
	dropped := s.historyDropped
	s.mu.Unlock()
	if len(rows) != limit {
		t.Fatalf("pending queue len=%d want %d", len(rows), limit)
	}
	if dropped != 250 {
		t.Fatalf("dropped=%d want 250", dropped)
	}
	if rows[0].Latency != 250 || rows[len(rows)-1].Latency != int64(limit+249) {
		t.Fatalf("unexpected retained pending range: first=%d last=%d", rows[0].Latency, rows[len(rows)-1].Latency)
	}
}

func TestStreamHistoryJSONLReadsNewestFirstAndStopsAtLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recent.jsonl")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(f)
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 1000; i++ {
		if err := enc.Encode(HistoryPoint{Time: base.Add(time.Duration(i) * time.Second), Latency: int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	seen := make([]int64, 0, 25)
	_, err = streamHistoryJSONL(path, base, func(point HistoryPoint) bool {
		seen = append(seen, point.Latency)
		return len(seen) < 25
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(seen) != 25 || seen[0] != 999 || seen[24] != 975 {
		t.Fatalf("unexpected reverse tail: len=%d first=%d last=%d", len(seen), seen[0], seen[len(seen)-1])
	}
}
