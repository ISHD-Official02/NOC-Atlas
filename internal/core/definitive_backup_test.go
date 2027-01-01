package core

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestDefinitiveBackupIntegrityAndUniqueness(t *testing.T) {
	s := NewAppState(t.TempDir())
	if err := s.ensureDirs(); err != nil {
		t.Fatal(err)
	}
	data := []byte(`{"test":"backup-only"}`)
	if err := os.WriteFile(filepath.Join(s.dataDir, "settings.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	a, b := s.CreateBackup("qa"), s.CreateBackup("qa")
	if a == "" || b == "" || a == b {
		t.Fatalf("invalid backup names: %q, %q", a, b)
	}
	for _, path := range []string{a, b} {
		zr, err := zip.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, f := range zr.File {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			buf, e := io.ReadAll(r)
			r.Close()
			if e != nil {
				t.Fatal(e)
			}
			if f.Name == "settings.json" {
				found = string(buf) == string(data)
			}
		}
		zr.Close()
		if !found {
			t.Fatal("configuration missing or changed")
		}
	}
	// An unreadable input (directory rather than file) cannot produce a reported successful ZIP.
	if err := os.Remove(filepath.Join(s.dataDir, "events.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(s.dataDir, "events.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if got := s.CreateBackup("qa_failure"); got != "" {
		t.Fatalf("reported success despite read failure: %s", got)
	}
	files, _ := filepath.Glob(filepath.Join(s.backupDir, ".noc-backup-*.tmp"))
	if len(files) > 0 {
		t.Fatal("temporary backup left behind")
	}
}
