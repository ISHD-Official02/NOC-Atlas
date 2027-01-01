package main

import (
	"runtime"
	"testing"
)

func TestDataDirLockIsExclusiveAndReleased(t *testing.T) {
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		t.Skip("lock non implementato su questa piattaforma")
	}
	dir := t.TempDir()
	release, free := acquireDataDirLock(dir)
	if !free {
		t.Fatal("prima istanza rifiutata")
	}
	if _, free := acquireDataDirLock(dir); free {
		t.Fatal("seconda istanza ammessa sulla stessa cartella dati")
	}
	if other, free := acquireDataDirLock(t.TempDir()); !free {
		t.Fatal("cartella diversa rifiutata")
	} else {
		other()
	}
	release()
	again, free := acquireDataDirLock(dir)
	if !free {
		t.Fatal("lock non rilasciato")
	}
	again()
}
