package network

import (
	"testing"
	"time"
)

func TestWindowsNativeRTTContract(t *testing.T) {
	for _, family := range []string{"IPv4", "IPv6"} {
		for _, status := range []uint32{StatusSuccess, StatusTTLExpired, StatusTimedOut, StatusHostUnreach, StatusGeneralFail} {
			for _, native := range []uint32{0, 1, 19, 30, 542, 1000} {
				r := PingResult{IPFamily: family, RTT: 999 * time.Millisecond, RTTMs: 999, RTTMsExact: 999.9, RTTSource: "old"}
				r.setWindowsRTT(status, native)
				valid := status == StatusSuccess || status == StatusTTLExpired
				if valid {
					if r.RTT != time.Duration(native)*time.Millisecond || r.RTTMs != int64(native) || r.RTTMsExact != float64(native) || r.MeasuredRTTMs() != float64(native) || r.RTTSource != NativeWindowsRTT {
						t.Fatalf("%s status=%d native=%d: %+v", family, status, native, r)
					}
				} else if r.MeasuredRTTMs() != -1 || r.RTT != 0 || r.RTTSource != "" {
					t.Fatalf("failure leaked RTT: %+v", r)
				}
				if r.OK != (status == StatusSuccess) || r.TTLExpired != (status == StatusTTLExpired) || r.TimedOut != (status == StatusTimedOut) {
					t.Fatalf("status flags: %+v", r)
				}
			}
		}
	}
	// New native 0 must never use a stale or conflicting fractional fallback.
	r := PingResult{OK: true, RTTSource: NativeWindowsRTT, RTTMs: 0, RTTMsExact: 30.3, RTT: 30 * time.Millisecond}
	if r.MeasuredRTTMs() != 0 {
		t.Fatal("native zero overwritten")
	}
	if (PingResult{OK: true, RTT: 19500 * time.Microsecond}).MeasuredRTTMs() != 19.5 {
		t.Fatal("legacy duration fallback")
	}
}
