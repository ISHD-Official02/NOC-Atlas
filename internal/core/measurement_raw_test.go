package core

import (
	"testing"

	"nocmaterialpro.local/suite/internal/network"
)

func TestRawLossPercentUsesOnlySentReceived(t *testing.T) {
	cases := []struct {
		name string
		sent uint64
		recv uint64
		want float64
	}{
		{"none", 0, 0, 0},
		{"no loss", 100, 100, 0},
		{"partial", 100, 97, 3},
		{"full", 5, 0, 100},
		{"defensive clamp", 10, 11, 0},
	}
	for _, tc := range cases {
		got := rawLossPercent(tc.sent, tc.recv)
		if got != tc.want {
			t.Fatalf("%s: rawLossPercent(%d,%d)=%.2f want %.2f", tc.name, tc.sent, tc.recv, got, tc.want)
		}
	}
}

func TestICMPRawCountersSeparateDNSAndTimeout(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.settings.SaveLatencyHistory = false
	cfg := MonitorConfig{ID: "m1", Name: "Test raw", Host: "192.0.2.1", IntervalMs: 1000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "ipv4", Enabled: false}
	s.monitors[cfg.ID] = newMonitor(cfg, s.settings.HistoryLimit)
	s.mu.Unlock()

	s.applyPingResult("m1", network.PingResult{Target: cfg.Host, IP: cfg.Host, StatusText: "TIMEOUT", TimedOut: true, Error: "timeout"})
	s.applyPingResult("m1", network.PingResult{Target: cfg.Host, StatusText: "DNS ERROR", Error: "no such host"})
	s.applyPingResult("m1", network.PingResult{Target: cfg.Host, IP: cfg.Host, StatusText: "OK", OK: true, RTTMs: 20, RTTMsExact: 20.4})

	snap := s.MonitorSnapshot("m1")
	if snap.Sent != 2 || snap.Received != 1 {
		t.Fatalf("raw counters got sent=%d recv=%d", snap.Sent, snap.Received)
	}
	if snap.LossPercent < 49.9 || snap.LossPercent > 50.1 {
		t.Fatalf("loss percent=%.2f want 50.00", snap.LossPercent)
	}
	if snap.DNSErrorCount != 1 {
		t.Fatalf("expected DNS error to be counted separately from ICMP sent, got %d", snap.DNSErrorCount)
	}
	if snap.DNSErrorConsecutive != 0 || snap.TimeoutConsecutive != 0 {
		t.Fatalf("success should clear DNS/timeout streaks, got dns=%d timeout=%d", snap.DNSErrorConsecutive, snap.TimeoutConsecutive)
	}
}

func TestWinMTRHopRawCountersAndLoss(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.mtrTargets["t1"] = newMTRTarget(MTRTargetConfig{ID: "t1", Name: "Target", Target: "198.51.100.1", IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, PacketSize: 32, Mode: "ipv4", Enabled: true}, s.settings.HistoryLimit)
	s.mu.Unlock()

	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.1", ReplyIP: "10.0.0.1", TTLExpired: true, StatusText: "TTL EXPIRED", RTTMs: 2}, false)
	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.1", ReplyIP: "10.0.0.1", TTLExpired: true, StatusText: "TTL EXPIRED", RTTMs: 4}, false)
	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.1", StatusText: "TIMEOUT", TimedOut: true}, false)

	snap := s.MTRTargetSnapshot("t1", false)
	if len(snap.Status.Hops) != 1 {
		t.Fatalf("hops=%d want 1", len(snap.Status.Hops))
	}
	h := snap.Status.Hops[0]
	if h.Sent != 3 || h.Received != 2 {
		t.Fatalf("hop counters sent=%d recv=%d want 3/2", h.Sent, h.Received)
	}
	if h.LossPercent < 33.3 || h.LossPercent > 33.4 {
		t.Fatalf("hop loss=%.2f want 33.33", h.LossPercent)
	}
	if h.AvgMs != 3 || h.BestMs != 2 || h.WorstMs != 4 || h.LastMs != 4 {
		t.Fatalf("latency stats best=%d avg=%d worst=%d last=%d", h.BestMs, h.AvgMs, h.WorstMs, h.LastMs)
	}
}

