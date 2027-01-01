package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"nocmaterialpro.local/suite/internal/core"
	"testing"
)

func TestLatencyDeleteBatchAcceptsMoreThan1000AndReportsFailures(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	monitor, err := state.AddMonitor(core.MonitorConfig{Name: "sample", Host: "127.0.0.1", Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	state.StopMonitor(monitor.ID)
	srv := New(state, nil, "test-token", nil)
	ids := make([]string, 0, 1002)
	ids = append(ids, monitor.ID)
	for i := 0; i < 1000; i++ {
		ids = append(ids, fmt.Sprintf("unknown-%04d", i))
	}
	ids = append(ids, monitor.ID)
	raw, _ := json.Marshal(deleteMonitorsBatchReq{IDs: ids})
	w := httptest.NewRecorder()
	srv.latencyDeleteBatch(w, httptest.NewRequest(http.MethodPost, "/api/latency/monitors/delete-batch", bytes.NewReader(raw)))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var got deleteMonitorsBatchResp
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.OK || got.Deleted != 1 || len(got.DeletedIDs) != 1 || got.DeletedIDs[0] != monitor.ID || len(got.Failed) != 1000 {
		t.Fatalf("wrong response: OK=%t removed=%d removedIDs=%v failed=%d", got.OK, got.Deleted, got.DeletedIDs, len(got.Failed))
	}
	if state.MonitorSnapshot(monitor.ID).ID != "" {
		t.Fatal("monitor still exists")
	}
}
func TestLatencyDeleteBatchRejectsAbove5000WithoutDeletion(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	monitor, err := state.AddMonitor(core.MonitorConfig{Name: "sample", Host: "127.0.0.1", Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	state.StopMonitor(monitor.ID)
	srv := New(state, nil, "test-token", nil)
	ids := make([]string, 5001)
	for i := range ids {
		ids[i] = fmt.Sprintf("id-%d", i)
	}
	ids[0] = monitor.ID
	raw, _ := json.Marshal(deleteMonitorsBatchReq{IDs: ids})
	w := httptest.NewRecorder()
	srv.latencyDeleteBatch(w, httptest.NewRequest(http.MethodPost, "/api/latency/monitors/delete-batch", bytes.NewReader(raw)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d: %s", w.Code, w.Body.String())
	}
	if state.MonitorSnapshot(monitor.ID).ID == "" {
		t.Fatal("rejected request deleted monitor")
	}
}
