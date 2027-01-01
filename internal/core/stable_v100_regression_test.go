package core

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

func TestStableV100PacketLossClassifiesOnlyRealICMPAttempts(t *testing.T) {
	noSend := []network.PingResult{
		{IP: "1.1.1.1", StatusText: "DNS ERROR", Error: "dns"},
		{IP: "1.1.1.1", StatusText: "ICMP ERROR", Error: "local api"},
		{IP: "2001:4860:4860::8888", StatusText: "ICMPV6 ERROR", Error: "local api"},
		{IP: "1.1.1.1", StatusText: "CANCELLED"},
		{IP: "1.1.1.1", StatusText: "UNSUPPORTED"},
		{IP: "2001:db8::1", StatusText: "IPV6 NON SUPPORTATO"},
	}
	for _, res := range noSend {
		if pingResultAttemptedICMP(res) {
			t.Fatalf("%q must not be counted as an ICMP send", res.StatusText)
		}
	}

	realAttempts := []network.PingResult{
		{IP: "1.1.1.1", OK: true, StatusText: "OK"},
		{IP: "1.1.1.1", TimedOut: true, StatusText: "TIMEOUT"},
		{IP: "1.1.1.1", StatusText: "HOST UNREACHABLE"},
		{IP: "1.1.1.1", StatusText: "NET UNREACHABLE"},
		{IP: "1.1.1.1", TTLExpired: true, StatusText: "TTL EXPIRED"},
	}
	for _, res := range realAttempts {
		if !pingResultAttemptedICMP(res) {
			t.Fatalf("%q must count as a real ICMP attempt", res.StatusText)
		}
	}
}

func TestStableV100LegacyHistoryDoesNotInventPacketLoss(t *testing.T) {
	statuses := []string{"DNS ERROR", "ICMP ERROR", "ICMPV6 ERROR", "CANCELLED", "UNSUPPORTED", "IPV6 NON SUPPORTATO", statePaused, stateWait, stateUnknown}
	for _, status := range statuses {
		p := HistoryPoint{Time: time.Now(), Status: status, Latency: -1, RawSampleVersion: 0}
		if historyPointICMPSent(p) {
			t.Fatalf("legacy status %q must not be treated as sent ICMP", status)
		}
	}
	if !historyPointICMPSent(HistoryPoint{Time: time.Now(), Status: stateTimeout, Latency: -1}) {
		t.Fatal("a legacy TIMEOUT must remain a real sent-but-not-received ICMP sample")
	}
}

func TestStableV100WinMTRLocalErrorDoesNotCreateFakeLossOrHop(t *testing.T) {
	s := NewAppState(t.TempDir())
	res := network.PingResult{IP: "203.0.113.10", StatusText: "ICMP ERROR", Error: "local api failure"}
	s.applyHop(1, res, false)

	s.mu.RLock()
	h := s.mtrHops[1]
	s.mu.RUnlock()
	if h == nil {
		t.Fatal("expected hop runtime")
	}
	if h.Sent != 0 || h.Received != 0 {
		t.Fatalf("local error must not alter packet counters: sent=%d received=%d", h.Sent, h.Received)
	}
	if h.IP != "" {
		t.Fatalf("destination IP must not become a fake discovered hop: %q", h.IP)
	}
	if h.Status != "ERROR" {
		t.Fatalf("local error must be diagnostic ERROR, got %q", h.Status)
	}
}

func TestStableV100WinMTRTargetLocalErrorDoesNotCreateFakeLossOrHop(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MTRTargetConfig{ID: "t_stable", Name: "stable", Target: "203.0.113.10", IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, Mode: "ipv4", PacketSize: 32, Enabled: true}
	s.mu.Lock()
	s.mtrTargets[cfg.ID] = newMTRTarget(cfg, 100)
	s.mu.Unlock()

	res := network.PingResult{IP: cfg.Target, StatusText: "ICMP ERROR", Error: "local api failure"}
	s.applyTargetHop(cfg.ID, 1, res, false)
	s.mu.RLock()
	h := s.mtrTargets[cfg.ID].hops[1]
	s.mu.RUnlock()
	if h == nil {
		t.Fatal("expected target hop runtime")
	}
	if h.Sent != 0 || h.Received != 0 || h.IP != "" || h.Status != "ERROR" {
		t.Fatalf("fake WinMTR target loss/hop detected: sent=%d recv=%d ip=%q status=%q", h.Sent, h.Received, h.IP, h.Status)
	}
}

