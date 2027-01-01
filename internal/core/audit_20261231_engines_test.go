// Deterministic validation of the four engines: ICMP IPv4/IPv6 and WinMTR
// IPv4/IPv6 (both WinMTR implementations). Only the network answer is synthetic:
// scheduling, matching, counters, snapshots and reports are the production code.
package core

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

var families = []struct{ name, target, router string }{{"IPv4", "203.0.113.9", "10.0.0."}, {"IPv6", "2001:db8::9", "2001:db8:1::"}}

type mtrRun struct {
	st         MTRStatus
	sent, lost uint64 // probes that reached the target distance
}

// runMTR runs the real loop for the given cycles. lose decides, for the n-th
// probe that reaches the target, whether it is lost.
func runMTR(t *testing.T, engine, target, router string, cycles, hops, maxHops int, lose func(n int64) bool) mtrRun {
	t.Helper()
	s := NewAppState(t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var count, sent, lost atomic.Int64
	useOracle(t, func(_ string, ttl int, _ network.IPMode) network.PingResult {
		if ttl == 1 && count.Add(1) > int64(cycles) {
			cancel()
			return network.PingResult{StatusText: "CANCELLED"}
		}
		if ttl < hops {
			return oHop(target, fmt.Sprintf("%s%d", router, ttl), int64(ttl))
		}
		n := sent.Add(1)
		if lose(n) {
			lost.Add(1)
			return oTimeout(target)
		}
		return oOK(target, n%50)
	})
	done := make(chan struct{})
	r := mtrRun{}
	if engine == "singolo" {
		s.mtrStatus.Running = true
		go func() {
			defer close(done)
			s.mtrLoop(ctx, MTRConfig{Target: target, MaxHops: maxHops, TimeoutMs: 100})
		}()
		<-done
		r.st = s.MTRStatus()
	} else {
		tg := newMTRTarget(MTRTargetConfig{ID: "t", Target: target, MaxHops: maxHops, TimeoutMs: 100}, 10)
		tg.running, tg.cfg.IntervalMs, tg.cfg.MaxHops = true, 0, maxHops
		s.mtrTargets["t"] = tg
		go func() { defer close(done); s.mtrTargetLoop(ctx, "t") }()
		<-done
		r.st = s.MTRTargetSnapshot("t", false).Status
	}
	r.sent, r.lost = uint64(sent.Load()), uint64(lost.Load())
	return r
}

func forEachWinMTR(t *testing.T, fn func(t *testing.T, engine, target, router string)) {
	for _, engine := range []string{"singolo", "multi"} {
		for _, f := range families {
			t.Run("WinMTR_"+f.name+"_"+engine, func(t *testing.T) { fn(t, engine, f.target, f.router) })
		}
	}
}

// 10,000 probes with 0, 500, 2,000 and 10,000 losses; ICMP: TestOraclePacketLossExact.
// MaxHops equal to the distance makes each cycle one trace probe plus, when it
// is lost, the direct evidence probe, so the losses are placed per cycle.
func TestEnginesWinMTR10000Cycles(t *testing.T) {
	forEachWinMTR(t, func(t *testing.T, engine, target, router string) {
		for _, lost := range []int{0, 500, 2000, 10000} {
			order := rand.New(rand.NewSource(int64(lost))).Perm(10000)
			cycle, second := -1, false
			r := runMTR(t, engine, target, router, 10000, 2, 2, func(int64) bool {
				if second { // direct probe of the same lost cycle
					second = false
					return true
				}
				cycle++
				second = order[cycle] < lost
				return second
			})
			st := r.st
			if st.Cycle != 10000 || st.FinalHopSent != 10000 || st.FinalHopReceived != uint64(10000-lost) || st.FinalHopLoss != float64(lost)/100 || st.EndToEndUnknownCycles != 0 || st.RouteChanges != 0 {
				t.Fatalf("perdite %d: cicli=%d %d/%d loss=%v ignoti=%d cambi=%d", lost, st.Cycle, st.FinalHopReceived, st.FinalHopSent, st.FinalHopLoss, st.EndToEndUnknownCycles, st.RouteChanges)
			}
		}
	})
}

// Random loss on a route where the following TTL also reaches the target.
func TestEnginesWinMTRRandomLossIsExact(t *testing.T) {
	forEachWinMTR(t, func(t *testing.T, engine, target, router string) {
		for _, percent := range []int{1, 10, 30, 50} {
			rng := rand.New(rand.NewSource(int64(percent)))
			r := runMTR(t, engine, target, router, 3000, 4, 30, func(int64) bool { return rng.Intn(100) < percent })
			st := r.st
			lost := st.FinalHopSent - st.FinalHopReceived
			if lost+st.EndToEndPendingProbes+st.EndToEndUnattributedProbes != r.lost || st.FinalHopReceived != r.sent-r.lost {
				t.Fatalf("%d%%: reali %d/%d, mostrati %d/%d, in attesa %d, non attribuite %d", percent, r.lost, r.sent, lost, st.FinalHopSent, st.EndToEndPendingProbes, st.EndToEndUnattributedProbes)
			}
			if percent <= 30 && st.RouteChanges != 0 {
				t.Fatalf("%d%%: %d cambi percorso inesistenti", percent, st.RouteChanges)
			}
		}
	})
}

// 1 loss in 1,000, 2,000, 10,000 and 100,000 probes stays visible in counters,
// percentages, JSON and reports of every engine.
func TestEnginesMinimalLossVisible(t *testing.T) {
	for _, total := range []int{1000, 2000, 10000, 100000} {
		if total > 10000 && testing.Short() {
			continue // slow with the race detector
		}
		want := 100 / float64(total)
		text := FormatPercent(want, 1) + "%"
		for _, f := range families {
			t.Run(fmt.Sprintf("ICMP_%s/%d", f.name, total), func(t *testing.T) {
				s := NewAppState(t.TempDir())
				s.settings.SaveLatencyHistory = false
				s.running = true
				rMon(s, "m", f.target)
				var n atomic.Int64
				useOracle(t, func(h string, _ int, _ network.IPMode) network.PingResult {
					if n.Add(1) == int64(total/2) {
						return oTimeout(h)
					}
					return oOK(h, 3)
				})
				runProbes(s, "m", total)
				sn := s.MonitorSnapshot("m")
				if sn.Sent != uint64(total) || sn.RawLostPackets != 1 || math.Abs(sn.LossPercent-want) > 1e-12 {
					t.Fatalf("%+v", sn)
				}
				if b, _ := json.Marshal(sn); strings.Contains(string(b), `"lossPercent":0,`) {
					t.Fatal("JSON con loss 0")
				}
				if b, _ := s.ExportLatencyCSV(); !strings.Contains(string(b), FormatPercent(want, 2)) {
					t.Fatalf("CSV senza %s: %s", FormatPercent(want, 2), b)
				}
			})
		}
		forEachWinMTR(t, func(t *testing.T, engine, target, router string) {
			r := runMTR(t, engine, target, router, total-1, 2, 30, func(n int64) bool { return n == int64(total/2) })
			if r.st.FinalHopSent != uint64(total) || r.st.FinalHopReceived != uint64(total-1) || math.Abs(r.st.FinalHopLoss-want) > 1e-12 {
				t.Fatalf("%d/%d loss %v", r.st.FinalHopReceived, r.st.FinalHopSent, r.st.FinalHopLoss)
			}
			for _, format := range []string{"md", "txt"} {
				if rep := mtrReportFromStatus(r.st, format); !strings.Contains(rep, text) {
					t.Fatalf("report %s senza %s", format, text)
				}
			}
		})
	}
}

// One valid loss at the very beginning stays in the cumulative session.
func TestEnginesInitialLossIsKept(t *testing.T) {
	const total = 20000
	for _, f := range families {
		t.Run("ICMP_"+f.name, func(t *testing.T) {
			s := NewAppState(t.TempDir())
			s.settings.SaveLatencyHistory = false
			s.running = true
			rMon(s, "m", f.target)
			var n atomic.Int64
			useOracle(t, func(h string, _ int, _ network.IPMode) network.PingResult {
				if n.Add(1) == 1 {
					return oTimeout(h)
				}
				return oOK(h, 3)
			})
			for done := 1; done <= total; done += 1000 {
				runProbes(s, "m", 1000)
				if sn := s.MonitorSnapshot("m"); sn.RawLostPackets != 1 || sn.TimeoutCount != 1 || sn.LossPercent == 0 {
					t.Fatalf("dopo %d sonde: %+v", done+999, sn)
				}
			}
		})
	}
	forEachWinMTR(t, func(t *testing.T, engine, target, router string) {
		r := runMTR(t, engine, target, router, total, 5, 30, func(n int64) bool { return n == 1 })
		if r.st.FinalHopSent-r.st.FinalHopReceived != 1 || r.st.EndToEndLostBeforeReply != 1 || r.st.RouteChanges != 0 || r.st.FinalHop != 5 {
			t.Fatalf("%d/%d cambi=%d final=%d", r.st.FinalHopReceived, r.st.FinalHopSent, r.st.RouteChanges, r.st.FinalHop)
		}
	})
}

func distanceSession(cycles []mtrCycleEvidence) (e mtrEndToEnd, last, changes int) {
	for _, c := range cycles {
		if e.observeDistance(c, &last) {
			changes++
		}
		e.commit(c)
	}
	return e, last, changes
}

// A missing reply that has another explanation is never added to the target loss.
func TestEnginesNoFalseTargetLoss(t *testing.T) {
	echo := func(ttl int, silent ...int) mtrCycleEvidence {
		return mtrCycleEvidence{success: true, rtt: 5, echoTTL: ttl, silent: silent}
	}
	times := func(n int, c mtrCycleEvidence) (out []mtrCycleEvidence) {
		for i := 0; i < n; i++ {
			out = append(out, c)
		}
		return
	}
	join := func(l ...[]mtrCycleEvidence) (out []mtrCycleEvidence) {
		for _, x := range l {
			out = append(out, x...)
		}
		return
	}
	for _, c := range []struct {
		name          string
		cycles        []mtrCycleEvidence
		lost          uint64
		last, changes int
	}{
		{"router silenzioso prima del target", times(500, echo(9, 7, 8)), 0, 9, 0},
		{"percorso allungato con router visibile", join(times(50, echo(8)), times(50, echo(9))), 0, 9, 1},
		{"percorso allungato con router silenzioso", join(times(50, echo(8)), times(50, echo(9, 8))), 0, 9, 1},
		{"percorso accorciato", join(times(50, echo(9, 8)), times(50, echo(8))), 0, 8, 1},
		{"percorso accorciato con router silenzioso", join(times(50, echo(9)), times(50, echo(7, 6))), 0, 7, 1},
		{"una perdita", join(times(50, echo(8)), times(1, echo(9, 8)), times(50, echo(8))), 1, 8, 0},
		{"tre perdite nello stesso ciclo", join(times(50, echo(8)), times(1, echo(11, 8, 9, 10)), times(50, echo(8))), 3, 8, 0},
		{"perdita dietro un router silenzioso", join(times(50, echo(8, 7)), times(1, echo(9, 7, 8)), times(50, echo(8, 7))), 1, 8, 0},
		{"perdita poi router al suo posto", join(times(50, echo(8)), times(1, echo(9, 8)), times(50, echo(9))), 0, 9, 1},
		{"perdita al primo ciclo", join(times(1, echo(9, 8)), times(50, echo(8))), 1, 8, 0},
		{"primo ciclo perso e router silenzioso", join(times(1, echo(9, 7, 8)), times(50, echo(8, 7))), 1, 8, 0},
	} {
		e, last, changes := distanceSession(c.cycles)
		if e.distance.lost != c.lost || e.sent-e.received != c.lost || last != c.last || changes != c.changes {
			t.Errorf("%s: perse %d (attese %d), distanza %d (attesa %d), cambi %d (attesi %d)", c.name, e.distance.lost, c.lost, last, c.last, changes, c.changes)
		}
		if len(e.distance.pending) > mtrDistanceCycles {
			t.Errorf("%s: memoria non limitata", c.name)
		}
	}
}

// The four engines run together: each one sees only its own losses.
func TestEnginesFourTogether(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = false
	s.settings.ReliabilityMode = false
	s.running = true
	hosts := map[string]int64{"203.0.113.1": 10, "2001:db8::1": 4, "203.0.113.2": 5, "2001:db8::2": 20} // one loss every n
	type counter struct{ sent, lost atomic.Int64 }
	counts := map[string]*counter{}
	for h := range hosts {
		counts[h] = &counter{}
	}
	useOracle(t, func(h string, ttl int, _ network.IPMode) network.PingResult {
		mtr := strings.HasSuffix(h, "2")
		if mtr && ttl < 3 {
			return oHop(h, fmt.Sprintf("10.9.%d.%d", len(h), ttl), 1)
		}
		c := counts[h]
		if c.sent.Add(1)%hosts[h] == 0 {
			c.lost.Add(1)
			return oTimeout(h)
		}
		return oOK(h, hosts[h])
	})
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	icmp := map[string]string{"i4": "203.0.113.1", "i6": "2001:db8::1"}
	for id, h := range icmp {
		rMon(s, id, h)
	}
	for id := range icmp {
		wg.Add(1)
		go func() { defer wg.Done(); runProbes(s, id, 10000) }()
	}
	var mtrs sync.WaitGroup
	for id, h := range map[string]string{"w4": "203.0.113.2", "w6": "2001:db8::2"} {
		tg := newMTRTarget(MTRTargetConfig{ID: id, Target: h, MaxHops: 30, TimeoutMs: 100}, 50)
		tg.running, tg.cfg.IntervalMs = true, 0
		s.mu.Lock()
		s.mtrTargets[id] = tg
		s.mu.Unlock()
		mtrs.Add(1)
		go func() { defer mtrs.Done(); s.mtrTargetLoop(ctx, id) }()
	}
	wg.Wait()
	for s.MTRTargetSnapshot("w4", false).Status.Cycle < 500 || s.MTRTargetSnapshot("w6", false).Status.Cycle < 500 {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	mtrs.Wait()
	for id, h := range map[string]string{"i4": "203.0.113.1", "i6": "2001:db8::1"} {
		sn := s.MonitorSnapshot(id)
		if sn.Sent != 10000 || int64(sn.RawLostPackets) != counts[h].lost.Load() || sn.AvgLatencyExactMs != float64(hosts[h]) {
			t.Errorf("%s: %d/%d", id, sn.Received, sn.Sent)
		}
	}
	for id, h := range map[string]string{"w4": "203.0.113.2", "w6": "2001:db8::2"} {
		st := s.MTRTargetSnapshot(id, false).Status
		lost, real := int64(st.FinalHopSent-st.FinalHopReceived+st.EndToEndPendingProbes), counts[h].lost.Load()
		if real-lost > 1 || lost > real || real == 0 || st.AvgLatencyMsExact != float64(hosts[h]) { // the interrupted cycle is not counted
			t.Errorf("%s: perse %d, mostrate %d", id, real, lost)
		}
		t.Logf("%s: %d cicli, target %d/%d", id, st.Cycle, st.FinalHopReceived, st.FinalHopSent)
	}
}

// 64-bit counters: no overflow, no negative or >100% loss, exact in JSON up to
// Number.MAX_SAFE_INTEGER (2^53-1), about 285 million years at one probe per second.
func TestEnginesCounterLimits(t *testing.T) {
	const maxSafe = uint64(1)<<53 - 1
	for _, n := range []uint64{math.MaxInt32, math.MaxUint32, maxSafe, math.MaxUint64} {
		if l := rawLossPercent(n, n-1); l < 0 || l > 1e-6 || rawLossPercent(n, 0) != 100 || rawLossPercent(n, n) != 0 {
			t.Errorf("%d: loss %v", n, l)
		}
	}
	s := NewAppState(t.TempDir())
	s.settings.SaveLatencyHistory = false
	s.running = true
	m := rMon(s, "m", "203.0.113.1")
	m.sent, m.received = math.MaxUint32, math.MaxUint32
	useOracle(t, func(h string, _ int, _ network.IPMode) network.PingResult { return oTimeout(h) })
	runProbes(s, "m", 3)
	if sn := s.MonitorSnapshot("m"); sn.Sent != math.MaxUint32+3 || sn.RawLostPackets != 3 || sn.LossPercent <= 0 {
		t.Fatalf("%+v", sn)
	}
	b, _ := json.Marshal(map[string]uint64{"n": maxSafe})
	var back map[string]float64
	if json.Unmarshal(b, &back) != nil || uint64(back["n"]) != maxSafe {
		t.Fatal("contatore alterato dal passaggio a double")
	}
}
