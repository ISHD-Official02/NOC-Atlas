package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/core"
)

func TestSignalLiveAnalyticsServerClock(t *testing.T) {
	dir := t.TempDir()
	state := core.NewAppState(dir)
	// Load a persisted fixture without starting the scheduler. AddMonitor starts
	// ICMP immediately; an asynchronous sample made the empty-history assertion
	// timing-dependent (particularly on non-Windows, where ICMP is a stub).
	m := core.MonitorConfig{ID: "m_clock_fixture", Name: "clock fixture", Host: "192.0.2.1", IntervalMs: 30000}
	fixture, err := json.Marshal([]core.MonitorConfig{m})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "monitors.json"), fixture, 0600); err != nil {
		t.Fatal(err)
	}
	if err := state.Load(); err != nil {
		t.Fatal(err)
	}
	s := New(state, nil, "test", nil)
	before := time.Now()
	w := httptest.NewRecorder()
	s.latencyMonitorAnalytics(w, httptest.NewRequest(http.MethodGet, "/api/latency/monitor/analytics?id="+url.QueryEscape(m.ID)+"&period=1h", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var out struct {
		ServerTime time.Time            `json:"serverTime"`
		Snapshot   core.MonitorSnapshot `json:"snapshot"`
		History    []core.HistoryBucket `json:"history"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.ServerTime.Before(before) || out.ServerTime.After(time.Now()) || out.Snapshot.ID != m.ID || len(out.History) != 0 {
		t.Fatalf("unexpected clock/identity/history: %+v", out)
	}
}
