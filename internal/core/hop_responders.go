package core

import (
	"sort"
	"time"
)

// maxHopResponders bounds the list on routes balanced over many addresses.
const maxHopResponders = 16

type hopResponder struct {
	IP                 string
	Received           uint64
	Total, Best, Worst float64
	LastSeen           time.Time
}

// observeResponder keeps which address answered each probe of a TTL. Before, a
// route change merged the replies of different routers under the last address.
func (h *hopRuntime) observeResponder(ip string, rttMs float64) {
	if ip == "" {
		return
	}
	now := time.Now()
	oldest := 0
	for i := range h.Responders {
		r := &h.Responders[i]
		if r.IP == ip {
			r.Received++
			r.Total += rttMs
			r.Best = min(r.Best, rttMs)
			r.Worst = max(r.Worst, rttMs)
			r.LastSeen = now
			return
		}
		if r.LastSeen.Before(h.Responders[oldest].LastSeen) {
			oldest = i
		}
	}
	entry := hopResponder{IP: ip, Received: 1, Total: rttMs, Best: rttMs, Worst: rttMs, LastSeen: now}
	if len(h.Responders) >= maxHopResponders {
		h.Responders[oldest] = entry
		return
	}
	h.Responders = append(h.Responders, entry)
}

func (h *hopRuntime) respondersSnapshot() []HopResponder {
	if len(h.Responders) < 2 {
		return nil
	}
	out := make([]HopResponder, len(h.Responders))
	for i, r := range h.Responders {
		out[i] = HopResponder{IP: r.IP, Received: r.Received, AvgMs: r.Total / float64(r.Received), BestMs: r.Best, WorstMs: r.Worst, LastSeen: r.LastSeen}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Received != out[j].Received {
			return out[i].Received > out[j].Received
		}
		return out[i].IP < out[j].IP
	})
	return out
}