func TestStableV100DowntimeUsesSampleDurationNotBucketDuration(t *testing.T) {
	now := time.Now().Truncate(15 * time.Minute).Add(time.Minute)
	points := []HistoryPoint{
		{Time: now, RawSampleVersion: 2, ICMPSent: true, ICMPReceived: false, TimeoutAfterSend: true, Status: stateTimeout, Latency: -1, IntervalSec: 30},
		{Time: now.Add(30 * time.Second), RawSampleVersion: 2, ICMPSent: false, ICMPReceived: false, DNSError: true, Status: stateDNSError, Latency: -1, IntervalSec: 30},
	}
	rows := aggregateHistory(points, 15*time.Minute)
	if len(rows) != 1 {
		t.Fatalf("expected one bucket, got %d", len(rows))
	}
	if rows[0].DowntimeSeconds != 30 {
		t.Fatalf("one 30s timeout must equal 30s downtime, got %ds", rows[0].DowntimeSeconds)
	}
	if rows[0].Sent != 1 || rows[0].Received != 0 || rows[0].DNSErrorCount != 1 {
		t.Fatalf("unexpected raw counters: sent=%d recv=%d dns=%d", rows[0].Sent, rows[0].Received, rows[0].DNSErrorCount)
	}

	raw := historyPointsToBuckets(points)
	if raw[0].DowntimeSeconds != 30 || raw[1].DowntimeSeconds != 0 {
		t.Fatalf("raw downtime incorrect: timeout=%d dns=%d", raw[0].DowntimeSeconds, raw[1].DowntimeSeconds)
	}
}

func TestStableV100SummaryAveragesAreWeightedByRealSamples(t *testing.T) {
	rows := []HistoryBucket{
		{Sent: 1, Received: 1, AvgLatencyMs: 100, MinLatencyMs: 100, MaxLatencyMs: 100, AvgJitterMs: 20, MaxJitterMs: 20},
		{Sent: 9, Received: 9, AvgLatencyMs: 10, MinLatencyMs: 8, MaxLatencyMs: 12, AvgJitterMs: 2, MaxJitterMs: 4},
	}
	s := summarizeBuckets(rows)
	if s.AvgLatencyMs != 19 {
		t.Fatalf("weighted latency must be 19ms, got %d", s.AvgLatencyMs)
	}
	if s.AvgJitterMs != 3 { // integer result: (20*1 + 2*9) / 10 = 3.8 -> 3
		t.Fatalf("weighted jitter must use received sample count, got %d", s.AvgJitterMs)
	}
	if s.LatencySamples != 10 || s.Sent != 10 || s.Received != 10 {
		t.Fatalf("summary counters incorrect: samples=%d sent=%d recv=%d", s.LatencySamples, s.Sent, s.Received)
	}
}

func TestStableV100ThirtyDayHistoryBoundedAndRawLossExact(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "m_30d_stable", Name: "30d stable", Host: "198.51.100.10", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true}
	s.mu.Lock()
	s.monitors[cfg.ID] = newMonitor(cfg, memoryHistoryLimitFor(s.settings, 1))
	s.mu.Unlock()

	path := s.historyStreamFile(cfg.ID)
	if err := os.MkdirAll(s.historyDir(), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriterSize(f, 1024*1024)
	enc := json.NewEncoder(w)

	const samples = 86280 // 29d23h at 30-second cadence; safely inside the 30d cutoff.
	start := time.Now().Add(-719 * time.Hour).Truncate(time.Second)
	var expectedSent, expectedRecv uint64
	for i := 0; i < samples; i++ {
		p := HistoryPoint{Time: start.Add(time.Duration(i) * 30 * time.Second), MonitorID: cfg.ID, MonitorName: cfg.Name, Host: cfg.Host, RawSampleVersion: 2, IntervalSec: 30, Latency: 20 + int64(i%11), LatencyExactMs: 20.25 + float64(i%11), Jitter: int64(i % 4), JitterExactMs: float64(i%4) + 0.25, Status: stateUP}
		if i%97 == 0 {
			p.ICMPSent = false
			p.ICMPReceived = false
			p.DNSError = true
			p.Status = stateDNSError
			p.Latency = -1
			p.LatencyExactMs = -1
		} else if i%53 == 0 {
			p.ICMPSent = true
			p.ICMPReceived = false
			p.TimeoutAfterSend = true
			p.Status = stateTimeout
			p.Latency = -1
			p.LatencyExactMs = -1
			expectedSent++
		} else {
			p.ICMPSent = true
			p.ICMPReceived = true
			expectedSent++
			expectedRecv++
		}
		if err := enc.Encode(p); err != nil {
			_ = f.Close()
			t.Fatal(err)
		}
	}
	if err := w.Flush(); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	started := time.Now()
	rows30 := s.LatencyHistory(cfg.ID, "30d")
	elapsed := time.Since(started)
	if len(rows30) < 2800 || len(rows30) > 2900 {
		t.Fatalf("30d history should be bounded around 2880 15m buckets, got %d", len(rows30))
	}
	var gotSent, gotRecv uint64
	for _, b := range rows30 {
		gotSent += b.Sent
		gotRecv += b.Received
	}
	if gotSent != expectedSent || gotRecv != expectedRecv {
		t.Fatalf("30d RAW loss counters changed: sent=%d/%d recv=%d/%d", gotSent, expectedSent, gotRecv, expectedRecv)
	}
	if gotSent-gotRecv == 0 {
		t.Fatal("synthetic dataset expected real timeouts")
	}

	rows7 := s.LatencyHistory(cfg.ID, "7d")
	if len(rows7) < 2000 || len(rows7) > 2020 {
		t.Fatalf("7d history should be bounded around 2016 5m buckets, got %d", len(rows7))
	}
	t.Logf("30d synthetic history: %d raw samples -> %d buckets in %s; 7d -> %d buckets", samples, len(rows30), elapsed, len(rows7))
}

