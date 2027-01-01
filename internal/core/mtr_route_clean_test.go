package core

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

// Reproduce a long running session whose last hop moves from 13 to 12,
// grows again, and returns. These are deterministic samples, not live probes.
func TestRouteCleanCumulativeFinalAcrossTTL(t *testing.T) {
	for _, family := range []struct{ target, router string }{{"192.0.2.1", "192.0.2.2"}, {"2001:db8::1", "2001:db8::2"}} {
		t.Run(family.target, func(t *testing.T) {
			s := NewAppState(t.TempDir())
			s.settings.MTRHistoryMemoryLimit = 8
			r := newMTRTarget(MTRTargetConfig{ID: "a", Target: family.target}, 8)
			r.status.TargetIP = family.target
			r.running = true
			s.mtrTargets["a"] = r
			other := newMTRTarget(MTRTargetConfig{ID: "b", Target: family.router}, 8)
			other.status.TargetIP = family.router
			other.running = true
			s.mtrTargets["b"] = other
			// Preload the same exact evidence counters as a 74,704-cycle session.
			// One snapshot is checked after each route change; no live packet sent.
			for i := 0; i < 74704; i++ {
				r.endToEnd.commit(mtrCycleEvidence{success: true, rtt: 41})
			}
			r.status.Cycle = 74704
			r.status.ConfirmedFinalHop = 13
			r.lastConfirmedTTL = 13
			r.hops[13] = &hopRuntime{Hop: 13, IP: family.target, Sent: 74704, Received: 74704, BestMs: 41, WorstMs: 41, LastMs: 41, TotalMs: 41 * 74704, BestMsExact: 41, WorstMsExact: 41, LastMsExact: 41, TotalMsExact: 41 * 74704, FinalEcho: true, Status: "OK"}
			verify := func(ttl int, sent, recv, unknown uint64, avg float64) MTRStatus {
				t.Helper()
				st := s.MTRTargetSnapshot("a", false).Status
				if st.FinalHop != ttl || st.FinalHopSent != sent || st.FinalHopReceived != recv || st.EndToEndUnknownCycles != unknown || math.Abs(st.AvgLatencyMsExact-avg) > 1e-8 {
					t.Fatalf("unexpected session %+v", st)
				}
				n := 0
				for _, h := range st.Hops {
					if h.Hop > ttl {
						t.Fatalf("historical hop leaked: %+v", h)
					}
					if h.IP == family.target {
						n++
						if !h.IsFinalHop || !h.SessionCumulative || h.TraceHop == nil || h.Sent != sent || h.Received != recv || h.LossPercent != st.FinalHopLoss || h.AvgMsExact != st.AvgLatencyMsExact {
							t.Fatalf("final row %+v", h)
						}
					}
				}
				if n != 1 {
					t.Fatalf("target appears %d times: %+v", n, st.Hops)
				}
				return st
			}
			s.applyTargetHop("a", 12, syntheticNative(family.target, 43, network.StatusSuccess), false)
			s.updateMTRTargetCycle("a")
			st := verify(12, 74705, 74705, 0, (41*74704+43)/74705.0)
			if len(st.HistoricalHops) != 1 || st.HistoricalHops[0].Hop != 13 || st.HistoricalHops[0].Sent != 74704 || st.FinalTTLChanges != 1 {
				t.Fatalf("history or change count %+v", st)
			}
			// The former target becomes a real intermediate router when route grows.
			s.applyTargetHop("a", 12, syntheticNative(family.router, 39, network.StatusTTLExpired), false)
			s.applyTargetHop("a", 13, syntheticNative(family.target, 44, network.StatusSuccess), false)
			s.updateMTRTargetCycle("a")
			st = verify(13, 74706, 74706, 0, (41*74704+43+44)/74706.0)
			if st.Hops[0].IP != family.router || st.Hops[0].Sent != 1 || st.Hops[0].AvgMsExact != 39 || st.FinalTTLChanges != 2 {
				t.Fatalf("intermediate contamination %+v", st)
			}
			// A direct timeout is exactly one end-to-end lost observation; a local error is unknown.
			s.applyTargetHop("a", 13, syntheticNative(family.target, 0, network.StatusTimedOut), false)
			r.cycleEvidence.observeDirect(syntheticNative(family.target, 0, network.StatusTimedOut), family.target)
			s.updateMTRTargetCycle("a")
			st = verify(13, 74707, 74706, 0, (41*74704+43+44)/74706.0)
			if st.Hops[len(st.Hops)-1].JitterAvailable || st.FinalHopLoss <= 0 {
				t.Fatal("timeout not reflected")
			}
			r.cycleEvidence.observeDirect(network.PingResult{StatusText: "ICMP ERROR"}, family.target)
			s.updateMTRTargetCycle("a")
			st = verify(13, 74707, 74706, 1, (41*74704+43+44)/74706.0)
			s.applyTargetHop("a", 12, syntheticNative(family.target, 0, network.StatusSuccess), false)
			s.updateMTRTargetCycle("a")
			st = verify(12, 74708, 74707, 1, (41*74704+43+44)/74707.0)
			if st.BestMsExact != 0 || st.EndToEndLastRTTMs != 0 || st.Hops[len(st.Hops)-1].JitterAvailable || st.FinalTTLChanges != 3 {
				t.Fatalf("zero / jitter / changes %+v", st)
			}
			s.applyTargetHop("b", 1, syntheticNative(family.router, 5, network.StatusSuccess), false)
			s.updateMTRTargetCycle("b")
			if b := s.MTRTargetSnapshot("b", false).Status; b.FinalHopSent != 1 || b.AvgLatencyMsExact != 5 {
				t.Fatalf("other target contaminated: %+v", b)
			}
			if len(r.history) > 8 {
				t.Fatal("unbounded history")
			}
			data, err := json.Marshal(st)
			if err != nil {
				t.Fatal(err)
			}
			var decoded MTRStatus
			if err = json.Unmarshal(data, &decoded); err != nil || decoded.Hops[len(decoded.Hops)-1].TraceHop == nil {
				t.Fatal("JSON roundtrip", err)
			}
		})
	}
}

