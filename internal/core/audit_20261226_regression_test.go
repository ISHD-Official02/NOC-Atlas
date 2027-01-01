package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"nocmaterialpro.local/suite/internal/network"
)

func rMon(s *AppState, id, host string) *monitorRuntime {
	cfg := MonitorConfig{ID: id, Name: id, Host: host, Enabled: true, UseGlobalInterval: true}
	normalizeMonitor(&cfg, s.settings)
	m := newMonitor(cfg, 600)
	m.running, m.state = true, stateWait
	s.monitors[id] = m
	return m
}

// Each test reproduced a defect of the build dated 13/12/2026 before the fix.

// Crash/power loss between the two renames of replaceFileAtomic.
func TestAudit01CrashWindowKeepsMonitors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "monitors.json.replacebak"), []byte(`[{"id":"m_1","name":"A","host":"192.0.2.1"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	s := NewAppState(dir)
	b, _ := os.ReadFile(filepath.Join(dir, "monitors.json"))
	if len(s.monitors) != 1 {
		t.Fatalf("destinazioni perse dopo crash: %d; monitors.json=%s", len(s.monitors), b)
	}
}

func TestAudit02IncompleteTailDoesNotStopHistory(t *testing.T) {
	dir := t.TempDir()
	good := `{"time":"2026-12-20T10:00:00Z","latency":10,"status":"UP","loss":0,"jitter":0}` + "\n"
	p := filepath.Join(dir, "m_1_history.jsonl")
	_ = os.WriteFile(p, []byte(good+`{"time":"2026-12-20T10:00:30Z","lat`), 0600)
	for i := 0; i < 3; i++ {
		batch := map[string][]HistoryPoint{"m_1": {{Time: time.Now(), Latency: 11, Status: "UP"}}}
		if err := appendLatencyHistoryBatch(dir, batch); err != nil {
			t.Fatalf("tentativo %d: storico bloccato in modo permanente: %v", i+1, err)
		}
	}
}

func TestAudit04UpdateMonitorRejectsOldHostSample(t *testing.T) {
	s := NewAppState(t.TempDir())
	rMon(s, "m_1", "192.0.2.1")
	s.running = true
	s.schedulerGeneration = 7
	s.saveMu.Lock() // keep UpdateMonitor inside Save(), where disk I/O takes place
	done := make(chan struct{})
	go func() { _ = s.UpdateMonitor(MonitorConfig{ID: "m_1", Name: "B", Host: "198.51.100.9"}); close(done) }()
	for {
		s.mu.RLock()
		h := s.monitors["m_1"].cfg.Host
		s.mu.RUnlock()
		if h == "198.51.100.9" {
			break
		}
		time.Sleep(time.Millisecond)
	}
	late := scheduledResult(s, "m_1", 7, network.PingResult{IP: "192.0.2.1", TimedOut: true, Status: 11010, StatusText: "TIMEOUT"})
	_ = late
	s.mu.RLock()
	sent, ip := s.monitors["m_1"].sent, s.monitors["m_1"].resolvedIP
	s.mu.RUnlock()
	s.saveMu.Unlock()
	<-done
	s.StopLatency()
	if sent != 0 {
		t.Fatalf("timeout del vecchio host 192.0.2.1 attribuito al nuovo host: sent=%d resolvedIP=%s", sent, ip)
	}
}

func TestAudit05GraphResetCountersCoherent(t *testing.T) {
	s := NewAppState(t.TempDir())
	m := rMon(s, "m_1", "192.0.2.1")
	m.sent, m.received, m.timeoutCount, m.dnsErrorCount, m.noSampleCount = 100, 50, 50, 4, 3
	s.ResetLatencyGraphs([]string{"m_1"}, false, false)
	if m.sent != 0 || m.timeoutCount > m.sent {
		t.Fatalf("contatori incoerenti dopo reset: sent=%d timeout=%d dns=%d noSample=%d", m.sent, m.timeoutCount, m.dnsErrorCount, m.noSampleCount)
	}
}

func TestAudit07ThrottleIgnoresStoppedMonitor(t *testing.T) {
	s := NewAppState(t.TempDir())
	m := rMon(s, "m_1", "192.0.2.1")
	m.running, m.state = false, statePaused
	m.schedulerDelay = 4 * time.Second
	m.lastSentAt = time.Now().Add(-24 * time.Hour)
	if d, th := s.mtrThrottleDelay(); th {
		t.Fatalf("WinMTR rallentato per sempre (%s per sonda) da un monitor fermo da 24 h", d)
	}
}

func TestAudit08DeleteDoesNotSkipCycle(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.running = true
	const n = 40
	for i := 0; i < n; i++ {
		rMon(s, fmt.Sprintf("m_%02d", i), fmt.Sprintf("192.0.2.%d", i))
	}
	cycle := 30 * time.Second
	start := time.Now()
	run := func(at time.Time) (skipped int) {
		targets, _ := s.pacedSchedulerTargets()
		sp := pacedSpacing(cycle, len(targets))
		for i, tg := range targets {
			if !cycleSchedule(s, tg, at.Add(time.Duration(i)*sp), cycle) {
				skipped++
			}
			s.monitors[tg.ID].inFlight = false
		}
		return
	}
	run(start)
	delete(s.monitors, "m_00")
	if sk := run(start.Add(cycle)); sk != 0 {
		t.Fatalf("dopo l'eliminazione di 1 destinazione, %d/%d destinazioni saltano un intero ciclo di 30 s", sk, n-1)
	}
}

func TestAudit09LabelKeepsUTF8(t *testing.T) {
	if v := cleanLabel(strings.Repeat("a", 59)+"è fibra", 60); !utf8.ValidString(v) {
		t.Fatalf("etichetta troncata a metà carattere: %q", v)
	}
}

func TestAudit10RemoteICMPErrorsCountAsUnanswered(t *testing.T) {
	for _, code := range []uint32{11004, 11005, 11012, 11040} {
		r := remoteResult(code)
		if !pingResultAttemptedICMP(r) {
			t.Errorf("IP_STATUS %d ricevuto dalla rete classificato come 'nessun campione' (%s): interruzione nascosta", code, r.StatusText)
		}
	}
}

func TestAudit12DiagnosticHostRejectsOptions(t *testing.T) {
	for _, h := range []string{"-t", "-6", "-n"} {
		if v, err := sanitizeDiagnosticHost(h); err == nil {
			t.Errorf("host %q accettato e passato come opzione a ping.exe (%q)", h, v)
		}
	}
}

func TestAudit13WindowsPingOrder(t *testing.T) {
	for _, line := range []string{"    Minimum = 10ms, Maximum = 90ms, Average = 25ms", "    Minimo = 10ms, Massimo =  90ms, Medio =  25ms"} {
		p := parseExternalPingOutput("    Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),\r\n" + line)
		if p.MinMs != 10 || p.AvgMs != 25 || p.MaxMs != 90 {
			t.Errorf("min/avg/max=%v/%v/%v, atteso 10/25/90", p.MinMs, p.AvgMs, p.MaxMs)
		}
	}
}

func TestAudit18NewPingLimitAppliedOnRestart(t *testing.T) {
	s := NewAppState(t.TempDir())
	st := s.Settings()
	st.ReliabilityMode, st.MaxConcurrentPings = false, 24
	_ = s.UpdateSettings(st)
	rMon(s, "m_1", "192.0.2.1")
	s.mu.Lock()
	s.activePings = 1 // a probe is in flight while the setting is saved
	s.mu.Unlock()
	st.MaxConcurrentPings = 40
	_ = s.UpdateSettings(st)
	s.mu.Lock()
	s.activePings = 0
	s.mu.Unlock()
	s.StopLatency()
	s.StartLatency()
	s.mu.RLock()
	c := cap(s.sem)
	s.mu.RUnlock()
	s.StopLatency()
	if c != 40 {
		t.Fatalf("limite salvato 40, effettivo %d anche dopo il riavvio del monitoraggio", c)
	}
}

func TestAudit19IncidentStart(t *testing.T) {
	s := NewAppState(t.TempDir())
	m := rMon(s, "m_1", "192.0.2.1")
	m.state, m.stateSince, m.lastCheck, m.sent = stateTimeout, time.Now().Add(-2*time.Hour), time.Now(), 10
	inc := s.Incidents("open")
	if len(inc) != 1 || time.Since(inc[0].StartedAt) < 119*time.Minute {
		t.Fatalf("incidente aperto da 2 h riportato con durata %s", inc[0].Duration)
	}
}

func TestAudit20DeletedMonitorLeavesNoQueue(t *testing.T) {
	s := NewAppState(t.TempDir())
	rMon(s, "m_deleted", "192.0.2.1")
	s.historyFlushRunning = true // a batch is being written...
	s.mu.Lock()
	s.settings.SaveLatencyHistory = false // (keep the synchronous flush of Save out of the test)
	s.mu.Unlock()
	_ = s.DeleteMonitorWithOptions("m_deleted", true)                                           // ...the monitor is deleted...
	s.restorePendingHistoryLocked(map[string][]HistoryPoint{"m_deleted": {{Time: time.Now()}}}) // ...the write fails
	if len(s.pendingHistory) != 0 {
		t.Fatal("campioni di un monitor eliminato rimessi in coda e riscritti su disco")
	}
}

func TestAudit21DirectProbeUnreachable(t *testing.T) {
	var e mtrCycleEvidence
	e.observeDirect(network.PingResult{Status: 11003, StatusText: "HOST UNREACHABLE", ReplyIP: "192.0.2.254"}, "192.0.2.1")
	var total mtrEndToEnd
	total.commit(e)
	if total.unknown != 0 || total.sent != 1 {
		t.Fatalf("destinazione irraggiungibile mai conteggiata: sent=%d unknown=%d", total.sent, total.unknown)
	}
}

func TestAudit23HostChangeDoesNotInheritLoss(t *testing.T) {
	s := NewAppState(t.TempDir())
	m := rMon(s, "m_1", "192.0.2.1")
	m.running = false
	m.sent, m.received = 100, 0
	for i := 0; i < 5; i++ {
		m.history = append(m.history, HistoryPoint{Time: time.Now(), RawSampleVersion: 2, ICMPSent: true, Latency: -1, Status: stateTimeout, Host: "192.0.2.1"})
	}
	_ = s.UpdateMonitor(MonitorConfig{ID: "m_1", Name: "B", Host: "198.51.100.9"})
	sn := s.MonitorSnapshot("m_1")
	if sn.LossPercent != 0 || sn.Loss5Min != 0 {
		t.Fatalf("nuovo host mai interrogato ma Packet Loss=%.0f%% (5m %.0f%%) ereditato dal precedente", sn.LossPercent, sn.Loss5Min)
	}
}

func TestAudit25ResetAbortsWithoutBackup(t *testing.T) {
	s := NewAppState(t.TempDir())
	rMon(s, "m_1", "192.0.2.1")
	hist := s.historyStreamFile("m_1")
	_ = os.WriteFile(hist, []byte("{}\n"), 0600)
	_ = os.RemoveAll(s.backupDir)
	_ = os.WriteFile(s.backupDir, []byte("x"), 0600) // backup folder unusable
	res := s.ResetLatencyGraphs([]string{"m_1"}, false, false)
	if _, err := os.Stat(hist); err != nil {
		t.Fatalf("backup non riuscito (%q) ma storico eliminato ugualmente, esito OK=%v", res.BackupFile, res.OK)
	}
}

func TestAudit06MTRRetentionKeepsNewestEvents(t *testing.T) {
	events := []MTREvent{}
	for i := 0; i < 80; i++ { // newest first, exactly like applyTargetHop
		events = append([]MTREvent{{Message: fmt.Sprint(i)}}, events...)
	}
	kept := trimRetainedMTREvents(events)
	if len(kept) != 50 || kept[0].Message != "79" || kept[49].Message != "30" {
		t.Fatalf("%d eventi, primo=%s", len(kept), kept[0].Message)
	}
}

func scheduledResult(s *AppState, id string, gen uint64, r network.PingResult) bool {
	s.applyProbeResult(id, gen, 0, r) // epoch captured when the probe was scheduled
	return true
}
func cycleSchedule(s *AppState, t pacedSchedulerTarget, at time.Time, cycle time.Duration) bool {
	return s.trySchedulePingWithin(t.ID, at, cycleTolerance(t.Interval, cycle))
}
func remoteResult(code uint32) network.PingResult {
	return network.PingResult{Status: code, StatusText: network.StatusMessage(code), ReplyIP: "192.0.2.254", RemoteError: network.IsRemoteICMPError(code)}
}
