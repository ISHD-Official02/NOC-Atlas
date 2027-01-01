package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"nocmaterialpro.local/suite/internal/core"
)

func rSrv(t *testing.T) *Server {
	st := core.NewAppState(t.TempDir())
	s := st.Settings()
	s.DashboardAccessMode, s.DashboardAdminPassword = "lan", "correct-horse-battery"
	if err := st.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	return New(st, fstest.MapFS{"index.html": {Data: []byte("ok")}}, "tok", nil)
}
func rReq(h http.Handler, method, path, ip, body string, c *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "https://192.168.1.10:55281"+path, strings.NewReader(body))
	r.RemoteAddr = ip
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAudit14ParallelLoginCannotBypassLockout(t *testing.T) {
	h := rSrv(t).Handler()
	var wg sync.WaitGroup
	var verified atomic.Int32
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if w := rReq(h, "POST", "/api/auth/login", "192.168.1.50:1000", fmt.Sprintf(`{"role":"admin","password":"guess%d"}`, i), nil); w.Code == 401 {
				verified.Add(1)
			}
		}(i)
	}
	wg.Wait()
	if n := verified.Load(); n > 5 {
		t.Fatalf("%d password verificate prima del blocco; limite previsto 5", n)
	}
}

func TestAudit15LoopbackNotLockedOutByLANClients(t *testing.T) {
	h := rSrv(t).Handler()
	for i := 0; i < 12; i++ { // unauthenticated LAN hosts
		rReq(h, "GET", "/api/health", fmt.Sprintf("192.168.1.%d:1000", 100+i), "", nil)
	}
	if w := rReq(h, "GET", "/api/health", "127.0.0.1:1000", "", nil); w.Code != 200 {
		t.Fatalf("PC locale escluso dalla dashboard da 12 client LAN non autenticati: HTTP %d", w.Code)
	}
}

func TestAudit16SettingsIgnoreClientHash(t *testing.T) {
	s := rSrv(t)
	h := s.Handler()
	w := rReq(h, "POST", "/api/auth/login", "127.0.0.1:1", `{"role":"admin","password":"correct-horse-battery"}`, nil)
	before := s.State.Settings().DashboardAdminPasswordHash
	rReq(h, "POST", "/api/settings", "127.0.0.1:1", `{"dashboardAccessMode":"lan","dashboardAdminPasswordSalt":"x","dashboardAdminPasswordHash":"abc"}`, w.Result().Cookies()[0])
	if s.State.Settings().DashboardAdminPasswordHash != before {
		t.Fatal("hash password sostituito con un valore arbitrario inviato dal client (mass assignment)")
	}
}
