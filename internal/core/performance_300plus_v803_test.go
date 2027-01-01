package core

import (
	"testing"
	"time"
)

func TestLargeScale300ProfileNormalizesForThirtySecondDistributedMonitoring(t *testing.T) {
	st := defaultSettings()
	st.PerformanceProfile = "Large Scale / 300+ Targets"
	st.DefaultLatencyIntervalSec = 5
	st.UIRefreshMs = 1000
	st.MaxConcurrentPings = 128
	st.MaxConcurrentMTR = 8
	st.GraphPoints = 1000
	st.AlertAfterFailures = 1
	st.AlertCooldownSec = 10
	got := normalizeSettings(st)
	if got.DefaultLatencyIntervalSec != 30 {
		t.Fatalf("expected 30s default interval for 300+ profile, got %d", got.DefaultLatencyIntervalSec)
	}
	if got.UIRefreshMs < 3000 {
		t.Fatalf("expected adaptive UI refresh >=3000ms for v9.0.3 central pacer, got %d", got.UIRefreshMs)
	}
	if got.MaxConcurrentPings != 32 {
		t.Fatalf("expected fixed 32 ping worker cap for 300+ central paced profile, got %d", got.MaxConcurrentPings)
	}
	if got.MaxConcurrentMTR != 8 || effectiveMTRProbeLimit(got) != 1 {
		t.Fatalf("expected requested 8 and protected probe cap 1 for 300+ profile, got %d", got.MaxConcurrentMTR)
	}
	if got.GraphPoints > 150 {
		t.Fatalf("expected graph points capped for 300+ profile, got %d", got.GraphPoints)
	}
	if got.AlertAfterFailures < 3 || got.AlertCooldownSec < 120 {
		t.Fatalf("expected debounced alerts for 300+ profile, got failures=%d cooldown=%d", got.AlertAfterFailures, got.AlertCooldownSec)
	}
}

func TestLargeScale500ProfileIsMoreConservative(t *testing.T) {
	st := defaultSettings()
	st.PerformanceProfile = "Large Scale / 500+ Targets"
	st.DefaultLatencyIntervalSec = 10
	st.UIRefreshMs = 1000
	st.MaxConcurrentPings = 128
	st.MaxConcurrentMTR = 8
	st.GraphPoints = 1000
	got := normalizeSettings(st)
	if got.DefaultLatencyIntervalSec != 30 {
		t.Fatalf("expected 30s default interval for 500+ profile, got %d", got.DefaultLatencyIntervalSec)
	}
	if got.UIRefreshMs < 3200 {
		t.Fatalf("expected conservative UI refresh >=3200ms, got %d", got.UIRefreshMs)
	}
	if got.MaxConcurrentPings > 20 || got.MaxConcurrentMTR != 8 || effectiveMTRProbeLimit(got) != 1 || got.GraphPoints > 120 {
		t.Fatalf("500+ profile not conservative enough: ping=%d mtr=%d graph=%d", got.MaxConcurrentPings, got.MaxConcurrentMTR, got.GraphPoints)
	}
}

func TestMonitorStartSpreadUsesNearlyFullThirtySecondWindowFor300Plus(t *testing.T) {
	st := defaultSettings()
	st.PerformanceProfile = "Large Scale / 300+ Targets"
	st.DefaultLatencyIntervalSec = 30
	cfg := MonitorConfig{ID: "m-001", Host: "192.0.2.1", IntervalMs: 30000, TimeoutMs: 1000}
	max := time.Duration(0)
	seen := map[time.Duration]bool{}
	for i := 0; i < 512; i++ {
		cfg.ID = "m-" + string(rune(i+65))
		d := monitorStartSpread(cfg.ID, cfg, st, 300)
		if d < 0 || d >= 30*time.Second {
			t.Fatalf("spread outside interval: %s", d)
		}
		if d > max {
			max = d
		}
		seen[d] = true
	}
	if max < 20*time.Second {
		t.Fatalf("expected distributed spread over most of 30s interval, max=%s", max)
	}
	if len(seen) < 100 {
		t.Fatalf("expected deterministic spread diversity, unique offsets=%d", len(seen))
	}
}

func TestSchedulerDiagnosticsExpose300PlusBackpressureCounters(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.settings.PerformanceProfile = "Large Scale / 300+ Targets"
	s.settings.MaxConcurrentPings = 24
	s.sem = make(chan struct{}, 24)
	for i := 0; i < 300; i++ {
		id := "bulk-" + string(rune(i+65))
		s.monitors[id] = &monitorRuntime{cfg: MonitorConfig{ID: id, Name: id, Host: "192.0.2.1", IntervalMs: 30000, Enabled: true}}
	}
	s.skippedPings = 3
	s.schedulerBurstMax = 12
	s.mu.Unlock()
	d := s.SchedulerDiagnostics()
	if d["monitorCount"].(int) != 300 {
		t.Fatalf("expected 300 monitors in diagnostics, got %#v", d["monitorCount"])
	}
	if d["skippedBackpressure"].(uint64) != 3 {
		t.Fatalf("expected skipped backpressure counter, got %#v", d["skippedBackpressure"])
	}
	if !d["centralPaced"].(bool) {
		t.Fatalf("expected central paced scheduler flag in diagnostics")
	}
	if d["burstTarget"].(int) > 32 {
		t.Fatalf("burst target should respect central pacer cap, got %#v", d["burstTarget"])
	}
}
