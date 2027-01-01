package core

import (
	"strings"
	"testing"
	"time"
)

func TestV900RawPacketLossRules(t *testing.T) {
	cases := []struct {
		name      string
		sent      uint64
		recv      uint64
		available bool
		lost      uint64
		pct       float64
	}{
		{"all received", 100, 100, true, 0, 0},
		{"partial loss", 100, 75, true, 25, 25},
		{"not sent", 0, 0, false, 0, 0},
		{"received over sent clamped", 10, 12, true, 0, 0},
	}
	for _, tc := range cases {
		got := rawPacketLoss(tc.sent, tc.recv)
		if got.Available != tc.available || got.Lost != tc.lost || got.Percent != tc.pct {
			t.Fatalf("%s: %+v", tc.name, got)
		}
	}
}

func TestV900ClassifySeparatesOperationalEventsFromLoss(t *testing.T) {
	m := MonitorSnapshot{Sent: 0, Received: 0, BackpressureSkipCount: 12, SchedulerSkipCount: 12, NoSampleCount: 12}
	class, conclusion := classifyPacketLoss(m)
	if class != "NOT_SENT" || !strings.Contains(conclusion, "non sono packet loss") {
		t.Fatalf("unexpected classification: %s / %s", class, conclusion)
	}
	m = MonitorSnapshot{Sent: 100, Received: 90, MeasurementConfidence: "Bassa", PossibleSelfInducedLoss: true}
	class, conclusion = classifyPacketLoss(m)
	if class != "SUSPICIOUS_LOCAL" || !strings.Contains(conclusion, "sospetta") {
		t.Fatalf("unexpected suspicious classification: %s / %s", class, conclusion)
	}
	m = MonitorSnapshot{Sent: 100, Received: 90, MeasurementConfidence: "Alta"}
	class, conclusion = classifyPacketLoss(m)
	if class != "CONFIRMED_OR_PROBABLE" || !strings.Contains(conclusion, "probabilmente reale") {
		t.Fatalf("unexpected confirmed classification: %s / %s", class, conclusion)
	}
}

func TestV900HistoryPointRawRules(t *testing.T) {
	skipped := HistoryPoint{RawSampleVersion: 2, SchedulerSkip: true, BackpressureSkip: true, NoSample: true, ICMPSent: false, ICMPReceived: false}
	sent, recv := rawPacketLossFromHistoryPoint(skipped)
	if sent != 0 || recv != 0 {
		t.Fatalf("scheduler/backpressure must not count as ICMP raw: %d/%d", sent, recv)
	}
	timeout := HistoryPoint{RawSampleVersion: 2, ICMPSent: true, ICMPReceived: false, TimeoutAfterSend: true}
	sent, recv = rawPacketLossFromHistoryPoint(timeout)
	if sent != 1 || recv != 0 {
		t.Fatalf("timeout after send must count as sent/lost raw: %d/%d", sent, recv)
	}
}

func TestV900DefaultReliabilityModeIsConservative(t *testing.T) {
	st := defaultSettings()
	if !st.ReliabilityMode {
		t.Fatalf("v9 default must enable reliability mode")
	}
	if st.DefaultLatencyIntervalSec < 30 {
		t.Fatalf("default interval too aggressive for 300+ reliability: %d", st.DefaultLatencyIntervalSec)
	}
	if st.MaxConcurrentMTR > 2 {
		t.Fatalf("WinMTR default concurrency must be conservative: %d", st.MaxConcurrentMTR)
	}
}

func TestV900MTRIntermediateFilteredNotEndToEndLoss(t *testing.T) {
	st := MTRStatus{Target: "198.51.100.10", TargetIP: "198.51.100.10", ConfirmedFinalHop: 3, Hops: []HopSnapshot{
		{Hop: 1, IP: "192.0.2.1", Sent: 10, Received: 10},
		{Hop: 2, IP: "192.0.2.2", Sent: 10, Received: 0, LossPercent: 100, Status: stateTimeout},
		{Hop: 3, IP: "198.51.100.10", Sent: 10, Received: 10},
	}}
	applyMTRInterpretation(&st, 30, 20)
	if st.EndToEndStatus != "OK" || st.FinalHopLoss != 0 || st.IntermediateFilteredCount != 1 {
		t.Fatalf("unexpected WinMTR interpretation: status=%s final=%.1f filtered=%d", st.EndToEndStatus, st.FinalHopLoss, st.IntermediateFilteredCount)
	}
}

func TestV900MTRThrottleProtectsMainScheduler(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.ReliabilityMode = true
	s.sem = make(chan struct{}, 1)
	s.activePings = 1
	wait, throttled := s.mtrThrottleDelay()
	if !throttled || wait <= 0 || wait > time.Second {
		t.Fatalf("expected bounded WinMTR throttle, got throttled=%v wait=%s", throttled, wait)
	}
}

func TestV900RejectsShellInjectionHosts(t *testing.T) {
	bad := []string{"8.8.8.8 & del *", "google.com && whoami", "1.1.1.1 | calc", "`whoami`", "$(whoami)", ";dir", "../../windows/system32", "host; shutdown"}
	for _, h := range bad {
		if _, err := sanitizeDiagnosticHost(h); err == nil {
			t.Fatalf("expected host to be rejected: %q", h)
		}
	}
}