func TestStableV100LocalICMPErrorIsNoSampleNotRemoteDown(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer func() { _ = s.FlushLatencyHistory() }()
	cfg := MonitorConfig{ID: "m_local_error", Name: "local error", Host: "203.0.113.20", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true, HighLatencyMs: 150, LossThreshold: 20}
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.state = stateUP
	m.stateSince = time.Now().Add(-time.Minute)
	s.monitors[cfg.ID] = m
	s.mu.Unlock()

	s.applyPingResult(cfg.ID, network.PingResult{IP: cfg.Host, StatusText: "ICMP ERROR", Error: "local API failure"})
	s.mu.RLock()
	m = s.monitors[cfg.ID]
	if m.sent != 0 || m.received != 0 || m.failureStreak != 0 || m.downEvents != 0 || !m.lastDownStarted.IsZero() {
		s.mu.RUnlock()
		t.Fatalf("local error polluted remote availability: sent=%d recv=%d failures=%d downEvents=%d downStarted=%v", m.sent, m.received, m.failureStreak, m.downEvents, m.lastDownStarted)
	}
	if m.state != stateWarning || m.noSampleCount != 1 || len(m.history) != 1 || !m.history[0].NoSample || m.history[0].ICMPSent {
		s.mu.RUnlock()
		t.Fatalf("local error must be WARNING/no-sample: state=%q noSample=%d history=%+v", m.state, m.noSampleCount, m.history)
	}
	s.mu.RUnlock()
}

func TestStableV100DNSErrorIsDiagnosticNotMeasuredDowntime(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer func() { _ = s.FlushLatencyHistory() }()
	cfg := MonitorConfig{ID: "m_dns_error", Name: "dns error", Host: "invalid.example", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "auto", Enabled: true, HighLatencyMs: 150, LossThreshold: 20}
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.state = stateUP
	s.monitors[cfg.ID] = m
	s.mu.Unlock()

	s.applyPingResult(cfg.ID, network.PingResult{StatusText: "DNS ERROR", Error: "resolution failed"})
	s.mu.RLock()
	m = s.monitors[cfg.ID]
	defer s.mu.RUnlock()
	if m.sent != 0 || m.dnsErrorCount != 1 || m.state != stateDNSError {
		t.Fatalf("DNS diagnostic counters wrong: sent=%d dns=%d state=%q", m.sent, m.dnsErrorCount, m.state)
	}
	if !m.lastDownStarted.IsZero() || m.downEvents != 0 {
		t.Fatalf("DNS no-send must not start measured ICMP downtime: started=%v events=%d", m.lastDownStarted, m.downEvents)
	}
}

