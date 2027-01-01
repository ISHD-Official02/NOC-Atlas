package core

import (
	"testing"
	"time"
)

func TestV822HistoryWindowUsesOnlySentRecvICMP(t *testing.T) {
	now := time.Now()
	hist := []HistoryPoint{
		{Time: now.Add(-2 * time.Minute), RawSampleVersion: 2, Status: stateUP, Latency: 10, ICMPSent: true, ICMPReceived: true},
		{Time: now.Add(-90 * time.Second), RawSampleVersion: 2, Status: stateDNSError, Latency: -1, DNSError: true, NoSample: true},
		{Time: now.Add(-80 * time.Second), RawSampleVersion: 2, Status: stateWait, Latency: -1, SchedulerSkip: true, BackpressureSkip: true, NoSample: true},
	}
	got := computeHistoryWindow(hist, 5*time.Minute)
	if got.Sent != 1 || got.Received != 1 {
		t.Fatalf("sent/received must count only real ICMP samples, got sent=%d received=%d", got.Sent, got.Received)
	}
	if got.LossPercent != 0 {
		t.Fatalf("DNS/backpressure/no-sample must not become packet loss, got %.1f", got.LossPercent)
	}
}

func TestV822HistoryBucketNoICMPShowsLossUnavailable(t *testing.T) {
	rows := historyPointsToBuckets([]HistoryPoint{
		{Time: time.Now(), RawSampleVersion: 2, Status: stateDNSError, Latency: -1, DNSError: true, NoSample: true},
	})
	if len(rows) != 1 {
		t.Fatalf("expected one bucket, got %d", len(rows))
	}
	if rows[0].Sent != 0 || rows[0].PacketLossAvailable {
		t.Fatalf("SentICMP=0 must expose PacketLossAvailable=false, got sent=%d available=%v", rows[0].Sent, rows[0].PacketLossAvailable)
	}
	sum := summarizeBuckets(rows)
	if sum.PacketLossAvailable || sum.LossPercent != 0 {
		t.Fatalf("summary without ICMP samples must be N/D-capable, got available=%v loss=%.1f", sum.PacketLossAvailable, sum.LossPercent)
	}
}

func TestV822MTRFinalHopNoReplyIsEndToEndLoss(t *testing.T) {
	st := MTRStatus{
		Target:   "example",
		TargetIP: "198.51.100.1", ConfirmedFinalHop: 2,
		Hops: []HopSnapshot{
			{Hop: 1, IP: "192.0.2.1", Sent: 4, Received: 4, LossPercent: 0, Status: "OK"},
			{Hop: 2, IP: "198.51.100.1", Sent: 4, Received: 0, LossPercent: 100, Status: "LOSS"},
		},
	}
	applyMTRInterpretation(&st, 8, 4)
	if st.FinalHop != 2 || st.FinalHopSent != 4 || st.FinalHopReceived != 0 {
		t.Fatalf("final hop no-reply was not identified: finalHop=%d sent=%d recv=%d", st.FinalHop, st.FinalHopSent, st.FinalHopReceived)
	}
	if st.FinalHopLoss != 100 || st.EndToEndStatus != "DEGRADED" || !st.RouteDegraded {
		t.Fatalf("final hop no-reply must be end-to-end degraded/loss, loss=%.1f status=%s degraded=%v", st.FinalHopLoss, st.EndToEndStatus, st.RouteDegraded)
	}
	if !st.Hops[1].IsFinalHop {
		t.Fatalf("target-matching no-reply hop must be marked final")
	}
}

func TestV822MTRIntermediateFilteredDoesNotBecomeEndToEndLoss(t *testing.T) {
	st := MTRStatus{
		Target:   "example",
		TargetIP: "203.0.113.10", ConfirmedFinalHop: 3,
		Hops: []HopSnapshot{
			{Hop: 1, IP: "192.0.2.1", Sent: 4, Received: 4, LossPercent: 0, Status: "OK"},
			{Hop: 2, IP: "192.0.2.2", Sent: 4, Received: 0, LossPercent: 100, Status: "LOSS"},
			{Hop: 3, IP: "203.0.113.10", Sent: 4, Received: 4, LossPercent: 0, Status: "OK"},
		},
	}
	applyMTRInterpretation(&st, 12, 8)
	if st.EndToEndStatus != "OK" || st.FinalHopLoss != 0 || !st.RouteOK {
		t.Fatalf("intermediate no-reply with final OK must remain end-to-end OK, status=%s finalLoss=%.1f routeOK=%v", st.EndToEndStatus, st.FinalHopLoss, st.RouteOK)
	}
	if st.IntermediateFilteredCount != 1 || !st.Hops[1].IntermediateFiltered {
		t.Fatalf("expected one intermediate ICMP filtered hop, count=%d flag=%v", st.IntermediateFilteredCount, st.Hops[1].IntermediateFiltered)
	}
}
