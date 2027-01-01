package core

import (
	"encoding/csv"
	"math"
	"nocmaterialpro.local/suite/internal/network"
	"strings"
	"testing"
	"time"
)

func syntheticNative(ip string, ms int64, status uint32) network.PingResult {
	return network.PingResult{IP: ip, ReplyIP: ip, Status: status, StatusText: network.StatusMessage(status), OK: status == network.StatusSuccess, TTLExpired: status == network.StatusTTLExpired, TimedOut: status == network.StatusTimedOut, RTTMs: ms, RTTMsExact: float64(ms), RTT: time.Duration(ms) * time.Millisecond, RTTSource: network.NativeWindowsRTT}
}
func TestNativeRTTICMPAndHistory(t *testing.T) {
	for _, ip := range []string{"192.0.2.1", "2001:db8::1"} {
		t.Run(ip, func(t *testing.T) {
			s := NewAppState(t.TempDir())
			s.settings.SaveLatencyHistory = false
			cfg := MonitorConfig{ID: "a", Name: "RTT", Host: ip, HighLatencyMs: 150, IntervalMs: 1000, TimeoutMs: 1000, PacketSize: 32}
			s.monitors["a"] = newMonitor(cfg, 100)
			for _, v := range []int64{0, 19, 30} {
				s.applyPingResult("a", syntheticNative(ip, v, network.StatusSuccess))
			}
			snap := s.MonitorSnapshot("a")
			if !snap.CurrentRTTAvailable || snap.LastLatencyExactMs != 30 || snap.MinLatencyExactMs != 0 || snap.MaxLatencyExactMs != 30 || math.Abs(snap.AvgLatencyExactMs-49.0/3) > 1e-8 || snap.JitterSamples != 2 || snap.AvgJitterExactMs != 15 {
				t.Fatalf("runtime: %+v", snap)
			}
			if snap.History[0].Jitter != -1 || snap.History[1].JitterExactMs != 19 || snap.History[0].RTTSource != network.NativeWindowsRTT {
				t.Fatal("raw jitter or provenance")
			}
			s.applyPingResult("a", syntheticNative(ip, 0, network.StatusTimedOut))
			snap = s.MonitorSnapshot("a")
			if snap.CurrentRTTAvailable || snap.CurrentJitterAvailable || snap.History[len(snap.History)-1].Latency != -1 || !snap.History[len(snap.History)-1].ReceivedAt.IsZero() {
				t.Fatal("timeout published as a sample")
			}
			s.applyPingResult("a", syntheticNative(ip, 0, network.StatusSuccess))
			snap = s.MonitorSnapshot("a")
			if !snap.CurrentRTTAvailable || snap.LastLatencyMs != 0 || snap.CurrentJitterAvailable || snap.JitterSamples != 2 || snap.Sent != 5 || snap.Received != 4 {
				t.Fatalf("recovery: %+v", snap)
			}
			if snap.AvgLatency5MinExactMs == nil || *snap.AvgLatency5MinExactMs != 12.25 {
				t.Fatal("resident exact average")
			}
			ov := s.LatencyOverview()
			if ov.AvgLatencyExactMs == nil || *ov.AvgLatencyExactMs != 12.25 {
				t.Fatal("overview exact average")
			}
			data, _ := s.ExportLatencyCSV()
			csvRows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
			if err != nil || len(csvRows) != 2 || csvRows[1][3] != "0.0" || csvRows[1][5] != "0.0" || csvRows[1][7] != "N/D" {
				t.Fatalf("CSV: %v %v", csvRows, err)
			}
			rows := aggregateHistory(snap.History, time.Hour)
			sum := summarizeBuckets(rows)
			if sum.LatencySamples != 4 || sum.MinLatencyExactMs != 0 || sum.MaxLatencyExactMs != 30 || sum.AvgLatencyExactMs != 12.25 || sum.JitterSamples != 2 || sum.AvgJitterExactMs != 15 {
				t.Fatalf("summary: %+v", sum)
			}
			raw := historyPointsToBuckets(snap.History)
			rawSum := summarizeBuckets(raw)
			if rawSum.LatencySamples != sum.LatencySamples || rawSum.MinLatencyExactMs != sum.MinLatencyExactMs || rawSum.AvgLatencyExactMs != sum.AvgLatencyExactMs || rawSum.JitterSamples != sum.JitterSamples || rawSum.AvgJitterExactMs != sum.AvgJitterExactMs {
				t.Fatalf("raw/aggregate mismatch: %+v %+v", rawSum, sum)
			}
		})
	}
}
func TestNativeRTTMTRHopAndCumulative(t *testing.T) {
	for _, ip := range []string{"192.0.2.1", "2001:db8::1"} {
		t.Run(ip, func(t *testing.T) {
			s := NewAppState(t.TempDir())
			r := newMTRTarget(MTRTargetConfig{ID: "a", Target: ip}, 100)
			r.status.TargetIP = ip
			r.running = true
			r.status.StartedAt = time.Now()
			s.mtrTargets["a"] = r
			for _, v := range []int64{0, 19, 30} {
				s.applyTargetHop("a", 1, syntheticNative(ip, v, network.StatusSuccess), false)
				s.updateMTRTargetCycle("a")
			}
			st := s.MTRTargetSnapshot("a", false).Status
			h := st.Hops[0]
			if h.BestMsExact != 0 || h.WorstMsExact != 30 || h.LastMsExact != 30 || h.JitterMsExact != 11 || !h.JitterAvailable || st.BestMsExact != 0 || st.EndToEndAvgJitterMs != 15 || st.FinalHopReceived != 3 {
				t.Fatalf("hop %+v status %+v", h, st)
			}
			s.applyTargetHop("a", 1, syntheticNative(ip, 0, network.StatusTimedOut), false)
			r.cycleEvidence.observeDirect(syntheticNative(ip, 0, network.StatusTimedOut), ip)
			s.updateMTRTargetCycle("a")
			s.applyTargetHop("a", 1, syntheticNative(ip, 0, network.StatusSuccess), false)
			s.updateMTRTargetCycle("a")
			st = s.MTRTargetSnapshot("a", false).Status
			h = st.Hops[0]
			if h.JitterAvailable || st.FinalHopReceived != 4 || st.FinalHopSent != 5 || st.EndToEndLastRTTMs != 0 || st.AvgLatencyMsExact != 12.25 || st.EndToEndAvgJitterMs != 15 {
				t.Fatalf("after gap: %+v %+v", h, st)
			}
			if mtrFormatMs(0, 0, true) != "0.0" || mtrFormatMs(0, 0, false) != "N/D" {
				t.Fatal("zero/no-data formatting")
			}
		})
	}
}
