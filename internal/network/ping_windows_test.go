//go:build windows

package network

import (
	"encoding/binary"
	"net"
	"testing"
)

func TestIPv6AddressExIPUsesPackedAddressWords(t *testing.T) {
	ip := net.ParseIP("2620:fe::9").To16()
	if ip == nil {
		t.Fatal("invalid test IPv6 address")
	}
	var addr ipv6AddressEx
	for i := 0; i < 8; i++ {
		addr.Addr[i] = binary.LittleEndian.Uint16(ip[i*2 : i*2+2])
	}
	got := ipv6AddressExIP(addr)
	if got == nil || got.String() != "2620:fe::9" {
		t.Fatalf("expected 2620:fe::9, got %v", got)
	}
}

func TestIPv6AddressExIPZeroIsNil(t *testing.T) {
	if got := ipv6AddressExIP(ipv6AddressEx{}); got != nil {
		t.Fatalf("expected nil for empty address, got %v", got)
	}
}
