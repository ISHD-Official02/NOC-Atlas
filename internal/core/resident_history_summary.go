package core

import (
	"sync/atomic"
	"time"
)

// residentSummary holds every figure derived from the resident history.
// Status views request it several times per refresh for each monitor, while the
// data changes only when a sample arrives or a record leaves a window.
type residentSummary struct {
	points      int
	first, last time.Time
	computedAt  time.Time
	validUntil  time.Time

	m5, h1, h6, h24                  historyWindowMetrics
	sent7, recv7, sent30, recv30     uint64
	residentHistoryFrom, residentHTo time.Time
}

type residentCache struct {
	p atomic.Pointer[residentSummary]
}

const (
	window7d  = 7 * 24 * time.Hour
	window30d = 30 * 24 * time.Hour
)

func (c *residentSummary) validFor(hist []HistoryPoint, now time.Time) bool {
	return c != nil && len(hist) > 0 && c.points == len(hist) &&
		c.first.Equal(hist[0].Time) && c.last.Equal(hist[len(hist)-1].Time) &&
		!now.Before(c.computedAt) && now.Before(c.validUntil)
}

// residentSummaryLocked is exact, not time based: a cached result is reused only
// while the same records fall inside the same windows. Readers may race on the
// pointer; each computes an identical value.
func (m *monitorRuntime) residentSummaryLocked(now time.Time) *residentSummary {
	if m.resident != nil {
		if c := m.resident.p.Load(); c.validFor(m.history, now) {
			return c
		}
	}
	c := summarizeResident(m.history, now)
	if m.resident != nil {
		m.resident.p.Store(c)
	}
	return c
}

func summarizeResident(hist []HistoryPoint, now time.Time) *residentSummary {
	windows := [...]time.Duration{5 * time.Minute, time.Hour, 6 * time.Hour, 24 * time.Hour}
	w := computeHistoryWindows(hist, now, windows[:]...)
	c := &residentSummary{points: len(hist), computedAt: now, m5: w[0], h1: w[1], h6: w[2], h24: w[3]}
	if len(hist) == 0 {
		return c
	}
	c.first, c.last = hist[0].Time, hist[len(hist)-1].Time
	from, to := hist[0].Time, hist[0].Time
	cutoff7, cutoff30 := now.Add(-window7d), now.Add(-window30d)
	c.validUntil = now.Add(window30d)
	future := false
	for i := range hist {
		p := &hist[i]
		if p.Time.Before(from) {
			from = p.Time
		}
		if p.Time.After(to) {
			to = p.Time
		}
		// The next change happens when this record leaves its shortest window.
		age := now.Sub(p.Time)
		for _, d := range [...]time.Duration{windows[0], windows[1], windows[2], windows[3], window7d, window30d} {
			if age <= d {
				if leave := p.Time.Add(d); leave.Before(c.validUntil) {
					c.validUntil = leave
				}
				break
			}
		}
		if p.Time.After(now) {
			future = true
			continue
		}
		if p.Time.Before(cutoff30) {
			continue
		}
		sent, received := p.icmpSent(), p.icmpReceived()
		if sent {
			c.sent30++
		}
		if received {
			c.recv30++
		}
		if !p.Time.Before(cutoff7) {
			if sent {
				c.sent7++
			}
			if received {
				c.recv7++
			}
		}
	}
	if future {
		c.validUntil = now // clock moved back: never reuse
	}
	c.residentHistoryFrom, c.residentHTo = from, to
	return c
}

// Lightweight list/status views must never scan every history file every tick.
// Expose the real resident window and its coverage, not lifetime statistics
// labelled as 24h/7d/30d. Full disk-backed summaries remain in MonitorAnalytics.
func fillResidentUptime(snap *MonitorSnapshot, hist []HistoryPoint, h24 historyWindowMetrics, now time.Time) {
	c := summarizeResident(hist, now)
	c.h24 = h24
	applyResidentUptime(snap, c)
}

func applyResidentUptime(snap *MonitorSnapshot, c *residentSummary) {
	snap.HistoryWindowScope = "resident"
	snap.Uptime24hAvailable = c.h24.Sent > 0
	if c.h24.Sent > 0 {
		snap.Uptime24h = 100 - rawLossPercent(c.h24.Sent, c.h24.Received)
	}
	if c.points == 0 {
		return
	}
	from, to := c.residentHistoryFrom, c.residentHTo
	snap.ResidentHistoryFrom = &from
	snap.ResidentHistoryTo = &to
	snap.Uptime7dAvailable = c.sent7 > 0
	snap.Uptime30dAvailable = c.sent30 > 0
	if c.sent7 > 0 {
		snap.Uptime7d = 100 - rawLossPercent(c.sent7, c.recv7)
	}
	if c.sent30 > 0 {
		snap.Uptime30d = 100 - rawLossPercent(c.sent30, c.recv30)
	}
}

// historyInterner shares the few distinct strings repeated by every record
// (IDs, names, host, states). Decoded from JSON they were separate allocations
// for each of the resident samples after every restart.
type historyInterner map[string]string

func (in historyInterner) share(v *string) {
	if *v == "" {
		return
	}
	if have, ok := in[*v]; ok {
		*v = have
		return
	}
	if len(in) < 256 {
		in[*v] = *v
	}
}

func (in historyInterner) point(p *HistoryPoint) {
	for _, v := range [...]*string{&p.MonitorID, &p.MonitorName, &p.Host, &p.RTTSource, &p.Status, &p.MeasurementConfidence, &p.ReliabilityReason, &p.Error, &p.IPFamily} {
		in.share(v)
	}
}
