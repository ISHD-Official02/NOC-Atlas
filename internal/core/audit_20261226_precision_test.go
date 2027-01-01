package core

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

type oracle func(host string, ttl int, mode network.IPMode) network.PingResult

func useOracle(t *testing.T, fn oracle) {
	t.Helper()
	pingProbe = func(ctx context.Context, host string, _ time.Duration, _ int, ttl int, mode network.IPMode) network.PingResult {
		if ctx.Err() != nil {
			return network.PingResult{IP: host, StatusText: "CANCELLED"}
		}
		return fn(host, ttl, mode)
	}
	t.Cleanup(func() { pingProbe = network.Ping })
}

func oOK(ip string, ms int64) network.PingResult {
	return network.PingResult{IP: ip, ReplyIP: ip, OK: true, StatusText: "OK", RTT: time.Duration(ms) * time.Millisecond, RTTMs: ms, RTTMsExact: float64(ms), RTTSource: network.NativeWindowsRTT}
}
func oTimeout(ip string) network.PingResult {
	return network.PingResult{IP: ip, Status: network.StatusTimedOut, StatusText: "TIMEOUT", TimedOut: true}
}
func oHop(target, hop string, ms int64) network.PingResult {
	r := oOK(target, ms)
	r.OK, r.TTLExpired, r.ReplyIP, r.Status, r.StatusText = false, true, hop, network.StatusTTLExpired, "TTL EXPIRED"
	return r
}

// Runs the production path (queue, semaphore, send, matching, counters).
func runProbes(s *AppState, id string, n int) {
	m := s.monitors[id]
	tg := pacedSchedulerTarget{ID: id, Config: m.cfg, Interval: 30 * time.Second, Generation: s.schedulerGeneration, Epoch: m.epoch}
	for i := 0; i < n; i++ {
		s.executeScheduledPing(context.Background(), tg, time.Now())
	}
}

func TestOraclePacketLossExact(t *testing.T) {
	for _, family := range []string{"192.0.2.1", "2001:db8::1"} {
		for _, lost := range []int{0, 500, 2000, 10000} {
			t.Run(fmt.Sprintf("%s/%d", family, lost), func(t *testing.T) {
				s := NewAppState(t.TempDir())
				s.settings.SaveLatencyHistory = false
				s.running = true
				rMon(s, "m", family)
				order := rand.New(rand.NewSource(int64(lost))).Perm(10000)
				var i, sum atomic.Int64
				useOracle(t, func(h string, _ int, _ network.IPMode) network.PingResult {
					k := order[i.Add(1)-1]
					if k < lost {
						return oTimeout(h)
					}
					sum.Add(int64(k % 200))
					return oOK(h, int64(k%200)) // includes valid 0 ms replies
				})
				runProbes(s, "m", 10000)
				sn := s.MonitorSnapshot("m")
				want := float64(lost) / 100
				if sn.Sent != 10000 || sn.Received != uint64(10000-lost) || sn.LossPercent != want || sn.TimeoutCount != uint64(lost) || sn.RawLostPackets != uint64(lost) || sn.NoSampleCount != 0 {
					t.Fatalf("sent=%d recv=%d loss=%v timeout=%d noSample=%d", sn.Sent, sn.Received, sn.LossPercent, sn.TimeoutCount, sn.NoSampleCount)
				}
				if lost < 10000 && math.Abs(sn.AvgLatencyExactMs-float64(sum.Load())/float64(10000-lost)) > 1e-9 {
					t.Fatalf("media %v", sn.AvgLatencyExactMs)
				}
				if s.schedulerSamplesReplied != sn.Received || s.schedulerSamplesTimeout != sn.TimeoutCount || s.activePings != 0 || len(s.sem) != 0 {
					t.Fatal("contatori globali o slot non coerenti")
				}
			})
		}
	}
}

