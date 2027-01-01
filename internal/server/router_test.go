package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/core"
)

var tinyPNG = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R', 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00, 0x0a, 'I', 'D', 'A', 'T', 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00, 0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 'I', 'E', 'N', 'D', 0xae, 0x42, 0x60, 0x82}

func TestSanitizeScreenshotPart(t *testing.T) {
	cases := map[string]string{
		"Dashboard Light":            "dashboard_light",
		"../Latency Monitor!!":       "latency_monitor",
		"WinMTR/Azure:Milano target": "winmtr_azure_milano_target",
		"":                           "section",
	}
	for in, want := range cases {
		got := sanitizeScreenshotPart(in, "section")
		if got != want {
			t.Fatalf("sanitizeScreenshotPart(%q)=%q want %q", in, got, want)
		}
	}
}

func TestScreenshotSaveAcceptsPNGAndSanitizesFilename(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "tok", nil)
	payload := screenshotSaveReq{
		Section:   "../Dashboard Light",
		Target:    "Target / Milano",
		ImageData: "data:image/png;base64," + base64.StdEncoding.EncodeToString(tinyPNG),
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/screenshots/save", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.screenshotSave(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp screenshotSaveResp
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !strings.HasPrefix(resp.Filename, "dashboard_light_target_milano_") || !strings.HasSuffix(resp.Filename, ".png") {
		t.Fatalf("unexpected filename: %s", resp.Filename)
	}
	if resp.DownloadURL != "/api/screenshots/download?name="+resp.Filename {
		t.Fatalf("unexpected download URL: %s", resp.DownloadURL)
	}
	if _, err := os.Stat(filepath.Join(state.Paths().ExportDir, "screenshots", resp.Filename)); err != nil {
		t.Fatalf("expected screenshot file: %v", err)
	}
}

func TestScreenshotDownloadReturnsSavedPNGAsAttachment(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "tok", nil)
	name := "noc_dashboard_2026-09-12.png"
	if err := os.WriteFile(filepath.Join(s.screenshotsDir(), name), tinyPNG, 0644); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/screenshots/download?name="+name, nil)
	w := httptest.NewRecorder()
	s.screenshotDownload(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Disposition"); !strings.Contains(got, "attachment") || !strings.Contains(got, name) {
		t.Fatalf("unexpected content disposition: %q", got)
	}
	if got := w.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("content type=%q", got)
	}
	if !bytes.Equal(w.Body.Bytes(), tinyPNG) {
		t.Fatal("downloaded PNG differs from saved file")
	}
}

func TestScreenshotDownloadRejectsTraversal(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "tok", nil)
	for _, raw := range []string{"../secret.png", `..\\secret.png`, "not-a-png.txt", ""} {
		req := httptest.NewRequest(http.MethodGet, "/api/screenshots/download?name="+url.QueryEscape(raw), nil)
		w := httptest.NewRecorder()
		s.screenshotDownload(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("name=%q status=%d want %d", raw, w.Code, http.StatusBadRequest)
		}
	}
}

func TestScreenshotDownloadRouteRequiresAndAcceptsSession(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "bootstrap-only", nil)
	name := "noc_dashboard_session_test.png"
	if err := os.WriteFile(filepath.Join(s.screenshotsDir(), name), tinyPNG, 0644); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()

	unauthorized := httptest.NewRequest(http.MethodGet, "https://127.0.0.1/api/screenshots/download?name="+name, nil)
	unauthorized.RemoteAddr = "127.0.0.1:50000"
	unauthorizedW := httptest.NewRecorder()
	h.ServeHTTP(unauthorizedW, unauthorized)
	if unauthorizedW.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d want %d", unauthorizedW.Code, http.StatusUnauthorized)
	}

	s.sessions["screenshot-session"] = authSession{Role: "admin", ExpiresAt: time.Now().Add(time.Hour)}
	authorized := httptest.NewRequest(http.MethodGet, "https://127.0.0.1/api/screenshots/download?name="+name, nil)
	authorized.RemoteAddr = "127.0.0.1:50001"
	authorized.AddCookie(&http.Cookie{Name: "noc_session_secure", Value: "screenshot-session"})
	authorizedW := httptest.NewRecorder()
	h.ServeHTTP(authorizedW, authorized)
	if authorizedW.Code != http.StatusOK {
		t.Fatalf("authorized status=%d body=%s", authorizedW.Code, authorizedW.Body.String())
	}
	if !bytes.Equal(authorizedW.Body.Bytes(), tinyPNG) {
		t.Fatal("authenticated route changed PNG bytes")
	}
}

