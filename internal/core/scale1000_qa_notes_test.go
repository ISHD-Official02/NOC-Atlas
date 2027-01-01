package core

import (
	"fmt"
	"testing"
)

// TestScale1000DiagnosticInventoryNoNetwork exercises synthetic targets without
// sending even a single packet to third-party addresses.
func TestScale1000DiagnosticInventoryNoNetwork(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	for i := 0; i < 1000; i++ {
		id := fmt.Sprintf("synthetic-%04d", i)
		s.monitors[id] = &monitorRuntime{cfg: MonitorConfig{ID: id, Name: id, Host: "192.0.2.1", IntervalMs: 30000, Enabled: true}, running: true}
	}
	s.applyLargeScaleRuntimeProfileLocked()
	s.mu.Unlock()
	diag := s.SchedulerDiagnostics()
	if diag["monitorCount"] != 1000 {
		t.Fatalf("expected 1000 in diagnostics, got %v", diag["monitorCount"])
	}
	if diag["maxConcurrentPings"] != 64 {
		t.Fatalf("expected capacity of 64 from runtime, got %v", diag["maxConcurrentPings"])
	}
	if diag["burstTarget"] != 48 {
		t.Fatalf("1000+ diagnostic burst target invalid: %v", diag["burstTarget"])
	}
}
