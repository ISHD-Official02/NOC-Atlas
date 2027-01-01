package core

// A trace raises the TTL until the target answers. When the probe sent with the
// right TTL is lost, the next one (TTL+1) reaches the target as well: the cycle
// ends with a reply and the lost probe used to disappear. With 10% real loss the
// session showed 0% and one route change for every lost probe.
//
// A missing reply at that TTL has two possible causes: the probe was lost, or the
// route became longer and the new router is silent. The later cycles decide:
//   - the target answers again at that TTL: the route is the same, the probes were lost;
//   - a router answers at that TTL, or the target keeps answering farther away for
//     mtrDistanceCycles cycles: the route changed, nothing is added to the loss.
// Until then the probes are pending and are never reported as loss.

const mtrDistanceCycles = 10

type mtrTargetDistance struct {
	pending      [][]int // unanswered TTLs of the cycles still to be decided
	confirmed    int     // consecutive cycles that agree with the current distance
	missed       int     // consecutive cycles answered only beyond the current distance
	lost         uint64  // probes attributed to the target: part of sent, never received
	unattributed uint64  // probes left without an attribution after a route change
}

func (d *mtrTargetDistance) settle(ttl int) {
	for _, silent := range d.pending {
		for _, k := range silent {
			if k >= ttl {
				d.lost++
			}
		}
	}
	d.pending, d.missed = nil, 0
}

func containsInt(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// observe updates the distance after a completed cycle; last is the TTL at which
// the target is known to answer. It reports whether the route length changed.
func (d *mtrTargetDistance) observe(c mtrCycleEvidence, last *int) (changed bool) {
	if !c.success || c.echoTTL == 0 {
		return false
	}
	known := *last
	switch {
	case len(c.silent) == 0 || (c.echoTTL < known && !containsInt(c.silent, known)):
		// The previous TTL was answered by a router (or the target came closer).
		if known != 0 && known != c.echoTTL {
			changed = true
			for _, silent := range d.pending {
				if containsInt(silent, c.echoTTL) {
					changed = false // explained by the lost probes, not by the route
				}
			}
		}
		d.settle(c.echoTTL)
		*last = c.echoTTL
		d.confirmed = 0
		if len(c.silent) == 0 {
			d.confirmed = mtrDistanceCycles
		} else {
			d.pending = append(d.pending, c.silent)
		}
	case known == c.echoTTL:
		// Silent hops before the target: normal when a router does not answer, but
		// at the start of a session they may be lost probes of a closer target.
		if d.missed > 0 {
			d.settle(known)
		}
		if d.confirmed < mtrDistanceCycles {
			d.confirmed++
			d.pending = append(d.pending, c.silent)
			if d.confirmed == mtrDistanceCycles {
				d.pending = nil
			}
		}
	case containsInt(c.silent, known):
		d.missed++
		var beyond []int
		for _, k := range c.silent {
			if k >= known {
				beyond = append(beyond, k)
			}
		}
		if d.missed == 1 {
			d.pending = nil // older doubts concern closer TTLs
		}
		d.pending = append(d.pending, beyond)
		if d.missed >= mtrDistanceCycles {
			for _, silent := range d.pending {
				d.unattributed += uint64(len(silent))
			}
			d.pending, d.missed, d.confirmed = nil, 0, mtrDistanceCycles
			*last = c.echoTTL
			changed = true
		}
	default:
		// First reply of the session, or a longer route proved by a router.
		changed = known != 0
		d.pending, d.missed, d.confirmed = [][]int{c.silent}, 0, 1
		*last = c.echoTTL
	}
	return changed
}

func (d *mtrTargetDistance) pendingProbes() (n uint64) {
	if d.missed == 0 {
		return 0
	}
	for _, silent := range d.pending {
		n += uint64(len(silent))
	}
	return n
}
