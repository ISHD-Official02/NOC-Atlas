package server

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/core"
)

func TestStableV100LatencyGraphCSVIsRFC4180AndFormulaSafe(t *testing.T) {
	snap := core.MonitorSnapshot{MonitorConfig: core.MonitorConfig{Name: "=SUM(1,2)", Host: "+host"}, LastError: "@error,with,comma"}
	rows := []core.HistoryBucket{{Start: time.Date(2026, 9, 8, 10, 0, 0, 0, time.UTC), Sent: 3, Received: 2, AvgLatencyMs: 42, AvgJitterMs: 3, LossPercent: 33.33, Status: "-DOWN", MinLatencyMs: 40, MaxLatencyMs: 45}}
	data := buildLatencyGraphCSV("=id", "@period", "+metric", snap, rows)
	r := csv.NewReader(strings.NewReader(string(data)))
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("graph CSV parse failed: %v\n%s", err, string(data))
	}
	if len(records) != 2 || len(records[1]) != 16 {
		t.Fatalf("unexpected CSV shape: %#v", records)
	}
	got := records[1]
	want := []string{"'=id", "'=SUM(1,2)", "'+host", "'@period", "'+metric"}
	for i, w := range want {
		if got[i] != w {
			t.Fatalf("field %d=%q want %q", i, got[i], w)
		}
	}
	if got[9] != "'-DOWN" || got[10] != "'@error,with,comma" {
		t.Fatalf("status/error not neutralized: %#v", got[9:11])
	}
}
