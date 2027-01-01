package core

import (
	"strings"
	"testing"
)

func TestStableV100AddMonitorUsesServerOwnedID(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer s.StopLatency()

	const clientID = `../../client-controlled-@id`
	first, err := s.AddMonitor(MonitorConfig{ID: clientID, Name: "Server owned A", Host: "127.0.0.1"})
	if err != nil {
		t.Fatalf("AddMonitor first: %v", err)
	}
	if first.ID != stableMonitorID("127.0.0.1") {
		t.Fatalf("server monitor ID=%q want=%q", first.ID, stableMonitorID("127.0.0.1"))
	}
	if first.ID == clientID {
		t.Fatalf("client-provided monitor ID was trusted: %q", first.ID)
	}

	second, err := s.AddMonitor(MonitorConfig{ID: clientID, Name: "Server owned B", Host: "127.0.0.2"})
	if err != nil {
		t.Fatalf("AddMonitor second: %v", err)
	}
	if second.ID == first.ID || second.ID == clientID {
		t.Fatalf("monitor IDs not isolated: first=%q second=%q client=%q", first.ID, second.ID, clientID)
	}

	s.mu.RLock()
	_, clientKeyExists := s.monitors[clientID]
	_, firstExists := s.monitors[first.ID]
	_, secondExists := s.monitors[second.ID]
	s.mu.RUnlock()
	if clientKeyExists || !firstExists || !secondExists {
		t.Fatalf("unexpected monitor map ownership: client=%v first=%v second=%v", clientKeyExists, firstExists, secondExists)
	}
}

func TestStableV100AddMonitorResolvesGeneratedIDCollisionWithoutOverwrite(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer s.StopLatency()
	incomingHost := "192.0.2.10"
	baseID := stableMonitorID(incomingHost)
	existing := MonitorConfig{ID: baseID, Name: "Existing", Host: "192.0.2.99", Enabled: true}
	s.mu.Lock()
	s.monitors[baseID] = newMonitor(existing, 10)
	s.mu.Unlock()

	added, err := s.AddMonitor(MonitorConfig{ID: "attacker-id", Name: "Incoming", Host: incomingHost})
	if err != nil {
		t.Fatalf("collision should be resolved with a server-owned alternate ID: %v", err)
	}
	if added.ID == baseID || !strings.HasPrefix(added.ID, baseID+"_") {
		t.Fatalf("unexpected alternate monitor ID: %q base=%q", added.ID, baseID)
	}
	s.mu.RLock()
	gotExisting := s.monitors[baseID].cfg
	_, addedExists := s.monitors[added.ID]
	s.mu.RUnlock()
	if gotExisting.Host != existing.Host || gotExisting.Name != existing.Name || !addedExists {
		t.Fatalf("existing monitor changed or alternate missing: existing=%+v added=%v", gotExisting, addedExists)
	}
}

func TestStableV100UpdateMonitorRequiresExistingServerID(t *testing.T) {
	s := NewAppState(t.TempDir())
	if err := s.UpdateMonitor(MonitorConfig{Host: "127.0.0.1"}); err == nil || !strings.Contains(err.Error(), "id monitor obbligatorio") {
		t.Fatalf("empty update ID should be rejected, got %v", err)
	}
}

