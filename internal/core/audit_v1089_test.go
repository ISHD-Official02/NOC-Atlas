package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

func TestV1089SecurityLogWriterRespectsRequestedFile(t *testing.T) {
	dir := t.TempDir()
	s := &AppState{logQueue: make(chan logWriteRequest, 4)}
	done := make(chan struct{})
	go func() {
		s.logWriter()
		close(done)
	}()
	line := "2026-09-05T00:00:00Z [WARN] Auth blocked\n"
	s.logQueue <- logWriteRequest{LogDir: dir, FileName: "security.log", Line: line, Level: "WARN"}
	close(s.logQueue)
	<-done

	security, err := os.ReadFile(filepath.Join(dir, "security.log"))
	if err != nil {
		t.Fatalf("security.log missing: %v", err)
	}
	if !strings.Contains(string(security), "Auth blocked") {
		t.Fatalf("security.log does not contain event: %q", security)
	}
	app, err := os.ReadFile(filepath.Join(dir, "app.log"))
	if err != nil || !strings.Contains(string(app), "Auth blocked") {
		t.Fatalf("app.log mirror missing, err=%v data=%q", err, app)
	}
	if _, err := os.Stat(filepath.Join(dir, "events.log")); !os.IsNotExist(err) {
		t.Fatalf("security event must not be silently rerouted to events.log, err=%v", err)
	}
}

func TestV1089MTRThrottleIgnoresHistoricalPressure(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.settings.ReliabilityMode = true
	s.sem = make(chan struct{}, 2)
	s.skippedPings = 999 // historical counter must not throttle forever
	s.lastBackpressureAt = time.Now().Add(-10 * time.Second)
	m := newMonitor(MonitorConfig{ID: "m1", Name: "m1", Host: "192.0.2.1", IntervalMs: 30000, TimeoutMs: 1000, Mode: "ipv4"}, 100)
	m.maxSchedulerDelay = 20 * time.Second // historical maximum must not throttle forever
	m.schedulerDelay = 100 * time.Millisecond
	s.monitors[m.cfg.ID] = m
	s.mu.Unlock()

	if wait, throttled := s.mtrThrottleDelay(); throttled || wait != 0 {
		t.Fatalf("historical pressure kept WinMTR throttled: throttled=%v wait=%s", throttled, wait)
	}

	s.mu.Lock()
	s.lastBackpressureAt = time.Now()
	s.mu.Unlock()
	if wait, throttled := s.mtrThrottleDelay(); !throttled || wait <= 0 {
		t.Fatalf("recent pressure must throttle WinMTR: throttled=%v wait=%s", throttled, wait)
	}
}

func TestV1089MTRDNSCacheAppliesHostnameWithoutBlockingLookup(t *testing.T) {
	s := NewAppState(t.TempDir())
	const ip = "192.0.2.10"
	s.mtrDNSMu.Lock()
	s.mtrDNSCache[ip] = mtrDNSCacheEntry{Hostname: "cached-hop.example", ExpiresAt: time.Now().Add(time.Hour)}
	s.mtrDNSMu.Unlock()
	s.mu.Lock()
	s.mtrTargets["t1"] = newMTRTarget(MTRTargetConfig{ID: "t1", Name: "Target", Target: "198.51.100.1", IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, PacketSize: 32, Mode: "ipv4", ResolveDNS: true, Enabled: true}, s.settings.HistoryLimit)
	s.mu.Unlock()

	s.applyTargetHop("t1", 1, network.PingResult{Target: "198.51.100.1", IP: ip, ReplyIP: ip, TTLExpired: true, StatusText: "TTL EXPIRED", RTTMs: 2}, true)
	snap := s.MTRTargetSnapshot("t1", false)
	if len(snap.Status.Hops) != 1 || snap.Status.Hops[0].Hostname != "cached-hop.example" {
		t.Fatalf("cached PTR hostname not applied: %#v", snap.Status.Hops)
	}
}
