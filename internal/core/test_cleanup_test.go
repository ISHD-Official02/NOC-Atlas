package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	cleanupCoreTestRuntimeResidues()
	os.Exit(code)
}

func TestCoreTestsDoNotLeaveRuntimeHistoryResidues(t *testing.T) {
	cleanupCoreTestRuntimeResidues()
	if _, err := os.Stat(filepath.Join("history", "monitors", "m0_history.jsonl")); !os.IsNotExist(err) {
		t.Fatalf("runtime history residue still present after cleanup: %v", err)
	}
}

func cleanupCoreTestRuntimeResidues() {
	_ = os.Remove(filepath.Join("history", "monitors", "m0_history.jsonl"))
	_ = os.Remove(filepath.Join("history", "monitors"))
	_ = os.Remove(filepath.Join("history"))
}
