package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Do not send traffic: inject paused test configurations directly into the
// in-memory map to exercise the large-batch path without costly AddMonitor IO.
func TestDeleteMonitorsBatch2000PreservesHistoryAndSavesOnce(t *testing.T) {
	s := NewAppState(t.TempDir())
	ids := make([]string, 0, 2002)
	s.mu.Lock()
	for i := 0; i < 2000; i++ {
		id := fmt.Sprintf("test-%04d", i)
		cfg := MonitorConfig{ID: id, Name: id, Host: "127.0.0.1"}
		s.monitors[id] = newMonitor(cfg, 8)
		ids = append(ids, id)
	}
	s.mu.Unlock()
	hist := s.historyFile(ids[0])
	if err := os.MkdirAll(filepath.Dir(hist), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hist, []byte("history-preserved"), 0644); err != nil {
		t.Fatal(err)
	}
	ids = append(ids, ids[0], "not-present")
	deleted, failed, err := s.DeleteMonitorsBatchWithOptions(ids, false)
	if err != nil {
		t.Fatalf("batch deletion: %v", err)
	}
	if len(deleted) != 2000 || len(failed) != 1 || !strings.Contains(failed[0], "not-present") {
		t.Fatalf("deleted=%d failed=%v", len(deleted), failed)
	}
	s.mu.RLock()
	remaining := len(s.monitors)
	s.mu.RUnlock()
	if remaining != 0 {
		t.Fatalf("%d monitors remain", remaining)
	}
	if _, err := os.Stat(hist); err != nil {
		t.Fatalf("history was removed even though deleteHistory=false: %v", err)
	}
	config, err := os.ReadFile(filepath.Join(s.dataDir, "monitors.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(config), "test-0000") {
		t.Fatal("deleted monitor persisted on disk")
	}
}
func TestDeleteMonitorsBatchHistoryOption(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "remove-me", Name: "remove-me", Host: "127.0.0.1"}
	s.mu.Lock()
	s.monitors[cfg.ID] = newMonitor(cfg, 8)
	s.mu.Unlock()
	h := s.historyFile(cfg.ID)
	if err := os.MkdirAll(filepath.Dir(h), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	deleted, failed, err := s.DeleteMonitorsBatchWithOptions([]string{cfg.ID}, true)
	if err != nil || len(deleted) != 1 || len(failed) != 0 {
		t.Fatalf("deleted=%v failed=%v err=%v", deleted, failed, err)
	}
	if _, err := os.Stat(h); !os.IsNotExist(err) {
		t.Fatalf("history still exists or unexpected error: %v", err)
	}
}