// Every probe has exactly one terminal outcome, whatever the API returns.
func TestOracleEveryOutcomeClosesOnce(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = false
	s.running = true
	rMon(s, "m", "192.0.2.1")
	kinds := []network.PingResult{
		oOK("192.0.2.1", 12), oTimeout("192.0.2.1"), remoteResult(11003), remoteResult(11004), remoteResult(11005),
		{StatusText: "ICMP ERROR", Status: 11050}, {StatusText: "DNS ERROR"}, {StatusText: "CANCELLED"}, {StatusText: "ICMPV6 ERROR", Status: 87},
	}
	var i atomic.Int64
	useOracle(t, func(string, int, network.IPMode) network.PingResult { return kinds[int(i.Add(1)-1)%len(kinds)] })
	const rounds = 400
	runProbes(s, "m", rounds*len(kinds))
	sn := s.MonitorSnapshot("m")
	if sn.Sent != 5*rounds || sn.Received != rounds || sn.TimeoutCount != rounds || sn.DNSErrorCount != rounds || sn.NoSampleCount != 3*rounds {
		t.Fatalf("sent=%d recv=%d timeout=%d dns=%d noSample=%d", sn.Sent, sn.Received, sn.TimeoutCount, sn.DNSErrorCount, sn.NoSampleCount)
	}
	if total := sn.Sent + sn.DNSErrorCount + sn.NoSampleCount; total != uint64(rounds*len(kinds)) {
		t.Fatalf("esiti %d su %d sonde", total, rounds*len(kinds))
	}
	if sn.LossPercent != 80 { // 4 of 5 sent probes had no Echo Reply
		t.Fatalf("loss %v", sn.LossPercent)
	}
}

func TestOracleJitterOnlyBetweenConsecutiveReplies(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = false
	s.running = true
	rMon(s, "m", "192.0.2.1")
	seq := []int64{10, 14, -1, 50, 47, 0, -1, -1, 5} // -1 = timeout
	var i atomic.Int64
	useOracle(t, func(h string, _ int, _ network.IPMode) network.PingResult {
		if v := seq[i.Add(1)-1]; v >= 0 {
			return oOK(h, v)
		}
		return oTimeout(h)
	})
	runProbes(s, "m", len(seq))
	sn := s.MonitorSnapshot("m")
	if sn.JitterSamples != 3 || sn.AvgJitterExactMs != (4.0+3+47)/3 || sn.MaxJitterMs != 47 || sn.CurrentJitterAvailable {
		t.Fatalf("campioni=%d media=%v max=%d", sn.JitterSamples, sn.AvgJitterExactMs, sn.MaxJitterMs)
	}
}

func TestSuspendedProbeIsNotPacketLoss(t *testing.T) {
	now := time.Now()
	r := discardSuspendedTimeout(oTimeout("192.0.2.1"), now, now.Add(3*time.Hour), time.Second)
	if r.TimedOut || pingResultAttemptedICMP(r) {
		t.Fatalf("%+v", r)
	}
	for _, d := range []time.Duration{time.Second, 1500 * time.Millisecond, 10 * time.Second} {
		if r := discardSuspendedTimeout(oTimeout("192.0.2.1"), now, now.Add(d), time.Second); !r.TimedOut {
			t.Fatalf("timeout reale scartato dopo %s", d)
		}
	}
	if r := discardSuspendedTimeout(oOK("192.0.2.1", 5), now, now.Add(time.Hour), time.Second); !r.OK {
		t.Fatal("risposta valida scartata")
	}
}