func TestWinMTRRouteChangesAreNotDoubleCounted(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.mtrTargets["t1"] = newMTRTarget(MTRTargetConfig{ID: "t1", Name: "Target", Target: "198.51.100.1", IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, PacketSize: 32, Mode: "ipv4", Enabled: true}, s.settings.HistoryLimit)
	s.mu.Unlock()

	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.1", ReplyIP: "10.0.0.1", TTLExpired: true, StatusText: "TTL EXPIRED", RTTMs: 2}, false)
	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.2", ReplyIP: "10.0.0.2", TTLExpired: true, StatusText: "TTL EXPIRED", RTTMs: 2}, false)

	snap := s.MTRTargetSnapshot("t1", false)
	if snap.Status.RouteChanges != 1 {
		t.Fatalf("route changes=%d want 1", snap.Status.RouteChanges)
	}
}

func TestWinMTRDecimalPrecisionIsPreserved(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.mtrTargets["t1"] = newMTRTarget(MTRTargetConfig{ID: "t1", Name: "Target", Target: "198.51.100.1", IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, PacketSize: 32, Mode: "ipv4", Enabled: true}, s.settings.HistoryLimit)
	s.mu.Unlock()

	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.1", ReplyIP: "10.0.0.1", TTLExpired: true, StatusText: "TTL EXPIRED", RTTMs: 12, RTTMsExact: 11.9}, false)
	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.1", ReplyIP: "10.0.0.1", TTLExpired: true, StatusText: "TTL EXPIRED", RTTMs: 12, RTTMsExact: 12.3}, false)
	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.1", ReplyIP: "10.0.0.1", TTLExpired: true, StatusText: "TTL EXPIRED", RTTMs: 13, RTTMsExact: 13.0}, false)

	snap := s.MTRTargetSnapshot("t1", false)
	h := snap.Status.Hops[0]
	if h.BestMsExact != 11.9 || h.LastMsExact != 13.0 {
		t.Fatalf("exact best/last got %.1f %.1f", h.BestMsExact, h.LastMsExact)
	}
	if h.AvgMsExact < 12.39 || h.AvgMsExact > 12.41 {
		t.Fatalf("avg exact=%.3f want approx 12.4", h.AvgMsExact)
	}
	if got := mtrFormatMs(h.BestMs, h.BestMsExact); got != "11.9" {
		t.Fatalf("formatted best=%s want 11.9", got)
	}
	if got := mtrFormatMs(h.AvgMs, h.AvgMsExact); got != "12.4" {
		t.Fatalf("formatted avg=%s want 12.4", got)
	}
}

func TestWinMTRNoReplyKeepsLatencyUnavailable(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.mtrTargets["t1"] = newMTRTarget(MTRTargetConfig{ID: "t1", Name: "Target", Target: "198.51.100.1", IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, PacketSize: 32, Mode: "ipv4", Enabled: true}, s.settings.HistoryLimit)
	s.mu.Unlock()

	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: "10.0.0.1", StatusText: "TIMEOUT", TimedOut: true}, false)
	snap := s.MTRTargetSnapshot("t1", false)
	h := snap.Status.Hops[0]
	if h.BestMs != 0 || h.AvgMs != 0 || h.WorstMs != 0 || h.LastMs != 0 {
		t.Fatalf("no reply should keep latency empty, got best=%d avg=%d worst=%d last=%d", h.BestMs, h.AvgMs, h.WorstMs, h.LastMs)
	}
	if got := mtrFormatMs(h.WorstMs, h.WorstMsExact); got != "N/D" {
		t.Fatalf("formatted no reply=%s want N/D", got)
	}
}
