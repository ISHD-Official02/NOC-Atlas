package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSignalHistoryLateMemoryOverlap(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "signal_test", Host: "192.0.2.1", Name: "Synthetic", IntervalMs: 30000}
	m := newMonitor(cfg, 10)
	s.monitors[cfg.ID] = m
	now := time.Now().Truncate(time.Second).Add(-5 * time.Minute)
	a := HistoryPoint{Time: now, Latency: 3, LatencyExactMs: 3, Status: "UP", RawSampleVersion: 1, ICMPSent: true, ICMPReceived: true, IntervalSec: 30}
	b := a
	b.Time = now.Add(2 * time.Minute)
	b.Latency = 4
	b.LatencyExactMs = 4
	late := a
	late.Time = now.Add(time.Minute)
	late.Latency = 367
	late.LatencyExactMs = 367
	m.history = []HistoryPoint{a, b, late}
	path := s.historyStreamFile(cfg.ID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := appendHistoryFile(path, []HistoryPoint{a, b}); err != nil {
		t.Fatal(err)
	}
	for _, period := range []string{"1h", "24h", "7d"} {
		rows := s.LatencyHistory(cfg.ID, period)
		var sent, recv uint64
		var max float64
		for _, r := range rows {
			sent += r.Sent
			recv += r.Received
			if r.MaxLatencyExactMs > max {
				max = r.MaxLatencyExactMs
			}
		}
		if sent != 3 || recv != 3 || max != 367 {
			t.Fatalf("%s: sent=%d recv=%d max=%v rows=%+v", period, sent, recv, max, rows)
		}
	}
}

func TestSignalConcurrentMTRProbeSlots(t *testing.T) {
	s := NewAppState(t.TempDir())
	st := s.Settings()
	st.PerformanceProfile = "Custom"
	st.MaxConcurrentMTR = 2
	st.ReliabilityMode = true
	if err := s.UpdateSettings(st); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := s.acquireMTR(ctx); err != nil {
		t.Fatal(err)
	}
	defer s.releaseMTR()
	if err := s.acquireMTR(ctx); err != nil {
		t.Fatal(err)
	}
	defer s.releaseMTR()
	s.mu.RLock()
	n := s.mtrActivePings
	s.mu.RUnlock()
	if n != 2 {
		t.Fatalf("active slots=%d", n)
	}
	blocked, stop := context.WithTimeout(ctx, 40*time.Millisecond)
	defer stop()
	if err := s.acquireMTR(blocked); err == nil {
		s.releaseMTR()
		t.Fatal("third slot exceeded limit")
	}
}

func TestSignalActualBucketBounds(t *testing.T) {
	now := time.Now().Truncate(time.Hour).Add(12 * time.Second)
	a := HistoryPoint{Time: now, Latency: 2, LatencyExactMs: 2.25, Status: "UP", RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true}
	b := a
	b.Time = now.Add(8 * time.Second)
	b.Latency = 3
	b.LatencyExactMs = 3.5
	c := a
	c.Time = now.Add(10 * time.Second)
	c.Latency = -1
	c.LatencyExactMs = 0
	c.Status = "TIMEOUT"
	c.ICMPReceived = false
	c.TimeoutAfterSend = true
	d := c
	d.Time = now.Add(15 * time.Second)
	d.ICMPSent = false
	d.TimeoutAfterSend = false
	d.NoSample = true
	d.SchedulerSkip = true
	d.Status = "N/D"
	rows := aggregateHistory([]HistoryPoint{d, b, a, c}, time.Minute)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	r := rows[0]
	if !r.FirstSampleAt.Equal(a.Time) || !r.LastSampleAt.Equal(d.Time) || !r.LastValidAt.Equal(b.Time) || r.LastValidLatencyExactMs != 3.5 || r.SampleCount != 4 || r.MissingCount != 1 {
		t.Fatalf("actual sample metadata: %+v", r)
	}
}

func TestSignalRawTooltipMetadata(t *testing.T) {
	now := time.Now().Truncate(time.Millisecond)
	p := HistoryPoint{Time: now, SampleTimestamp: now, ScheduledAt: now.Add(-4 * time.Millisecond), SentAt: now.Add(-3 * time.Millisecond), ReceivedAt: now, CompletedAt: now, Latency: 3, LatencyExactMs: 3.25, Status: "UP", RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true, SchedulerDelayMs: 1, MeasurementConfidence: "High"}
	r := historyPointsToBuckets([]HistoryPoint{p})[0]
	if !r.ScheduledAt.Equal(p.ScheduledAt) || !r.SentAt.Equal(p.SentAt) || !r.ReceivedAt.Equal(p.ReceivedAt) || !r.CompletedAt.Equal(p.CompletedAt) || !r.SampleTimestamp.Equal(p.SampleTimestamp) || r.SchedulerDelayMs != 1 || r.MeasurementConfidence != "High" || r.AvgLatencyExactMs != 3.25 {
		t.Fatalf("raw metadata: %+v", r)
	}
	a := aggregateHistory([]HistoryPoint{p}, time.Minute)[0]
	if !a.SentAt.IsZero() || a.MeasurementConfidence != "" {
		t.Fatalf("fake individual metadata in aggregate: %+v", a)
	}
}