// Real scheduler, 533 destinations, concurrent stop/start/edit/delete/reset.
func TestStress533ConcurrentOperationsKeepCountersCoherent(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = false
	var issued, lost atomic.Uint64
	useOracle(t, func(h string, _ int, _ network.IPMode) network.PingResult {
		time.Sleep(time.Duration(200+issued.Add(1)%700) * time.Microsecond)
		if h == "192.0.2.200" {
			lost.Add(1)
			return oTimeout(h)
		}
		return oOK(h, 5)
	})
	for i := 0; i < 533; i++ {
		rMon(s, fmt.Sprintf("m%03d", i), fmt.Sprintf("192.0.2.%d", i%200))
	}
	s.StartLatency()
	stop := make(chan struct{})
	var wg sync.WaitGroup
	run := func(f func(r *rand.Rand)) {
		wg.Add(1)
		seed := rand.Int63()
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewSource(seed))
			for {
				select {
				case <-stop:
					return
				default:
					f(r)
				}
			}
		}()
	}
	id := func(r *rand.Rand) string { return fmt.Sprintf("m%03d", r.Intn(533)) }
	// Many schedulers' worth of probes in a few seconds, on top of the pacer.
	for k := 0; k < 8; k++ {
		run(func(r *rand.Rand) {
			targets, _ := s.pacedSchedulerTargets()
			if len(targets) == 0 {
				return
			}
			for i := 0; i < 60; i++ { // the list becomes stale on purpose
				s.executeScheduledPing(context.Background(), targets[r.Intn(len(targets))], time.Now())
			}
		})
	}
	run(func(r *rand.Rand) { s.StopMonitor(id(r)); time.Sleep(120 * time.Millisecond) })
	run(func(r *rand.Rand) { s.StartMonitor(id(r)); time.Sleep(120 * time.Millisecond) })
	run(func(r *rand.Rand) { _ = s.ResetMonitor(id(r)); time.Sleep(120 * time.Millisecond) })
	run(func(r *rand.Rand) { s.StopLatency(); s.StartLatency(); time.Sleep(700 * time.Millisecond) })
	run(func(r *rand.Rand) {
		s.StatusSummary()
		s.OperationsSummary()
		s.WorstDestinations("6h", 5)
		s.ReliabilitySummary()
		time.Sleep(20 * time.Millisecond)
	})
	run(func(r *rand.Rand) {
		s.LatencyHistory(id(r), "live")
		s.MTRTargets(true)
		s.ApplicationHealth()
		time.Sleep(10 * time.Millisecond)
	})
	// Every start/stop starts a new scheduler generation, so slow machines (race
	// detector) discard more stale probes: run until the load is really reached.
	limit := time.Now().Add(60 * time.Second)
	time.Sleep(3 * time.Second)
	for issued.Load() < 2000 && time.Now().Before(limit) {
		time.Sleep(50 * time.Millisecond)
	}
	close(stop)
	wg.Wait()
	s.StopLatency()
	deadline := time.Now().Add(3 * time.Second)
	for {
		s.mu.RLock()
		idle := s.activePings == 0 && s.queuedPings == 0
		s.mu.RUnlock()
		if idle || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.activePings != 0 || s.queuedPings != 0 || len(s.sem) != 0 {
		t.Fatalf("slot trattenuti: active=%d queued=%d sem=%d", s.activePings, s.queuedPings, len(s.sem))
	}
	var sent uint64
	for id, m := range s.monitors {
		sent += m.sent
		if m.received != m.sent || m.timeoutCount != 0 || m.inFlight || m.running {
			t.Fatalf("%s: Packet Loss inesistente sent=%d recv=%d timeout=%d inFlight=%v", id, m.sent, m.received, m.timeoutCount, m.inFlight)
		}
	}
	if lost.Load() != 0 || issued.Load() < 2000 {
		t.Fatalf("carico insufficiente: %d sonde", issued.Load())
	}
	t.Logf("sonde emesse=%d, conteggiate nelle sessioni correnti=%d", issued.Load(), sent)
}

type simRoute struct{ target, prefix string }

// 12 hops: hop 4 silent, hop 7 drops every 5th probe, final hop at TTL 12.
func (r simRoute) answer(count *[13]atomic.Int64, ttl int) network.PingResult {
	switch {
	case ttl >= 12:
		return oOK(r.target, 40)
	case ttl == 4:
		return oTimeout(r.target)
	case ttl == 7 && count[7].Add(1)%5 == 0:
		return oTimeout(r.target)
	}
	return oHop(r.target, fmt.Sprintf("%s%d", r.prefix, ttl), int64(ttl))
}

