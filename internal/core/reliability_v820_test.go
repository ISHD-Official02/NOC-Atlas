package core

import (
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

func TestV820DNSAndBackpressureDoNotIncrementRawLoss(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.settings.SaveLatencyHistory = false
	cfg := MonitorConfig{ID: "m1", Name: "Reliability", Host: "example.invalid", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "ipv4", Enabled: true}
	s.monitors[cfg.ID] = newMonitor(cfg, s.settings.HistoryLimit)
	s.mu.Unlock()

	s.applyPingResult("m1", network.PingResult{Target: cfg.Host, StatusText: "DNS ERROR", Error: "lookup failed"})
	s.recordSkippedPing("m1", time.Second)
	s.applyPingResult("m1", network.PingResult{Target: cfg.Host, IP: "192.0.2.1", StatusText: "TIMEOUT", TimedOut: true})

	snap := s.MonitorSnapshot("m1")
	if snap.Sent != 1 || snap.Received != 0 {
		t.Fatalf("expected only timeout to count as ICMP sent, got sent=%d recv=%d", snap.Sent, snap.Received)
	}
	if snap.DNSErrorCount != 1 || snap.BackpressureSkipCount != 1 {
		t.Fatalf("expected DNS/backpressure separated, dns=%d backpressure=%d", snap.DNSErrorCount, snap.BackpressureSkipCount)
	}
	if !snap.PossibleSelfInducedLoss || snap.MeasurementConfidence != "Bassa" {
		t.Fatalf("expected low confidence self-induced flag, confidence=%s possible=%v", snap.MeasurementConfidence, snap.PossibleSelfInducedLoss)
	}
}

func TestV820ExternalHostSanitizationRejectsCommandInjection(t *testing.T) {
	bad := []string{"8.8.8.8 && whoami", "example.com;calc", "$(whoami)", "a|b"}
	for _, host := range bad {
		if _, err := sanitizeDiagnosticHost(host); err == nil {
			t.Fatalf("expected host %q to be rejected", host)
		}
	}
	if got, err := sanitizeDiagnosticHost("dns.google"); err != nil || got != "dns.google" {
		t.Fatalf("expected valid host, got %q err=%v", got, err)
	}
}

func TestV820ReliabilitySummaryExposesConfidenceBuckets(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.settings.SaveLatencyHistory = false
	cfg := MonitorConfig{ID: "m1", Name: "OK", Host: "192.0.2.1", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: 150, LossThreshold: 20, Mode: "ipv4", Enabled: true}
	s.monitors[cfg.ID] = newMonitor(cfg, s.settings.HistoryLimit)
	s.mu.Unlock()
	s.applyPingResult("m1", network.PingResult{Target: cfg.Host, IP: cfg.Host, StatusText: "OK", OK: true, RTTMs: 10, RTTMsExact: 10.2})
	summary := s.ReliabilitySummary()
	if summary["total"].(int) != 1 {
		t.Fatalf("total=%#v", summary["total"])
	}
	if summary["highConfidence"].(int) != 1 {
		t.Fatalf("expected high confidence bucket, got %#v", summary)
	}
}
