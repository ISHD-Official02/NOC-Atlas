package core

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

// A completed trace supplies at most one final-target observation. TTL-limited
// non-replies are not target loss. Only a direct full-hop-limit probe can
// contribute a timeout or an unreachable answer; local/API errors stay unknown. No extra probe
// is sent for a successful trace. This is ICMP observation, not proof of
// application or forwarding loss.
type mtrCycleEvidence struct {
	success, timeout, unreachable bool
	rtt                           float64
	echoTTL                       int   // TTL at which the target answered
	silent                        []int // unanswered TTLs after the last router that replied
}

func (e *mtrCycleEvidence) observe(ttl int, _ int, res network.PingResult, target string) {
	switch {
	case isMTREchoReply(res, target):
		e.success = true
		e.rtt = mtrRTTExactMs(res)
		e.echoTTL = ttl
	case res.TTLExpired:
		e.silent = nil
	case pingResultAttemptedICMP(res):
		e.silent = append(e.silent, ttl)
	}
}
func (e *mtrCycleEvidence) observeDirect(res network.PingResult, target string) {
	if isMTREchoReply(res, target) {
		e.success = true
		e.rtt = mtrRTTExactMs(res)
		return
	}
	if pingResultAttemptedICMP(res) && (res.TimedOut || strings.EqualFold(res.StatusText, "TIMEOUT")) {
		e.timeout = true
	} else if pingResultAttemptedICMP(res) && !res.OK {
		// A router or the target rejected the full-TTL probe. As in latency
		// monitoring, it was sent and no Echo Reply came back.
		e.unreachable = true
	}
}
func (s *AppState) mtrFinalEvidenceProbe(ctx context.Context, target string, timeoutMs, packetSize int, mode network.IPMode) (network.PingResult, bool) {
	if wait, throttled := s.mtrThrottleDelay(); throttled {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return network.PingResult{}, false
		case <-timer.C:
		}
	}
	if err := s.acquireMTR(ctx); err != nil {
		return network.PingResult{}, false
	}
	defer s.releaseMTR()
	res := runProbe(ctx, target, time.Duration(timeoutMs)*time.Millisecond, packetSize, 255, mode)
	return res, ctx.Err() == nil
}

type mtrEndToEnd struct {
	distance                             mtrTargetDistance
	sent, received, unknown, jitterCount uint64
	min, max, total, last, jitterTotal   float64
	previousValid                        bool
	lastJitter                           float64
	lastJitterAvailable                  bool
	lastObservation                      string
}

// observeDistance adds to the session the lost probes that this cycle allows to
// attribute with certainty, and reports whether the route length changed.
func (e *mtrEndToEnd) observeDistance(c mtrCycleEvidence, last *int) bool {
	before := e.distance.lost
	changed := e.distance.observe(c, last)
	e.sent += e.distance.lost - before
	return changed
}