func TestOracleWinMTRHopStatistics(t *testing.T) {
	routes := []simRoute{}
	for i := 0; i < 16; i++ { // highest value accepted by the setting
		if i%2 == 0 {
			routes = append(routes, simRoute{fmt.Sprintf("198.51.100.%d", i+1), fmt.Sprintf("10.%d.0.", i)})
		} else {
			routes = append(routes, simRoute{fmt.Sprintf("2001:db8:%d::1", i), fmt.Sprintf("2001:db8:ffff:%d::", i)})
		}
	}
	s := NewAppState(t.TempDir())
	s.settings.ReliabilityMode = false
	s.settings.MaxConcurrentMTR = 16
	byTarget := map[string]simRoute{}
	counts := map[string]*[13]atomic.Int64{}
	for i, r := range routes {
		byTarget[r.target], counts[r.target] = r, &[13]atomic.Int64{}
		id := fmt.Sprintf("t%02d", i)
		s.mtrTargets[id] = newMTRTarget(MTRTargetConfig{ID: id, Name: id, Target: r.target, IntervalMs: 500}, 100)
		s.mtrTargets[id].cfg.IntervalMs = 5
	}
	useOracle(t, func(h string, ttl int, _ network.IPMode) network.PingResult {
		return byTarget[h].answer(counts[h], ttl)
	})
	if n := s.StartAllMTRTargets(); n != 16 {
		t.Fatalf("avviati %d", n)
	}
	time.Sleep(1500 * time.Millisecond)
	s.StopAllMTRTargets()
	time.Sleep(50 * time.Millisecond)
	for i, r := range routes {
		st := s.MTRTargetSnapshot(fmt.Sprintf("t%02d", i), false).Status
		if st.Cycle < 5 || len(st.Hops) != 12 {
			t.Fatalf("%s: cicli=%d hop=%d", r.target, st.Cycle, len(st.Hops))
		}
		if st.FinalHopSent != st.Cycle || st.FinalHopReceived != st.Cycle || st.PacketLoss != 0 || st.AvgLatencyMsExact != 40 || st.FinalHop != 12 || st.RouteChanges != 0 {
			t.Fatalf("%s end-to-end: %+v", r.target, st)
		}
		for _, h := range st.Hops {
			switch h.Hop {
			case 12:
				continue
			case 4:
				if h.IP != "" || h.Received != 0 || h.LossPercent != 100 || !h.IntermediateFiltered {
					t.Fatalf("hop silenzioso: %+v", h)
				}
			case 7:
				probes := uint64(counts[r.target][7].Load())
				if d := probes - h.Sent; d > 1 || h.Sent-h.Received != h.Sent/5 {
					t.Fatalf("%s hop 7: sonde=%d sent=%d recv=%d", r.target, probes, h.Sent, h.Received)
				}
				fallthrough
			default:
				if h.IP != fmt.Sprintf("%s%d", r.prefix, h.Hop) || h.BestMs != int64(h.Hop) || h.WorstMs != int64(h.Hop) || h.AvgMsExact != float64(h.Hop) || h.LastMs != int64(h.Hop) || h.JitterMsExact != 0 {
					t.Fatalf("%s contaminazione fra sessioni o hop: %+v", r.target, h)
				}
			}
		}
	}
}

// ---- parity with the build of 13/12/2026 (reference = its original code)

func legacyWindow(hist []HistoryPoint, now time.Time, window time.Duration) historyWindowMetrics {
	cutoff := now.Add(-window)
	var out historyWindowMetrics
	out.MinLatencyMs = math.MaxInt64
	var totalJitter, latencyCount, jitterCount int64
	var totalLatencyExact, totalJitterExact float64
	for _, p := range hist {
		if p.Time.Before(cutoff) {
			continue
		}
		if historyPointICMPSent(p) {
			out.Sent++
		}
		if historyPointICMPReceived(p) {
			out.Received++
		}
		if p.Latency >= 0 && historyPointICMPReceived(p) {
			v := p.LatencyExactMs
			if v <= 0 {
				v = float64(p.Latency)
			}
			totalLatencyExact += v
			latencyCount++
			out.MinLatencyMs = min(out.MinLatencyMs, p.Latency)
			if latencyCount == 1 || v < out.MinLatencyExactMs {
				out.MinLatencyExactMs = v
			}
			out.MaxLatencyMs = max(out.MaxLatencyMs, p.Latency)
			out.MaxLatencyExactMs = max(out.MaxLatencyExactMs, v)
		}
		if p.Jitter >= 0 && historyPointICMPReceived(p) {
			v := p.JitterExactMs
			if v <= 0 {
				v = float64(p.Jitter)
			}
			totalJitter += p.Jitter
			totalJitterExact += v
			jitterCount++
			out.MaxJitterMs = max(out.MaxJitterMs, p.Jitter)
			out.MaxJitterExactMs = max(out.MaxJitterExactMs, v)
		}
	}
	if latencyCount > 0 {
		out.AvgLatencyExactMs = totalLatencyExact / float64(latencyCount)
		out.AvgLatencyMs = int64(math.Round(out.AvgLatencyExactMs))
	}
	if out.MinLatencyMs == math.MaxInt64 {
		out.MinLatencyMs = 0
	}
	if jitterCount > 0 {
		out.AvgJitterMs = totalJitter / jitterCount
		out.AvgJitterExactMs = totalJitterExact / float64(jitterCount)
	}
	if out.Sent > 0 {
		out.LossPercent = rawLossPercent(out.Sent, out.Received)
	}
	return out
}

