package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"nocmaterialpro.local/suite/internal/core"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBulkScreenshotPathsAndValidation(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "tok", nil)
	valid := "20261101_160000_a1b2c3d4"
	path, ok := s.bulkScreenshotFolder(valid, "7d")
	if !ok || !strings.HasSuffix(filepath.ToSlash(path), "/exports/Screenshot_Automatici/"+valid+"/7d") {
		t.Fatalf("path %q ok=%t", path, ok)
	}
	for _, tc := range [][2]string{{"../../tmp", "7d"}, {valid, "../../tmp"}, {"abc", "30d"}, {valid, "wrong"}, {valid, "7d/../../"}, {valid + "/evil", "7d"}} {
		if _, ok := s.bulkScreenshotFolder(tc[0], tc[1]); ok {
			t.Errorf("accepted %q %q", tc[0], tc[1])
		}
	}
}
func TestBulkScreenshotSaveDownloadAndManualIsolation(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	monitor, err := state.AddMonitor(core.MonitorConfig{Name: "Test Milano", Host: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	defer state.StopMonitor(monitor.ID)
	s := New(state, nil, "tok", nil)
	session := "20261101_160000_a1b2c3d4"
	reqObj := screenshotSaveReq{Section: "Monitor", Target: "Test Milano", ImageData: base64.StdEncoding.EncodeToString(tinyPNG), BulkSession: session, BulkPeriod: "30d", MonitorID: monitor.ID}
	raw, _ := json.Marshal(reqObj)
	w := httptest.NewRecorder()
	s.screenshotSave(w, httptest.NewRequest(http.MethodPost, "/api/screenshots/save", bytes.NewReader(raw)))
	if w.Code != http.StatusOK {
		t.Fatalf("save status=%d: %s", w.Code, w.Body.String())
	}
	var resp screenshotSaveResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp.Filename, "test_milano_") || !strings.Contains(resp.Filename, "_30d_") {
		t.Fatalf("filename=%q", resp.Filename)
	}
	path := filepath.Join(state.Paths().ExportDir, "Screenshot_Automatici", session, "30d", resp.Filename)
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.screenshotsDir(), resp.Filename)); !os.IsNotExist(err) {
		t.Fatalf("bulk screenshot entered manual dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(state.Paths().ExportDir, "Screenshot_Automatici", session, "7d")); !os.IsNotExist(err) {
		t.Fatal("unexpected 7d directory")
	}
	down := httptest.NewRecorder()
	s.screenshotDownload(down, httptest.NewRequest(http.MethodGet, resp.DownloadURL, nil))
	if down.Code != http.StatusOK || !bytes.Equal(down.Body.Bytes(), tinyPNG) {
		t.Fatalf("download status=%d", down.Code)
	}
	// Existing manual route cannot reach the dedicated bulk directory.
	manual := httptest.NewRecorder()
	s.screenshotDownload(manual, httptest.NewRequest(http.MethodGet, "/api/screenshots/download?name="+url.QueryEscape(resp.Filename), nil))
	if manual.Code != http.StatusNotFound {
		t.Fatalf("manual endpoint accessed bulk PNG: %d", manual.Code)
	}
	for _, testURL := range []string{"/api/screenshots/download?name=x.png&session=../test&period=7d", "/api/screenshots/download?name=x.png&session=" + session + "&period=../30d"} {
		r := httptest.NewRecorder()
		s.screenshotDownload(r, httptest.NewRequest(http.MethodGet, testURL, nil))
		if r.Code != http.StatusBadRequest {
			t.Fatalf("URL %q status=%d", testURL, r.Code)
		}
	}
}
func TestBulkScreenshotRejectsInvalidMonitorAndPeriod(t *testing.T) {
	s := New(core.NewAppState(t.TempDir()), nil, "tok", nil)
	for _, tc := range []screenshotSaveReq{
		{BulkSession: "20261101_160000_a1b2c3d4", BulkPeriod: "7d", MonitorID: "unknown"},
		{BulkSession: "../../evil", BulkPeriod: "7d", MonitorID: "unknown"},
		{BulkSession: "20261101_160000_a1b2c3d4", BulkPeriod: "../../evil", MonitorID: "unknown"},
	} {
		tc.ImageData = base64.StdEncoding.EncodeToString(tinyPNG)
		body, _ := json.Marshal(tc)
		w := httptest.NewRecorder()
		s.screenshotSave(w, httptest.NewRequest(http.MethodPost, "/api/screenshots/save", bytes.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("unexpected status %d: %s", w.Code, w.Body.String())
		}
	}
}
