package core

import (
	"math"
	"nocmaterialpro.local/suite/internal/network"
	"testing"
	"time"
)

func TestStatisticsDeepBlueSessionContinuity(t *testing.T) {
	for _, ip := range []string{"198.51.100.1", "2001:db8::1"} {
		t.Run(ip, func(t *testing.T) {
			s := NewAppState(t.TempDir())
			r := newMTRTarget(MTRTargetConfig{ID: "a", Target: ip}, 100)
			r.status.TargetIP = ip
			r.running = true
			r.status.StartedAt = time.Now().Add(-time.Hour)
			s.mtrTargets["a"] = r
			other := newMTRTarget(MTRTargetConfig{ID: "b", Target: "192.0.2.2"}, 100)
			s.mtrTargets["b"] = other
			for i, ttl := range []int{12, 13, 12} {
				s.applyTargetHop("a", 2, network.PingResult{TimedOut: true, StatusText: "TIMEOUT"}, false)
				s.applyTargetHop("a", ttl, network.PingResult{OK: true, ReplyIP: ip, StatusText: "OK", RTTMs: int64(10 + i*2), RTTMsExact: float64(10 + i*2)}, false)
				s.updateMTRTargetCycle("a")
			}
			st := s.MTRTargetSnapshot("a", false).Status
			if st.Cycle != 3 || st.FinalHopSent != 3 || st.FinalHopReceived != 3 || st.FinalHopLoss != 0 || st.EndToEndAvgJitterMs != 2 || st.EndToEndJitterSamples != 2 || st.AvgLatencyMsExact != 12 || st.FinalTTLChanges != 2 || st.LastRouteChange.IsZero() || st.WorstHop == 2 {
				t.Fatalf("unexpected cumulative status: %+v", st)
			}
			// Intermediary timeouts alone cannot establish destination loss.
			s.applyTargetHop("a", 2, network.PingResult{TimedOut: true, StatusText: "TIMEOUT"}, false)
			s.updateMTRTargetCycle("a")
			r.cycleEvidence.observeDirect(network.PingResult{TimedOut: true, StatusText: "TIMEOUT"}, ip)
			s.updateMTRTargetCycle("a")
			r.cycleEvidence.observeDirect(network.PingResult{StatusText: "ICMP ERROR"}, ip)
			s.updateMTRTargetCycle("a")
			r.cycleEvidence.observeDirect(network.PingResult{OK: true, ReplyIP: ip, RTTMs: 20, RTTMsExact: 20, StatusText: "OK"}, ip)
			s.updateMTRTargetCycle("a")
			st = s.MTRTargetSnapshot("a", false).Status
			if st.Cycle != 7 || st.FinalHopSent != 5 || st.FinalHopReceived != 4 || st.EndToEndUnknownCycles != 2 || math.Abs(st.FinalHopLoss-20) > 1e-8 || st.EndToEndJitterSamples != 2 || st.AvgLatencyMsExact != 14 {
				t.Fatalf("wrong evidence: %+v", st)
			}
			if other.endToEnd.sent != 0 {
				t.Fatal("target isolation")
			}
			r.running = false
			r.stoppedAt = r.status.StartedAt.Add(30 * time.Second)
			if st := s.MTRTargetSnapshot("a", false).Status; st.Duration != "30s" {
				t.Fatalf("stopped duration=%s", st.Duration)
			}
		})
	}
}
func TestStatisticsDeepBlueResidentCoverage(t *testing.T) {
	now := time.Now()
	hist := []HistoryPoint{{Time: now.Add(-20 * 24 * time.Hour), RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true}, {Time: now.Add(-6 * 24 * time.Hour), RawSampleVersion: 2, ICMPSent: true}, {Time: now.Add(-time.Hour), RawSampleVersion: 2, ICMPSent: true, ICMPReceived: true}, {Time: now.Add(-time.Minute), RawSampleVersion: 2, DNSError: true}}
	var snap MonitorSnapshot
	fillResidentUptime(&snap, hist, computeHistoryWindow(hist, 24*time.Hour), now)
	if snap.Uptime24h != 100 || snap.Uptime7d != 50 || math.Abs(snap.Uptime30d-66.6666666667) > 1e-6 || snap.HistoryWindowScope != "resident" || !snap.Uptime30dAvailable {
		t.Fatalf("bad resident coverage %+v", snap)
	}
	var empty MonitorSnapshot
	fillResidentUptime(&empty, nil, historyWindowMetrics{}, now)
	if empty.Uptime24hAvailable || empty.Uptime7dAvailable || empty.Uptime30dAvailable {
		t.Fatal("empty coverage marked available")
	}
}
func TestStatisticsDeepBlueTheme(t *testing.T) {
	for _, theme := range []string{"hybrid", "dark", "light", "deepblue", "auto"} {
		if got := normalizeSettings(Settings{UITheme: theme}).UITheme; got != theme {
			t.Fatalf("%s -> %s", theme, got)
		}
	}
}