func TestStableV100MonitorLifecycleDuplicateUpdateAndHostReuse(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer s.StopLatency()

	first, err := s.AddMonitor(MonitorConfig{Name: "A", Host: "192.0.2.41"})
	if err != nil {
		t.Fatal(err)
	}
	copySnap, err := s.DuplicateMonitor(first.ID)
	if err != nil {
		t.Fatalf("DuplicateMonitor must work for an explicit duplicate: %v", err)
	}
	if copySnap.ID == first.ID || !strings.EqualFold(copySnap.Host, first.Host) {
		t.Fatalf("bad duplicate: first=%+v copy=%+v", first, copySnap)
	}

	second, err := s.AddMonitor(MonitorConfig{Name: "B", Host: "192.0.2.42"})
	if err != nil {
		t.Fatal(err)
	}
	secondCfg := s.monitors[second.ID].cfg
	secondCfg.Host = first.Host
	if err := s.UpdateMonitor(secondCfg); err == nil || !strings.Contains(err.Error(), "già presente") {
		t.Fatalf("changing a monitor to an already-used host must be rejected, got %v", err)
	}

	// Existing explicit duplicates must still be editable when their host is not changed.
	copyCfg := s.monitors[copySnap.ID].cfg
	copyCfg.Name = "A copia modificata"
	if err := s.UpdateMonitor(copyCfg); err != nil {
		t.Fatalf("editing an explicit duplicate without changing host must remain valid: %v", err)
	}

	firstCfg := s.monitors[first.ID].cfg
	firstCfg.Host = "192.0.2.43"
	if err := s.UpdateMonitor(firstCfg); err != nil {
		t.Fatalf("moving first monitor to a free host: %v", err)
	}
	// Remove the explicit copy so the original host is logically free, while the
	// original deterministic ID remains attached to the moved monitor.
	if err := s.DeleteMonitor(copySnap.ID); err != nil {
		t.Fatal(err)
	}
	readded, err := s.AddMonitor(MonitorConfig{Name: "A readded", Host: "192.0.2.41"})
	if err != nil {
		t.Fatalf("old host must be reusable after an edit: %v", err)
	}
	if readded.ID == first.ID || !strings.HasPrefix(readded.ID, stableMonitorID("192.0.2.41")+"_") {
		t.Fatalf("host reuse did not allocate a safe alternate ID: first=%q readded=%q", first.ID, readded.ID)
	}
}

func TestStableV100AddMTRTargetUsesServerOwnedID(t *testing.T) {
	s := NewAppState(t.TempDir())
	const clientID = `../../client-controlled-@mtr`

	first, err := s.AddMTRTarget(MTRTargetConfig{ID: clientID, Name: "MTR A", Target: "192.0.2.20"})
	if err != nil {
		t.Fatalf("AddMTRTarget first: %v", err)
	}
	if first.ID != stableMTRTargetID("192.0.2.20") || first.ID == clientID {
		t.Fatalf("unexpected first MTR ID=%q", first.ID)
	}
	second, err := s.AddMTRTarget(MTRTargetConfig{ID: clientID, Name: "MTR B", Target: "192.0.2.21"})
	if err != nil {
		t.Fatalf("AddMTRTarget second: %v", err)
	}
	if second.ID == first.ID || second.ID == clientID {
		t.Fatalf("MTR IDs not isolated: first=%q second=%q client=%q", first.ID, second.ID, clientID)
	}

	s.mu.RLock()
	_, clientKeyExists := s.mtrTargets[clientID]
	_, firstExists := s.mtrTargets[first.ID]
	_, secondExists := s.mtrTargets[second.ID]
	s.mu.RUnlock()
	if clientKeyExists || !firstExists || !secondExists {
		t.Fatalf("unexpected MTR map ownership: client=%v first=%v second=%v", clientKeyExists, firstExists, secondExists)
	}
}

func TestStableV100AddMTRTargetResolvesGeneratedIDCollisionWithoutOverwrite(t *testing.T) {
	s := NewAppState(t.TempDir())
	incomingTarget := "192.0.2.30"
	baseID := stableMTRTargetID(incomingTarget)
	existing := MTRTargetConfig{ID: baseID, Name: "Existing MTR", Target: "192.0.2.99", Enabled: true}
	s.mu.Lock()
	s.mtrTargets[baseID] = newMTRTarget(existing, 10)
	s.mu.Unlock()

	added, err := s.AddMTRTarget(MTRTargetConfig{ID: "attacker-id", Name: "Incoming MTR", Target: incomingTarget})
	if err != nil {
		t.Fatalf("MTR collision should be resolved with an alternate server ID: %v", err)
	}
	if added.ID == baseID || !strings.HasPrefix(added.ID, baseID+"_") {
		t.Fatalf("unexpected alternate MTR ID: %q base=%q", added.ID, baseID)
	}
	s.mu.RLock()
	gotExisting := s.mtrTargets[baseID].cfg
	_, addedExists := s.mtrTargets[added.ID]
	s.mu.RUnlock()
	if gotExisting.Target != existing.Target || gotExisting.Name != existing.Name || !addedExists {
		t.Fatalf("existing MTR changed or alternate missing: %+v added=%v", gotExisting, addedExists)
	}
}

