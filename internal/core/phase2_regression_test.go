package core

import (
	"math"
	"nocmaterialpro.local/suite/internal/network"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPhase2MTRWrongFinalHop(t *testing.T) {
	ip := "2001:4860:4860::8844"
	st := MTRStatus{TargetIP: ip, ConfirmedFinalHop: 6, Hops: []HopSnapshot{{Hop: 6, IP: ip, Sent: 129822, Received: 129675}, {Hop: 30, IP: ip, Sent: 5, Received: 2}}}
	applyMTRInterpretation(&st, 129827, 129677)
	t.Logf("actual final=%d loss=%.4f%% confidence=%s", st.FinalHop, st.FinalHopLoss, st.WinMTRConfidence)
	if st.FinalHop != 6 || math.Abs(st.FinalHopLoss-rawLossPercent(129822, 129675)) > 0.0001 {
		t.Fail()
	}
}
func TestPhase2MTRUnknownDestination(t *testing.T) {
	st := MTRStatus{TargetIP: "2001:db8::1", Hops: []HopSnapshot{{Hop: 1, IP: "2001:db8::2", Sent: 10, Received: 10}, {Hop: 2, Sent: 10}}}
	applyMTRInterpretation(&st, 20, 10)
	t.Logf("actual final=%d loss=%f status=%s", st.FinalHop, st.FinalHopLoss, st.EndToEndStatus)
	if st.FinalHop != 0 || st.EndToEndStatus != "UNKNOWN" {
		t.Fail()
	}
}
func TestPhase2MTRReliabilityPersistence(t *testing.T) {
	d := t.TempDir()
	s := NewAppState(d)
	cfg := s.Settings()
	cfg.PerformanceProfile = "Custom"
	cfg.ReliabilityMode = true
	cfg.MaxConcurrentMTR = 2
	if err := s.UpdateSettings(cfg); err != nil {
		t.Fatal(err)
	}
	r := NewAppState(d)
	if err := r.Load(); err != nil {
		t.Fatal(err)
	}
	t.Logf("requested=2 after save=%d after reload=%d", s.Settings().MaxConcurrentMTR, r.Settings().MaxConcurrentMTR)
	if r.Settings().MaxConcurrentMTR != 2 {
		t.Fail()
	}
}
func TestPhase2MTRNoResponderAddress(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MTRTargetConfig{ID: "t", Target: "2001:db8::1"}
	s.mtrTargets[cfg.ID] = newMTRTarget(cfg, 100)
	s.applyTargetHop(cfg.ID, 9, network.PingResult{IP: cfg.Target, StatusText: "TTL EXPIRED", TTLExpired: true}, false)
	h := s.mtrTargets[cfg.ID].hops[9]
	t.Logf("actual responder=%q sent=%d recv=%d", h.IP, h.Sent, h.Received)
	if h.IP != "" {
		t.Fail()
	}
}
func TestPhase2MTRLateResultAfterStop(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MTRTargetConfig{ID: "t", Target: "2001:db8::1"}
	s.mtrTargets[cfg.ID] = newMTRTarget(cfg, 100)
	s.mtrTargets[cfg.ID].running = true
	if err := s.StopMTRTarget(cfg.ID); err != nil {
		t.Fatal(err)
	}
	defer s.mtrTargets[cfg.ID].retentionTimer.Stop()
	s.applyTargetHop(cfg.ID, 1, network.PingResult{IP: cfg.Target, ReplyIP: cfg.Target, StatusText: "OK", OK: true, RTTMs: 1}, false)
	h := s.mtrTargets[cfg.ID].hops[1]
	if h != nil {
		t.Logf("stopped session updated sent=%d recv=%d", h.Sent, h.Received)
		t.Fail()
	}
}
func TestPhase2HistoryPartialWriteRetry(t *testing.T) {
	d := t.TempDir()
	bad := filepath.Join(d, "z_history.jsonl")
	if err := os.Mkdir(bad, 0700); err != nil {
		t.Fatal(err)
	}
	p := HistoryPoint{Time: time.Now(), Latency: 1, Status: "UP"}
	batch := map[string][]HistoryPoint{"a": {p}, "z": {p}}
	if err := appendLatencyHistoryBatch(d, batch); err == nil {
		t.Fatal("expected failure")
	}
	if err := os.Remove(bad); err != nil {
		t.Fatal(err)
	}
	if err := appendLatencyHistoryBatch(d, batch); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(d, "a_history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range b {
		if c == '\n' {
			n++
		}
	}
	t.Logf("records after retry=%d expected=1", n)
	if n != 1 {
		t.Fail()
	}
}

func TestPhase2EchoEvidence(t *testing.T) {
	for _, ip := range []string{"198.51.100.1", "2001:db8::1"} {
		s := NewAppState(t.TempDir())
		cfg := MTRTargetConfig{ID: "t", Target: ip}
		r := newMTRTarget(cfg, 100)
		r.status.TargetIP = ip
		s.mtrTargets[cfg.ID] = r
		s.applyTargetHop("t", 6, network.PingResult{ReplyIP: ip, TTLExpired: true}, false)
		if r.status.ConfirmedFinalHop != 0 {
			t.Fatal("TTL expired is not echo")
		}
		s.applyTargetHop("t", 6, network.PingResult{ReplyIP: ip, OK: true, RTTMs: 1}, false)
		if r.status.ConfirmedFinalHop != 6 {
			t.Fatal("echo not confirmed")
		}
		s.applyTargetHop("t", 6, network.PingResult{ReplyIP: "::", TimedOut: true}, false)
		if r.status.ConfirmedFinalHop != 6 {
			t.Fatal("timeout invalidated prior confirmation")
		}
	}
}