func randomHistory(r *rand.Rand, n int, end time.Time, step time.Duration) []HistoryPoint {
	out := make([]HistoryPoint, n)
	at := end.Add(-time.Duration(n) * step)
	for i := range out {
		at = at.Add(step + time.Duration(r.Intn(2000)-1000)*time.Millisecond)
		p := HistoryPoint{Time: at, SampleTimestamp: at, MonitorID: "m", MonitorName: "m", Host: "192.0.2.1", IntervalSec: 30, RawSampleVersion: 2, Latency: -1, LatencyExactMs: -1, Jitter: -1, JitterExactMs: -1, Status: stateTimeout}
		switch r.Intn(12) {
		case 0:
			p.ICMPSent, p.TimeoutAfterSend = true, true
		case 1:
			p.NoSample, p.SchedulerSkip, p.BackpressureSkip, p.ExpiredBeforeSend, p.Status = true, true, true, true, stateWait
		case 2:
			p.DNSError, p.Status = true, stateDNSError
		case 3: // record written by older builds
			p.RawSampleVersion, p.Status, p.Latency, p.Jitter = 0, stateUP, int64(r.Intn(300)), int64(r.Intn(9))
			p.LatencyExactMs, p.JitterExactMs = 0, 0
		default:
			v := float64(r.Intn(3000)) / 10
			p.ICMPSent, p.ICMPReceived, p.Status = true, true, stateUP
			p.Latency, p.LatencyExactMs = int64(math.Round(v)), v
			if r.Intn(3) > 0 {
				p.Jitter, p.JitterExactMs = int64(r.Intn(20)), float64(r.Intn(200))/10
			}
		}
		out[i] = p
	}
	return out
}

func TestParityResidentWindowsBitExact(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	now := time.Now()
	for run := 0; run < 120; run++ {
		step := []time.Duration{time.Second, 30 * time.Second, 10 * time.Minute, 7 * time.Hour}[run%4]
		m := newMonitor(MonitorConfig{ID: "m"}, 0)
		m.history = randomHistory(r, r.Intn(400), now, step)
		at := now
		for i := 0; i < 12; i++ { // cached and recomputed answers while time passes
			c := m.residentSummaryLocked(at)
			for k, w := range map[time.Duration]historyWindowMetrics{5 * time.Minute: c.m5, time.Hour: c.h1, 6 * time.Hour: c.h6, 24 * time.Hour: c.h24} {
				if want := legacyWindow(m.history, at, k); w != want {
					t.Fatalf("run %d finestra %s:\n%+v\n%+v", run, k, w, want)
				}
			}
			if fresh := summarizeResident(m.history, at); fresh.sent7 != c.sent7 || fresh.recv7 != c.recv7 || fresh.sent30 != c.sent30 || fresh.recv30 != c.recv30 {
				t.Fatal("7g/30g")
			}
			if i%3 == 2 {
				m.history = appendBoundedHistory(m.history, randomHistory(r, 1, at, time.Second)[0], 400)
			}
			at = at.Add(time.Duration(r.Intn(int(step/time.Millisecond))+1) * time.Millisecond)
		}
	}
}