func (e *mtrEndToEnd) commit(c mtrCycleEvidence) {
	e.lastJitterAvailable = false
	if c.success {
		e.lastObservation = "OK"
		e.sent++
		e.received++
		if e.received == 1 || c.rtt < e.min {
			e.min = c.rtt
		}
		if c.rtt > e.max {
			e.max = c.rtt
		}
		if e.previousValid {
			e.lastJitter = math.Abs(c.rtt - e.last)
			e.lastJitterAvailable = true
			e.jitterTotal += e.lastJitter
			e.jitterCount++
		}
		e.last = c.rtt
		e.total += c.rtt
		e.previousValid = true
	} else if c.timeout || c.unreachable {
		e.lastObservation = stateTimeout
		if c.unreachable {
			e.lastObservation = "UNREACHABLE"
		}
		e.sent++
		e.previousValid = false
	} else {
		e.lastObservation = stateUnknown
		e.unknown++
		e.previousValid = false
	}
}
func (e mtrEndToEnd) apply(st *MTRStatus) {
	if st.Cycle == 0 {
		return
	}
	st.EndToEndMeasured = true
	st.EndToEndUnknownCycles = e.unknown
	st.EndToEndLostBeforeReply = e.distance.lost
	st.EndToEndPendingProbes = e.distance.pendingProbes()
	st.EndToEndUnattributedProbes = e.distance.unattributed
	st.FinalHopSent = e.sent
	st.FinalHopReceived = e.received
	st.FinalHopLoss = rawLossPercent(e.sent, e.received)
	st.PacketLoss = st.FinalHopLoss
	st.AvgLatencyMs = 0
	st.AvgLatencyMsExact = 0
	st.BestMs = 0
	st.BestMsExact = 0
	st.WorstMs = 0
	st.WorstMsExact = 0
	if e.received > 0 {
		st.AvgLatencyMsExact = e.total / float64(e.received)
		st.BestMsExact = e.min
		st.WorstMsExact = e.max
		st.AvgLatencyMs = int64(math.Round(st.AvgLatencyMsExact))
		st.BestMs = int64(math.Round(e.min))
		st.WorstMs = int64(math.Round(e.max))
	}
	st.EndToEndLastRTTMs = e.last
	st.EndToEndJitterSamples = e.jitterCount
	if e.jitterCount > 0 {
		st.EndToEndAvgJitterMs = e.jitterTotal / float64(e.jitterCount)
	}
	st.RouteOK = false
	st.RouteDegraded = false
	switch {
	case e.sent == 0:
		st.EndToEndStatus = "UNKNOWN"
	case st.FinalHopLoss > 0:
		st.EndToEndStatus = "DEGRADED"
		st.RouteDegraded = true
	default:
		st.EndToEndStatus = "OK"
		st.RouteOK = true
	}
	switch {
	case e.sent < 3 || e.unknown > e.sent:
		st.WinMTRConfidence = "Bassa"
	case e.unknown > 0:
		st.WinMTRConfidence = "Media"
	default:
		st.WinMTRConfidence = "Alta"
	}
	// The current final row uses session evidence, not the current TTL's counters.
	// Keep the raw TTL snapshot separately for diagnostics and JSON consumers.
	for i := range st.Hops {
		h := &st.Hops[i]
		if !h.IsFinalHop {
			continue
		}
		raw := *h
		h.TraceHop = &raw
		h.SessionCumulative = true
		h.Sent, h.Received, h.LossPercent = e.sent, e.received, st.FinalHopLoss
		h.BestMs, h.BestMsExact = st.BestMs, st.BestMsExact
		h.AvgMs, h.AvgMsExact = st.AvgLatencyMs, st.AvgLatencyMsExact
		h.WorstMs, h.WorstMsExact = st.WorstMs, st.WorstMsExact
		h.LastMs, h.LastMsExact = int64(math.Round(e.last)), e.last
		h.JitterAvailable = e.lastJitterAvailable
		h.JitterMs, h.JitterMsExact = 0, 0
		if e.lastJitterAvailable {
			h.JitterMs, h.JitterMsExact = int64(math.Round(e.lastJitter)), e.lastJitter
		}
		h.Status = e.lastObservation
		if h.Status == "OK" && e.last > 150 {
			h.Status = stateHighLatency
		}
		h.LastError = ""
		h.Interpretation = "Target finale: statistiche cumulative di sessione (TTL variabili e fallback diretto); traceHop contiene i dati del singolo TTL"
	}
	st.Explanation = fmt.Sprintf("Sessione: %d/%d risposte ICMP target; %d cicli non attribuibili; %d hop intermedi senza risposta con hop successivi attivi", e.received, e.sent, e.unknown, st.IntermediateFilteredCount)
	if e.distance.lost > 0 {
		st.Explanation += fmt.Sprintf("; %d sonde perse al TTL del target e seguite da una risposta nello stesso ciclo", e.distance.lost)
	}
}
func selectMTRWorstHop(st *MTRStatus) {
	st.WorstHop = 0
	worstScore := 0.0
	for _, h := range st.Hops {
		if h.IntermediateFiltered || (st.FinalHop > 0 && h.Hop > st.FinalHop) || h.Sent == 0 {
			continue
		}
		score := h.LossPercent*2 + float64(h.AvgMs)/10
		if score > worstScore {
			worstScore = score
			st.WorstHop = h.Hop
		}
	}
}

// Historical rows are retained in a bounded diagnostic snapshot, never shown
// as part of the current route. In particular a previous final echo cannot
// masquerade as an intermediate hop after a change of route length.
func filterCurrentMTRHops(st *MTRStatus, raw map[int]*hopRuntime) {
	current := make([]HopSnapshot, 0, len(st.Hops))
	st.HistoricalHops = nil
	for _, h := range st.Hops {
		r := raw[h.Hop]
		if (st.ConfirmedFinalHop > 0 && h.Hop > st.ConfirmedFinalHop) || (r != nil && r.FinalEcho && h.Hop != st.ConfirmedFinalHop) {
			h.Interpretation = "Hop storico, non appartenente al percorso corrente"
			st.HistoricalHops = append(st.HistoricalHops, h)
			if r != nil && r.FinalEcho && st.ConfirmedFinalHop > h.Hop {
				// The old final TTL was probed on the longer path, but no
				// intermediate responder has been identified. Do not assign
				// its missing replies to the old target IP.
				unknown := HopSnapshot{Hop: h.Hop, Sent: r.UnconfirmedSent, Status: stateUnknown}
				if unknown.Sent > 0 {
					unknown.LossPercent = 100
					unknown.Status = stateTimeout
				}
				current = append(current, unknown)
			}
			continue
		}
		current = append(current, h)
	}
	st.Hops = current
}