func TestRouteCleanLegacyFinalRow(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mtrStatus.TargetIP = "192.0.2.1"
	s.mtrStatus.StartedAt = time.Now()
	for _, ttl := range []int{13, 12, 13, 12} {
		s.applyHop(ttl, syntheticNative("192.0.2.1", int64(ttl), network.StatusSuccess), false)
		s.mtrStatus.Cycle++
		s.mtrEndToEnd.commit(s.mtrCycleEvidence)
		s.mtrCycleEvidence = mtrCycleEvidence{}
		st := s.MTRStatus()
		if len(st.Hops) == 0 || st.Hops[len(st.Hops)-1].Hop != ttl || st.Hops[len(st.Hops)-1].Sent != st.Cycle || st.FinalHopReceived != st.Cycle {
			t.Fatalf("legacy %+v", st)
		}
	}
}

func TestRouteCleanShorterThenLongerWithoutResponder(t *testing.T) {
	s := NewAppState(t.TempDir())
	r := newMTRTarget(MTRTargetConfig{ID: "a", Target: "192.0.2.1"}, 8)
	r.status.TargetIP = r.cfg.Target
	r.running = true
	s.mtrTargets["a"] = r
	s.applyTargetHop("a", 12, syntheticNative(r.cfg.Target, 41, network.StatusSuccess), false)
	s.updateMTRTargetCycle("a")
	s.applyTargetHop("a", 12, syntheticNative(r.cfg.Target, 0, network.StatusTimedOut), false)
	s.applyTargetHop("a", 13, syntheticNative(r.cfg.Target, 42, network.StatusSuccess), false)
	s.updateMTRTargetCycle("a")
	st := s.MTRTargetSnapshot("a", false).Status
	if len(st.Hops) != 2 || st.Hops[0].Hop != 12 || st.Hops[0].IP != "" || st.Hops[0].Sent != 1 || st.Hops[0].Received != 0 || st.Hops[1].Hop != 13 || st.Hops[1].Sent != 2 || len(st.HistoricalHops) != 1 || st.HistoricalHops[0].Hop != 12 {
		t.Fatalf("stale duplicate %+v", st)
	}
}
