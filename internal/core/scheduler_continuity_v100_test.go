package core

import (
	"context"
	"testing"
	"time"
)

func TestStableV100SchedulerContinuityDetectsDeadSchedulerWhileEngineRunning(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "continuity-dead", Name: "continuity", Host: "127.0.0.1", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true}
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.running = true
	s.monitors[cfg.ID] = m
	s.running = true
	s.latencySchedulerRunning = false
	s.latencySchedulerCancel = nil
	broken, _, _ := s.latencySchedulerContinuityStateLocked(time.Now())
	s.running = false
	s.mu.Unlock()
	if !broken {
		t.Fatal("engine RUNNING with a dead scheduler must be detected")
	}
}

func TestStableV100SchedulerContinuityDetectsStalledProgress(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "continuity-stale", Name: "continuity", Host: "127.0.0.1", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	now := time.Now()
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.running = true
	m.lastScheduledAt = now.Add(-10 * time.Minute)
	m.lastCompletedAt = now.Add(-10 * time.Minute)
	s.monitors[cfg.ID] = m
	s.running = true
	s.latencySchedulerRunning = true
	s.latencySchedulerCancel = cancel
	s.schedulerStartedAt = now.Add(-10 * time.Minute)
	broken, reason, age := s.latencySchedulerContinuityStateLocked(now)
	s.running = false
	s.mu.Unlock()
	_ = ctx
	if !broken {
		t.Fatalf("stalled scheduler must be detected; age=%s reason=%q", age, reason)
	}
	if age < 9*time.Minute {
		t.Fatalf("unexpected stale age: %s", age)
	}
}

func TestStableV100SchedulerContinuityDoesNotRepairHealthyScheduler(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "continuity-ok", Name: "continuity", Host: "127.0.0.1", IntervalMs: 30000, TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true}
	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	now := time.Now()
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.running = true
	m.lastScheduledAt = now.Add(-20 * time.Second)
	m.lastCompletedAt = now.Add(-20 * time.Second)
	s.monitors[cfg.ID] = m
	s.running = true
	s.latencySchedulerRunning = true
	s.latencySchedulerCancel = cancel
	s.schedulerStartedAt = now.Add(-time.Minute)
	broken, reason, age := s.latencySchedulerContinuityStateLocked(now)
	s.running = false
	s.mu.Unlock()
	if broken {
		t.Fatalf("healthy scheduler falsely classified as stalled: age=%s reason=%q", age, reason)
	}
}

func TestStableV100SchedulerContinuityRespectsLongConfiguredIntervals(t *testing.T) {
	s := NewAppState(t.TempDir())
	cfg := MonitorConfig{ID: "continuity-long", Name: "continuity", Host: "127.0.0.1", IntervalMs: int((time.Hour) / time.Millisecond), TimeoutMs: 1000, PacketSize: 32, Mode: "ipv4", Enabled: true}
	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	now := time.Now()
	s.mu.Lock()
	m := newMonitor(cfg, 120)
	m.running = true
	m.lastScheduledAt = now.Add(-10 * time.Minute)
	m.lastCompletedAt = now.Add(-10 * time.Minute)
	s.monitors[cfg.ID] = m
	s.running = true
	s.latencySchedulerRunning = true
	s.latencySchedulerCancel = cancel
	s.schedulerStartedAt = now.Add(-10 * time.Minute)
	threshold := s.schedulerContinuityThresholdLocked()
	broken, reason, age := s.latencySchedulerContinuityStateLocked(now)
	s.running = false
	s.mu.Unlock()
	if threshold < 4*time.Hour {
		t.Fatalf("one-hour monitor threshold unexpectedly aggressive: %s", threshold)
	}
	if broken {
		t.Fatalf("long configured interval falsely classified as stalled: age=%s threshold=%s reason=%q", age, threshold, reason)
	}
}
