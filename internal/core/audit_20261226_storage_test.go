package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// emulateWindowsSharing makes a rename fail when source or destination is still
// open in this process, as on Windows where os.Open omits FILE_SHARE_DELETE.
func emulateWindowsSharing(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		return // Windows enforces the real rule
	}
	renameFile = func(from, to string) error {
		fds, _ := os.ReadDir("/proc/self/fd")
		for _, fd := range fds {
			if target, err := os.Readlink("/proc/self/fd/" + fd.Name()); err == nil && (target == from || target == to) {
				return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.EBUSY}
			}
		}
		return os.Rename(from, to)
	}
	t.Cleanup(func() { renameFile = os.Rename })
}

func writeHistory(t *testing.T, path string, times []time.Time, noise *rand.Rand) {
	t.Helper()
	var b bytes.Buffer
	for i, at := range times {
		if noise != nil && noise.Intn(9) == 0 {
			b.WriteString([]string{"{corrupt\n", "\n", "{}\n", strings.Repeat("\x00", 200) + "\n"}[noise.Intn(4)])
		}
		line, _ := json.Marshal(HistoryPoint{Time: at, Latency: int64(i), Status: "UP", Error: strings.Repeat("x", i%300)})
		b.Write(append(line, '\n'))
	}
	if err := os.WriteFile(path, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func readLatencies(t *testing.T, path string) (out []int64) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range bytes.Split(b, []byte{'\n'}) {
		var p HistoryPoint
		if json.Unmarshal(line, &p) == nil && !p.Time.IsZero() {
			out = append(out, p.Latency)
		}
	}
	return
}

func TestAuditCompactionWorksWithWindowsSharing(t *testing.T) {
	emulateWindowsSharing(t)
	path := filepath.Join(t.TempDir(), "m_history.jsonl")
	now := time.Now()
	writeHistory(t, path, []time.Time{now.Add(-72 * time.Hour), now.Add(-48 * time.Hour), now}, nil)
	kept, removed, err := compactHistoryJSONL(path, now.Add(-24*time.Hour))
	if err != nil || kept != 1 || removed != 2 {
		t.Fatalf("kept=%d removed=%d err=%v", kept, removed, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".history-*")); len(left) != 0 {
		t.Fatalf("file temporanei residui: %v", left)
	}
}

// Property: binary search + raw copy == record by record filter.
func TestAuditCompactionEqualsLinearFilter(t *testing.T) {
	rng := rand.New(rand.NewSource(20261226))
	dir := t.TempDir()
	base := time.Now().Add(-40 * 24 * time.Hour).Truncate(time.Second)
	for run := 0; run < 300; run++ {
		path := filepath.Join(dir, fmt.Sprintf("m%d_history.jsonl", run))
		n := 1 + rng.Intn(120)
		times := make([]time.Time, n)
		at := base
		for i := range times {
			at = at.Add(time.Duration(rng.Intn(4000)) * time.Second)
			times[i] = at
		}
		var noise *rand.Rand
		if run%2 == 1 {
			noise = rng
		}
		writeHistory(t, path, times, noise)
		cutoff := base.Add(time.Duration(rng.Intn(n*2200+1)) * time.Second)
		archive := filepath.Join(dir, fmt.Sprintf("a%d", run))
		var wantKept, wantGone []int64
		for i, x := range times {
			if x.Before(cutoff) {
				wantGone = append(wantGone, int64(i))
			} else {
				wantKept = append(wantKept, int64(i))
			}
		}
		if _, _, err := compactHistoryFile(path, cutoff, archive); err != nil {
			t.Fatal(err)
		}
		if got := readLatencies(t, path); fmt.Sprint(got) != fmt.Sprint(wantKept) {
			t.Fatalf("run %d: kept %v want %v", run, got, wantKept)
		}
		var gone []int64
		files, _ := filepath.Glob(filepath.Join(archive, "*.jsonl"))
		for _, f := range files {
			gone = append(gone, readLatencies(t, f)...)
		}
		if fmt.Sprint(gone) != fmt.Sprint(wantGone) {
			t.Fatalf("run %d: archived %v want %v", run, gone, wantGone)
		}
	}
}

func TestAuditRetentionFirstPassArchivesThenDeletes(t *testing.T) {
	emulateWindowsSharing(t)
	s := NewAppState(t.TempDir())
	rMon(s, "m_1", "192.0.2.1")
	now := time.Now()
	path := s.historyStreamFile("m_1")
	writeHistory(t, path, []time.Time{now.Add(-90 * 24 * time.Hour), now.Add(-60 * 24 * time.Hour), now.Add(-33 * 24 * time.Hour), now}, nil)
	// A failed replacement must lose nothing and must be retried.
	renameOK := renameFile
	renameFile = func(string, string) error { return errors.New("sharing violation") }
	s.compactHistoryPass(retentionSlack(30))
	if got := readLatencies(t, path); len(got) != 4 {
		t.Fatalf("storico toccato dopo un errore: %v", got)
	}
	if _, err := os.Stat(s.historyArchiveMarker()); err == nil {
		t.Fatal("passaggio incompleto segnato come concluso")
	}
	renameFile = renameOK
	s.compactHistoryPass(retentionSlack(30))
	if got := readLatencies(t, path); fmt.Sprint(got) != "[2 3]" { // 33 days: inside the 6-day slack
		t.Fatalf("storico attivo: %v", got)
	}
	files, _ := filepath.Glob(filepath.Join(s.historyArchiveDir(), "*.jsonl"))
	if len(files) != 1 || fmt.Sprint(readLatencies(t, files[0])) != "[0 1]" {
		t.Fatalf("archivio: %v", files)
	}
	s.compactHistoryPass(0)
	if got := readLatencies(t, path); fmt.Sprint(got) != "[3]" {
		t.Fatalf("retention esatta: %v", got)
	}
	if files, _ = filepath.Glob(filepath.Join(s.historyArchiveDir(), "*.jsonl")); len(files) != 1 {
		t.Fatalf("dopo il primo passaggio non si archivia più: %v", files)
	}
}

func TestAuditNothingExpiredMeansNoRewrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m_history.jsonl")
	writeHistory(t, path, []time.Time{time.Now().Add(-time.Hour), time.Now()}, nil)
	before, _ := os.Stat(path)
	if _, removed, err := compactHistoryJSONL(path, time.Now().Add(-24*time.Hour)); err != nil || removed != 0 {
		t.Fatal(removed, err)
	}
	after, _ := os.Stat(path)
	if !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("file riscritto senza motivo")
	}
}

