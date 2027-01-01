package core

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
	"unsafe"
)

func TestRAMR8ScaleShrinkAndCapacity(t *testing.T) {
	rows := make([]HistoryPoint, 1800, 2400)
	for i := range rows {
		rows[i].Latency = int64(i)
	}
	rows = appendBoundedHistory(rows, HistoryPoint{Latency: 1800}, 900)
	if len(rows) != 900 || cap(rows) != 900 || rows[0].Latency != 901 || rows[899].Latency != 1800 {
		t.Fatalf("len=%d cap=%d first=%d last=%d", len(rows), cap(rows), rows[0].Latency, rows[len(rows)-1].Latency)
	}
	rows = nil
	for i := 0; i < 5000; i++ {
		rows = appendBoundedHistory(rows, HistoryPoint{Latency: int64(i)}, 900)
		if cap(rows) > 900 {
			t.Fatal("capacity over limit")
		}
	}
	if rows[0].Latency != 4100 {
		t.Fatal("wrong tail")
	}
}

func TestRAMR8FailedFlushBound(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = true
	s.settings.InMemoryHistoryPoints = 120
	limit := pendingHistoryLimitFor(s.settings, 1)
	id := "retry"
	path := s.historyStreamFile(id)
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	// Simulate overlapping producer and writer over repeated real I/O failures.
	for cycle := 0; cycle < 16; cycle++ {
		s.mu.Lock()
		for j := 0; j < 100; j++ {
			n := int64(cycle*200 + j)
			s.queueHistoryPointLocked(id, HistoryPoint{Time: time.Unix(n, 0), Latency: n})
		}
		batch := s.takePendingHistoryLocked()
		s.historyFlushRunning = true
		for j := 100; j < 200; j++ {
			n := int64(cycle*200 + j)
			s.queueHistoryPointLocked(id, HistoryPoint{Time: time.Unix(n, 0), Latency: n})
		}
		s.mu.Unlock()
		s.runHistoryFlush(batch)
		if len(s.pendingHistory[id]) > limit {
			t.Fatalf("retry cycle %d len %d > %d", cycle, len(s.pendingHistory[id]), limit)
		}
	}
	rows := s.pendingHistory[id]
	if len(rows) != limit || rows[0].Latency != int64(3200-limit) || rows[len(rows)-1].Latency != 3199 || s.historyDropped != uint64(3200-limit) {
		t.Fatalf("len=%d dropped=%d", len(rows), s.historyDropped)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := s.FlushLatencyHistory(); err != nil {
		t.Fatal(err)
	}
	count := 0
	_, err := streamHistoryJSONL(path, time.Time{}, func(p HistoryPoint) bool { count++; return true })
	if err != nil || count != limit || len(s.pendingHistory) != 0 {
		t.Fatalf("recovery count=%d pending=%d err=%v", count, len(s.pendingHistory), err)
	}
}

func TestRAMR8ExactMultiplicityAndReaderBoundary(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "ram", Host: "192.0.2.1", Name: "RAM", IntervalMs: 30000}
	m := newMonitor(cfg, 900)
	s.monitors[cfg.ID] = m
	a := HistoryPoint{Time: time.Now().Add(-20 * time.Minute).Truncate(time.Second), Latency: 10, LatencyExactMs: 10.25, Status: stateUP, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true, IntervalSec: 30}
	b := a
	b.Latency = 367
	b.LatencyExactMs = 367
	m.history = []HistoryPoint{a, a, b}
	if err := os.MkdirAll(filepath.Dir(s.historyStreamFile(cfg.ID)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := appendHistoryFile(s.historyStreamFile(cfg.ID), []HistoryPoint{a}); err != nil {
		t.Fatal(err)
	}
	for _, period := range []string{"1h", "3h", "6h", "12h", "24h", "7d", "30d"} {
		var sent, recv uint64
		var peak float64
		for _, r := range s.LatencyHistory(cfg.ID, period) {
			sent += r.Sent
			recv += r.Received
			if r.MaxLatencyExactMs > peak {
				peak = r.MaxLatencyExactMs
			}
		}
		if sent != 3 || recv != 3 || peak != 367 {
			t.Fatalf("%s %d/%d peak=%f", period, sent, recv, peak)
		}
	}
	path := filepath.Join(t.TempDir(), "boundary.jsonl")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	const n = 2500
	for i := 0; i < n; i++ {
		p := a
		p.Time = time.Unix(int64(i+1), 0)
		p.Latency = int64(i)
		if err := enc.Encode(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	i := int64(n - 1)
	_, err = streamHistoryJSONL(path, time.Time{}, func(p HistoryPoint) bool {
		if p.Latency != i {
			t.Fatalf("reverse index=%d expected=%d", p.Latency, i)
		}
		i--
		return true
	})
	if err != nil || i != -1 {
		t.Fatalf("err=%v last=%d", err, i)
	}
}

// Same fixture and metrics for r7 and r8. Synthetic samples, not a wall-clock burn-in.
func TestRAMR8AcceleratedPlateau(t *testing.T) {
	const monitors = 590
	const limit = 900
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = false
	s.settings.InMemoryHistoryPoints = 2400
	ids := make([]string, monitors)
	for i := range ids {
		id := fmt.Sprintf("m%d", i)
		ids[i] = id
		s.monitors[id] = newMonitor(MonitorConfig{ID: id, Name: id, Host: "192.0.2.1", IntervalMs: 30000}, memoryHistoryLimitFor(s.settings, len(s.monitors)))
	}
	measure := func(cycle int) {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		n, c := 0, 0
		for _, r := range s.monitors {
			n += len(r.history)
			c += cap(r.history)
		}
		t.Logf("cycle=%d points=%d capacity=%d HeapAlloc=%d HeapInuse=%d HeapSys=%d goroutines=%d pointBytes=%d", cycle, n, c, m.HeapAlloc, m.HeapInuse, m.HeapSys, runtime.NumGoroutine(), unsafe.Sizeof(HistoryPoint{}))
	}
	measure(0)
	base := time.Now().Add(-48 * time.Hour)
	for cycle := 1; cycle <= 1800; cycle++ {
		for _, id := range ids {
			r := s.monitors[id]
			p := HistoryPoint{Time: base.Add(time.Duration(cycle) * 30 * time.Second), MonitorID: id, MonitorName: id, Host: r.cfg.Host, Latency: int64(cycle % 50), Status: stateUP, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true, IntervalSec: 30}
			r.history = appendBoundedHistory(r.history, p, limit)
		}
		if cycle == 450 || cycle == 900 || cycle == 1350 || cycle == 1800 {
			measure(cycle)
		}
	}
	// Verify actual 590*900 samples retained in both versions.
	for _, r := range s.monitors {
		if len(r.history) != limit {
			t.Fatal("wrong resident history")
		}
	}
}

func BenchmarkRAMHistoryStatus(b *testing.B) {
	s := NewAppState(b.TempDir())
	s.settings.SaveLatencyHistory = true
	now := time.Now()
	for i := 0; i < 590; i++ {
		id := fmt.Sprintf("m%d", i)
		r := newMonitor(MonitorConfig{ID: id}, 900)
		r.history = make([]HistoryPoint, 900)
		for j := range r.history {
			r.history[j].Time = now.Add(time.Duration(j) * time.Second)
		}
		s.monitors[id] = r
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if s.LatencyHistoryStatus("").PointCount != 590*900 {
			b.Fatal("bad count")
		}
	}
}
func BenchmarkRAMHistoryQuery(b *testing.B) {
	s := NewAppState(b.TempDir())
	cfg := MonitorConfig{ID: "ram", Host: "192.0.2.1", Name: "RAM", IntervalMs: 30000}
	m := newMonitor(cfg, 900)
	s.monitors[cfg.ID] = m
	now := time.Now().Add(-24 * time.Hour)
	points := make([]HistoryPoint, 2880)
	for i := range points {
		t := now.Add(time.Duration(i) * 30 * time.Second)
		points[i] = HistoryPoint{Time: t, SampleTimestamp: t, SentAt: t, ReceivedAt: t, CompletedAt: t, MonitorID: cfg.ID, MonitorName: cfg.Name, Host: cfg.Host, Latency: 5, LatencyExactMs: 5.25, Status: stateUP, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true, IntervalSec: 30}
	}
	m.history = append([]HistoryPoint(nil), points[len(points)-900:]...)
	if err := os.MkdirAll(s.historyDir(), 0700); err != nil {
		b.Fatal(err)
	}
	if err := appendHistoryFile(s.historyStreamFile(cfg.ID), points); err != nil {
		b.Fatal(err)
	}
	for _, period := range []string{"1h", "24h", "7d"} {
		b.Run(period, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if len(s.LatencyHistory(cfg.ID, period)) == 0 {
					b.Fatal("missing data")
				}
			}
		})
	}
}

// A frozen fixture compares every serialized bucket field (not only counts).
// The two versions receive the same timestamp and exact file bytes.
func TestRAMR8BucketParity(t *testing.T) {
	anchor, err := strconv.ParseInt(os.Getenv("NOC_RAM_QA_ANCHOR"), 10, 64)
	if err != nil {
		anchor = time.Now().Unix() / 3600 * 3600
	}
	now := time.Unix(anchor, 0).UTC()
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "ram_parity", Name: "Parity", Host: "2001:db8::1", IntervalMs: 30000}
	m := newMonitor(cfg, 900)
	s.monitors[cfg.ID] = m
	for _, days := range []int{1, 8, 25} {
		// Data every 10 minutes over a partial or complete long span. A final
		// late point and exact duplicate share timestamps in the resident tail.
		points := make([]HistoryPoint, 0, days*144)
		start := now.Add(-time.Duration(days) * 24 * time.Hour)
		for i := 0; i < days*144; i++ {
			stamp := start.Add(time.Duration(i)*10*time.Minute + 3*time.Second)
			p := HistoryPoint{Time: stamp, SampleTimestamp: stamp, SentAt: stamp, ReceivedAt: stamp, CompletedAt: stamp, MonitorID: cfg.ID, MonitorName: cfg.Name, Host: cfg.Host, Latency: int64(1 + i%30), LatencyExactMs: float64(1+i%30) + .25, Jitter: 2, JitterExactMs: 2.5, Status: stateUP, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true, IntervalSec: 30, IPFamily: "IPv6"}
			if i%53 == 0 {
				p.Status = stateTimeout
				p.Latency = -1
				p.LatencyExactMs = -1
				p.ICMPReceived = false
				p.TimeoutAfterSend = true
			}
			if i%89 == 0 {
				p.Status = stateDNSError
				p.Latency = -1
				p.LatencyExactMs = -1
				p.ICMPSent = false
				p.ICMPReceived = false
				p.TimeoutAfterSend = false
				p.DNSError = true
			}
			points = append(points, p)
		}
		// Also keep recent points in all short ranges, including two distinct
		// records at one instant and one identical disk/resident overlap.
		for i := 0; i < 12; i++ {
			stamp := time.Now().Truncate(time.Hour).Add(-time.Duration(16-i) * time.Minute)
			if anchor > 0 {
				stamp = now.Add(-time.Duration(16-i) * time.Minute)
			}
			p := points[len(points)-1]
			p.Time = stamp
			p.SampleTimestamp = stamp
			p.SentAt = stamp
			p.ReceivedAt = stamp
			p.CompletedAt = stamp
			p.Status = stateUP
			p.ICMPSent = true
			p.ICMPReceived = true
			p.TimeoutAfterSend = false
			p.DNSError = false
			p.Latency = int64(i + 1)
			p.LatencyExactMs = float64(i+1) + .25
			points = append(points, p)
		}
		path := s.historyStreamFile(cfg.ID)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(path)
		if err := appendHistoryFile(path, points); err != nil {
			t.Fatal(err)
		}
		m.history = append([]HistoryPoint(nil), points[maxInt(0, len(points)-900):]...)
		extra := points[len(points)-1]
		extra.Latency = 367
		extra.LatencyExactMs = 367
		m.history = append(m.history, extra, points[len(points)-1])
		for _, period := range []string{"1h", "3h", "6h", "12h", "24h", "7d", "30d", fmt.Sprintf("custom-%d-%d", now.Add(-17*time.Hour).Unix(), now.Unix())} {
			rows := s.LatencyHistory(cfg.ID, period)
			data, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("PARITY days=%d period=%s buckets=%d sha256=%x", days, period, len(rows), sha256.Sum256(data))
		}
	}
}

func TestRAMR8HealthyFlushPreservesAll(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = true
	const monitors = 8
	const cycles = 32
	const batchSize = 10
	for cycle := 0; cycle < cycles; cycle++ {
		for k := 0; k < monitors; k++ {
			id := fmt.Sprintf("m%d", k)
			for j := 0; j < batchSize; j++ {
				n := int64(cycle*batchSize + j)
				s.queueHistoryPointLocked(id, HistoryPoint{Time: time.Unix(n+1, 0), Latency: n})
			}
		}
		if err := s.FlushLatencyHistory(); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.pendingHistory) != 0 || s.historyDropped != 0 || s.historyPersisted != monitors*cycles*batchSize {
		t.Fatalf("pending=%d dropped=%d persisted=%d", len(s.pendingHistory), s.historyDropped, s.historyPersisted)
	}
	for k := 0; k < monitors; k++ {
		expected := int64(cycles*batchSize - 1)
		_, err := streamHistoryJSONL(s.historyStreamFile(fmt.Sprintf("m%d", k)), time.Time{}, func(p HistoryPoint) bool {
			if p.Latency != expected {
				t.Fatalf("got %d expected %d", p.Latency, expected)
			}
			expected--
			return true
		})
		if err != nil || expected != -1 {
			t.Fatalf("err=%v expected=%d", err, expected)
		}
	}
}
