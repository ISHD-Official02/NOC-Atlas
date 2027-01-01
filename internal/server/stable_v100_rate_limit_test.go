package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStableV100RateLimitCannotBeBypassedWithUniquePaths(t *testing.T) {
	s := New(nil, nil, "", nil)
	h := s.rateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	blocked := 0
	for i := 0; i < 1000; i++ {
		r := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/notfound-%d", i), nil)
		r.RemoteAddr = "192.168.1.50:50000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code == http.StatusTooManyRequests {
			blocked++
		}
	}
	if blocked == 0 {
		t.Fatal("unique request paths bypassed the per-client rate limit")
	}
	s.rateMu.Lock()
	bucketCount := len(s.rate)
	s.rateMu.Unlock()
	if bucketCount != 2 {
		t.Fatalf("unique paths created unbounded rate buckets: got=%d want=2", bucketCount)
	}
}

func TestStableV100RateLimitWriteClassIsStricter(t *testing.T) {
	s := New(nil, nil, "", nil)
	h := s.rateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for i := 0; i < 120; i++ {
		r := httptest.NewRequest(http.MethodPost, "/api/latency/monitors/update", nil)
		r.RemoteAddr = "192.168.1.51:50000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusNoContent {
			t.Fatalf("write request %d blocked early: status=%d", i+1, w.Code)
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/api/latency/monitors/update", nil)
	r.RemoteAddr = "192.168.1.51:50000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("write class did not enforce limit: status=%d", w.Code)
	}
}

func TestStableV100RateBucketCardinalityIsBounded(t *testing.T) {
	s := New(nil, nil, "", nil)
	h := s.rateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for i := 1; i <= 700; i++ {
		r := httptest.NewRequest(http.MethodGet, "/api/app/info", nil)
		r.RemoteAddr = fmt.Sprintf("10.%d.%d.%d:50000", (i/65536)%256, (i/256)%256, i%256)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
	}
	s.rateMu.Lock()
	bucketCount := len(s.rate)
	s.rateMu.Unlock()
	if bucketCount > 512 {
		t.Fatalf("rate limiter map exceeded hard bound: %d", bucketCount)
	}
}
