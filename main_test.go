package main

import (
	"os"
	"path/filepath"
	"testing"

	"nocmaterialpro.local/suite/internal/core"
)

func TestEnforceSafeLANAccessFallsBackWithoutAdminPassword(t *testing.T) {
	bind, port, mode, fallback := enforceSafeLANAccess("0.0.0.0", 8080, "lan", core.Settings{}, false)
	if !fallback {
		t.Fatalf("expected fallback for LAN without admin password")
	}
	if bind != "127.0.0.1" || port != 0 || mode != "local" {
		t.Fatalf("unsafe fallback: bind=%q port=%d mode=%q", bind, port, mode)
	}
}

func TestEnforceSafeLANAccessAllowsLANWithAdminPassword(t *testing.T) {
	settings := core.Settings{DashboardAdminPasswordHash: "pbkdf2-sha256$v1$iter=210000$dummy$dummy"}
	bind, port, mode, fallback := enforceSafeLANAccess("0.0.0.0", 8080, "lan", settings, false)
	if fallback {
		t.Fatalf("unexpected fallback with admin password configured")
	}
	if bind != "0.0.0.0" || port != 8080 || mode != "lan" {
		t.Fatalf("unexpected LAN values: bind=%q port=%d mode=%q", bind, port, mode)
	}
}

func TestDesiredBindLocalUsesStableHTTPSPort(t *testing.T) {
	st := core.Settings{DashboardAccessMode: "local", DashboardHTTPSPort: 55281}
	bind, port := desiredBind(st, false)
	if bind != "127.0.0.1" || port != 55281 {
		t.Fatalf("local bind=%q port=%d, want 127.0.0.1:55281", bind, port)
	}
}

func TestDesiredBindSafeModeKeepsEphemeralLoopback(t *testing.T) {
	st := core.Settings{DashboardAccessMode: "remote", DashboardBindIP: "0.0.0.0", DashboardHTTPSPort: 55281, DashboardAdminPasswordHash: "configured"}
	bind, port := desiredBind(st, true)
	if bind != "127.0.0.1" || port != 0 {
		t.Fatalf("safe mode bind=%q port=%d, want 127.0.0.1:0", bind, port)
	}
}

func TestConfiguredPrimaryLocalURLFromDisk(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"dashboardTransportMode":"http","dashboardPort":55880,"dashboardHttpsPort":55881}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := configuredPrimaryLocalURLFromDisk(dir); got != "https://127.0.0.1:55881/" {
		t.Fatalf("configured URL=%q", got)
	}
}
