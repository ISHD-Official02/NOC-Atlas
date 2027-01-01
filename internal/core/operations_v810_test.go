package core

import (
	"fmt"
	"testing"
	"time"
)

func TestOperationsCoverage321Targets(t *testing.T) {
	s := &AppState{settings: defaultSettings(), monitors: map[string]*monitorRuntime{}, sem: make(chan struct{}, defaultSettings().MaxConcurrentPings), startedAt: time.Now()}
	now := time.Now()
	for i := 0; i < 321; i++ {
		id := fmt.Sprintf("m%d", i)
		s.monitors[id] = &monitorRuntime{cfg: MonitorConfig{ID: id, Name: fmt.Sprintf("AWS | Francia | Parigi | 52.46.68.%d", i%254), Host: fmt.Sprintf("52.46.68.%d", i%254), Group: "Cloud AWS", Enabled: true, IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "auto"}, state: stateUP, running: true, sent: 10, received: 10, lastLatency: 42, totalLatency: 420, lastCheck: now.Add(-10 * time.Second), nextCheck: now.Add(20 * time.Second), minLatency: 40, maxLatency: 44, stateSince: now.Add(-time.Hour)}
	}
	cov := s.TargetCoverage()
	if cov["total"].(int) != 321 || cov["tested30s"].(int) != 321 || cov["neverTested"].(int) != 0 {
		t.Fatalf("coverage inattesa: %#v", cov)
	}
	ops := s.OperationsSummary()
	if ops["profileHint"].(string) != "Large Scale / 300+ Targets" {
		t.Fatalf("profile hint errato: %#v", ops["profileHint"])
	}
}

func TestOperationsGeographicWarningDoesNotZeroHealth(t *testing.T) {
	s := &AppState{settings: defaultSettings(), monitors: map[string]*monitorRuntime{}, sem: make(chan struct{}, defaultSettings().MaxConcurrentPings), startedAt: time.Now()}
	now := time.Now()
	s.monitors["au"] = &monitorRuntime{cfg: MonitorConfig{ID: "au", Name: "Proton VPN | Australia | Sydney | HostRoyale | AU#250 | 180.149.228.74", Host: "180.149.228.74", Group: "Proton VPN", Enabled: true, IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "auto"}, state: stateWarning, running: true, sent: 10, received: 10, lastLatency: 307, totalLatency: 3070, lastCheck: now.Add(-5 * time.Second), nextCheck: now.Add(25 * time.Second), minLatency: 300, maxLatency: 315, stateSince: now.Add(-time.Hour)}
	health := s.OperationHealth()
	if health["warningGeographic"].(int) != 1 {
		t.Fatalf("warning geografico non rilevato: %#v", health)
	}
	if health["score"].(int) < 80 {
		t.Fatalf("health troppo penalizzato per warning geografico: %#v", health)
	}
}

func TestCSVImportAuditPreservesFullNamesAndInterval(t *testing.T) {
	s := &AppState{settings: defaultSettings()}
	csv := "Nome,Host,Gruppo,IntervalloSec\nMullvad VPN | Finlandia | Helsinki | Blix | 193.138.7.197,193.138.7.197,Mullvad VPN,30\nProton VPN | Australia | Sydney | HostRoyale Technologies Pvt Ltd | AU#250 | 180.149.228.74,180.149.228.74,Proton VPN,30\n"
	audit := s.AuditImportContent(csv)
	if audit["validTargets"].(int) != 2 || audit["intervalSec"].(int) != 30 || audit["namesPreserved"].(int) != 2 {
		t.Fatalf("audit import inatteso: %#v", audit)
	}
}
