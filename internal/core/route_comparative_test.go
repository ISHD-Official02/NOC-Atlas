package core

import (
	"nocmaterialpro.local/suite/internal/network"
	"testing"
)

func TestRouteComparativeCurrentFinalRow(t *testing.T) {
	for _, ip := range []string{"192.0.2.1", "2001:db8::1"} {
		t.Run(ip, func(t *testing.T) {
			s := NewAppState(t.TempDir())
			r := newMTRTarget(MTRTargetConfig{ID: "a", Target: ip}, 8)
			r.status.TargetIP = ip
			r.running = true
			s.mtrTargets["a"] = r
			s.settings.MTRHistoryMemoryLimit = 8
			for i := 0; i < 100; i++ {
				s.applyTargetHop("a", 13, syntheticNative(ip, 41, network.StatusSuccess), false)
				s.updateMTRTargetCycle("a")
			}
			s.applyTargetHop("a", 12, syntheticNative(ip, 42, network.StatusSuccess), false)
			s.updateMTRTargetCycle("a")
			st := s.MTRTargetSnapshot("a", false).Status
			matches := 0
			var finalSent uint64
			for _, h := range st.Hops {
				if h.IP == ip {
					matches++
				}
				if h.IsFinalHop {
					finalSent = h.Sent
				}
			}
			t.Logf("session received=%d, current target row sent=%d, target IP occurrences=%d", st.FinalHopReceived, finalSent, matches)
			if st.FinalHopReceived != 101 || finalSent != 101 || matches != 1 {
				t.Errorf("expected 101 session and row, one current target")
			}
		})
	}
}