func TestScreenshotSaveDoesNotOverwriteSameSecond(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "tok", nil)
	payload := screenshotSaveReq{
		Section:   "WinMTR",
		Target:    "example.test",
		ImageData: "data:image/png;base64," + base64.StdEncoding.EncodeToString(tinyPNG),
	}
	body, _ := json.Marshal(payload)
	save := func() screenshotSaveResp {
		req := httptest.NewRequest(http.MethodPost, "/api/screenshots/save", bytes.NewReader(body))
		w := httptest.NewRecorder()
		s.screenshotSave(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		var resp screenshotSaveResp
		if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	a := save()
	b := save()
	if a.Filename == b.Filename {
		t.Fatalf("same-second screenshots collided: %s", a.Filename)
	}
	dir := filepath.Join(state.Paths().ExportDir, "screenshots")
	for _, name := range []string{a.Filename, b.Filename} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("missing screenshot %s: %v", name, err)
		}
	}
}

func TestScreenshotSaveRejectsNonPNG(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "tok", nil)
	payload := screenshotSaveReq{Section: "x", ImageData: base64.StdEncoding.EncodeToString([]byte("not-png"))}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/screenshots/save", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.screenshotSave(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestScreenshotListReturnsNewestFirstAndLimits(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "tok", nil)
	dir := s.screenshotsDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 55; i++ {
		name := filepath.Join(dir, "shot_"+time.Unix(int64(i), 0).Format("150405")+".png")
		if err := os.WriteFile(name, tinyPNG, 0644); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(name, base.Add(time.Duration(i)*time.Second), base.Add(time.Duration(i)*time.Second))
	}
	req := httptest.NewRequest(http.MethodGet, "/api/screenshots/list", nil)
	w := httptest.NewRecorder()
	s.screenshotList(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Items []struct {
			Filename string    `json:"filename"`
			Modified time.Time `json:"modified"`
		} `json:"items"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 50 {
		t.Fatalf("items=%d want 50", len(resp.Items))
	}
	for i := 1; i < len(resp.Items); i++ {
		if resp.Items[i-1].Modified.Before(resp.Items[i].Modified) {
			t.Fatalf("items not newest first at %d", i)
		}
	}
}

func TestTrackClientsEnforcesConfiguredBound(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	st := state.Settings()
	st.MaxLANClients = 1
	if err := state.UpdateSettings(st); err != nil {
		t.Fatal(err)
	}
	s := New(state, nil, "tok", nil)
	h := s.trackClients(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))

	r1 := httptest.NewRequest(http.MethodGet, "/", nil)
	r1.RemoteAddr = "192.168.1.10:50000"
	w1 := httptest.NewRecorder()
	h.ServeHTTP(w1, r1)
	if w1.Code != http.StatusNoContent {
		t.Fatalf("first client status=%d", w1.Code)
	}

	r2 := httptest.NewRequest(http.MethodGet, "/", nil)
	r2.RemoteAddr = "192.168.1.11:50001"
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	if w2.Code != http.StatusServiceUnavailable {
		t.Fatalf("second client status=%d want %d", w2.Code, http.StatusServiceUnavailable)
	}
}

func TestDetailedHealthIsAdminOnly(t *testing.T) {
	state := core.NewAppState(t.TempDir())
	s := New(state, nil, "admin-token", nil)

	s.sessionMu.Lock()
	s.sessions["admin-session"] = authSession{Role: "admin", ExpiresAt: time.Now().Add(time.Hour)}
	s.sessionMu.Unlock()
	adminReq := httptest.NewRequest(http.MethodGet, "/api/app/health-detailed", nil)
	adminReq.RemoteAddr = "127.0.0.1:50000"
	adminReq.AddCookie(&http.Cookie{Name: "noc_session", Value: "admin-session"})
	adminW := httptest.NewRecorder()
	s.Handler().ServeHTTP(adminW, adminReq)
	if adminW.Code != http.StatusOK {
		t.Fatalf("admin health status=%d body=%s", adminW.Code, adminW.Body.String())
	}

	s.sessionMu.Lock()
	s.sessions["readonly-session"] = authSession{Role: "readonly", ExpiresAt: time.Now().Add(time.Hour)}
	s.sessionMu.Unlock()
	readReq := httptest.NewRequest(http.MethodGet, "/api/app/health-detailed", nil)
	readReq.RemoteAddr = "127.0.0.1:50001"
	readReq.AddCookie(&http.Cookie{Name: "noc_session", Value: "readonly-session"})
	readW := httptest.NewRecorder()
	s.Handler().ServeHTTP(readW, readReq)
	if readW.Code != http.StatusForbidden {
		t.Fatalf("readonly health status=%d want %d body=%s", readW.Code, http.StatusForbidden, readW.Body.String())
	}
}
