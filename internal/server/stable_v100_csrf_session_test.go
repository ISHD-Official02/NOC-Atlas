package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func stableJSONRequest(t *testing.T, method, path string, body any) *http.Request {
	t.Helper()
	var b bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&b).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	r := httptest.NewRequest(method, path, &b)
	r.RemoteAddr = "127.0.0.1:50123"
	r.Host = "127.0.0.1:18082"
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

func TestStableV100BrowserMutationBoundaryExactOrigin(t *testing.T) {
	tests := []struct {
		name      string
		origin    string
		fetchSite string
		want      int
	}{
		{name: "same origin", origin: "http://127.0.0.1:18082", fetchSite: "same-origin", want: http.StatusOK},
		{name: "same host different port", origin: "http://127.0.0.1:9999", fetchSite: "same-site", want: http.StatusForbidden},
		{name: "cross site", origin: "https://evil.example", fetchSite: "cross-site", want: http.StatusForbidden},
		{name: "null origin", origin: "null", fetchSite: "same-origin", want: http.StatusForbidden},
		{name: "cross site metadata without origin", fetchSite: "cross-site", want: http.StatusForbidden},
		{name: "native client without browser metadata", want: http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := stableTestServer(t)
			cookie := stableBootstrapCookie(t, s)
			r := stableJSONRequest(t, http.MethodPost, "/api/groups/add", map[string]any{})
			r.AddCookie(cookie)
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			if tc.fetchSite != "" {
				r.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

func TestStableV100BrowserMutationBoundaryRejectsCrossOriginRefererFallback(t *testing.T) {
	s := stableTestServer(t)
	cookie := stableBootstrapCookie(t, s)
	r := stableJSONRequest(t, http.MethodPost, "/api/groups/add", map[string]any{})
	r.AddCookie(cookie)
	r.Header.Set("Referer", "http://127.0.0.1:9999/attacker")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-origin Referer status=%d want=403 body=%s", w.Code, w.Body.String())
	}
}

func TestStableV100StrictAPIMethodPolicy(t *testing.T) {
	s := stableTestServer(t)
	for _, tc := range []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodPost, "/api/app/info", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/groups/add", http.StatusMethodNotAllowed},
		{http.MethodPut, "/api/settings", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/api/latency/stats", http.StatusMethodNotAllowed},
	} {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, stableReq(tc.method, tc.path))
		if w.Code != tc.want {
			t.Fatalf("%s %s status=%d want=%d body=%s", tc.method, tc.path, w.Code, tc.want, w.Body.String())
		}
		if w.Header().Get("Allow") == "" {
			t.Fatalf("%s %s missing Allow header", tc.method, tc.path)
		}
	}
}

func TestStableV100SecuritySettingsRotateAllSessions(t *testing.T) {
	s := stableTestServer(t)
	first := stableBootstrapCookie(t, s)

	// Create another live session to prove that the security update invalidates
	// every pre-existing browser session, not only the caller's cookie.
	secondW := httptest.NewRecorder()
	if _, err := s.issueSession(secondW, stableReq(http.MethodPost, "/api/auth/login"), "admin"); err != nil {
		t.Fatal(err)
	}
	secondCookies := secondW.Result().Cookies()
	if len(secondCookies) != 1 {
		t.Fatalf("unexpected second session cookies: %#v", secondCookies)
	}
	second := secondCookies[0]

	st := s.State.SanitizedSettings()
	st.DashboardSessionTimeoutMin++
	r := stableJSONRequest(t, http.MethodPost, "/api/settings", st)
	r.AddCookie(first)
	r.Header.Set("Origin", "http://127.0.0.1:18082")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("settings update status=%d body=%s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-NOC-Session-Rotated") != "1" {
		t.Fatalf("security settings update did not report session rotation: %#v", w.Header())
	}
	rotated := w.Result().Cookies()
	if len(rotated) != 1 || rotated[0].Name != "noc_session" || rotated[0].Value == "" || rotated[0].Value == first.Value {
		t.Fatalf("unexpected rotated session cookie: %#v", rotated)
	}

	for name, old := range map[string]*http.Cookie{"caller": first, "other": second} {
		q := stableReq(http.MethodGet, "/api/app/info")
		q.AddCookie(old)
		qw := httptest.NewRecorder()
		s.Handler().ServeHTTP(qw, q)
		if qw.Code != http.StatusUnauthorized {
			t.Fatalf("old %s session remained valid: status=%d body=%s", name, qw.Code, qw.Body.String())
		}
	}

	q := stableReq(http.MethodGet, "/api/app/info")
	q.AddCookie(rotated[0])
	qw := httptest.NewRecorder()
	s.Handler().ServeHTTP(qw, q)
	if qw.Code != http.StatusOK {
		t.Fatalf("rotated current session invalid: status=%d body=%s", qw.Code, qw.Body.String())
	}
}

func TestStableV100NonSecuritySettingsDoNotRotateSession(t *testing.T) {
	s := stableTestServer(t)
	cookie := stableBootstrapCookie(t, s)
	st := s.State.SanitizedSettings()
	if st.Language == "en" {
		st.Language = "it"
	} else {
		st.Language = "en"
	}
	r := stableJSONRequest(t, http.MethodPost, "/api/settings", st)
	r.AddCookie(cookie)
	r.Header.Set("Origin", "http://127.0.0.1:18082")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("settings update status=%d body=%s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-NOC-Session-Rotated") != "" {
		t.Fatal("non-security settings unexpectedly rotated session")
	}
	q := stableReq(http.MethodGet, "/api/app/info")
	q.AddCookie(cookie)
	qw := httptest.NewRecorder()
	s.Handler().ServeHTTP(qw, q)
	if qw.Code != http.StatusOK {
		t.Fatalf("non-security settings invalidated session: status=%d body=%s", qw.Code, qw.Body.String())
	}
}

func TestStableV100PasswordChangeRevokesPriorSessionsAndRotatesCaller(t *testing.T) {
	s := stableTestServer(t)
	old := stableBootstrapCookie(t, s)
	st := s.State.SanitizedSettings()
	st.DashboardAdminPassword = "New-Admin-Password-2026!"
	r := stableJSONRequest(t, http.MethodPost, "/api/settings", st)
	r.AddCookie(old)
	r.Header.Set("Origin", "http://127.0.0.1:18082")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("password update status=%d body=%s", w.Code, w.Body.String())
	}
	rotated := w.Result().Cookies()
	if len(rotated) != 1 || rotated[0].Value == "" || rotated[0].Value == old.Value {
		t.Fatalf("password change did not rotate caller session: %#v", rotated)
	}
	q := stableReq(http.MethodGet, "/api/app/info")
	q.AddCookie(old)
	qw := httptest.NewRecorder()
	s.Handler().ServeHTTP(qw, q)
	if qw.Code != http.StatusUnauthorized {
		t.Fatalf("pre-password-change session remained valid: status=%d", qw.Code)
	}

	login := stableJSONRequest(t, http.MethodPost, "/api/auth/login", loginReq{Role: "admin", Password: "New-Admin-Password-2026!"})
	login.Header.Set("Origin", "http://127.0.0.1:18082")
	login.Header.Set("Sec-Fetch-Site", "same-origin")
	lw := httptest.NewRecorder()
	s.Handler().ServeHTTP(lw, login)
	if lw.Code != http.StatusOK {
		t.Fatalf("new admin password login failed: status=%d body=%s", lw.Code, lw.Body.String())
	}
}

func TestStableV100TailscaleServeHTTPSProxyOriginAndSecureCookie(t *testing.T) {
	s := stableTestServer(t)
	s.AccessMode = "remote"

	bootstrap := stableReq(http.MethodPost, "/api/auth/bootstrap")
	bootstrap.Host = "pc-1.example-tailnet.ts.net"
	bootstrap.Header.Set("X-NOC-Token", "stable-secret-token")
	bootstrap.Header.Set("X-Forwarded-Proto", "https")
	bootstrap.Header.Set("X-Forwarded-Host", "pc-1.example-tailnet.ts.net")
	bootstrap.Header.Set("X-Forwarded-For", "100.101.102.103")
	bw := httptest.NewRecorder()
	s.Handler().ServeHTTP(bw, bootstrap)
	if bw.Code != http.StatusOK {
		t.Fatalf("tailscale bootstrap status=%d body=%s", bw.Code, bw.Body.String())
	}
	cookies := bw.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "noc_session_secure" || !cookies[0].Secure || !cookies[0].HttpOnly {
		t.Fatalf("unexpected tailscale HTTPS cookie: %#v", cookies)
	}

	r := stableJSONRequest(t, http.MethodPost, "/api/groups/add", map[string]any{})
	r.Host = "pc-1.example-tailnet.ts.net"
	r.AddCookie(cookies[0])
	r.Header.Set("Origin", "https://pc-1.example-tailnet.ts.net")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("X-Forwarded-Host", "pc-1.example-tailnet.ts.net")
	r.Header.Set("X-Forwarded-For", "100.101.102.103")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("tailscale proxied same-origin mutation status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestStableV100ForwardedHTTPSHeadersIgnoredFromLANClient(t *testing.T) {
	s := stableTestServer(t)
	s.AccessMode = "remote"

	cookieW := httptest.NewRecorder()
	direct := stableReq(http.MethodPost, "/api/auth/login")
	direct.RemoteAddr = "192.168.1.50:50000"
	if _, err := s.issueSession(cookieW, direct, "admin"); err != nil {
		t.Fatal(err)
	}
	cookies := cookieW.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "noc_session" || cookies[0].Secure {
		t.Fatalf("unexpected direct HTTP cookie: %#v", cookies)
	}

	r := stableJSONRequest(t, http.MethodPost, "/api/groups/add", map[string]any{})
	r.RemoteAddr = "192.168.1.50:50000"
	r.Host = "192.168.1.10:55280"
	r.AddCookie(cookies[0])
	r.Header.Set("Origin", "https://attacker-tailnet.ts.net")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("X-Forwarded-Host", "attacker-tailnet.ts.net")
	r.Header.Set("X-Forwarded-For", "127.0.0.1")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("LAN spoofed forwarded HTTPS unexpectedly accepted: status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestStableV100LocalModeRejectsRemoteLoopbackProxyClient(t *testing.T) {
	s := stableTestServer(t)
	r := stableReq(http.MethodGet, "/api/health")
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("X-Forwarded-Host", "pc-1.example-tailnet.ts.net")
	r.Header.Set("X-Forwarded-For", "100.101.102.103")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("local mode accepted remote reverse-proxy client: status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestStableV100HTTPAndHTTPSSessionsRemainSeparated(t *testing.T) {
	s := stableTestServer(t)
	s.AccessMode = "remote"

	httpW := httptest.NewRecorder()
	httpReq := stableReq(http.MethodPost, "/api/auth/login")
	if _, err := s.issueSession(httpW, httpReq, "admin"); err != nil {
		t.Fatal(err)
	}
	httpCookie := httpW.Result().Cookies()[0]

	httpsW := httptest.NewRecorder()
	httpsReq := stableReq(http.MethodPost, "/api/auth/login")
	httpsReq.Header.Set("X-Forwarded-Proto", "https")
	httpsReq.Header.Set("X-Forwarded-Host", "pc-1.example-tailnet.ts.net")
	httpsReq.Header.Set("X-Forwarded-For", "100.101.102.103")
	if _, err := s.issueSession(httpsW, httpsReq, "admin"); err != nil {
		t.Fatal(err)
	}
	httpsCookie := httpsW.Result().Cookies()[0]

	if httpCookie.Name != "noc_session" || httpCookie.Secure {
		t.Fatalf("HTTP session cookie changed unexpectedly: %#v", httpCookie)
	}
	if httpsCookie.Name != "noc_session_secure" || !httpsCookie.Secure {
		t.Fatalf("HTTPS session cookie not separated/secure: %#v", httpsCookie)
	}
}
