package core

import (
	"fmt"
	"testing"
	"time"
)

func TestTargetInventoryDistinguishesTotalVisibleAndFilters(t *testing.T) {
	s := NewAppState(t.TempDir())
	now := time.Now()
	s.mu.Lock()
	s.monitors = map[string]*monitorRuntime{}
	for i := 0; i < 321; i++ {
		st := stateUP
		grp := "Cloud AWS"
		if i >= 241 {
			st = stateWarning
			grp = "VPN Mondo"
		}
		id := fmt.Sprintf("m%03d", i)
		s.monitors[id] = &monitorRuntime{cfg: MonitorConfig{ID: id, Name: fmt.Sprintf("Target Completo | Gruppo | Host | 10.0.%d.%d", i/255, i%255), Host: fmt.Sprintf("10.0.%d.%d", i/255, i%255), Group: grp, Enabled: true, IntervalMs: 30000}, running: true, state: st, sent: 1, received: 1, lastCheck: now, nextCheck: now.Add(30 * time.Second)}
	}
	s.mu.Unlock()
	invAll := s.TargetInventory("", "all", "all")
	if invAll["totalTargets"].(int) != 321 || invAll["visibleTargets"].(int) != 321 || invAll["hiddenByFilters"].(int) != 0 {
		t.Fatalf("unexpected all inventory: %#v", invAll)
	}
	invUP := s.TargetInventory("", "UP", "all")
	if invUP["totalTargets"].(int) != 321 || invUP["visibleTargets"].(int) != 241 || invUP["hiddenByFilters"].(int) != 80 {
		t.Fatalf("unexpected filtered inventory: %#v", invUP)
	}
}

func TestImportAuditCountsDuplicateAndPreservesFullName(t *testing.T) {
	s := NewAppState(t.TempDir())
	t.Cleanup(s.StopLatency)
	csv := "Nome,Host,Gruppo,IntervalloSec\n" +
		"Mullvad VPN | Finlandia | Helsinki | Blix | 193.138.7.197,193.138.7.197,VPN / Mullvad,30\n" +
		"Mullvad VPN | Finlandia | Helsinki | Blix | 193.138.7.197 duplicate,193.138.7.197,VPN / Mullvad,30\n"
	res := s.ImportMonitorsWithFilename(csv, "test_321.csv")
	if res.RowsRead != 2 || res.ValidTargets != 2 || res.Imported != 1 || res.Duplicates != 1 || res.Skipped != 1 || res.IntervalSec != 30 {
		t.Fatalf("unexpected import result: %#v", res)
	}
	audit := s.LastImportAudit()
	if audit.Filename != "test_321.csv" || audit.RowsRead != 2 || audit.ValidTargets != 2 || audit.Duplicates != 1 || audit.NamesPreserved == 0 {
		t.Fatalf("unexpected audit: %#v", audit)
	}
}
