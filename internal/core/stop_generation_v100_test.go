package core

import (
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

func TestStableV100GlobalStopInvalidatesInFlightGeneration(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "m_stop_global", Name: "global stop", Host: "198.51.100.40", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true, HighLatencyMs: 150, LossThreshold: 20}

	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.state = stateUP
	m.stateSince = time.Now().Add(-time.Minute)
	m.running = true
	m.inFlight = true
	s.monitors[cfg.ID] = m
	s.running = true
	s.schedulerGeneration = 41
	generation := s.schedulerGeneration
	s.mu.Unlock()

	s.StopLatency()
	s.applyPingResultWithGeneration(cfg.ID, generation, network.PingResult{StatusText: "CANCELLED", Error: "context canceled"})

	s.mu.RLock()
	defer s.mu.RUnlock()
	m = s.monitors[cfg.ID]
	if s.schedulerGeneration == generation {
		t.Fatalf("global stop did not invalidate scheduler generation: %d", generation)
	}
	if m.running || m.state != statePaused {
		t.Fatalf("late result changed stopped monitor: running=%v state=%q", m.running, m.state)
	}
	if len(m.history) != 0 {
		t.Fatalf("late stale result must not append history after global stop: history=%d", len(m.history))
	}
	if m.sent != 0 || m.received != 0 || m.downEvents != 0 || !m.lastDownStarted.IsZero() {
		t.Fatalf("late stale result polluted availability: sent=%d recv=%d downEvents=%d downStarted=%v", m.sent, m.received, m.downEvents, m.lastDownStarted)
	}
}

func TestStableV100LastMonitorStopInvalidatesInFlightGeneration(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "m_stop_last", Name: "last stop", Host: "198.51.100.41", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true, HighLatencyMs: 150, LossThreshold: 20}

	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.state = stateUP
	m.stateSince = time.Now().Add(-time.Minute)
	m.running = true
	m.inFlight = true
	s.monitors[cfg.ID] = m
	s.running = true
	s.schedulerGeneration = 73
	generation := s.schedulerGeneration
	s.mu.Unlock()

	s.StopMonitor(cfg.ID)
	s.applyPingResultWithGeneration(cfg.ID, generation, network.PingResult{StatusText: "CANCELLED", Error: "context canceled"})

	s.mu.RLock()
	defer s.mu.RUnlock()
	m = s.monitors[cfg.ID]
	if s.schedulerGeneration == generation {
		t.Fatalf("stopping the last monitor did not invalidate scheduler generation: %d", generation)
	}
	if s.running || m.running || m.state != statePaused {
		t.Fatalf("late result changed last stopped monitor: appRunning=%v running=%v state=%q", s.running, m.running, m.state)
	}
	if len(m.history) != 0 {
		t.Fatalf("late stale result must not append history after last monitor stop: history=%d", len(m.history))
	}
	if m.sent != 0 || m.received != 0 || m.downEvents != 0 || !m.lastDownStarted.IsZero() {
		t.Fatalf("late stale result polluted availability: sent=%d recv=%d downEvents=%d downStarted=%v", m.sent, m.received, m.downEvents, m.lastDownStarted)
	}
}
