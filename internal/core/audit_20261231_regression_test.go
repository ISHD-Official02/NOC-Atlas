// Regression tests of the 31/12/2026 audit (phase 2).
package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

func TestPhaseTwo01NotDueIsNotASkippedProbe(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = false
	useOracle(t, func(h string, _ int, _ network.IPMode) network.PingResult { return oOK(h, 1) })
	for i, ms := range []int{1000, 1500, 3000} {
		m := rMon(s, fmt.Sprintf("m%d", i), "192.0.2.1")
		m.cfg.UseGlobalInterval = false
		m.cfg.IntervalMs = ms
	}
	s.StartLatency()
	time.Sleep(15200 * time.Millisecond)
	s.StopLatency()
	for i, ms := range []int{1000, 1500, 3000} {
		sn := s.MonitorSnapshot(fmt.Sprintf("m%d", i))
		want := 15200 / ms
		t.Logf("intervallo %d ms: previste %d, inviate %d, conteggiate come saltate %d", ms, want, sn.Sent, sn.SchedulerSkipCount)
		if int(sn.Sent) < want-1 || sn.SchedulerSkipCount > 0 || sn.NoSampleCount > 0 {
			t.Fail()
		}
	}
}

const pingUnreachable = `Esecuzione di Ping 192.168.1.77 con 32 byte di dati:
Risposta da 192.168.1.10: Host di destinazione non raggiungibile.
Risposta da 192.168.1.10: Host di destinazione non raggiungibile.
Risposta da 192.168.1.77: byte=32 durata<1ms TTL=64
Richiesta scaduta.

Statistiche Ping per 192.168.1.77:
    Pacchetti: Trasmessi = 4, Ricevuti = 3,
    Persi = 1 (25% persi),
`

func TestPhaseTwo02ExternalPingUnreachableIsNotAReply(t *testing.T) {
	p := parseExternalPingOutput(pingUnreachable)
	t.Logf("%+v", p)
	if p.Received != 1 || p.LossPercent != 75 {
		t.Fail()
	}
}

func TestPhaseTwo03ReportsKeepSmallLoss(t *testing.T) {
	st := MTRStatus{Target: "x", FinalHopLoss: 0.01, FinalHopSent: 10000, FinalHopReceived: 9999, Hops: []HopSnapshot{{Hop: 1, IP: "10.0.0.1", Sent: 100000, Received: 99999, LossPercent: 0.001}}}
	for _, f := range []string{"md", "txt"} {
		r := mtrReportFromStatus(st, f)
		if !strings.Contains(r, "0.01%") || !strings.Contains(r, "0.001") {
			t.Errorf("%s: %s", f, r)
		}
	}
}

func TestPhaseTwo04HopKeepsResponderIdentity(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mtrTargets["t"] = newMTRTarget(MTRTargetConfig{ID: "t", Target: "203.0.113.9"}, 10)
	s.mtrTargets["t"].running = true
	s.mtrTargets["t"].status.TargetIP = "203.0.113.9"
	for i := 0; i < 10; i++ {
		s.applyTargetHop("t", 2, oHop("203.0.113.9", fmt.Sprintf("10.0.0.%d", 1+i%2), int64(5+i%2*50)), false)
	}
	b, _ := json.Marshal(s.MTRTargetSnapshot("t", false).Status.Hops)
	t.Log(string(b))
	if !strings.Contains(string(b), "10.0.0.1") || !strings.Contains(string(b), "10.0.0.2") {
		t.Fail()
	}
}

func TestPhaseTwo07ZeroMsIsAValidLANValue(t *testing.T) {
	fast := MonitorSnapshot{Sent: 100, Received: 100, State: stateUP, LastCheck: time.Now(), CurrentRTTAvailable: true, LastLatencyMs: 0, AvgLatencyMs: 900}
	if c := opsClassifyMonitor(fast); c.Severity != "OK" {
		t.Errorf("RTT attuale 0 ms classificato %s: %s", c.Severity, c.Reason)
	}
	s := NewAppState(t.TempDir())
	slow := MonitorSnapshot{Sent: 1, Received: 1, State: stateUP, LastCheck: time.Now(), CurrentRTTAvailable: true, LastLatencyMs: 10}
	fast.AvgLatencyMs = 0
	if c := s.operationsCounters([]MonitorSnapshot{fast, slow}); c.AvgLatencyMs != 5 || !c.LatencyAvailable || !c.LossAvailable {
		t.Errorf("media di 0 e 10 ms: %+v", c)
	}
	if c := s.operationsCounters([]MonitorSnapshot{{State: stateWait}}); c.LatencyAvailable || c.LossAvailable {
		t.Error("gruppo senza campioni dichiarato disponibile")
	}
}

