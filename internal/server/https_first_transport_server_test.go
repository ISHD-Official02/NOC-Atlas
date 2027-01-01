package server

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestHTTPSOnlyDashboardAccessExposesNoHTTPService(t *testing.T) {
	s := stableTestServer(t)
	s.URL = "https://127.0.0.1:55281/"
	s.LocalURL = s.URL
	s.LANURL = ""
	s.HTTPSURL = s.URL
	s.HTTPSLocalURL = s.URL

	w := httptest.NewRecorder()
	s.dashboardAccess(w, stableReq("GET", "/api/dashboard/access"))
	if w.Code != 200 {
		t.Fatalf("dashboard access status=%d body=%s", w.Code, w.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["transportMode"] != "https" || got["httpsEnabled"] != true || got["httpExternalEnabled"] != false || got["httpLoopbackServiceOnly"] != false {
		t.Fatalf("unexpected HTTPS-only status: %#v", got)
	}
	if got["port"] != "55281" || got["httpsPort"] != "55281" {
		t.Fatalf("HTTPS port mismatch: port=%v httpsPort=%v", got["port"], got["httpsPort"])
	}
	if got["localUrl"] != "https://127.0.0.1:55281/" {
		t.Fatalf("local URL=%v", got["localUrl"])
	}
}

func TestHTTPSOnlyDiagnosticsParsesPrimaryPort(t *testing.T) {
	s := stableTestServer(t)
	s.URL = "https://127.0.0.1:55281/"

	w := httptest.NewRecorder()
	s.diagnostics(w, stableReq("GET", "/api/app/diagnostics"))
	if w.Code != 200 {
		t.Fatalf("diagnostics status=%d body=%s", w.Code, w.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["port"] != "55281" || got["url"] != "https://127.0.0.1:55281/" {
		t.Fatalf("unexpected diagnostics: %#v", got)
	}
}
