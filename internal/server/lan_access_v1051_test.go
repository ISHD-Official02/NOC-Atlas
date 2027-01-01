package server

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrivateDashboardIPAllowsExpectedLANRanges(t *testing.T) {
	cases := []string{"127.0.0.1", "192.168.178.40", "10.0.0.5", "172.16.1.8", "100.115.117.111", "fc00::1", "fe80::1"}
	for _, c := range cases {
		if !isPrivateDashboardIP(net.ParseIP(c)) {
			t.Fatalf("expected %s to be allowed as local/private LAN/VPN", c)
		}
	}
}

func TestPrivateDashboardIPRejectsPublicIPv4(t *testing.T) {
	if isPrivateDashboardIP(net.ParseIP("8.8.8.8")) {
		t.Fatalf("public IPv4 must not be allowed as private dashboard client")
	}
}

func TestStableV100ConnectAllowsPrivateLANClient(t *testing.T) {
	s := stableTestServer(t)
	s.AccessMode = "lan"
	r := httptest.NewRequest(http.MethodGet, "/connect", nil)
	r.RemoteAddr = "192.168.178.55:50123"
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != http.StatusOK {
		t.Fatalf("private LAN /connect status=%d want=200 body=%s", rr.Code, rr.Body.String())
	}
	if rr.Header().Get("X-NOC-LAN-Diagnostic") != "connect" {
		t.Fatalf("private LAN /connect missing diagnostic header: %#v", rr.Header())
	}
}

func TestStableV100ConnectRejectsPublicClient(t *testing.T) {
	s := stableTestServer(t)
	s.AccessMode = "lan"
	r := httptest.NewRequest(http.MethodGet, "/connect", nil)
	r.RemoteAddr = "8.8.8.8:50123"
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("public /connect status=%d want=403 body=%s", rr.Code, rr.Body.String())
	}
	if rr.Header().Get("X-NOC-LAN-Diagnostic") != "" {
		t.Fatalf("blocked public /connect must not receive diagnostic header: %#v", rr.Header())
	}
}