func TestAuditTailRepairPreservesEverything(t *testing.T) {
	complete := `{"time":"2026-12-20T10:00:00Z","latency":1,"status":"UP","loss":0,"jitter":0}`
	for name, c := range map[string]struct {
		content string
		want    string
		aside   int
	}{
		"manca solo il ritorno a capo": {complete + "\n" + complete, "[1 1 9]", 0},
		"record tronco":                {complete + "\n" + complete[:40], "[1 9]", 1},
		"zeri NTFS":                    {complete + "\n" + strings.Repeat("\x00", 70000), "[1 9]", 1},
		"unico record tronco":          {complete[:30], "[9]", 1},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "m_history.jsonl")
			_ = os.WriteFile(path, []byte(c.content), 0600)
			if err := appendHistoryFile(path, []HistoryPoint{{Time: time.Now(), Latency: 9, Status: "UP"}}); err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprint(readLatencies(t, path)); got != c.want {
				t.Fatalf("%s want %s", got, c.want)
			}
			if a, _ := filepath.Glob(path + ".tail.*.corrupt"); len(a) != c.aside {
				t.Fatalf("frammenti conservati: %v", a)
			}
		})
	}
}

func TestAuditConfigurationSurvivesFaults(t *testing.T) {
	dir := t.TempDir()
	s := NewAppState(dir)
	if _, err := s.AddMonitor(MonitorConfig{Name: "A", Host: "192.0.2.1"}); err != nil {
		t.Fatal(err)
	}
	s.StopLatency()
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "monitors.json")
	good, _ := os.ReadFile(path)
	// 1. every replacement fails: previous file intact, error reported
	renameFile = func(string, string) error { return errors.New("locked") }
	s.mu.Lock()
	s.monitors = map[string]*monitorRuntime{}
	s.mu.Unlock()
	if s.Save() == nil {
		t.Fatal("errore di scrittura non segnalato")
	}
	renameFile = os.Rename
	if now, _ := os.ReadFile(path); !bytes.Equal(now, good) {
		t.Fatal("configurazione alterata da un salvataggio fallito")
	}
	// 2. corrupt main file, valid .bak: recovered and active copy restored
	_ = os.WriteFile(path, []byte(`[{"id":`), 0600)
	_ = os.WriteFile(path+".bak", good, 0600)
	if r := NewAppState(dir); len(r.monitors) != 1 {
		t.Fatal("recupero da .bak non riuscito")
	}
	if now, _ := os.ReadFile(path); !json.Valid(now) || !bytes.Equal(now, good) {
		t.Fatal("copia attiva non ripristinata subito")
	}
	// 3. RESET_DASHBOARD_ACCESS removes settings.json: .bak must NOT undo it
	st := filepath.Join(dir, "settings.json")
	_ = os.WriteFile(st+".bak", []byte(`{"dashboardAccessMode":"lan","dashboardAdminPasswordHash":"x"}`), 0600)
	_ = os.Remove(st)
	if r := NewAppState(dir); r.Settings().DashboardAdminPasswordHash != "" || r.Settings().DashboardAccessMode != "local" {
		t.Fatal("il reset dell'accesso è stato annullato dal backup")
	}
}