func TestStableV100UpdateMTRTargetRequiresExistingServerID(t *testing.T) {
	s := NewAppState(t.TempDir())
	if err := s.UpdateMTRTarget(MTRTargetConfig{Target: "192.0.2.40"}); err == nil || !strings.Contains(err.Error(), "id target WinMTR obbligatorio") {
		t.Fatalf("empty MTR update ID should be rejected, got %v", err)
	}
}

func TestStableV100MTRLifecycleDuplicateUpdateAndTargetReuse(t *testing.T) {
	s := NewAppState(t.TempDir())
	first, err := s.AddMTRTarget(MTRTargetConfig{Name: "MTR A", Target: "192.0.2.51"})
	if err != nil {
		t.Fatal(err)
	}
	copySnap, err := s.DuplicateMTRTarget(first.ID)
	if err != nil {
		t.Fatalf("DuplicateMTRTarget must work for an explicit duplicate: %v", err)
	}
	if copySnap.ID == first.ID || !strings.EqualFold(copySnap.Target, first.Target) {
		t.Fatalf("bad MTR duplicate: first=%+v copy=%+v", first, copySnap)
	}

	second, err := s.AddMTRTarget(MTRTargetConfig{Name: "MTR B", Target: "192.0.2.52"})
	if err != nil {
		t.Fatal(err)
	}
	secondCfg := s.mtrTargets[second.ID].cfg
	secondCfg.Target = first.Target
	if err := s.UpdateMTRTarget(secondCfg); err == nil || !strings.Contains(err.Error(), "già presente") {
		t.Fatalf("changing an MTR target to an already-used target must be rejected, got %v", err)
	}

	copyCfg := s.mtrTargets[copySnap.ID].cfg
	copyCfg.Name = "MTR A copia modificata"
	if err := s.UpdateMTRTarget(copyCfg); err != nil {
		t.Fatalf("editing an explicit MTR duplicate without changing target must remain valid: %v", err)
	}

	firstCfg := s.mtrTargets[first.ID].cfg
	firstCfg.Target = "192.0.2.53"
	if err := s.UpdateMTRTarget(firstCfg); err != nil {
		t.Fatalf("moving MTR target to a free address: %v", err)
	}
	if err := s.DeleteMTRTarget(copySnap.ID); err != nil {
		t.Fatal(err)
	}
	readded, err := s.AddMTRTarget(MTRTargetConfig{Name: "MTR A readded", Target: "192.0.2.51"})
	if err != nil {
		t.Fatalf("old MTR target must be reusable after an edit: %v", err)
	}
	if readded.ID == first.ID || !strings.HasPrefix(readded.ID, stableMTRTargetID("192.0.2.51")+"_") {
		t.Fatalf("MTR target reuse did not allocate safe alternate ID: first=%q readded=%q", first.ID, readded.ID)
	}
}

