package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteJSONAtomicCreatesBackupAndReplacesContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := writeJSONAtomic(path, map[string]any{"version": "old"}); err != nil {
		t.Fatalf("first write: %v", err)
	}
	if err := writeJSONAtomic(path, map[string]any{"version": "new"}); err != nil {
		t.Fatalf("second write: %v", err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read current: %v", err)
	}
	var got map[string]string
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("json current: %v", err)
	}
	if got["version"] != "new" {
		t.Fatalf("current version=%q", got["version"])
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatalf("expected .bak backup: %v", err)
	}
}
