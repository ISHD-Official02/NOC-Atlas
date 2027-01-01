package core

import (
	"fmt"
	"testing"
	"time"
)

const scale2000Name = "Large Scale / 2000+ Targets"

// These tests never start ICMP, DNS or WinMTR traffic.
func TestScale2000ProfileNormalizationNoNetwork(t *testing.T) {
	st := defaultSettings()
	st.PerformanceProfile = scale2000Name
	st.DefaultLatencyIntervalSec = 5
	st.UIRefreshMs = 1000
	st.MaxConcurrentPings = 1000
	st.MaxConcurrentMTR = 8
	st.GraphPoints = 1500
	st.InMemoryHistoryPoints = 2400
	st.HistoryLimit = 3000
	st.EnableAutoTrace = true
	st.AlertAfterFailures = 1
	st.AlertCooldownSec = 10
	got := normalizeSettings(st)
	if got.PerformanceProfile != scale2000Name || got.DefaultLatencyIntervalSec != 30 || got.UIRefreshMs != 6000 || got.MaxConcurrentPings != 128 || got.MaxConcurrentMTR != 8 || effectiveMTRProbeLimit(got) != 1 {
		t.Fatalf("2000+ profile mismatch: %+v", got)
	}
	if got.GraphPoints > 100 || got.HistoryLimit > 500 || got.InMemoryHistoryPoints > 500 || got.EnableAutoTrace {
		t.Fatalf("2000+ resource ceilings missing: %+v", got)
	}
	if got.AlertAfterFailures < 3 || got.AlertCooldownSec < 180 {
		t.Fatalf("2000+ alert throttling missing: %+v", got)
	}
	st.PerformanceProfile = "Large Scale / 2000+ IP"
	if normalizeSettings(st).PerformanceProfile != scale2000Name {
		t.Fatal("2000+ alias not normalized")
	}
	if opsProfileHint(1999) != scale1000Name || opsProfileHint(2000) != scale2000Name {
		t.Fatal("2000 threshold or 1000 fallback incorrect")
	}
}

func TestScale2000PacedSchedulerCompletesThirtySecondPlanningNoNetwork(t *testing.T) {
	st := defaultSettings()
	st.PerformanceProfile = scale2000Name
	st = normalizeSettings(st)
	targets := make([]pacedSchedulerTarget, 2000)
	for i := range targets {
		id := fmt.Sprintf("virtual-%04d", i)
		targets[i] = pacedSchedulerTarget{ID: id, Config: MonitorConfig{ID: id, Host: "192.0.2.1", IntervalMs: 30000, TimeoutMs: 1000, Enabled: true}, Interval: 30 * time.Second}
	}
	cycle := pacedCycleInterval(targets, st)
	spacing := pacedSpacing(cycle, len(targets))
	if cycle != 30*time.Second || spacing != 15*time.Millisecond {
		t.Fatalf("2000 cycle/spacing invalid: %v/%v", cycle, spacing)
	}
	if time.Duration(len(targets)-1)*spacing >= cycle {
		t.Fatal("last target scheduled beyond cycle end")
	}
	if pacedSpacing(30*time.Second, 1000) != 30*time.Millisecond || pacedSpacing(30*time.Second, 1200) != 25*time.Millisecond {
		t.Fatal("previous pacing cadence changed")
	}
	if schedulerBurstTarget(st, 2000) != 96 || schedulerQueueTimeout(st, 2000, cycle) > 4*time.Second || adaptiveUIRefreshMs(st, 2000) < 6000 {
		t.Fatal("2000 pacing diagnostics incorrect")
	}
}

func TestScale2000AutoProfileAndSafeSemaphoreTransitionNoNetwork(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	for i := 0; i < 2000; i++ {
		id := fmt.Sprintf("sim-%04d", i)
		s.monitors[id] = &monitorRuntime{cfg: MonitorConfig{ID: id, Name: id, Host: "192.0.2.1", IntervalMs: 30000, TimeoutMs: 1000, Enabled: true}, running: true}
	}
	// Active workers prevent resizing the channel while it is in use.
	priorCap := cap(s.sem)
	s.activePings = 1
	s.applyLargeScaleRuntimeProfileLocked()
	if s.settings.PerformanceProfile != scale2000Name || s.settings.MaxConcurrentPings != 128 || cap(s.sem) != priorCap {
		s.mu.Unlock()
		t.Fatal("in-flight semaphore was resized or profile not selected")
	}
	s.activePings = 0
	s.applyLargeScaleRuntimeProfileLocked()
	gotCapacity := cap(s.sem)
	s.mu.Unlock()
	if gotCapacity != 128 {
		t.Fatalf("expected 128 worker capacity after idle transition, got %d", gotCapacity)
	}
	if s.SchedulerDiagnostics()["monitorCount"] != 2000 {
		t.Fatal("2000 monitoring diagnostics incorrect")
	}
}

func TestScale2000PreservesPreviousProfileValuesNoNetwork(t *testing.T) {
	for _, pair := range []struct {
		name string
		ping int
	}{
		{scale1000Name, 64}, {"Large Scale / 500+ Targets", 20},
	} {
		st := defaultSettings()
		st.PerformanceProfile = pair.name
		st.MaxConcurrentPings = 1000
		got := normalizeSettings(st)
		if got.PerformanceProfile != pair.name || got.MaxConcurrentPings != pair.ping {
			t.Fatalf("prior profile %s changed unexpectedly: %+v", pair.name, got)
		}
	}
}
