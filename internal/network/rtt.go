package network

import (
	"math"
	"time"
)

// NativeWindowsRTT identifies the integer-millisecond RTT supplied by IP Helper.
// A fractional duration around a synchronous API call includes local execution
// and scheduling time and is not an authoritative ICMP RTT.
const NativeWindowsRTT = "windows-icmp-round-trip-time-ms"

func (r *PingResult) setWindowsRTT(status, milliseconds uint32) {
	r.Status = status
	r.StatusText = StatusMessage(status)
	r.OK = status == StatusSuccess
	r.TTLExpired = status == StatusTTLExpired
	r.TimedOut = status == StatusTimedOut
	r.RTT, r.RTTMs, r.RTTMsExact, r.RTTSource = 0, 0, 0, ""
	if r.OK || r.TTLExpired {
		r.RTT = time.Duration(milliseconds) * time.Millisecond
		r.RTTMs = int64(milliseconds)
		r.RTTMsExact = float64(milliseconds)
		r.RTTSource = NativeWindowsRTT
	}
}

// MeasuredRTTMs centralizes legacy/synthetic-result compatibility. Zero is
// valid on a successful reply; failure validity is determined by the status,
// never by a numeric RTT. Native zero must not fall through to elapsed time.
func (r PingResult) MeasuredRTTMs() float64 {
	if !r.OK && !r.TTLExpired {
		return -1
	}
	if r.RTTSource == NativeWindowsRTT {
		return float64(r.RTTMs)
	}
	if r.RTTMsExact > 0 && !math.IsNaN(r.RTTMsExact) && !math.IsInf(r.RTTMsExact, 0) {
		return r.RTTMsExact
	}
	if r.RTT > 0 {
		return float64(r.RTT) / float64(time.Millisecond)
	}
	if r.RTTMs >= 0 {
		return float64(r.RTTMs)
	}
	return -1
}
