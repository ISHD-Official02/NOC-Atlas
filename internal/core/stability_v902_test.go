package core

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

func TestV902Import315AtomicSpacingAndStats(t *testing.T) {
	s := NewAppState(t.TempDir())
	var b strings.Builder
	b.WriteString("Nome,Host,Gruppo,Tag,IntervalloSec\n")
	for i := 1; i <= 315; i++ {
		fmt.Fprintf(&b, "Target %03d,198.51.%d.%d,Test,v902,30\n", i, i/250, (i%250)+1)
	}
	res := s.ImportMonitorsWithFilename(b.String(), "v902_315.csv")
	defer s.StopLatency()
	if res.Imported != 315 || res.Skipped != 0 {
		t.Fatalf("unexpected import result: imported=%d skipped=%d errors=%v", res.Imported, res.Skipped, res.Errors)
	}
	deadline := time.Now().Add(2 * time.Second)
	var diag map[string]any
	for time.Now().Before(deadline) {
		diag = s.SchedulerDiagnostics()
		if diag["activeTargets"].(int) == 315 && diag["schedulerSpacingMs"].(int64) > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	diag = s.SchedulerDiagnostics()
	if got := diag["activeTargets"].(int); got != 315 {
		t.Fatalf("activeTargets=%d", got)
	}
	spacing := diag["schedulerSpacingMs"].(int64)
	if spacing < 90 || spacing > 100 {
		t.Fatalf("schedulerSpacingMs=%d, want about 95; diag=%v", spacing, diag)
	}
	if got := diag["currentCycleTargetCount"].(int); got != 315 {
		t.Fatalf("currentCycleTargetCount=%d", got)
	}
	if diag["schedulerGeneration"].(uint64) == 0 {
		t.Fatalf("schedulerGeneration not initialized: %v", diag)
	}
}

func TestV902InFlightGuardDoesNotIncrementRawLoss(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "m1", Name: "m1", Host: "198.51.100.1", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "auto", Enabled: true}
	s.mu.Lock()
	s.monitors[cfg.ID] = newMonitor(cfg, 10)
	s.monitors[cfg.ID].running = true
	s.running = true
	s.mu.Unlock()
	first := s.trySchedulePing(cfg.ID, time.Now())
	second := s.trySchedulePing(cfg.ID, time.Now().Add(31*time.Second))
	s.mu.RLock()
	sent := s.monitors[cfg.ID].sent
	received := s.monitors[cfg.ID].received
	already := s.schedulerSamplesAlreadyInFlight
	s.mu.RUnlock()
	if !first || second {
		t.Fatalf("inflight guard failed first=%v second=%v", first, second)
	}
	if sent != 0 || received != 0 {
		t.Fatalf("inflight guard must not affect RAW counters: sent=%d received=%d", sent, received)
	}
	if already != 1 {
		t.Fatalf("samplesAlreadyInFlight=%d", already)
	}
}

func TestV903StaleGenerationPingResultIgnored(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "m1", Name: "m1", Host: "198.51.100.1", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "auto", Enabled: true}
	s.mu.Lock()
	s.monitors[cfg.ID] = newMonitor(cfg, 10)
	s.monitors[cfg.ID].running = true
	s.monitors[cfg.ID].inFlight = true
	s.running = true
	s.schedulerGeneration = 2
	s.mu.Unlock()

	s.applyPingResultWithGeneration(cfg.ID, 1, network.PingResult{Target: cfg.Host, IP: cfg.Host, StatusText: "OK", OK: true, RTTMs: 10, RTTMsExact: 10})

	s.mu.RLock()
	m := s.monitors[cfg.ID]
	if m.sent != 0 || m.received != 0 || m.state == stateUP {
		t.Fatalf("stale generation result affected monitor: sent=%d received=%d state=%s", m.sent, m.received, m.state)
	}
	if m.inFlight {
		t.Fatalf("stale generation result did not clear inFlight")
	}
	s.mu.RUnlock()
}

func TestV903ImportPreservesManuallyPausedExistingTarget(t *testing.T) {
	s := NewAppState(t.TempDir())
	csv1 := "Nome,Host,Gruppo,Tag,IntervalloSec\nTarget A,198.51.100.10,Test,v903,30\n"
	res := s.ImportMonitorsWithFilename(csv1, "initial.csv")
	if res.Imported != 1 {
		t.Fatalf("initial import failed: %+v", res)
	}
	var id string
	s.mu.RLock()
	for k := range s.monitors {
		id = k
	}
	s.mu.RUnlock()
	if id == "" {
		t.Fatal("monitor not found after import")
	}
	s.StopMonitor(id)
	csv2 := "Nome,Host,Gruppo,Tag,IntervalloSec\nTarget A Updated,198.51.100.10,Test,v903,30\n"
	res = s.ImportMonitorsWithFilename(csv2, "update.csv")
	if res.Imported != 1 {
		t.Fatalf("update import failed: %+v", res)
	}
	s.mu.RLock()
	m := s.monitors[id]
	if m.running || m.state != statePaused {
		t.Fatalf("paused existing target was reactivated: running=%v state=%s", m.running, m.state)
	}
	s.mu.RUnlock()
}
