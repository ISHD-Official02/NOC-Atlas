package network

import (
	"context"
	"testing"
)

func TestResolveTargetLiteralIPv6HonorsMode(t *testing.T) {
	ctx := context.Background()
	ip, _, err := ResolveTarget(ctx, "2001:4860:4860::8888", ModeIPv6)
	if err != nil {
		t.Fatalf("expected IPv6 literal to resolve in IPv6 mode: %v", err)
	}
	if ip == nil || ip.To4() != nil || ip.To16() == nil {
		t.Fatalf("expected IPv6 address, got %v", ip)
	}
	if _, _, err := ResolveTarget(ctx, "2001:4860:4860::8888", ModeIPv4); err == nil {
		t.Fatalf("expected IPv4 mode to reject an IPv6 literal")
	}
}

func TestResolveTargetLiteralIPv4HonorsMode(t *testing.T) {
	ctx := context.Background()
	ip, _, err := ResolveTarget(ctx, "8.8.8.8", ModeIPv4)
	if err != nil {
		t.Fatalf("expected IPv4 literal to resolve in IPv4 mode: %v", err)
	}
	if ip == nil || ip.To4() == nil {
		t.Fatalf("expected IPv4 address, got %v", ip)
	}
	if _, _, err := ResolveTarget(ctx, "8.8.8.8", ModeIPv6); err == nil {
		t.Fatalf("expected IPv6 mode to reject an IPv4 literal")
	}
}

func TestIPCapabilitiesExposeIPv6Ping(t *testing.T) {
	caps := IPCapabilities()
	if caps["ipv4Ping"] != true {
		t.Fatalf("expected ipv4Ping capability true, got %#v", caps["ipv4Ping"])
	}
	if caps["ipv6Ping"] != true {
		t.Fatalf("expected ipv6Ping capability true, got %#v", caps["ipv6Ping"])
	}
	if caps["ipv6Traceroute"] != true {
		t.Fatalf("expected ipv6Traceroute capability true after WinMTR IPv6 enablement, got %#v", caps["ipv6Traceroute"])
	}
}