func TestPhaseTwo08PercentNeverHidesLoss(t *testing.T) {
	for v, want := range map[float64]string{0: "0.0", 12.34: "12.3", 0.1: "0.1", 0.05: "0.05", 0.01: "0.01", 0.001: "0.001", 99.99: "99.99", 100: "100.0", 1.0 / 3e7 * 100: "0.0000033"} {
		if got := FormatPercent(v, 1); got != want {
			t.Errorf("%v: %s, atteso %s", v, got, want)
		}
	}
	for lost := uint64(1); lost < 1e9; lost *= 7 { // from 1 lost probe in a billion up
		v := rawLossPercent(1e9, 1e9-lost)
		if s := FormatPercent(v, 1); strings.Trim(s, "0.") == "" || s == "100.0" {
			t.Errorf("%d perse su 1e9: %s", lost, s)
		}
	}
}

func TestPhaseTwo09SchedulerPlan(t *testing.T) {
	start := time.Now()
	tg := func(interval, due time.Duration) pacedSchedulerTarget {
		return pacedSchedulerTarget{Interval: interval, NextDue: start.Add(due)}
	}
	list := []pacedSchedulerTarget{tg(time.Second, 0), tg(3*time.Second, 2500*time.Millisecond), tg(1500*time.Millisecond, 700*time.Millisecond), tg(time.Second, 990*time.Millisecond), {Interval: time.Second}}
	plan := planSchedulerCycle(list, start, time.Second, 200*time.Millisecond)
	if len(plan) != 4 { // the 3 s target is not due before the next cycle
		t.Fatalf("%d sonde pianificate", len(plan))
	}
	for i, p := range plan {
		if i > 0 && p.At.Before(plan[i-1].At) {
			t.Error("piano non ordinato")
		}
		if p.At.Before(start) || !p.At.Before(start.Add(time.Second)) {
			t.Errorf("sonda fuori ciclo: %v", p.At.Sub(start))
		}
	}
	// Equal intervals: same slots as before.
	same := make([]pacedSchedulerTarget, 500)
	for i := range same {
		same[i] = tg(30*time.Second, time.Duration(i)*60*time.Millisecond)
	}
	for i, p := range planSchedulerCycle(same, start, 30*time.Second, 60*time.Millisecond) {
		if p.At != start.Add(time.Duration(i)*60*time.Millisecond) {
			t.Fatal("distribuzione cambiata")
		}
	}
}

func TestPhaseTwo10SystemToolExists(t *testing.T) {
	if SystemTool("ping") == "" {
		t.Fatal("percorso vuoto")
	}
}

// The streamed answer of /api/latency/history has the content of the old one.
func TestPhaseTwo11StreamedHistoryIsEqual(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = false
	s.running = true
	useOracle(t, func(h string, _ int, _ network.IPMode) network.PingResult { return oOK(h, 4) })
	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("m%d", i)
		rMon(s, id, "192.0.2.1")
		runProbes(s, id, 40)
	}
	var b bytes.Buffer
	if err := s.WriteLatencySnapshotsCompact(&b); err != nil {
		t.Fatal(err)
	}
	var streamed, whole []map[string]any
	raw, _ := json.Marshal(s.LatencySnapshots(true))
	if json.Unmarshal(b.Bytes(), &streamed) != nil || json.Unmarshal(raw, &whole) != nil {
		t.Fatal("JSON non valido")
	}
	for _, l := range [][]map[string]any{streamed, whole} {
		for _, m := range l {
			delete(m, "currentDuration")
			delete(m, "downtime")
		}
	}
	if !reflect.DeepEqual(streamed, whole) || len(streamed) != 5 {
		t.Fatal("contenuto diverso")
	}
	b.Reset()
	if NewAppState(t.TempDir()).WriteLatencySnapshotsCompact(&b); strings.TrimSpace(b.String()) != "[]" {
		t.Fatal("elenco vuoto: " + b.String())
	}
}
