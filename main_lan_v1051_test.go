package main

import "testing"

func TestListenNetworkForBind(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1":    "tcp4",
		"0.0.0.0":      "tcp4",
		"192.168.1.10": "tcp4",
		"::1":          "tcp6",
		"[::]":         "tcp6",
	}
	for bind, want := range cases {
		if got := listenNetworkForBind(bind); got != want {
			t.Fatalf("bind %s: got %s want %s", bind, got, want)
		}
	}
}
