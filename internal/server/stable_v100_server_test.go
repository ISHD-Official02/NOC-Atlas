package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"nocmaterialpro.local/suite/internal/core"
)

func stableTestServer(t *testing.T) *Server {
	t.Helper()
	state := core.NewAppState(t.TempDir())
	web := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!doctype html><title>NOC Atlas</title>")}}
	var webFS fs.FS = web
	s := New(state, webFS, "stable-secret-token", func() {})
	s.AccessMode = "local"
	s.BindIP = "127.0.0.1"
	s.LocalURL = "http://127.0.0.1:18082/"
	s.URL = s.LocalURL
	return s
}

func stableReq(method, path string) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.RemoteAddr = "127.0.0.1:50123"
	return r
}

func stableBootstrapCookie(t *testing.T, s *Server) *http.Cookie {
	t.Helper()
	r := stableReq(http.MethodPost, "/api/auth/bootstrap")
	r.Header.Set("X-NOC-Token", "stable-secret-token")
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", rr.Code, rr.Body.String())
	}
	cookies := rr.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "noc_session" {
		t.Fatalf("unexpected bootstrap cookies: %#v", cookies)
	}
	return cookies[0]
}

func TestStableV100PublicHealthIsMinimal(t *testing.T) {
	s := stableTestServer(t)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, stableReq(http.MethodGet, "/api/health"))
	if rr.Code != http.StatusOK {
		t.Fatalf("health status=%d body=%s", rr.Code, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"paths", "storage", "dataDir", "history", "monitors", "security"} {
		if _, ok := body[forbidden]; ok {
			t.Fatalf("public health leaked %q: %v", forbidden, body)
		}
	}
	if body["version"] != core.Version {
		t.Fatalf("health version=%v want=%s", body["version"], core.Version)
	}
}

func TestStableV100ProtectedAPIRejectsMissingToken(t *testing.T) {
	s := stableTestServer(t)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, stableReq(http.MethodGet, "/api/app/info"))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("protected API without token status=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestStableV100AdminTokenAndBranding(t *testing.T) {
	s := stableTestServer(t)
	cookie := stableBootstrapCookie(t, s)
	r := stableReq(http.MethodGet, "/api/app/info")
	r.AddCookie(cookie)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != http.StatusOK {
		t.Fatalf("app info status=%d body=%s", rr.Code, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["name"] != "NOC Atlas" || body["version"] != core.Version {
		t.Fatalf("stable branding/version mismatch: %v", body)
	}
	csp := rr.Header().Get("Content-Security-Policy")
	if csp == "" || rr.Header().Get("X-Content-Type-Options") != "nosniff" || rr.Header().Get("Cross-Origin-Opener-Policy") != "same-origin" || rr.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" {
		t.Fatalf("security headers missing: %#v", rr.Header())
	}
	for _, required := range []string{"connect-src 'self'", "form-action 'self'", "frame-src 'none'", "object-src 'none'"} {
		if !strings.Contains(csp, required) {
			t.Fatalf("CSP missing %q: %s", required, csp)
		}
	}
}

func TestStableV100SensitivePublicHandlersHaveMethodGuards(t *testing.T) {
	s := stableTestServer(t)
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/health"},
		{http.MethodGet, "/api/auth/logout"},
		{http.MethodPost, "/api/auth/me"},
	} {
		rr := httptest.NewRecorder()
		s.Handler().ServeHTTP(rr, stableReq(tc.method, tc.path))
		if rr.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s status=%d want=405 body=%s", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}
}

func TestStableV100QueryTokenRejectedOnNormalAPI(t *testing.T) {
	s := stableTestServer(t)
	r := stableReq(http.MethodGet, "/api/app/info?token=stable-secret-token")
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("normal API accepted query token: status=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestStableV100QueryTokenRejectedOnDownloadEndpointsToo(t *testing.T) {
	s := stableTestServer(t)
	r := stableReq(http.MethodGet, "/api/latency/export/csv?token=stable-secret-token")
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("download endpoint accepted query token: status=%d body=%s", rr.Code, rr.Body.String())
	}

	cookie := stableBootstrapCookie(t, s)
	r = stableReq(http.MethodGet, "/api/latency/export/csv")
	r.AddCookie(cookie)
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != http.StatusOK {
		t.Fatalf("session-authenticated download status=%d body=%s", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); ct == "" || ct[:min(len(ct), 8)] != "text/csv" {
		t.Fatalf("unexpected download content type: %q", ct)
	}
}

func TestStableV100BootstrapExchangesBearerForHttpOnlySession(t *testing.T) {
	s := stableTestServer(t)
	bad := stableReq(http.MethodPost, "/api/auth/bootstrap")
	bad.Header.Set("X-NOC-Token", "wrong")
	badW := httptest.NewRecorder()
	s.Handler().ServeHTTP(badW, bad)
	if badW.Code != http.StatusUnauthorized {
		t.Fatalf("invalid bootstrap token status=%d", badW.Code)
	}

	r := stableReq(http.MethodPost, "/api/auth/bootstrap")
	r.Header.Set("X-NOC-Token", "stable-secret-token")
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	if rr.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", rr.Code, rr.Body.String())
	}
	cookies := rr.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "noc_session" || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].MaxAge <= 0 {
		t.Fatalf("unexpected bootstrap cookie: %#v", cookies)
	}

	apiReq := stableReq(http.MethodGet, "/api/app/info")
	apiReq.AddCookie(cookies[0])
	apiW := httptest.NewRecorder()
	s.Handler().ServeHTTP(apiW, apiReq)
	if apiW.Code != http.StatusOK {
		t.Fatalf("HttpOnly bootstrap session did not authenticate API: status=%d body=%s", apiW.Code, apiW.Body.String())
	}

	replay := stableReq(http.MethodPost, "/api/auth/bootstrap")
	replay.Header.Set("X-NOC-Token", "stable-secret-token")
	replayW := httptest.NewRecorder()
	s.Handler().ServeHTTP(replayW, replay)
	if replayW.Code != http.StatusUnauthorized {
		t.Fatalf("bootstrap token was reusable: status=%d body=%s", replayW.Code, replayW.Body.String())
	}

	bearerAPI := stableReq(http.MethodGet, "/api/app/info")
	bearerAPI.Header.Set("X-NOC-Token", "stable-secret-token")
	bearerW := httptest.NewRecorder()
	s.Handler().ServeHTTP(bearerW, bearerAPI)
	if bearerW.Code != http.StatusUnauthorized {
		t.Fatalf("bootstrap secret authenticated a normal API: status=%d body=%s", bearerW.Code, bearerW.Body.String())
	}
}

func TestStableV100SessionMapIsBounded(t *testing.T) {
	s := stableTestServer(t)
	for i := 0; i < 320; i++ {
		r := stableReq(http.MethodPost, "/api/auth/bootstrap")
		w := httptest.NewRecorder()
		if _, err := s.issueSession(w, r, "admin"); err != nil {
			t.Fatal(err)
		}
	}
	s.sessionMu.Lock()
	count := len(s.sessions)
	s.sessionMu.Unlock()
	if count > 256 {
		t.Fatalf("session map exceeded bound: %d", count)
	}
}
