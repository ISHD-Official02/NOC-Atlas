//go:build windows

package network

import (
	"context"
	"testing"
	"time"
	"unsafe"
)

// The same sizes are checked by the compiler: this file does not build if the
// Windows x64 layout changes, so the check also holds when cross-compiling.
var (
	_ [40]byte = [unsafe.Sizeof(icmpEchoReply{})]byte{}
	_ [8]byte  = [unsafe.Offsetof(icmpEchoReply{}.RoundTripTime)]byte{}
	_ [16]byte = [unsafe.Sizeof(ipOptionInformation{})]byte{}
	_ [36]byte = [unsafe.Sizeof(icmp6EchoReply{})]byte{}
	_ [28]byte = [unsafe.Offsetof(icmp6EchoReply{}.Status)]byte{}
	_ [32]byte = [unsafe.Offsetof(icmp6EchoReply{}.RoundTripTime)]byte{}
)

// ABI checks against ipexport.h (x64): sizes and offsets read by the engine.
func TestICMPReplyLayoutX64(t *testing.T) {
	if unsafe.Sizeof(icmpEchoReply{}) != 40 || unsafe.Offsetof(icmpEchoReply{}.RoundTripTime) != 8 || unsafe.Sizeof(ipOptionInformation{}) != 16 {
		t.Fatal("ICMP_ECHO_REPLY / IP_OPTION_INFORMATION layout")
	}
	if unsafe.Sizeof(icmp6EchoReply{}) != 36 || unsafe.Offsetof(icmp6EchoReply{}.Status) != 28 || unsafe.Offsetof(icmp6EchoReply{}.RoundTripTime) != 32 {
		t.Fatal("ICMPV6_ECHO_REPLY layout")
	}
}

// Native smoke test, loopback only: no external traffic.
func TestNativeLoopbackEcho(t *testing.T) {
	for _, c := range []struct {
		host string
		mode IPMode
	}{{"127.0.0.1", ModeIPv4}, {"::1", ModeIPv6}} {
		for _, ttl := range []int{0, 1, 64} {
			r := Ping(context.Background(), c.host, time.Second, 32, ttl, c.mode)
			if !r.OK || r.TimedOut || r.RTTSource != NativeWindowsRTT {
				t.Fatalf("%s ttl=%d: %+v", c.host, ttl, r)
			}
		}
	}
}