func TestAuditEventsPersistBetweenSaves(t *testing.T) {
	dir := t.TempDir()
	s := NewAppState(dir)
	s.mu.Lock()
	for i := 0; i < 700; i++ {
		s.log("INFO", "Test", "", "", "X", "evento %d", i)
	}
	first, n := s.events[0].Message, len(s.events)
	s.mu.Unlock()
	if first != "evento 699" || n != 500 {
		t.Fatalf("ordine/limite: %s %d", first, n)
	}
	if err := s.saveEventsIfChanged(); err != nil {
		t.Fatal(err)
	}
	if r := NewAppState(dir); len(r.events) != 500 || r.events[0].Message != "evento 699" {
		t.Fatal("eventi persi senza salvataggio della configurazione")
	}
	info, _ := os.Stat(filepath.Join(dir, "events.json"))
	time.Sleep(15 * time.Millisecond)
	_ = s.saveEventsIfChanged()
	if again, _ := os.Stat(filepath.Join(dir, "events.json")); !again.ModTime().Equal(info.ModTime()) {
		t.Fatal("riscrittura senza nuovi eventi")
	}
}

func FuzzHistoryTailRepair(f *testing.F) {
	f.Add([]byte("{\"time\":\"2026-12-20T10:00:00Z\"}\n{\"ti"))
	f.Add([]byte("\x00\x00\x00"))
	f.Add([]byte("a\n\n"))
	f.Fuzz(func(t *testing.T, content []byte) {
		path := filepath.Join(t.TempDir(), "m_history.jsonl")
		_ = os.WriteFile(path, content, 0600)
		if err := appendHistoryFile(path, []HistoryPoint{{Time: time.Now(), Latency: 77}}); err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(path)
		if i := bytes.LastIndexByte(content, '\n'); i >= 0 && !bytes.HasPrefix(got, content[:i+1]) {
			t.Fatal("record completi alterati")
		}
		if l := readLatencies(t, path); len(l) == 0 || l[len(l)-1] != 77 {
			t.Fatal("nuovo campione non leggibile")
		}
	})
}