func TestStableV100ServerOwnedIDsRemainSafeAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	s := NewAppState(dir)
	defer s.StopLatency()
	first, err := s.AddMonitor(MonitorConfig{Name: "Persisted A", Host: "192.0.2.61"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := s.monitors[first.ID].cfg
	cfg.Host = "192.0.2.62"
	if err := s.UpdateMonitor(cfg); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s.StopLatency()

	reloaded := NewAppState(dir)
	defer reloaded.StopLatency()
	readded, err := reloaded.AddMonitor(MonitorConfig{Name: "Persisted old host", Host: "192.0.2.61"})
	if err != nil {
		t.Fatalf("old host must remain addable after restart: %v", err)
	}
	if readded.ID == first.ID || !strings.HasPrefix(readded.ID, stableMonitorID("192.0.2.61")+"_") {
		t.Fatalf("restart collision not safely resolved: original=%q readded=%q", first.ID, readded.ID)
	}

	mtr, err := reloaded.AddMTRTarget(MTRTargetConfig{Name: "Persisted MTR", Target: "192.0.2.71"})
	if err != nil {
		t.Fatal(err)
	}
	mtrCfg := reloaded.mtrTargets[mtr.ID].cfg
	mtrCfg.Target = "192.0.2.72"
	if err := reloaded.UpdateMTRTarget(mtrCfg); err != nil {
		t.Fatal(err)
	}
	if err := reloaded.Save(); err != nil {
		t.Fatal(err)
	}

	reloadedAgain := NewAppState(dir)
	defer reloadedAgain.StopLatency()
	readdedMTR, err := reloadedAgain.AddMTRTarget(MTRTargetConfig{Name: "Persisted old MTR", Target: "192.0.2.71"})
	if err != nil {
		t.Fatalf("old MTR target must remain addable after restart: %v", err)
	}
	if readdedMTR.ID == mtr.ID || !strings.HasPrefix(readdedMTR.ID, stableMTRTargetID("192.0.2.71")+"_") {
		t.Fatalf("restart MTR collision not safely resolved: original=%q readded=%q", mtr.ID, readdedMTR.ID)
	}
}

func TestStableV100MonitorImportUsesCollisionSafeServerOwnedID(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer s.StopLatency()

	first, err := s.AddMonitor(MonitorConfig{Name: "Original", Host: "192.0.2.81"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := s.monitors[first.ID].cfg
	cfg.Host = "192.0.2.82"
	if err := s.UpdateMonitor(cfg); err != nil {
		t.Fatal(err)
	}

	res := s.ImportMonitorsWithFilename("Nome,Host,Gruppo,Tag,IntervalloSec\nReimport old host,192.0.2.81,Closure,import,30\n", "closure_import.csv")
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected import errors: %v", res.Errors)
	}
	if res.Imported != 1 {
		t.Fatalf("imported=%d want=1 result=%+v", res.Imported, res)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	if got := s.monitors[first.ID].cfg.Host; got != "192.0.2.82" {
		t.Fatalf("existing monitor was overwritten by import: host=%q", got)
	}
	var importedID string
	for id, m := range s.monitors {
		if strings.EqualFold(m.cfg.Host, "192.0.2.81") {
			importedID = id
			break
		}
	}
	if importedID == "" {
		t.Fatal("imported old host not found")
	}
	base := stableMonitorID("192.0.2.81")
	if importedID == first.ID || !strings.HasPrefix(importedID, base+"_") {
		t.Fatalf("import did not allocate collision-safe ID: original=%q imported=%q base=%q", first.ID, importedID, base)
	}
}

func TestStableV100MonitorImportSkipsAmbiguousExplicitDuplicatesDeterministically(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer s.StopLatency()

	first, err := s.AddMonitor(MonitorConfig{Name: "Duplicate source", Host: "192.0.2.91"})
	if err != nil {
		t.Fatal(err)
	}
	copySnap, err := s.DuplicateMonitor(first.ID)
	if err != nil {
		t.Fatalf("duplicate monitor setup failed: %v", err)
	}

	beforeFirst := s.monitors[first.ID].cfg.Name
	beforeCopy := s.monitors[copySnap.ID].cfg.Name
	csv := "Nome,Host,Gruppo,Tag,IntervalloSec\nImported ambiguous name,192.0.2.91,Closure,ambiguous,30\n"
	res := s.ImportMonitorsWithFilename(csv, "ambiguous_duplicate.csv")
	if res.Imported != 0 || res.Updated != 0 || res.Skipped != 1 || res.Duplicates != 1 {
		t.Fatalf("ambiguous import must be skipped deterministically: %+v", res)
	}
	if len(res.Errors) == 0 || !strings.Contains(strings.ToLower(res.Errors[0]), "ambiguo") {
		t.Fatalf("ambiguous import did not report an explicit error: %+v", res.Errors)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	if got := s.monitors[first.ID].cfg.Name; got != beforeFirst {
		t.Fatalf("ambiguous import modified original monitor: got=%q want=%q", got, beforeFirst)
	}
	if got := s.monitors[copySnap.ID].cfg.Name; got != beforeCopy {
		t.Fatalf("ambiguous import modified duplicated monitor: got=%q want=%q", got, beforeCopy)
	}
}
