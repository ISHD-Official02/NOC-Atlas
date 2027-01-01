package core

import (
	"strings"
	"testing"
	"time"
)

func TestDashboardPasswordPBKDF2AndLegacyMigration(t *testing.T) {
	salt, hash := hashDashboardPassword("secret-password")
	if salt != "pbkdf2-v1" || !strings.HasPrefix(hash, "pbkdf2-sha256$v1$") {
		t.Fatalf("expected pbkdf2 hash, salt=%q hash=%q", salt, hash)
	}
	ok, legacy := dashboardPasswordOKWithLegacy("secret-password", salt, hash)
	if !ok || legacy {
		t.Fatalf("expected pbkdf2 password to verify without legacy migration")
	}
	legacySalt := randomSalt()
	legacyHash := passwordHash(legacySalt, "legacy-password")
	ok, legacy = dashboardPasswordOKWithLegacy("legacy-password", legacySalt, legacyHash)
	if !ok || !legacy {
		t.Fatalf("expected legacy hash to verify and request migration")
	}
}

func TestMarkdownCellEscapesPipesAndNewlines(t *testing.T) {
	got := markdownCell("Mullvad VPN | Finlandia | Helsinki\nBlix `node`")
	if !strings.Contains(got, `\|`) || strings.Contains(got, "\n") || !strings.Contains(got, "\\`") {
		t.Fatalf("markdown cell not escaped correctly: %q", got)
	}
}

func TestGroupCoverageCountsDisabledSeparately(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.monitors = map[string]*monitorRuntime{
		"a": {cfg: MonitorConfig{ID: "a", Name: "Italia A", Host: "1.1.1.1", Group: "TestGroup", Enabled: true}, running: true, state: stateUP, lastCheck: time.Now()},
		"b": {cfg: MonitorConfig{ID: "b", Name: "Italia B", Host: "1.1.1.2", Group: "TestGroup", Enabled: false}, running: false, state: statePaused},
	}
	groups := s.GroupCoverage()
	if len(groups) != 1 {
		t.Fatalf("expected one group, got %#v", groups)
	}
	if groups[0]["enabled"] != 1 || groups[0]["disabled"] != 1 {
		t.Fatalf("enabled/disabled counts wrong: %#v", groups[0])
	}
}
