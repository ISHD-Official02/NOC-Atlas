package core

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFreshInstallKeepsRuntimeDataScaffoldWithoutDefaultDestinationsOrCSV(t *testing.T) {
	dir := t.TempDir()
	state := NewAppState(dir)

	if got := state.MonitorCount(); got != 0 {
		t.Fatalf("fresh install has %d latency destinations, want 0", got)
	}
	if got := len(state.MTRTargets(false)); got != 0 {
		t.Fatalf("fresh install has %d WinMTR targets, want 0", got)
	}

	// Runtime state files must exist from the first launch. Only the destination
	// inventories are empty; data infrastructure itself is not removed.
	for _, name := range []string{"settings.json", "events.json", "monitors.json", "mtr_targets.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("missing first-run data file %s: %v", name, err)
		}
	}
	for _, name := range []string{"monitors.json", "mtr_targets.json"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if strings.TrimSpace(string(b)) != "[]" {
			t.Fatalf("%s contains seeded destinations: %s", name, strings.TrimSpace(string(b)))
		}
	}

	for _, rel := range []string{
		filepath.Join("exports", "screenshots"),
		filepath.Join("history", "monitors"),
		filepath.Join("reports", "sessions"),
		"logs", "backup", "settings",
	} {
		info, err := os.Stat(filepath.Join(dir, rel))
		if err != nil || !info.IsDir() {
			t.Fatalf("missing runtime data directory %s: %v", rel, err)
		}
	}

	var csvFiles []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".csv") {
			csvFiles = append(csvFiles, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk fresh data dir: %v", err)
	}
	if len(csvFiles) != 0 {
		t.Fatalf("fresh install generated CSV files: %v", csvFiles)
	}
}
