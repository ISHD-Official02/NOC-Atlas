package core

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"
)

func TestStableV100CSVSafeNeutralizesSpreadsheetFormulaPrefixes(t *testing.T) {
	cases := map[string]string{
		"=SUM(1,2)":   "'=SUM(1,2)",
		"+cmd":        "'+cmd",
		"-1+2":        "'-1+2",
		"@SUM(A1)":    "'@SUM(A1)",
		"  =1+1":      "'  =1+1",
		"normal":      "normal",
		"line\nbreak": "line break",
	}
	for in, want := range cases {
		if got := CSVSafe(in); got != want {
			t.Fatalf("CSVSafe(%q)=%q want %q", in, got, want)
		}
	}
}

func TestStableV100InventoryAndReliabilityCSVNeutralizeFormulaFields(t *testing.T) {
	s := NewAppState(t.TempDir())
	now := time.Now()
	s.mu.Lock()
	s.monitors = map[string]*monitorRuntime{
		"m1": {
			cfg:     MonitorConfig{ID: "m1", Name: "=SUM(1,2)", Host: "+cmd", Group: "@group", Enabled: true, IntervalMs: 30000},
			running: true, state: stateUP, sent: 2, received: 2, lastCheck: now, nextCheck: now.Add(30 * time.Second),
		},
	}
	s.mu.Unlock()

	for label, dataFn := range map[string]func() []byte{
		"inventory":   func() []byte { b, _ := s.ExportTargetInventoryCSV("", "all", "all"); return b },
		"reliability": func() []byte { b, _ := s.ExportReliabilityCSV(); return b },
	} {
		r := csv.NewReader(strings.NewReader(string(dataFn())))
		rows, err := r.ReadAll()
		if err != nil {
			t.Fatalf("%s CSV parse failed: %v", label, err)
		}
		if len(rows) < 2 {
			t.Fatalf("%s CSV missing data row: %#v", label, rows)
		}
		if rows[1][0] != "'=SUM(1,2)" || rows[1][1] != "'+cmd" || rows[1][2] != "'@group" {
			t.Fatalf("%s unsafe CSV fields: %#v", label, rows[1][:3])
		}
	}
}
