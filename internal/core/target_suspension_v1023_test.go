package core

import (
	"fmt"
	"testing"
	"time"
)

func TestV1023SafeTargetSuspensionResumeOnlyPreviouslyRunning(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer s.StopLatency()
	s.mu.Lock()
	s.monitors = map[string]*monitorRuntime{}
	s.targetSuspensionIDs = map[string]bool{}
	s.mu.Unlock()
	now := time.Now()
	s.mu.Lock()
	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("m%d", i)
		m := newMonitor(MonitorConfig{ID: id, Name: id, Host: "192.0.2.1", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "auto", Enabled: true}, 10)
		m.state = stateUP
		m.running = true
		m.sent = 10
		m.received = 10
		m.lastCheck = now
		s.monitors[id] = m
	}
	paused := newMonitor(MonitorConfig{ID: "paused", Name: "paused", Host: "192.0.2.2", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "auto", Enabled: true}, 10)
	paused.running = false
	paused.state = statePaused
	paused.sent = 4
	paused.received = 4
	s.monitors["paused"] = paused
	s.running = true
	s.mu.Unlock()

	st := s.SuspendRunningLatencyTargets()
	if !st.Active || st.Affected != 3 || st.RememberedTargets != 3 || st.RunningTargets != 0 {
		t.Fatalf("unexpected suspension status: %#v", st)
	}
	for id, m := range s.monitors {
		if id == "paused" {
			if m.running || m.state != statePaused {
				t.Fatalf("previously paused target changed: running=%v state=%s", m.running, m.state)
			}
			continue
		}
		if m.running || m.state != statePaused || m.sent != 10 || m.received != 10 {
			t.Fatalf("target %s not safely suspended: running=%v state=%s sent=%d recv=%d", id, m.running, m.state, m.sent, m.received)
		}
	}

	st = s.ResumeSuspendedLatencyTargets()
	if st.Active || st.Affected != 3 || st.RememberedTargets != 0 || st.RunningTargets != 3 {
		t.Fatalf("unexpected resume status: %#v", st)
	}
	if s.monitors["paused"].running {
		t.Fatalf("previously paused target was incorrectly resumed")
	}
}
