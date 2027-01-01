package network

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func resetDNS(t *testing.T, fn func(context.Context, string) ([]net.IPAddr, error)) {
	t.Helper()
	old := lookupIPAddr
	lookupIPAddr = fn
	clear := func() {
		dnsCache.Lock()
		dnsCache.m = map[string]dnsCacheEntry{}
		dnsCache.Unlock()
	}
	clear()
	t.Cleanup(func() { lookupIPAddr = old; clear() })
}

func TestICMPStatusClassification(t *testing.T) {
	remote := []uint32{11002, 11003, 11004, 11005, 11009, 11012, 11014, 11015, 11016, 11040, 11041, 11042, 11043, 11044, 11045}
	local := []uint32{11001, 11006, 11007, 11008, 11011, 11017, 11018, 11050}
	for _, c := range remote {
		r := PingResult{}
		r.setReplyStatus(c, 7)
		if !r.RemoteError || r.OK || r.TimedOut || r.TTLExpired || r.RTT != 0 || r.MeasuredRTTMs() != -1 || r.Error == "" || r.StatusText == "ICMP STATUS" || strings.HasPrefix(r.StatusText, "ICMP ") {
			t.Fatalf("%d: %+v", c, r)
		}
	}
	for _, c := range local {
		r := PingResult{}
		r.setReplyStatus(c, 7)
		if r.RemoteError || r.OK || r.StatusText != "ICMP ERROR" {
			t.Fatalf("%d: %+v", c, r)
		}
	}
	// Time Exceeded identifies a hop: never an Echo Reply, never an error text.
	r := PingResult{}
	r.setReplyStatus(StatusTTLExpired, 12)
	if r.OK || !r.TTLExpired || r.RemoteError || r.RTTMs != 12 || r.Error != "" {
		t.Fatalf("ttl: %+v", r)
	}
}

func TestSendFailureSeparatesIPStatusFromWin32(t *testing.T) {
	r := PingResult{}
	r.setSendFailure(syscall.Errno(11010), "ICMP ERROR")
	if !r.TimedOut || r.StatusText != "TIMEOUT" || !strings.Contains(r.Error, "IP_REQ_TIMED_OUT") {
		t.Fatalf("timeout: %+v", r)
	}
	for _, c := range []uint32{11002, 11003, 11050, 87, 997, 1231, 0} {
		r := PingResult{}
		r.setSendFailure(syscall.Errno(c), "ICMPV6 ERROR")
		if r.TimedOut || r.OK || r.RemoteError || r.StatusText != "ICMPV6 ERROR" || r.Error == "" {
			t.Fatalf("%d: %+v", c, r)
		}
	}
}

func TestDNSCancellationIsNotCachedOrShared(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	resetDNS(t, func(ctx context.Context, _ string) ([]net.IPAddr, error) {
		calls.Add(1)
		select {
		case <-release:
			return []net.IPAddr{{IP: net.ParseIP("192.0.2.7")}}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	})
	first, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { _, _, err := ResolveTarget(first, "shared.test", ModeAuto); errc <- err }()
	for calls.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	second := make(chan net.IP, 1)
	go func() { ip, _, _ := ResolveTarget(context.Background(), "shared.test", ModeAuto); second <- ip }()
	cancel()
	if err := <-errc; !errors.Is(err, context.Canceled) {
		t.Fatalf("first: %v", err)
	}
	close(release)
	if ip := <-second; ip == nil || ip.String() != "192.0.2.7" {
		t.Fatalf("un chiamante annullato ha fatto fallire gli altri: %v", ip)
	}
	if ip, _, err := ResolveTarget(context.Background(), "shared.test", ModeAuto); err != nil || ip.String() != "192.0.2.7" || calls.Load() != 1 {
		t.Fatalf("cache: %v %v calls=%d", ip, err, calls.Load())
	}
}

func TestDNSSlowLookupServesNextProbe(t *testing.T) {
	resetDNS(t, func(context.Context, string) ([]net.IPAddr, error) {
		time.Sleep(60 * time.Millisecond)
		return []net.IPAddr{{IP: net.ParseIP("2001:db8::7")}, {IP: net.ParseIP("192.0.2.7")}}, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, _, err := ResolveTarget(ctx, "slow.test", ModeIPv6); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected own deadline, got %v", err)
	}
	time.Sleep(90 * time.Millisecond)
	ip, _, err := ResolveTarget(context.Background(), "slow.test", ModeIPv6)
	if err != nil || ip.String() != "2001:db8::7" {
		t.Fatalf("%v %v", ip, err)
	}
	if ip, _, err = ResolveTarget(context.Background(), "slow.test", ModeAuto); err != nil || ip.String() != "192.0.2.7" {
		t.Fatalf("auto must keep preferring IPv4: %v %v", ip, err)
	}
}

func TestDNSNegativeTTLDependsOnCause(t *testing.T) {
	resetDNS(t, func(_ context.Context, h string) ([]net.IPAddr, error) {
		return nil, &net.DNSError{Name: h, Err: "x", IsNotFound: h == "gone.test", IsTimeout: h != "gone.test"}
	})
	for h, want := range map[string]time.Duration{"gone.test": dnsNegativeTTL, "flaky.test": dnsTransientTTL} {
		_, _, _ = ResolveTarget(context.Background(), h, ModeAuto)
		dnsCache.Lock()
		left := time.Until(dnsCache.m[h+"|auto"].ExpiresAt)
		dnsCache.Unlock()
		if left <= want-2*time.Second || left > want {
			t.Fatalf("%s: ttl %s want %s", h, left, want)
		}
	}
}

func TestProbeCancelledDuringDNSIsNotDNSError(t *testing.T) {
	r := PingResult{}
	r.setResolveError(context.Canceled)
	if r.StatusText != "CANCELLED" {
		t.Fatalf("%+v", r)
	}
}