func TestStableV100RealTimeoutStillCountsLossAndDowntime(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer func() { _ = s.FlushLatencyHistory() }()
	cfg := MonitorConfig{ID: "m_timeout", Name: "timeout", Host: "198.51.100.20", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true, HighLatencyMs: 150, LossThreshold: 20}
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.state = stateUP
	s.monitors[cfg.ID] = m
	s.mu.Unlock()

	s.applyPingResult(cfg.ID, network.PingResult{IP: cfg.Host, Status: network.StatusTimedOut, StatusText: "TIMEOUT", TimedOut: true})
	s.mu.RLock()
	m = s.monitors[cfg.ID]
	defer s.mu.RUnlock()
	if m.sent != 1 || m.received != 0 || m.timeoutCount != 1 || m.state != stateTimeout {
		t.Fatalf("real timeout must remain real loss: sent=%d recv=%d timeout=%d state=%q", m.sent, m.received, m.timeoutCount, m.state)
	}
	if m.lastDownStarted.IsZero() || m.downEvents != 1 || len(m.history) != 1 || !m.history[0].TimeoutAfterSend || !m.history[0].ICMPSent {
		t.Fatalf("real timeout must start measured downtime and RAW timeout history: %+v", m.history)
	}
}

func TestStableV100RuntimeDowntimeIsSampleBasedAndDoesNotGrowBetweenChecks(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer func() { _ = s.FlushLatencyHistory() }()
	cfg := MonitorConfig{ID: "m_runtime_down", Name: "runtime down", Host: "198.51.100.30", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true, HighLatencyMs: 150, LossThreshold: 20}
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.state = stateUP
	s.monitors[cfg.ID] = m
	s.mu.Unlock()

	s.applyPingResult(cfg.ID, network.PingResult{IP: cfg.Host, Status: network.StatusTimedOut, StatusText: "TIMEOUT", TimedOut: true})
	s.mu.Lock()
	m = s.monitors[cfg.ID]
	// Simulate a very old incident marker: snapshots must not add wall-clock time.
	m.lastDownStarted = time.Now().Add(-6 * time.Hour)
	s.mu.Unlock()

	snap := s.MonitorSnapshot(cfg.ID)
	if snap.Downtime != "30s" {
		t.Fatalf("one real 30s timeout must remain exactly 30s runtime downtime, got %q", snap.Downtime)
	}
}

func TestStableV100NoSampleBreaksOpenDowntimeWithoutInflation(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer func() { _ = s.FlushLatencyHistory() }()
	cfg := MonitorConfig{ID: "m_gap", Name: "gap", Host: "198.51.100.31", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true, HighLatencyMs: 150, LossThreshold: 20}
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.state = stateUP
	s.monitors[cfg.ID] = m
	s.mu.Unlock()

	s.applyPingResult(cfg.ID, network.PingResult{IP: cfg.Host, Status: network.StatusTimedOut, StatusText: "TIMEOUT", TimedOut: true})
	s.mu.Lock()
	s.monitors[cfg.ID].lastDownStarted = time.Now().Add(-4 * time.Hour)
	s.mu.Unlock()
	s.applyPingResult(cfg.ID, network.PingResult{IP: cfg.Host, StatusText: "ICMP ERROR", Error: "local API failure"})

	s.mu.RLock()
	m = s.monitors[cfg.ID]
	down := m.downtime
	open := m.lastDownStarted
	s.mu.RUnlock()
	if down != 30*time.Second {
		t.Fatalf("no-sample must not inflate prior measured downtime: got %s", down)
	}
	if !open.IsZero() {
		t.Fatalf("no-sample must close measurement continuity, open marker=%v", open)
	}
}

func TestStableV100StopMonitorDoesNotTurnPauseIntoDowntime(t *testing.T) {
	s := NewAppState(t.TempDir())
	defer func() { _ = s.FlushLatencyHistory() }()
	cfg := MonitorConfig{ID: "m_pause", Name: "pause", Host: "198.51.100.32", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true, HighLatencyMs: 150, LossThreshold: 20}
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.state = stateUP
	m.running = true
	s.monitors[cfg.ID] = m
	s.running = true
	s.mu.Unlock()

	s.applyPingResult(cfg.ID, network.PingResult{IP: cfg.Host, Status: network.StatusTimedOut, StatusText: "TIMEOUT", TimedOut: true})
	s.mu.Lock()
	s.monitors[cfg.ID].lastDownStarted = time.Now().Add(-3 * time.Hour)
	s.mu.Unlock()
	s.StopMonitor(cfg.ID)

	s.mu.RLock()
	m = s.monitors[cfg.ID]
	down := m.downtime
	open := m.lastDownStarted
	state := m.state
	s.mu.RUnlock()
	if down != 30*time.Second || !open.IsZero() || state != statePaused {
		t.Fatalf("pause inflated/broke downtime semantics: down=%s open=%v state=%q", down, open, state)
	}
}
