package core

import (
	"encoding/json"
	"testing"
	"time"
)

func TestFinalMasterPreservesRawPeakAndEventTimes(t *testing.T) {
	start := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	pts := []HistoryPoint{
		{Time: start.Add(37 * time.Second), Latency: 3, LatencyExactMs: 3.1, Status: stateUP, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true},
		{Time: start.Add(47 * time.Second), Latency: 367, LatencyExactMs: 367.25, Status: stateUP, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true},
		{Time: start.Add(53 * time.Second), Latency: -1, Status: stateTimeout, RawSampleVersion: 2, ICMPSent: true, TimeoutAfterSend: true},
		{Time: start.Add(56 * time.Second), Latency: -1, Status: stateDNSError, RawSampleVersion: 2, DNSError: true},
	}
	// Deliberately reverse input, as JSONL reader scans newest first.
	rows := aggregateHistory([]HistoryPoint{pts[3], pts[2], pts[1], pts[0]}, time.Minute)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	b := rows[0]
	if b.MaxLatencyExactMs != 367.25 || !b.MaxLatencyAt.Equal(pts[1].Time) || !b.FirstTimeoutAt.Equal(pts[2].Time) || !b.FirstDNSAt.Equal(pts[3].Time) || b.Received != 2 || b.Sent != 3 {
		t.Fatalf("unexpected aggregate: %+v", b)
	}
	raw := historyPointsToBuckets(pts)
	if !raw[1].MaxLatencyAt.Equal(pts[1].Time) || !raw[2].FirstTimeoutAt.Equal(pts[2].Time) || !raw[3].FirstDNSAt.Equal(pts[3].Time) {
		t.Fatal(raw)
	}
	j, _ := json.Marshal(b)
	var v map[string]any
	if err := json.Unmarshal(j, &v); err != nil || v["maxLatencyAt"] == nil {
		t.Fatalf("missing API timestamp: %s", j)
	}
}