func TestParityResidentHistoryEqualsDisk(t *testing.T) {
	s := NewAppState(t.TempDir())
	m := rMon(s, "m", "192.0.2.1")
	r := rand.New(rand.NewSource(7))
	m.history = randomHistory(r, 3600, time.Now(), 30*time.Second) // 30 h
	if err := appendHistoryFile(s.historyStreamFile("m"), m.history); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	for _, period := range []string{"live", "5m", "15m", "1h", "3h", "6h", "12h", "24h", fmt.Sprintf("custom-%d-%d", now-7200, now-3600), fmt.Sprintf("custom-%d-%d", now-90000, now-20000)} {
		var a, b []HistoryBucket
		for try := 0; try < 20; try++ { // same records unless one leaves the window between the calls
			var resident bool
			s.mu.RLock()
			a, resident = s.residentHistoryLocked(m, period, nil)
			s.mu.RUnlock()
			if !resident {
				t.Fatalf("%s: percorso RAM non usato", period)
			}
			b = s.latencyHistoryFromDisk("m", period)
			if len(a) == len(b) && (len(a) == 0 || a[0].SampleCount == b[0].SampleCount && a[0].Start.Equal(b[0].Start)) {
				break
			}
		}
		ja, _ := json.Marshal(a)
		jb, _ := json.Marshal(b)
		if !bytes.Equal(ja, jb) || len(a) == 0 {
			t.Fatalf("%s: %d/%d righe differenti", period, len(a), len(b))
		}
		if !reflect.DeepEqual(summarizeBuckets(a), summarizeBuckets(b)) {
			t.Fatal(period)
		}
	}
	// Not enough resident history: the disk must be used.
	m.history = m.history[3000:]
	if _, ok := s.residentHistoryLocked(m, "24h", nil); ok {
		t.Fatal("finestra incompleta servita dalla RAM")
	}
	if got := s.LatencyHistory("m", "24h"); len(got) < 1000 {
		t.Fatalf("storico su disco ignorato: %d", len(got))
	}
}

func TestParityPBKDF2AndStreamingExport(t *testing.T) {
	legacy := func(password, salt []byte, iter int) []byte {
		mac := hmac.New(sha256.New, password)
		mac.Write(append(append([]byte{}, salt...), 0, 0, 0, 1))
		u := mac.Sum(nil)
		out := append([]byte(nil), u...)
		for i := 1; i < iter; i++ {
			mac.Reset()
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range out {
				out[j] ^= u[j]
			}
		}
		return out
	}
	for _, pw := range []string{"a", "pässwörd-lunga-con-caratteri-€", string(bytes.Repeat([]byte("x"), 200))} {
		if !bytes.Equal(pbkdf2SHA256([]byte(pw), []byte("0123456789abcdef"), 1000, 32), legacy([]byte(pw), []byte("0123456789abcdef"), 1000)) {
			t.Fatal("hash delle password esistenti non più verificabili")
		}
	}
	s := NewAppState(t.TempDir())
	var empty bytes.Buffer
	if _ = s.WriteLatencySnapshotsJSON(&empty); empty.String() != "[]" {
		t.Fatalf("%q", empty.String())
	}
	for i := 0; i < 5; i++ {
		rMon(s, fmt.Sprintf("m%d", i), fmt.Sprintf("192.0.2.%d", i)).history = randomHistory(rand.New(rand.NewSource(int64(i))), 30, time.Now(), time.Second)
	}
	for try := 0; ; try++ {
		var got bytes.Buffer
		want, _ := json.MarshalIndent(s.LatencySnapshots(true), "", "  ")
		if err := s.WriteLatencySnapshotsJSON(&got); err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(got.Bytes(), want) {
			break
		}
		if try > 5 { // a duration in seconds may tick between the two calls
			t.Fatal("export differente dal precedente formato")
		}
	}
}

func FuzzImportAndLabels(f *testing.F) {
	f.Add("Nome;Host;Gruppo\nCittà|Milano;192.0.2.1;Italia")
	f.Add("fe80::1%12,\x00\xff,è")
	f.Fuzz(func(t *testing.T, content string) {
		s := &AppState{settings: defaultSettings()}
		s.AuditImportContent(content)
		if l := cleanLabel(content, 60); len(l) > 60 {
			t.Fatal("limite superato")
		}
		if h, err := sanitizeDiagnosticHost(content); err == nil && (h == "" || h[0] == '-') {
			t.Fatalf("host pericoloso %q", h)
		}
		parseExternalPingOutput(content)
		parseExternalTraceOutput(content)
	})
}
