package core

import (
	"testing"
	"time"
)

func TestV821PacketLossWindowExcludesNonICMPOperationalSamples(t *testing.T) {
	now := time.Now()
	hist := []HistoryPoint{
		{Time: now.Add(-4 * time.Minute), Status: stateUP, Latency: 10, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true},
		{Time: now.Add(-3 * time.Minute), Status: stateDNSError, Latency: -1, RawSampleVersion: 2, DNSError: true},
		{Time: now.Add(-2 * time.Minute), Status: stateWait, Latency: -1, RawSampleVersion: 2, SchedulerSkip: true, BackpressureSkip: true, NoSample: true},
		{Time: now.Add(-1 * time.Minute), Status: stateUP, Latency: 11, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true},
	}
	m := computeHistoryWindow(hist, 5*time.Minute)
	if m.Sent != 2 || m.Received != 2 || m.LossPercent != 0 {
		t.Fatalf("window counters sent=%d recv=%d loss=%.1f, want 2/2/0", m.Sent, m.Received, m.LossPercent)
	}
	sum := summarizeBuckets(historyPointsToBuckets(hist))
	if sum.Sent != 2 || sum.Received != 2 || sum.LossPercent != 0 {
		t.Fatalf("summary counters sent=%d recv=%d loss=%.1f, want 2/2/0", sum.Sent, sum.Received, sum.LossPercent)
	}
	if sum.DNSErrorCount != 1 || sum.BackpressureSkip != 1 || sum.NoSampleCount != 1 {
		t.Fatalf("operational counters dns=%d backpressure=%d noSample=%d", sum.DNSErrorCount, sum.BackpressureSkip, sum.NoSampleCount)
	}
}

func TestV821PacketLossWindowCountsOnlyTimeoutAfterSendAsLoss(t *testing.T) {
	now := time.Now()
	hist := []HistoryPoint{
		{Time: now.Add(-4 * time.Minute), Status: stateUP, Latency: 10, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true},
		{Time: now.Add(-3 * time.Minute), Status: stateTimeout, Latency: -1, RawSampleVersion: 2, ICMPSent: true, TimeoutAfterSend: true},
		{Time: now.Add(-2 * time.Minute), Status: stateWait, Latency: -1, RawSampleVersion: 2, ExpiredBeforeSend: true, NoSample: true},
		{Time: now.Add(-1 * time.Minute), Status: stateDNSError, Latency: -1, RawSampleVersion: 2, DNSError: true},
	}
	m := computeHistoryWindow(hist, 5*time.Minute)
	if m.Sent != 2 || m.Received != 1 || m.LossPercent < 49.9 || m.LossPercent > 50.1 {
		t.Fatalf("window counters sent=%d recv=%d loss=%.1f, want 2/1/50", m.Sent, m.Received, m.LossPercent)
	}
}

func TestV821WinMTRIntermediateNoReplyIsFilteredNotEndToEndLoss(t *testing.T) {
	st := MTRStatus{Target: "198.51.100.1", TargetIP: "198.51.100.1", ConfirmedFinalHop: 4, Hops: []HopSnapshot{
		{Hop: 1, IP: "10.0.0.1", Sent: 3, Received: 3, LossPercent: 0, Status: "OK"},
		{Hop: 2, IP: "", Sent: 3, Received: 0, LossPercent: 100, Status: stateTimeout},
		{Hop: 3, IP: "203.0.113.1", Sent: 3, Received: 3, LossPercent: 0, Status: "OK"},
		{Hop: 4, IP: "198.51.100.1", Sent: 3, Received: 3, LossPercent: 0, Status: "OK"},
	}}
	applyMTRInterpretation(&st, 12, 9)
	if st.EndToEndStatus != "OK" || st.FinalHopLoss != 0 || st.PacketLoss != 0 {
		t.Fatalf("end-to-end status=%s finalLoss=%.1f packetLoss=%.1f", st.EndToEndStatus, st.FinalHopLoss, st.PacketLoss)
	}
	if st.IntermediateFilteredCount != 1 || !st.Hops[1].IntermediateFiltered {
		t.Fatalf("expected one filtered intermediate hop, got %d %#v", st.IntermediateFilteredCount, st.Hops[1])
	}
}

func TestV821WinMTRFinalHopLossDegradesEndToEnd(t *testing.T) {
	st := MTRStatus{Target: "198.51.100.1", TargetIP: "198.51.100.1", ConfirmedFinalHop: 2, Hops: []HopSnapshot{
		{Hop: 1, IP: "10.0.0.1", Sent: 4, Received: 4, LossPercent: 0, Status: "OK"},
		{Hop: 2, IP: "198.51.100.1", Sent: 4, Received: 3, LossPercent: 25, Status: "LOSS"},
	}}
	applyMTRInterpretation(&st, 8, 7)
	if st.EndToEndStatus != "DEGRADED" || !st.RouteDegraded || st.FinalHopLoss < 24.9 || st.FinalHopLoss > 25.1 {
		t.Fatalf("status=%s degraded=%v finalLoss=%.1f", st.EndToEndStatus, st.RouteDegraded, st.FinalHopLoss)
	}
}

func TestV821ExternalPingParser(t *testing.T) {
	out := "Packets: Sent = 20, Received = 19, Lost = 1 (5% loss)\nMinimum = 10ms, Maximum = 30ms, Average = 20ms"
	p := parseExternalPingOutput(out)
	if p.Sent != 20 || p.Received != 19 || p.LossPercent != 5 {
		t.Fatalf("parsed ping=%#v", p)
	}
}
