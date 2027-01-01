package core

import (
	"fmt"
	"testing"
	"time"
)

const scale1000Name = "Large Scale / 1000+ Targets"

func TestScale1000ProfileNormalization(t *testing.T) {
	st := defaultSettings()
	st.PerformanceProfile = scale1000Name
	st.DefaultLatencyIntervalSec = 5
	st.UIRefreshMs = 1000
	st.MaxConcurrentPings = 1000
	st.MaxConcurrentMTR = 8
	st.GraphPoints = 2000
	st.InMemoryHistoryPoints = 2400
	st.HistoryLimit = 3000
	st.EnableAutoTrace = true
	st.AlertAfterFailures = 1
	st.AlertCooldownSec = 10
	got := normalizeSettings(st)
	if got.PerformanceProfile != scale1000Name || got.DefaultLatencyIntervalSec != 30 || got.UIRefreshMs != 4500 || got.MaxConcurrentPings != 64 || got.MaxConcurrentMTR != 8 || effectiveMTRProbeLimit(got) != 1 {
		t.Fatalf("1000+ normalization mismatch: %+v", got)
	}
	if got.GraphPoints > 100 || got.HistoryLimit > 600 || got.InMemoryHistoryPoints > 700 || got.EnableAutoTrace {
		t.Fatalf("1000+ memory/frontend load limits not applied: %+v", got)
	}
	if got.AlertAfterFailures < 3 || got.AlertCooldownSec < 180 {
		t.Fatalf("1000+ alert throttling missing: %+v", got)
	}
	if alias := st; true {
		alias.PerformanceProfile = "Large Scale / 1000+ IP"
		if normalizeSettings(alias).PerformanceProfile != scale1000Name {
			t.Fatal("1000+ alias not normalized")
		}
	}
}

func TestScale1000PacedSchedulingNoNetwork(t *testing.T) {
	st := normalizeSettings(func() Settings { s := defaultSettings(); s.PerformanceProfile = scale1000Name; return s }())
	targets := make([]pacedSchedulerTarget, 1000)
	for i := range targets {
		targets[i] = pacedSchedulerTarget{ID: fmt.Sprintf("virtual-%04d", i), Config: MonitorConfig{ID: fmt.Sprintf("virtual-%04d", i), Host: "192.0.2.1", IntervalMs: 30000, TimeoutMs: 1000, Enabled: true}, Interval: 30 * time.Second}
	}
	cycle := pacedCycleInterval(targets, st)
	spacing := pacedSpacing(cycle, len(targets))
	if cycle != 30*time.Second || spacing != 30*time.Millisecond || time.Duration(len(targets)-1)*spacing >= cycle {
		t.Fatalf("1000-target pacing incorrect: cycle=%s spacing=%s", cycle, spacing)
	}
	if schedulerBurstTarget(st, 1000) != 48 {
		t.Fatalf("1000-target burst diagnostic incorrect: %d", schedulerBurstTarget(st, 1000))
	}
	if schedulerQueueTimeout(st, 1000, cycle) > 4*time.Second {
		t.Fatal("queue timeout too long")
	}
	if adaptiveUIRefreshMs(st, 1000) < 4500 {
		t.Fatal("UI refresh too frequent")
	}
	if opsProfileHint(1000) != scale1000Name {
		t.Fatal("operational hint incorrect")
	}
	maxSpread := time.Duration(0)
	for _, target := range targets {
		d := monitorStartSpread(target.ID, target.Config, st, 1000)
		if d > maxSpread {
			maxSpread = d
		}
		if d >= cycle || d < 0 {
			t.Fatalf("invalid spread %s", d)
		}
	}
	if maxSpread < 25*time.Second {
		t.Fatalf("1000 start offsets not spread enough, max=%s", maxSpread)
	}
}

func TestScale1000AutomaticProfileSelectionNoPing(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	for i := 0; i < 1000; i++ {
		id := fmt.Sprintf("sim-%04d", i)
		s.monitors[id] = &monitorRuntime{cfg: MonitorConfig{ID: id, Name: id, Host: "192.0.2.1", IntervalMs: 30000, TimeoutMs: 1000, Enabled: true}, running: true}
	}
	s.applyLargeScaleRuntimeProfileLocked()
	profile, workers, refresh, semCapacity := s.settings.PerformanceProfile, s.settings.MaxConcurrentPings, s.settings.UIRefreshMs, cap(s.sem)
	s.mu.Unlock()
	if profile != scale1000Name || workers != 64 || refresh < 4500 || semCapacity != 64 {
		t.Fatalf("1000-target autoselect incorrect: profile=%q workers=%d ui=%d capacity=%d", profile, workers, refresh, semCapacity)
	}
}

func TestScale1000DoesNotAlter500Profile(t *testing.T) {
	st := defaultSettings()
	st.PerformanceProfile = "Large Scale / 500+ Targets"
	st.MaxConcurrentPings = 128
	got := normalizeSettings(st)
	if got.PerformanceProfile != "Large Scale / 500+ Targets" || got.MaxConcurrentPings != 20 {
		t.Fatalf("500+ profile changed unexpectedly: %+v", got)
	}
	if opsProfileHint(500) != "Large Scale / 500+ Targets" {
		t.Fatal("500+ hint changed")
	}
}
