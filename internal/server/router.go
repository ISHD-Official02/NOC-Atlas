package server

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"nocmaterialpro.local/suite/internal/core"
)

type Server struct {
	screenshotMu   sync.Mutex
	State          *core.AppState
	Web            fs.FS
	Shutdown       func()
	Token          string
	URL            string
	LocalURL       string
	LANURL         string
	HTTPSURL       string
	HTTPSLocalURL  string
	HTTPSLANURL    string
	BindIP         string
	AccessMode     string
	rateMu         sync.Mutex
	rate           map[string]*rateBucket
	loginMu        sync.Mutex
	login          map[string]*loginBucket
	loginVerifyMu  sync.Mutex
	sessionMu      sync.Mutex
	sessions       map[string]authSession
	bootstrapMu    sync.Mutex
	bootstrapUsed  bool
	clientMu       sync.Mutex
	clients        map[string]clientState
	activeRequests int
	peakClients    int
	lastCleanup    time.Time
}

type rateBucket struct {
	windowStart time.Time
	count       int
}

type loginBucket struct {
	WindowStart  time.Time
	Failures     int
	BlockedUntil time.Time
}

type authSession struct {
	Role      string
	ExpiresAt time.Time
}

type clientState struct {
	LastSeen  time.Time
	UserAgent string
	Requests  uint64
}

type loginReq struct {
	Role     string `json:"role"`
	Password string `json:"password"`
}

type apiError struct {
	Error string `json:"error"`
}

type apiOK struct {
	OK bool `json:"ok"`
}

func New(state *core.AppState, web fs.FS, token string, shutdown func()) *Server {
	return &Server{State: state, Web: web, Token: token, Shutdown: shutdown, rate: map[string]*rateBucket{}, login: map[string]*loginBucket{}, sessions: map[string]authSession{}, clients: map[string]clientState{}, lastCleanup: time.Now()}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/auth/bootstrap", s.authBootstrap)
	mux.HandleFunc("/api/auth/login", s.authLogin)
	mux.HandleFunc("/api/auth/logout", s.authLogout)
	mux.HandleFunc("/api/auth/me", s.authMe)
	mux.HandleFunc("/api/dashboard/access", s.withToken(s.dashboardAccess))
	mux.HandleFunc("/api/app/info", s.withToken(s.appInfo))
	mux.HandleFunc("/api/app/status", s.withToken(s.appStatus))
	mux.HandleFunc("/api/app/diagnostics", s.withToken(s.diagnostics))
	mux.HandleFunc("/api/app/health-detailed", s.withToken(s.applicationHealth))
	mux.HandleFunc("/api/performance/diagnostics", s.withToken(s.performanceDiagnostics))
	mux.HandleFunc("/api/engine/stats", s.withToken(s.engineStats))

	mux.HandleFunc("/api/operations/summary", s.withToken(s.operationsSummary))
	mux.HandleFunc("/api/operations/coverage", s.withToken(s.operationsCoverage))
	mux.HandleFunc("/api/operations/scheduler", s.withToken(s.operationsScheduler))
	mux.HandleFunc("/api/operations/groups", s.withToken(s.operationsGroups))
	mux.HandleFunc("/api/operations/targets", s.withToken(s.operationsTargets))
	mux.HandleFunc("/api/operations/report", s.withToken(s.operationsReport))
	mux.HandleFunc("/api/targets/suspension/state", s.withToken(s.targetsSuspensionState))
	mux.HandleFunc("/api/targets/suspension/suspend-all", s.withToken(s.targetsSuspensionSuspendAll))
	mux.HandleFunc("/api/targets/suspension/resume", s.withToken(s.targetsSuspensionResume))
	mux.HandleFunc("/api/targets/inventory", s.withToken(s.targetsInventory))
	mux.HandleFunc("/api/targets/inventory/export/csv", s.withToken(s.targetsInventoryExportCSV))
	mux.HandleFunc("/api/targets/inventory/export/md", s.withToken(s.targetsInventoryExportMD))
	mux.HandleFunc("/api/reliability/summary", s.withToken(s.reliabilitySummary))
	mux.HandleFunc("/api/reliability/target", s.withToken(s.reliabilityTarget))
	mux.HandleFunc("/api/reliability/report", s.withToken(s.reliabilityReport))
	mux.HandleFunc("/api/reliability/export/csv", s.withToken(s.reliabilityExportCSV))
	mux.HandleFunc("/api/reliability/external-ping", s.withToken(s.reliabilityExternalPing))
	mux.HandleFunc("/api/reliability/external-trace", s.withToken(s.reliabilityExternalTrace))
	mux.HandleFunc("/api/screenshots/save", s.withToken(s.screenshotSave))
	mux.HandleFunc("/api/screenshots/list", s.withToken(s.screenshotList))
	mux.HandleFunc("/api/screenshots/download", s.withToken(s.screenshotDownload))
	mux.HandleFunc("/api/app/shutdown", s.withToken(s.shutdown))
	mux.HandleFunc("/api/settings", s.withToken(s.settings))
	mux.HandleFunc("/api/i18n/", s.withToken(s.i18n))
	mux.HandleFunc("/api/network/resolve", s.withToken(s.networkResolve))
	mux.HandleFunc("/api/network/ipcapabilities", s.withToken(s.networkIPCapabilities))

	mux.HandleFunc("/api/status/summary", s.withToken(s.statusSummary))
	mux.HandleFunc("/api/status/worst-destinations", s.withToken(s.statusWorstDestinations))
	mux.HandleFunc("/api/status/recent-incidents", s.withToken(s.statusRecentIncidents))
	mux.HandleFunc("/api/incidents", s.withToken(s.incidents))
	mux.HandleFunc("/api/incidents/open", s.withToken(s.incidentsOpen))
	mux.HandleFunc("/api/incidents/resolved", s.withToken(s.incidentsResolved))
	mux.HandleFunc("/api/incidents/export", s.withToken(s.incidentsExport))
	mux.HandleFunc("/api/incidents/acknowledge", s.withToken(s.incidentsAcknowledge))
	mux.HandleFunc("/api/incidents/by-monitor", s.withToken(s.incidentsByMonitor))
	mux.HandleFunc("/api/groups", s.withToken(s.groups))
	mux.HandleFunc("/api/groups/add", s.withToken(s.groupNoop))
	mux.HandleFunc("/api/groups/update", s.withToken(s.groupNoop))
	mux.HandleFunc("/api/groups/delete", s.withToken(s.groupNoop))
	mux.HandleFunc("/api/groups/pause", s.withToken(s.latencyGroupPause))
	mux.HandleFunc("/api/groups/resume", s.withToken(s.latencyGroupResume))

	mux.HandleFunc("/api/latency/summary", s.withToken(s.latencySummary))
	mux.HandleFunc("/api/latency/changes", s.withToken(s.latencyChanges))
	mux.HandleFunc("/api/latency/monitors/light", s.withToken(s.latencyMonitorsLight))
	mux.HandleFunc("/api/latency/monitors", s.withToken(s.latencyMonitors))
	mux.HandleFunc("/api/latency/monitors/add", s.withToken(s.latencyAdd))
	mux.HandleFunc("/api/latency/monitors/update", s.withToken(s.latencyUpdate))
	mux.HandleFunc("/api/latency/monitors/delete", s.withToken(s.latencyDelete))
	mux.HandleFunc("/api/latency/monitors/delete-batch", s.withToken(s.latencyDeleteBatch))
	mux.HandleFunc("/api/latency/monitors/duplicate", s.withToken(s.latencyDuplicate))
	mux.HandleFunc("/api/latency/monitors/import", s.withToken(s.latencyImport))
	mux.HandleFunc("/api/latency/monitor/reset", s.withToken(s.latencyMonitorReset))
	mux.HandleFunc("/api/latency/monitors/reset", s.withToken(s.latencyMonitorReset))
	mux.HandleFunc("/api/latency/group/action", s.withToken(s.latencyGroupAction))
	mux.HandleFunc("/api/latency/groups/pause", s.withToken(s.latencyGroupPause))
	mux.HandleFunc("/api/latency/groups/resume", s.withToken(s.latencyGroupResume))
	mux.HandleFunc("/api/latency/start", s.withToken(s.latencyStart))
	mux.HandleFunc("/api/latency/stop", s.withToken(s.latencyStop))
	mux.HandleFunc("/api/latency/monitor/start", s.withToken(s.latencyMonitorStart))
	mux.HandleFunc("/api/latency/monitor/stop", s.withToken(s.latencyMonitorStop))
	mux.HandleFunc("/api/latency/stats", s.withToken(s.latencyStats))
	mux.HandleFunc("/api/latency/events", s.withToken(s.latencyEvents))
	mux.HandleFunc("/api/latency/history", s.withToken(s.latencyHistory))
	mux.HandleFunc("/api/latency/monitor/analytics", s.withToken(s.latencyMonitorAnalytics))
	mux.HandleFunc("/api/latency/monitor/events", s.withToken(s.latencyMonitorEvents))
	mux.HandleFunc("/api/latency/monitor/health", s.withToken(s.latencyMonitorHealth))
	mux.HandleFunc("/api/latency/monitor/status", s.withToken(s.latencyMonitorStatus))
	mux.HandleFunc("/api/latency/monitor/overview", s.withToken(s.latencyMonitorOverview))
	mux.HandleFunc("/api/latency/monitor/details", s.withToken(s.latencyMonitorDetails))
	mux.HandleFunc("/api/latency/monitor/timeline", s.withToken(s.latencyMonitorTimeline))
	mux.HandleFunc("/api/latency/monitor/last-error", s.withToken(s.latencyMonitorLastError))
	mux.HandleFunc("/api/latency/monitor/uptime", s.withToken(s.latencyMonitorUptime))
	mux.HandleFunc("/api/latency/history/export/csv", s.withToken(s.latencyHistoryExportCSV))
	mux.HandleFunc("/api/latency/history/export/json", s.withToken(s.latencyHistoryExportJSON))
	mux.HandleFunc("/api/latency/history/status", s.withToken(s.latencyHistoryStatus))
	mux.HandleFunc("/api/latency/view-state", s.withToken(s.latencyViewState))
	mux.HandleFunc("/api/latency/history/retention", s.withToken(s.latencyHistoryRetention))
	mux.HandleFunc("/api/latency/history/compact", s.withToken(s.latencyHistoryCompact))
	mux.HandleFunc("/api/latency/graphs/reset", s.withToken(s.latencyGraphsReset))
	mux.HandleFunc("/api/latency/graph-data", s.withToken(s.latencyGraphData))
	mux.HandleFunc("/api/latency/graph/export/csv", s.withToken(s.latencyGraphExportCSV))
	mux.HandleFunc("/api/latency/graph/export/json", s.withToken(s.latencyGraphExportJSON))
	mux.HandleFunc("/api/latency/report/md", s.withToken(s.latencyReportMD))
	mux.HandleFunc("/api/latency/export/csv", s.withToken(s.latencyExportCSV))
	mux.HandleFunc("/api/latency/export/json", s.withToken(s.latencyExportJSON))
	mux.HandleFunc("/api/latency/export/txt", s.withToken(s.latencyExportTXT))
	mux.HandleFunc("/api/latency/events/export/txt", s.withToken(s.latencyEventsExportTXT))

	mux.HandleFunc("/api/mtr/targets", s.withToken(s.mtrTargets))
	mux.HandleFunc("/api/mtr/targets/add", s.withToken(s.mtrTargetAdd))
	mux.HandleFunc("/api/mtr/targets/update", s.withToken(s.mtrTargetUpdate))
	mux.HandleFunc("/api/mtr/targets/delete", s.withToken(s.mtrTargetDelete))
	mux.HandleFunc("/api/mtr/targets/duplicate", s.withToken(s.mtrTargetDuplicate))
	mux.HandleFunc("/api/mtr/targets/import", s.withToken(s.mtrTargetImport))
	mux.HandleFunc("/api/mtr/target/start", s.withToken(s.mtrTargetStart))
	mux.HandleFunc("/api/mtr/target/stop", s.withToken(s.mtrTargetStop))
	mux.HandleFunc("/api/mtr/start-all", s.withToken(s.mtrStartAll))
	mux.HandleFunc("/api/mtr/stop-all", s.withToken(s.mtrStopAll))
	mux.HandleFunc("/api/mtr/status", s.withToken(s.mtrStatus))
	mux.HandleFunc("/api/mtr/start", s.withToken(s.mtrStart))
	mux.HandleFunc("/api/mtr/stop", s.withToken(s.mtrStop))
	mux.HandleFunc("/api/mtr/reset", s.withToken(s.mtrReset))
	mux.HandleFunc("/api/mtr/hops", s.withToken(s.mtrHops))
	mux.HandleFunc("/api/mtr/report", s.withToken(s.mtrReport))
	mux.HandleFunc("/api/mtr/session", s.withToken(s.mtrSession))
	mux.HandleFunc("/api/mtr/sessions", s.withToken(s.mtrSessions))
	mux.HandleFunc("/api/mtr/session/save", s.withToken(s.mtrSessionSave))
	mux.HandleFunc("/api/mtr/export/csv", s.withToken(s.mtrExportCSV))
	mux.HandleFunc("/api/mtr/export/json", s.withToken(s.mtrExportJSON))
	mux.HandleFunc("/api/mtr/export/txt", s.withToken(s.mtrExportTXT))
	mux.HandleFunc("/api/mtr/export/md", s.withToken(s.mtrExportMD))

	mux.HandleFunc("/connect", s.connectivityPage)

	fileServer := http.FileServer(http.FS(s.Web))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "API non trovata")
			return
		}
		// v6 Clean Core: embedded frontend assets must not be cached aggressively,
		// otherwise browser state can mask fixed app.js/style.css builds during tests.
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		fileServer.ServeHTTP(w, r)
	})
	return s.secureDashboardAccess(s.securityHeaders(s.rateLimit(s.trackClients(s.apiRequestBoundary(mux)))))
}

var apiPostOnlyPaths = map[string]struct{}{
	"/api/auth/bootstrap":                 {},
	"/api/auth/login":                     {},
	"/api/auth/logout":                    {},
	"/api/targets/suspension/suspend-all": {},
	"/api/targets/suspension/resume":      {},
	"/api/screenshots/save":               {},
	"/api/app/shutdown":                   {},
	"/api/incidents/acknowledge":          {},
	"/api/groups/add":                     {},
	"/api/groups/update":                  {},
	"/api/groups/delete":                  {},
	"/api/groups/pause":                   {},
	"/api/groups/resume":                  {},
	"/api/latency/monitors/add":           {},
	"/api/latency/monitors/update":        {},
	"/api/latency/monitors/delete":        {},
	"/api/latency/monitors/delete-batch":  {},
	"/api/latency/monitors/duplicate":     {},
	"/api/latency/monitors/import":        {},
	"/api/latency/monitor/reset":          {},
	"/api/latency/monitors/reset":         {},
	"/api/latency/group/action":           {},
	"/api/latency/groups/pause":           {},
	"/api/latency/groups/resume":          {},
	"/api/latency/start":                  {},
	"/api/latency/stop":                   {},
	"/api/latency/monitor/start":          {},
	"/api/latency/monitor/stop":           {},
	"/api/latency/history/compact":        {},
	"/api/latency/graphs/reset":           {},
	"/api/mtr/targets/add":                {},
	"/api/mtr/targets/update":             {},
	"/api/mtr/targets/delete":             {},
	"/api/mtr/targets/duplicate":          {},
	"/api/mtr/targets/import":             {},
	"/api/mtr/target/start":               {},
	"/api/mtr/target/stop":                {},
	"/api/mtr/start-all":                  {},
	"/api/mtr/stop-all":                   {},
	"/api/mtr/start":                      {},
	"/api/mtr/stop":                       {},
	"/api/mtr/reset":                      {},
	"/api/mtr/session/save":               {},
}

var apiGetPostPaths = map[string]struct{}{
	"/api/settings":                  {},
	"/api/latency/view-state":        {},
	"/api/latency/history/retention": {},
}

func apiAllowedMethod(path, method string) (bool, string) {
	if method == http.MethodOptions {
		return true, "GET, POST, OPTIONS"
	}
	if _, ok := apiPostOnlyPaths[path]; ok {
		return method == http.MethodPost, "POST, OPTIONS"
	}
	if _, ok := apiGetPostPaths[path]; ok {
		return method == http.MethodGet || method == http.MethodPost, "GET, POST, OPTIONS"
	}
	// Every other registered API endpoint is read-only. Keeping this default
	// centralizes method discipline so informational handlers cannot accidentally
	// start accepting POST/PUT/PATCH/DELETE simply because they omit a local guard.
	return method == http.MethodGet, "GET, OPTIONS"
}

func isUnsafeHTTPMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func canonicalOrigin(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil || u.User != nil || u.Host == "" {
		return "", false
	}
	scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
	if scheme != "http" && scheme != "https" {
		return "", false
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return "", false
	}
	port := u.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	return scheme + "://" + net.JoinHostPort(host, port), true
}

func immediateRemoteIP(r *http.Request) net.IP {
	if r == nil {
		return nil
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	return net.ParseIP(strings.Trim(host, "[]"))
}

// trustedLoopbackProxy deliberately trusts forwarded transport metadata only
// when the immediate TCP peer is loopback. This supports local reverse proxies
// such as Tailscale Serve without allowing LAN/VPN clients to spoof HTTPS.
func trustedLoopbackProxy(r *http.Request) bool {
	ip := immediateRemoteIP(r)
	return ip != nil && ip.IsLoopback()
}

func loopbackProxyMetadataPresent(r *http.Request) bool {
	if !trustedLoopbackProxy(r) {
		return false
	}
	return strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")) != "" ||
		strings.TrimSpace(r.Header.Get("X-Forwarded-Host")) != "" ||
		strings.TrimSpace(r.Header.Get("X-Forwarded-For")) != ""
}

func firstForwardedValue(raw string) string {
	if i := strings.IndexByte(raw, ','); i >= 0 {
		raw = raw[:i]
	}
	return strings.TrimSpace(raw)
}

func forwardedClientIP(r *http.Request) net.IP {
	if !trustedLoopbackProxy(r) {
		return nil
	}
	proto := strings.ToLower(firstForwardedValue(r.Header.Get("X-Forwarded-Proto")))
	if proto != "http" && proto != "https" {
		return nil
	}
	raw := firstForwardedValue(r.Header.Get("X-Forwarded-For"))
	if raw == "" {
		return nil
	}
	return net.ParseIP(strings.Trim(raw, "[]"))
}

func requestClientIP(r *http.Request) net.IP {
	if ip := forwardedClientIP(r); ip != nil {
		return ip
	}
	return immediateRemoteIP(r)
}

func clientIsLoopback(r *http.Request) bool {
	ip := requestClientIP(r)
	return ip != nil && ip.IsLoopback()
}

func requestClientKey(r *http.Request) string {
	if ip := requestClientIP(r); ip != nil {
		return ip.String()
	}
	return "unknown"
}

func externalRequestScheme(r *http.Request) string {
	if r != nil && r.TLS != nil {
		return "https"
	}
	if trustedLoopbackProxy(r) {
		proto := strings.ToLower(firstForwardedValue(r.Header.Get("X-Forwarded-Proto")))
		if proto == "https" {
			return "https"
		}
	}
	return "http"
}

func externalRequestHost(r *http.Request) string {
	if r == nil {
		return ""
	}
	host := strings.TrimSpace(r.Host)
	if trustedLoopbackProxy(r) {
		if forwarded := firstForwardedValue(r.Header.Get("X-Forwarded-Host")); forwarded != "" {
			// Reject whitespace/control/path-like forwarded hosts. canonicalOrigin
			// performs the final structural validation before security use.
			if !strings.ContainsAny(forwarded, " \t\r\n/\\") {
				host = forwarded
			}
		}
	}
	return host
}

func requestUsesExternalHTTPS(r *http.Request) bool {
	return externalRequestScheme(r) == "https"
}

func sessionCookieName(r *http.Request) string {
	if requestUsesExternalHTTPS(r) {
		return "noc_session_secure"
	}
	return "noc_session"
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	secure := requestUsesExternalHTTPS(r)
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName(r), Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secure, MaxAge: -1})
}

func sameRequestOrigin(raw string, r *http.Request) bool {
	if strings.EqualFold(strings.TrimSpace(raw), "null") {
		return false
	}
	provided, ok := canonicalOrigin(raw)
	if !ok {
		return false
	}
	expected, ok := canonicalOrigin(externalRequestScheme(r) + "://" + externalRequestHost(r))
	return ok && subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func browserMutationOriginAllowed(r *http.Request) bool {
	fetchSite := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")))
	switch fetchSite {
	case "", "same-origin", "none":
		// same-origin is the normal browser fetch path. "none" is retained for
		// user-initiated/local browser contexts that have no requesting site.
	default:
		return false
	}
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		return sameRequestOrigin(origin, r)
	}
	if referer := strings.TrimSpace(r.Header.Get("Referer")); referer != "" {
		return sameRequestOrigin(referer, r)
	}
	// Non-browser/native clients (curl, local diagnostics) may legitimately omit
	// Origin and Fetch Metadata. Browser cross-origin writes are rejected above
	// when either standard browser signal is present.
	return true
}

func (s *Server) apiRequestBoundary(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		allowed, allowHeader := apiAllowedMethod(r.URL.Path, r.Method)
		if !allowed {
			w.Header().Set("Allow", allowHeader)
			writeError(w, http.StatusMethodNotAllowed, "metodo non consentito")
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if isUnsafeHTTPMethod(r.Method) && !browserMutationOriginAllowed(r) {
			if s.State != nil {
				s.State.SecurityEvent("WARN", "CSRF", "richiesta mutativa cross-origin bloccata su "+r.URL.Path)
			}
			writeError(w, http.StatusForbidden, "richiesta mutativa bloccata: origine browser non consentita")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("X-Permitted-Cross-Domain-Policies", "none")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=(), payment=(), usb=()")
		// v10.0.38: soft CSP compatible with the embedded LAN UI, canvas-based
		// screenshots and local service worker assets. Inline remains allowed because
		// the current single-file UI still uses inline handlers/styles in the bundled HTML.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; font-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; connect-src 'self'; worker-src 'self' blob:; object-src 'none'; base-uri 'self'; form-action 'self'; frame-src 'none'; frame-ancestors 'none'; manifest-src 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Pragma", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) cleanupRuntimeMapsLocked(now time.Time) {
	if now.Sub(s.lastCleanup) < 30*time.Second {
		return
	}
	for key, client := range s.clients {
		if now.Sub(client.LastSeen) > 2*time.Minute {
			delete(s.clients, key)
		}
	}
	s.lastCleanup = now
	// Session and rate maps are cleaned under their own locks to avoid retaining
	// expired browser sessions or one-off endpoint keys for the full uptime.
	s.sessionMu.Lock()
	for token, session := range s.sessions {
		if now.After(session.ExpiresAt) {
			delete(s.sessions, token)
		}
	}
	s.sessionMu.Unlock()
	s.rateMu.Lock()
	for key, bucket := range s.rate {
		if now.Sub(bucket.windowStart) > time.Minute {
			delete(s.rate, key)
		}
	}
	s.rateMu.Unlock()
	s.loginMu.Lock()
	for key, bucket := range s.login {
		if now.After(bucket.BlockedUntil) && now.Sub(bucket.WindowStart) > time.Hour {
			delete(s.login, key)
		}
	}
	s.loginMu.Unlock()
}

func (s *Server) trackClients(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := requestClientKey(r)
		now := time.Now()
		s.clientMu.Lock()
		s.cleanupRuntimeMapsLocked(now)
		client := s.clients[host]
		isNew := client.LastSeen.IsZero() || now.Sub(client.LastSeen) > 2*time.Minute
		maxClients := 12
		if s.State != nil {
			if configured := s.State.Settings().MaxLANClients; configured > 0 {
				maxClients = configured
			}
		}
		// The PC running NOC Atlas is never locked out by LAN clients.
		if isNew && len(s.clients) >= maxClients && !clientIsLoopback(r) {
			s.clientMu.Unlock()
			writeError(w, http.StatusServiceUnavailable, "limite client LAN raggiunto")
			return
		}
		client.LastSeen = now
		client.UserAgent = r.UserAgent()
		client.Requests++
		s.clients[host] = client
		s.activeRequests++
		if len(s.clients) > s.peakClients {
			s.peakClients = len(s.clients)
		}
		s.clientMu.Unlock()
		defer func() {
			s.clientMu.Lock()
			if s.activeRequests > 0 {
				s.activeRequests--
			}
			s.clientMu.Unlock()
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) clientStats() map[string]any {
	now := time.Now()
	s.clientMu.Lock()
	s.cleanupRuntimeMapsLocked(now)
	clients := len(s.clients)
	active := s.activeRequests
	peak := s.peakClients
	s.clientMu.Unlock()
	s.sessionMu.Lock()
	sessions := len(s.sessions)
	s.sessionMu.Unlock()
	s.rateMu.Lock()
	rateBuckets := len(s.rate)
	s.rateMu.Unlock()
	return map[string]any{"connectedClients": clients, "activeRequests": active, "peakClients": peak, "activeSessions": sessions, "rateBuckets": rateBuckets}
}

func (s *Server) secureDashboardAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := requestClientIP(r)
		if ip == nil {
			writeError(w, http.StatusForbidden, "remote address non valido")
			return
		}
		st := s.State.Settings()
		mode := strings.ToLower(strings.TrimSpace(s.AccessMode))
		if mode == "" {
			mode = strings.ToLower(st.DashboardAccessMode)
		}
		if mode == "" {
			mode = "local"
		}
		// A local reverse proxy must not silently turn "Solo questo PC" into
		// remote access. If proxy metadata is present, local mode only accepts
		// an explicitly forwarded loopback client. LAN/remote modes continue below.
		if mode == "local" && loopbackProxyMetadataPresent(r) {
			forwarded := forwardedClientIP(r)
			if forwarded == nil || !forwarded.IsLoopback() {
				writeError(w, http.StatusForbidden, "modalità locale: accesso tramite reverse proxy remoto non consentito")
				return
			}
		}
		allowedRemote := ip.IsLoopback()
		if mode != "local" && !allowedRemote {
			allowedRemote = isPrivateDashboardIP(ip) || isSameLocalIPv6Prefix(ip)
		}
		if !allowedRemote {
			if s.State != nil {
				s.State.SecurityEvent("WARN", "Access", "accesso bloccato da "+ip.String())
			}
			writeError(w, http.StatusForbidden, "accesso consentito solo da localhost, LAN privata o VPN privata")
			return
		}
		if mode != "local" && r.URL.Path == "/connect" {
			// La pagina diagnostica LAN resta disponibile senza token soltanto a
			// localhost, LAN privata o VPN privata gia autorizzati sopra.
			w.Header().Set("X-NOC-LAN-Diagnostic", "connect")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		next.ServeHTTP(w, r)
	})
}

func isPrivateDashboardIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	v4 := ip.To4()
	if v4 != nil {
		// Allow CGNAT/VPN-style 100.64.0.0/10 used by Tailscale.
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return true
		}
		return false
	}
	// IPv6 ULA fc00::/7.
	return len(ip) == net.IPv6len && (ip[0]&0xfe) == 0xfc
}

func isSameLocalIPv6Prefix(ip net.IP) bool {
	remote := ip.To16()
	if remote == nil || ip.To4() != nil || !ip.IsGlobalUnicast() {
		return false
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			var local net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				local = v.IP
			case *net.IPAddr:
				local = v.IP
			}
			local16 := local.To16()
			if local16 == nil || local.To4() != nil || !local.IsGlobalUnicast() {
				continue
			}
			// Consumer IPv6 LANs normally share the same /64 prefix between PC
			// and smartphone. This permits local IPv6 dashboard access without
			// opening the dashboard to unrelated public IPv6 addresses.
			if bytes.Equal(remote[:8], local16[:8]) {
				return true
			}
		}
	}
	return false
}

func (s *Server) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const (
			window         = 10 * time.Second
			globalLimit    = 900
			maxRateBuckets = 512
		)
		class, classLimit := rateLimitClass(r.URL.Path, r.Method)
		host := requestClientKey(r)
		now := time.Now()
		s.rateMu.Lock()
		// Keep the limiter map bounded even if a LAN client deliberately varies
		// request paths or source addresses. Path names never become map keys.
		if len(s.rate) >= maxRateBuckets {
			for key, bucket := range s.rate {
				if now.Sub(bucket.windowStart) > time.Minute {
					delete(s.rate, key)
				}
			}
		}
		globalKey := host + ":global"
		classKey := host + ":class:" + class
		missingBuckets := 0
		if _, exists := s.rate[globalKey]; !exists {
			missingBuckets++
		}
		if _, exists := s.rate[classKey]; !exists {
			missingBuckets++
		}
		if len(s.rate)+missingBuckets > maxRateBuckets && !clientIsLoopback(r) {
			s.rateMu.Unlock()
			writeError(w, http.StatusTooManyRequests, "limite richieste LAN raggiunto: riprova tra pochi secondi")
			return
		}
		globalAllowed := consumeRateBucketLocked(s.rate, globalKey, now, window, globalLimit)
		classAllowed := consumeRateBucketLocked(s.rate, classKey, now, window, classLimit)
		allowed := globalAllowed && classAllowed
		s.rateMu.Unlock()
		if !allowed {
			if s.State != nil {
				s.State.SecurityEvent("WARN", "RateLimit", "limite "+class+" superato da client LAN su "+r.URL.Path)
			}
			writeError(w, http.StatusTooManyRequests, "troppe richieste locali: riprova tra pochi secondi")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func consumeRateBucketLocked(buckets map[string]*rateBucket, key string, now time.Time, window time.Duration, limit int) bool {
	b := buckets[key]
	if b == nil || now.Sub(b.windowStart) > window {
		b = &rateBucket{windowStart: now}
		buckets[key] = b
	}
	b.count++
	return b.count <= limit
}

func rateLimitClass(path, method string) (string, int) {
	if strings.HasPrefix(path, "/api/auth/") {
		return "auth", 60
	}
	if method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions {
		return "write", 120
	}
	lower := strings.ToLower(path)
	if strings.Contains(lower, "export") || strings.Contains(lower, "report") || strings.Contains(lower, "backup") || strings.Contains(lower, "restore") || strings.Contains(lower, "screenshots") {
		return "export", 120
	}
	return "read", 600
}

func (s *Server) tokenFingerprint() string {
	if s.Token == "" {
		return "disabled"
	}
	sum := sha256.Sum256([]byte(s.Token))
	hexv := hex.EncodeToString(sum[:])
	return hexv[:8] + "..." + hexv[len(hexv)-8:]
}

func (s *Server) publicURL() string {
	if s.URL == "" {
		return ""
	}
	url := strings.SplitN(s.URL, "#", 2)[0]
	return strings.SplitN(url, "?", 2)[0]
}

func (s *Server) randomSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto/rand: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Server) issueSession(w http.ResponseWriter, r *http.Request, role string) (time.Time, error) {
	ttl := time.Hour
	if s.State != nil {
		if configured := time.Duration(s.State.Settings().DashboardSessionTimeoutMin) * time.Minute; configured > 0 {
			ttl = configured
		}
	}
	tok, err := s.randomSessionToken()
	if err != nil {
		return time.Time{}, err
	}
	now := time.Now()
	expires := now.Add(ttl)
	s.sessionMu.Lock()
	for key, sess := range s.sessions {
		if now.After(sess.ExpiresAt) {
			delete(s.sessions, key)
		}
	}
	// Bound retained sessions even if a trusted LAN client repeatedly logs in.
	// 256 concurrent browser sessions is intentionally far above MaxLANClients.
	if len(s.sessions) >= 256 {
		oldestKey := ""
		var oldestExpiry time.Time
		for key, sess := range s.sessions {
			if oldestKey == "" || sess.ExpiresAt.Before(oldestExpiry) {
				oldestKey = key
				oldestExpiry = sess.ExpiresAt
			}
		}
		if oldestKey != "" {
			delete(s.sessions, oldestKey)
		}
	}
	s.sessions[tok] = authSession{Role: normalizeRole(role), ExpiresAt: expires}
	s.sessionMu.Unlock()
	secure := requestUsesExternalHTTPS(r)
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName(r), Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secure, Expires: expires, MaxAge: int(ttl.Seconds())})
	return expires, nil
}

func (s *Server) revokeAllSessions() int {
	s.sessionMu.Lock()
	count := len(s.sessions)
	s.sessions = make(map[string]authSession)
	s.sessionMu.Unlock()
	return count
}

func securitySettingsChanged(before, after core.Settings) bool {
	return before.DashboardAccessMode != after.DashboardAccessMode ||
		before.DashboardBindIP != after.DashboardBindIP ||
		before.DashboardPort != after.DashboardPort ||
		before.DashboardTransportMode != after.DashboardTransportMode ||
		before.DashboardHTTPSEnabled != after.DashboardHTTPSEnabled ||
		before.DashboardHTTPSPort != after.DashboardHTTPSPort ||
		before.DashboardTLSCertFile != after.DashboardTLSCertFile ||
		before.DashboardTLSKeyFile != after.DashboardTLSKeyFile ||
		before.DashboardSessionTimeoutMin != after.DashboardSessionTimeoutMin ||
		before.DashboardRequireAuth != after.DashboardRequireAuth ||
		before.DashboardAdminPasswordHash != after.DashboardAdminPasswordHash ||
		before.DashboardAdminPasswordSalt != after.DashboardAdminPasswordSalt ||
		before.DashboardReadOnlyPasswordHash != after.DashboardReadOnlyPasswordHash ||
		before.DashboardReadOnlyPasswordSalt != after.DashboardReadOnlyPasswordSalt
}

func normalizeRole(role string) string {
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "readonly" || role == "read-only" || role == "read_only" || role == "viewer" {
		return "readonly"
	}
	return "admin"
}

func (s *Server) sessionRole(r *http.Request) (string, bool) {
	if c, err := r.Cookie(sessionCookieName(r)); err == nil && c.Value != "" {
		now := time.Now()
		s.sessionMu.Lock()
		sess, ok := s.sessions[c.Value]
		if ok && now.After(sess.ExpiresAt) {
			delete(s.sessions, c.Value)
			ok = false
		}
		s.sessionMu.Unlock()
		if ok {
			return sess.Role, true
		}
	}
	return "", false
}

func (s *Server) requestRole(r *http.Request) (string, bool) {
	// The process bootstrap secret is intentionally NOT a general-purpose API
	// bearer. It can only be exchanged once at /api/auth/bootstrap. Normal API
	// authorization uses the HttpOnly session cookie (or password login session).
	return s.sessionRole(r)
}

func (s *Server) consumeBootstrapToken(provided string) bool {
	s.bootstrapMu.Lock()
	defer s.bootstrapMu.Unlock()
	if s.bootstrapUsed || s.Token == "" || provided == "" || len(provided) != len(s.Token) {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(provided), []byte(s.Token)) != 1 {
		return false
	}
	s.bootstrapUsed = true
	return true
}

func (s *Server) restoreBootstrapTokenAfterFailure() {
	s.bootstrapMu.Lock()
	s.bootstrapUsed = false
	s.bootstrapMu.Unlock()
}

func isWriteEndpoint(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
		return true
	}
	p := r.URL.Path
	return strings.Contains(p, "/shutdown") || strings.Contains(p, "/delete") || strings.Contains(p, "/reset") || strings.Contains(p, "/start") || strings.Contains(p, "/stop") || strings.Contains(p, "/add") || strings.Contains(p, "/update") || strings.Contains(p, "/import") || strings.Contains(p, "/save") || strings.Contains(p, "/compact") || strings.Contains(p, "/retention")
}

func (s *Server) withToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		role, ok := s.requestRole(r)
		if !ok {
			if s.State != nil {
				s.State.SecurityEvent("WARN", "Auth", "sessione API mancante o non valida su "+r.URL.Path)
			}
			writeError(w, http.StatusUnauthorized, "login richiesto: aprire la GUI dal programma o autenticarsi dalla dashboard")
			return
		}
		if normalizeRole(role) == "readonly" && isWriteEndpoint(r) {
			writeError(w, http.StatusForbidden, "modalità sola lettura: operazione non consentita")
			return
		}
		if s.State != nil {
			s.State.TouchAPI()
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiError{Error: msg})
}
func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(nil, r.Body, 8<<20)
	dec := json.NewDecoder(r.Body)
	return dec.Decode(v)
}
func method(w http.ResponseWriter, r *http.Request, m string) bool {
	if r.Method != m {
		writeError(w, http.StatusMethodNotAllowed, "metodo non consentito")
		return false
	}
	return true
}

func parseIntQuery(r *http.Request, key string, def int) int {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

type idReq struct {
	ID string `json:"id"`
}

type deleteMonitorReq struct {
	ID            string `json:"id"`
	DeleteHistory bool   `json:"deleteHistory"`
}

type deleteMonitorsBatchReq struct {
	IDs           []string `json:"ids"`
	DeleteHistory bool     `json:"deleteHistory"`
}

type deleteMonitorsBatchResp struct {
	OK         bool     `json:"ok"`
	Deleted    int      `json:"deleted"`
	DeletedIDs []string `json:"deletedIds"`
	Failed     []string `json:"failed,omitempty"`
	Error      string   `json:"error,omitempty"`
}

type resetGraphsReq struct {
	IDs          []string `json:"ids"`
	All          bool     `json:"all"`
	DeleteEvents bool     `json:"deleteEvents"`
}
type groupActionReq struct {
	Group  string `json:"group"`
	Action string `json:"action"`
}

func queryLimit(r *http.Request, def int) int {
	limit := def
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 100 {
		limit = 100
	}
	return limit
}

type screenshotSaveReq struct {
	Section     string `json:"section"`
	Target      string `json:"target"`
	Timestamp   string `json:"timestamp"`
	ImageData   string `json:"imageData"`
	BulkSession string `json:"bulkSession,omitempty"`
	BulkPeriod  string `json:"bulkPeriod,omitempty"`
	MonitorID   string `json:"monitorId,omitempty"`
}

type screenshotSaveResp struct {
	OK           bool   `json:"ok"`
	Filename     string `json:"filename"`
	RelativePath string `json:"relative_path"`
	DownloadURL  string `json:"download_url"`
	Size         int64  `json:"size"`
	Timestamp    string `json:"timestamp"`
}

func (s *Server) screenshotsDir() string {
	paths := s.State.Paths()
	return filepath.Join(paths.ExportDir, "screenshots")
}

const (
	// v10.0.38: retention is intentionally conservative and limited to PNG files
	// generated by this application, so reports/export/config files are never touched.
	maxScreenshotFilesV1037 = 200
	maxScreenshotBytesV1037 = 500 << 20
)

type screenshotRetentionFileV1037 struct {
	path string
	name string
	size int64
	mod  time.Time
}

func (s *Server) cleanupScreenshotRetentionV1037(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	items := make([]screenshotRetentionFileV1037, 0, len(entries))
	var total int64
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".png") || !strings.HasPrefix(lower, "noc_") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		items = append(items, screenshotRetentionFileV1037{path: filepath.Join(dir, name), name: name, size: info.Size(), mod: info.ModTime()})
		total += info.Size()
	}
	if len(items) <= maxScreenshotFilesV1037 && total <= maxScreenshotBytesV1037 {
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mod.Before(items[j].mod) })
	removed := 0
	for len(items) > maxScreenshotFilesV1037 || total > maxScreenshotBytesV1037 {
		oldest := items[0]
		items = items[1:]
		if err := os.Remove(oldest.path); err == nil {
			total -= oldest.size
			removed++
		}
		if len(items) == 0 {
			break
		}
	}
	if removed > 0 && s.State != nil {
		s.State.SecurityEvent("INFO", "Screenshot", fmt.Sprintf("retention removed %d old screenshot(s)", removed))
	}
}

func writeBinaryAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Remove(path)
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func screenshotUniqueSuffix() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err == nil {
		return hex.EncodeToString(b[:])
	}
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

func sanitizeScreenshotPart(v string, fallback string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		v = fallback
	}
	v = strings.ToLower(v)
	var b strings.Builder
	lastUnderscore := false
	for _, r := range v {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_'
		if ok {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "._-")
	if out == "" {
		out = fallback
	}
	if len(out) > 80 {
		out = out[:80]
		out = strings.Trim(out, "._-")
	}
	return out
}

var bulkScreenshotSessionPattern = regexp.MustCompile(`^[0-9]{8}_[0-9]{6}_[0-9a-f]{8}$`)

// bulkScreenshotFolder validates every path component before joining export paths.
// Bulk PNG files are separate from the manual screenshot retention directory.
func (s *Server) bulkScreenshotFolder(session, period string) (string, bool) {
	if !bulkScreenshotSessionPattern.MatchString(session) || !core.ValidHistoryPeriod(period) {
		return "", false
	}
	return filepath.Join(s.State.Paths().ExportDir, "Screenshot_Automatici", session, period), true
}

// Exclusive create: never overwrite a previous screenshot, even on collision.
func writeBulkScreenshotExclusive(path string, data []byte) (err error) {
	if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		_ = f.Close()
		if !committed {
			_ = os.Remove(path)
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	committed = true
	return nil
}

// Reject symlink/junction redirection from the export directory. The local data folder remains a trusted administrator boundary.
func safeExportPath(base, dir string) bool {
	a, e := filepath.Abs(base)
	if e != nil {
		return false
	}
	b, e := filepath.Abs(dir)
	if e != nil {
		return false
	}
	rel, e := filepath.Rel(a, b)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return false
	}
	cur := a
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		cur = filepath.Join(cur, part)
		info, e := os.Lstat(cur)
		if os.IsNotExist(e) {
			return true
		}
		if e != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return false
		}
		resolved, e := filepath.EvalSymlinks(cur)
		if e != nil || !strings.EqualFold(filepath.Clean(resolved), filepath.Clean(cur)) {
			return false
		}
	}
	return true
}

func (s *Server) screenshotSave(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodPost) {
		return
	}
	// Bound concurrent body parsing and PNG decode; server read timeout bounds slow clients.
	const maxScreenshotJSONPayload = 80 << 20
	const maxScreenshotPNGPayload = 50 << 20
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if ct != "" && !strings.HasPrefix(ct, "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "content-type screenshot non consentito")
		return
	}
	if !s.screenshotMu.TryLock() {
		writeError(w, http.StatusTooManyRequests, "salvataggio screenshot già in corso")
		return
	}
	defer s.screenshotMu.Unlock()
	r.Body = http.MaxBytesReader(w, r.Body, maxScreenshotJSONPayload)
	defer r.Body.Close()
	var req screenshotSaveReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if s.State != nil {
			s.State.SecurityEvent("WARN", "Screenshot", "invalid screenshot payload")
		}
		writeError(w, http.StatusBadRequest, "payload screenshot non valido")
		return
	}
	data := strings.TrimSpace(req.ImageData)
	if strings.HasPrefix(data, "data:image/png;base64,") {
		data = strings.TrimPrefix(data, "data:image/png;base64,")
	}
	if data == "" {
		writeError(w, http.StatusBadRequest, "immagine screenshot vuota")
		return
	}
	if len(data) > maxScreenshotJSONPayload {
		writeError(w, http.StatusRequestEntityTooLarge, "screenshot troppo grande")
		return
	}
	pngBytes, err := base64.StdEncoding.DecodeString(data)
	if err != nil || len(pngBytes) < 8 {
		if s.State != nil {
			s.State.SecurityEvent("WARN", "Screenshot", "invalid base64 screenshot payload")
		}
		writeError(w, http.StatusBadRequest, "immagine screenshot non valida")
		return
	}
	if !(pngBytes[0] == 0x89 && pngBytes[1] == 'P' && pngBytes[2] == 'N' && pngBytes[3] == 'G') {
		writeError(w, http.StatusBadRequest, "formato non valido: richiesto PNG")
		return
	}
	if len(pngBytes) > maxScreenshotPNGPayload {
		writeError(w, http.StatusRequestEntityTooLarge, "PNG screenshot oltre il limite consentito")
		return
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(pngBytes))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16384 || cfg.Height > 16384 || int64(cfg.Width)*int64(cfg.Height) > 32_000_000 {
		if s.State != nil {
			s.State.SecurityEvent("WARN", "Screenshot", "invalid png screenshot payload")
		}
		writeError(w, http.StatusBadRequest, "PNG screenshot non valido")
		return
	}
	if _, err := png.Decode(bytes.NewReader(pngBytes)); err != nil {
		writeError(w, http.StatusBadRequest, "PNG incompleto o danneggiato")
		return
	}
	now := time.Now()
	section := sanitizeScreenshotPart(req.Section, "section")
	target := sanitizeScreenshotPart(req.Target, "")
	timestamp := now.Format("2006-01-02_15-04-05_000") + "_" + screenshotUniqueSuffix()
	nameParts := []string{section}
	if target != "" {
		nameParts = append(nameParts, target)
	}
	nameParts = append(nameParts, timestamp)
	filename := strings.Join(nameParts, "_") + ".png"
	bulk := req.BulkSession != "" || req.BulkPeriod != "" || req.MonitorID != ""
	dir := s.screenshotsDir()
	if bulk {
		var valid bool
		dir, valid = s.bulkScreenshotFolder(req.BulkSession, req.BulkPeriod)
		if !valid || strings.TrimSpace(req.MonitorID) == "" || s.State.MonitorSnapshot(req.MonitorID).ID != req.MonitorID {
			writeError(w, http.StatusBadRequest, "sessione, periodo o destinazione screenshot non validi")
			return
		}
		filename = strings.Join([]string{sanitizeScreenshotPart(req.Target, "monitor"), sanitizeScreenshotPart(req.MonitorID, "id"), req.BulkPeriod, timestamp}, "_") + ".png"
	}
	if !safeExportPath(s.State.Paths().ExportDir, dir) {
		writeError(w, http.StatusBadRequest, "percorso screenshot non consentito")
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		writeError(w, http.StatusInternalServerError, "impossibile creare cartella screenshot")
		return
	}
	full := filepath.Join(dir, filename)
	cleanDir, err := filepath.Abs(dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "percorso screenshot non valido")
		return
	}
	cleanFile, err := filepath.Abs(full)
	if err != nil || !strings.HasPrefix(cleanFile, cleanDir+string(os.PathSeparator)) {
		if s.State != nil {
			s.State.SecurityEvent("WARN", "Screenshot", "screenshot path sanitized")
		}
		writeError(w, http.StatusBadRequest, "percorso screenshot non consentito")
		return
	}
	var saveErr error
	if bulk {
		saveErr = writeBulkScreenshotExclusive(cleanFile, pngBytes)
	} else {
		saveErr = writeBinaryAtomic(cleanFile, pngBytes, 0644)
	}
	if saveErr != nil {
		if s.State != nil {
			s.State.SecurityEvent("ERROR", "Screenshot", "screenshot failed: "+saveErr.Error())
		}
		writeError(w, http.StatusInternalServerError, "salvataggio screenshot fallito")
		return
	}
	if s.State != nil {
		s.State.SecurityEvent("INFO", "Screenshot", "screenshot saved "+filename)
	}
	if !bulk {
		s.cleanupScreenshotRetentionV1037(dir)
	}
	relative := filepath.ToSlash(filepath.Join("exports", "screenshots", filename))
	downloadURL := "/api/screenshots/download?name=" + url.QueryEscape(filename)
	if bulk {
		relative = filepath.ToSlash(filepath.Join("exports", "Screenshot_Automatici", req.BulkSession, req.BulkPeriod, filename))
		downloadURL += "&session=" + url.QueryEscape(req.BulkSession) + "&period=" + url.QueryEscape(req.BulkPeriod)
	}
	writeJSON(w, screenshotSaveResp{
		OK:           true,
		Filename:     filename,
		RelativePath: relative,
		DownloadURL:  downloadURL,
		Size:         int64(len(pngBytes)),
		Timestamp:    now.Format(time.RFC3339),
	})
}

// screenshotDownload exposes an explicit authenticated export endpoint for an
// already-saved PNG. The normal Screenshot action does not call this endpoint:
// it keeps exactly one durable copy under data/exports/screenshots beside the
// program data directory, avoiding an automatic duplicate in browser Downloads.
func (s *Server) screenshotDownload(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" || name != filepath.Base(name) || strings.ContainsAny(name, `/\\`) || !strings.HasSuffix(strings.ToLower(name), ".png") {
		writeError(w, http.StatusBadRequest, "nome screenshot non valido")
		return
	}
	sourceDir := s.screenshotsDir()
	session, period := r.URL.Query().Get("session"), r.URL.Query().Get("period")
	if session != "" || period != "" {
		var valid bool
		sourceDir, valid = s.bulkScreenshotFolder(session, period)
		if !valid {
			writeError(w, http.StatusBadRequest, "percorso screenshot non valido")
			return
		}
	}
	dir, err := filepath.Abs(sourceDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "percorso screenshot non valido")
		return
	}
	full, err := filepath.Abs(filepath.Join(dir, name))
	if err != nil || !strings.HasPrefix(full, dir+string(os.PathSeparator)) {
		writeError(w, http.StatusBadRequest, "percorso screenshot non consentito")
		return
	}
	root, err := os.OpenRoot(s.State.Paths().ExportDir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	rel, err := filepath.Rel(s.State.Paths().ExportDir, full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := root.Open(rel)
	if err != nil {
		if os.IsNotExist(err) {
			http.NotFound(w, r)
			return
		}
		writeError(w, http.StatusInternalServerError, "lettura screenshot fallita")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", sanitizeDownloadName(name)))
	http.ServeContent(w, r, name, info.ModTime(), f)
}

func (s *Server) screenshotList(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	dir := s.screenshotsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		writeJSON(w, map[string]any{"ok": true, "items": []any{}})
		return
	}
	type item struct {
		Filename     string    `json:"filename"`
		RelativePath string    `json:"relative_path"`
		Size         int64     `json:"size"`
		Modified     time.Time `json:"modified"`
	}
	items := make([]item, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		items = append(items, item{Filename: e.Name(), RelativePath: filepath.ToSlash(filepath.Join("exports", "screenshots", e.Name())), Size: info.Size(), Modified: info.ModTime()})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Modified.Before(items[j].Modified) })
	if len(items) > 50 {
		items = items[len(items)-50:]
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Modified.After(items[j].Modified) })
	writeJSON(w, map[string]any{"ok": true, "items": items})
}

func (s *Server) connectivityPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	remote := requestClientKey(r)
	immediate := r.RemoteAddr
	mode := s.AccessMode
	if mode == "" {
		mode = s.State.Settings().DashboardAccessMode
	}
	html := fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>NOC Connectivity Check</title><style>body{font-family:Segoe UI,Arial,sans-serif;background:#0b1020;color:#e5e7eb;margin:0;padding:24px}code,pre{background:#111827;border:1px solid #26324a;border-radius:10px;padding:12px;display:block;white-space:pre-wrap}.ok{color:#22c55e}.warn{color:#f59e0b}a{color:#38bdf8}.card{max-width:860px;margin:auto;background:#111827;border:1px solid #26324a;border-radius:18px;padding:22px}</style></head><body><div class="card"><h1>NOC Atlas - Connectivity Check</h1><p class="ok">Se vedi questa pagina, il browser raggiunge correttamente il server NOC Atlas.</p><pre>Client address effettivo: %s
Peer immediato: %s
Bind effettivo: %s
Access mode: %s
Local URL: %s
LAN URL: %s
Health: /api/health</pre><p>Apri la dashboard completa da: <a href="/">/</a></p><p class="warn">Se la dashboard richiede login, usa la password Admin configurata. Per accesso da smartphone usare l'URL LAN e verificare Windows Firewall su rete privata.</p></div></body></html>`, escHTML(remote), escHTML(immediate), escHTML(s.BindIP), escHTML(mode), escHTML(s.LocalURL), escHTML(s.LANURL))
	_, _ = w.Write([]byte(html))
}

func escHTML(v string) string {
	v = strings.ReplaceAll(v, "&", "&amp;")
	v = strings.ReplaceAll(v, "<", "&lt;")
	v = strings.ReplaceAll(v, ">", "&gt;")
	v = strings.ReplaceAll(v, "\"", "&quot;")
	return v
}

func (s *Server) loginKey(r *http.Request, role string) string {
	return requestClientKey(r) + ":" + normalizeRole(role)
}

func (s *Server) checkLoginBlocked(r *http.Request, role string) time.Duration {
	key := s.loginKey(r, role)
	now := time.Now()
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	b := s.login[key]
	if b == nil {
		return 0
	}
	if now.Before(b.BlockedUntil) {
		return time.Until(b.BlockedUntil)
	}
	if now.Sub(b.WindowStart) > 15*time.Minute {
		delete(s.login, key)
	}
	return 0
}

func (s *Server) recordLoginFailure(r *http.Request, role string) {
	key := s.loginKey(r, role)
	now := time.Now()
	s.loginMu.Lock()
	b := s.login[key]
	if b == nil || now.Sub(b.WindowStart) > 15*time.Minute {
		b = &loginBucket{WindowStart: now}
		s.login[key] = b
	}
	b.Failures++
	if b.Failures >= 5 {
		minutes := []time.Duration{5, 15, 30}
		idx := b.Failures - 5
		if idx >= len(minutes) {
			idx = len(minutes) - 1
		}
		b.BlockedUntil = now.Add(minutes[idx] * time.Minute)
	}
	s.loginMu.Unlock()
}

func (s *Server) recordLoginSuccess(r *http.Request, role string) {
	s.loginMu.Lock()
	delete(s.login, s.loginKey(r, role))
	s.loginMu.Unlock()
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	// Public heartbeat intentionally exposes no local paths, storage details,
	// monitor inventory or diagnostics. Detailed health remains authenticated.
	h := s.State.HealthSnapshot()
	ok, _ := h["ok"].(bool)
	writeJSON(w, map[string]any{"ok": ok, "version": core.Version, "time": time.Now()})
}

func (s *Server) authBootstrap(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodPost) {
		return
	}
	provided := r.Header.Get("X-NOC-Token")
	if !s.consumeBootstrapToken(provided) {
		writeError(w, http.StatusUnauthorized, "token bootstrap non valido, già utilizzato o scaduto")
		return
	}
	expires, err := s.issueSession(w, r, "admin")
	if err != nil {
		// A cryptographic/session allocation failure must not permanently burn the
		// only bootstrap opportunity; restore it only for this server process.
		s.restoreBootstrapTokenAfterFailure()
		if s.State != nil {
			s.State.SecurityEvent("ERROR", "Auth", "generazione sessione bootstrap sicura fallita")
		}
		writeError(w, http.StatusInternalServerError, "impossibile creare una sessione sicura")
		return
	}
	writeJSON(w, map[string]any{"ok": true, "role": "admin", "expiresAt": expires})
}

func (s *Server) authLogin(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	roleForRate := "admin"
	if r.Body == nil {
		writeError(w, 400, "richiesta login non valida")
		return
	}
	if wait := s.checkLoginBlocked(r, roleForRate); wait > 0 {
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf("troppi tentativi di login: riprova tra %d secondi", int(wait.Seconds())+1))
		return
	}
	var req loginReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, "richiesta login non valida")
		return
	}
	role := normalizeRole(req.Role)
	if wait := s.checkLoginBlocked(r, role); wait > 0 {
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf("troppi tentativi di login: riprova tra %d secondi", int(wait.Seconds())+1))
		return
	}
	// One verification at a time: parallel attempts used to pass the lockout
	// check together before the first failure was recorded, and each PBKDF2
	// evaluation occupies a CPU core needed by the monitoring engine.
	s.loginVerifyMu.Lock()
	if wait := s.checkLoginBlocked(r, role); wait > 0 {
		s.loginVerifyMu.Unlock()
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf("troppi tentativi di login: riprova tra %d secondi", int(wait.Seconds())+1))
		return
	}
	ok, migrated := s.State.CheckDashboardPasswordAndMigrate(role, req.Password)
	if !ok {
		s.recordLoginFailure(r, role)
	}
	s.loginVerifyMu.Unlock()
	if !ok {
		if s.State != nil {
			s.State.SecurityEvent("WARN", "Auth", "login fallito role="+role)
		}
		writeError(w, http.StatusUnauthorized, "credenziali non valide")
		return
	}
	s.recordLoginSuccess(r, role)
	if migrated && s.State != nil {
		s.State.SecurityEvent("INFO", "Auth", "hash password dashboard migrato a PBKDF2")
	}
	expires, err := s.issueSession(w, r, role)
	if err != nil {
		if s.State != nil {
			s.State.SecurityEvent("ERROR", "Auth", "generazione token sessione sicuro fallita")
		}
		writeError(w, http.StatusInternalServerError, "impossibile creare una sessione sicura")
		return
	}
	writeJSON(w, map[string]any{"ok": true, "role": role, "expiresAt": expires})
}

func (s *Server) authLogout(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodPost) {
		return
	}
	if c, err := r.Cookie(sessionCookieName(r)); err == nil {
		s.sessionMu.Lock()
		delete(s.sessions, c.Value)
		s.sessionMu.Unlock()
	}
	clearSessionCookie(w, r)
	writeJSON(w, apiOK{true})
}

func (s *Server) authMe(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	role, ok := s.requestRole(r)
	st := s.State.Settings()
	if !ok {
		role = ""
	} else {
		role = normalizeRole(role)
	}
	writeJSON(w, map[string]any{"authenticated": ok, "role": role, "requireAuth": st.DashboardRequireAuth, "adminPasswordSet": st.DashboardAdminPasswordHash != "", "mode": st.DashboardAccessMode})
}

func urlPort(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil {
		return ""
	}
	return u.Port()
}

func (s *Server) dashboardAccess(w http.ResponseWriter, r *http.Request) {
	// HTTPS is the only dashboard transport. LocalURL and HTTPSURL intentionally
	// point at the same native TLS listener; both are passed for API compatibility.
	writeJSON(w, s.State.DashboardAccessInfo(urlPort(s.LocalURL), s.LocalURL, s.LANURL, urlPort(s.HTTPSURL), s.HTTPSLocalURL, s.HTTPSLANURL))
}

func (s *Server) diagnostics(w http.ResponseWriter, r *http.Request) {
	// Diagnostics reports the native HTTPS dashboard port.
	writeJSON(w, s.State.Diagnostics(urlPort(s.URL), s.publicURL(), true, s.tokenFingerprint()))
}

func (s *Server) applicationHealth(w http.ResponseWriter, r *http.Request) {
	role, ok := s.requestRole(r)
	if !ok || normalizeRole(role) != "admin" {
		writeError(w, http.StatusForbidden, "Salute applicazione disponibile solo agli amministratori")
		return
	}
	health := s.State.ApplicationHealth()
	health["lan"] = s.clientStats()
	health["bind"] = s.BindIP
	health["accessMode"] = s.AccessMode
	health["localUrl"] = s.LocalURL
	health["lanUrl"] = s.LANURL
	health["httpsLocalUrl"] = s.HTTPSLocalURL
	health["httpsLanUrl"] = s.HTTPSLANURL
	writeJSON(w, health)
}

func (s *Server) appInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"name": "NOC Atlas", "version": core.Version, "url": s.publicURL(), "localUrl": s.LocalURL, "lanUrl": s.LANURL, "httpsLocalUrl": s.HTTPSLocalURL, "httpsLanUrl": s.HTTPSLANURL, "paths": s.State.Paths(), "security": map[string]any{"bind": s.BindIP, "accessMode": s.AccessMode, "remoteAccess": s.AccessMode, "tokenFingerprint": s.tokenFingerprint()}})
}
func (s *Server) appStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"ok": true, "version": core.Version, "url": s.publicURL(), "localUrl": s.LocalURL, "lanUrl": s.LANURL, "httpsLocalUrl": s.HTTPSLocalURL, "httpsLanUrl": s.HTTPSLANURL, "paths": s.State.Paths(), "latency": s.State.LatencyOverview(), "mtr": s.State.MTRStatus(), "security": map[string]any{"bind": s.BindIP, "accessMode": s.AccessMode, "remoteAccess": s.AccessMode, "tokenFingerprint": s.tokenFingerprint()}})
}
func (s *Server) shutdown(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	s.State.StopLatency()
	s.State.StopMTR()
	if err := s.State.Save(); err != nil {
		writeError(w, http.StatusInternalServerError, "salvataggio finale fallito: "+err.Error())
		return
	}
	writeJSON(w, apiOK{true})
	if s.Shutdown != nil {
		go s.Shutdown()
	}
}
func (s *Server) settings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, s.State.SanitizedSettings())
		return
	}
	if !method(w, r, http.MethodPost) {
		return
	}
	role, authenticated := s.requestRole(r)
	if !authenticated || normalizeRole(role) != "admin" {
		writeError(w, http.StatusForbidden, "impostazioni modificabili solo dagli amministratori")
		return
	}
	before := s.State.Settings()
	var st core.Settings
	if err := decode(r, &st); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Stored credentials change only through the password fields, which are
	// hashed by the server; hash and salt sent by a client are ignored.
	st.DashboardAdminPasswordHash, st.DashboardAdminPasswordSalt = "", ""
	st.DashboardReadOnlyPasswordHash, st.DashboardReadOnlyPasswordSalt = "", ""
	if s.State.CreateBackup("settings_update") == "" {
		writeError(w, http.StatusInternalServerError, "backup configurazione non riuscito: operazione annullata")
		return
	}
	if err := s.State.UpdateSettings(st); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	after := s.State.Settings()
	if securitySettingsChanged(before, after) {
		revoked := s.revokeAllSessions()
		expires, err := s.issueSession(w, r, "admin")
		if err != nil {
			clearSessionCookie(w, r)
			if s.State != nil {
				s.State.SecurityEvent("ERROR", "Auth", "impossibile ruotare la sessione dopo modifica impostazioni di sicurezza")
			}
			writeError(w, http.StatusInternalServerError, "impostazioni salvate, ma la sessione di sicurezza non è stata rigenerata: autenticarsi nuovamente")
			return
		}
		w.Header().Set("X-NOC-Session-Rotated", "1")
		w.Header().Set("X-NOC-Session-Expires", expires.UTC().Format(time.RFC3339))
		if s.State != nil {
			s.State.SecurityEvent("INFO", "Auth", fmt.Sprintf("sessioni revocate dopo modifica impostazioni di sicurezza: %d; sessione admin corrente ruotata", revoked))
		}
	}
	writeJSON(w, s.State.SanitizedSettings())
}

func (s *Server) i18n(w http.ResponseWriter, r *http.Request) {
	lang := strings.TrimPrefix(r.URL.Path, "/api/i18n/")
	lang = strings.TrimSuffix(lang, ".json")
	if lang != "it" && lang != "en" {
		writeError(w, 404, "lingua non disponibile")
		return
	}
	b, err := fs.ReadFile(s.Web, "i18n/"+lang+".json")
	if err != nil {
		writeError(w, 404, "file lingua non trovato")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(b)
}

func (s *Server) networkResolve(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Query().Get("host")
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "auto"
	}
	writeJSON(w, s.State.ResolveHost(host, mode))
}
func (s *Server) networkIPCapabilities(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.IPCapabilities())
}

func (s *Server) statusSummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.StatusSummary())
}

func (s *Server) statusWorstDestinations(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	writeJSON(w, s.State.WorstDestinations(period, queryLimit(r, 5)))
}
func (s *Server) statusRecentIncidents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.RecentIncidents(queryLimit(r, 5)))
}
func (s *Server) incidents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.Incidents("all"))
}
func (s *Server) incidentsOpen(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.Incidents("open"))
}
func (s *Server) incidentsResolved(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.Incidents("resolved"))
}
func (s *Server) incidentsExport(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ExportIncidentsTXT()
	download(w, name, "text/plain", data)
}
func (s *Server) incidentsAcknowledge(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	writeJSON(w, apiOK{true})
}

func (s *Server) incidentsByMonitor(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.IncidentsByMonitor(r.URL.Query().Get("id")))
}
func (s *Server) groups(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.State.StatusGroups()) }
func (s *Server) groupNoop(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	writeJSON(w, apiOK{true})
}

func (s *Server) performanceDiagnostics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.PerformanceDiagnostics())
}

func (s *Server) engineStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.EngineStats())
}

func (s *Server) operationsSummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.OperationsSummary())
}

func (s *Server) operationsCoverage(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.TargetCoverage())
}

func (s *Server) operationsScheduler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.SchedulerAudit())
}

func (s *Server) operationsGroups(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.GroupCoverage())
}

func (s *Server) operationsTargets(w http.ResponseWriter, r *http.Request) {
	limit := parseIntQuery(r, "limit", 50)
	filter := strings.TrimSpace(r.URL.Query().Get("filter"))
	writeJSON(w, map[string]any{"targets": s.State.OperationTargets(filter, limit), "updated": time.Now()})
}

func (s *Server) operationsReport(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.OperationsReportMD()
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, _ = w.Write(data)
}

func (s *Server) targetsInventory(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	group := strings.TrimSpace(r.URL.Query().Get("group"))
	writeJSON(w, s.State.TargetInventory(q, state, group))
}

func (s *Server) targetsInventoryExportCSV(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ExportTargetInventoryCSV(r.URL.Query().Get("q"), r.URL.Query().Get("state"), r.URL.Query().Get("group"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, _ = w.Write(data)
}

func (s *Server) targetsInventoryExportMD(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ExportTargetInventoryMarkdown(r.URL.Query().Get("q"), r.URL.Query().Get("state"), r.URL.Query().Get("group"))
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, _ = w.Write(data)
}

func (s *Server) reliabilitySummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.ReliabilitySummary())
}

func (s *Server) reliabilityTarget(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "id target richiesto")
		return
	}
	data, ok := s.State.TargetReliability(id)
	if !ok {
		writeError(w, http.StatusNotFound, "target non trovato")
		return
	}
	writeJSON(w, data)
}

func (s *Server) reliabilityReport(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ReliabilityReportMD(r.URL.Query().Get("id"))
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, _ = w.Write(data)
}

func (s *Server) reliabilityExportCSV(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ExportReliabilityCSV()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, _ = w.Write(data)
}

func (s *Server) reliabilityExternalPing(w http.ResponseWriter, r *http.Request) {
	role, ok := s.requestRole(r)
	if !ok || normalizeRole(role) != "admin" {
		writeError(w, http.StatusForbidden, "diagnostica esterna disponibile solo Admin")
		return
	}
	host := strings.TrimSpace(r.URL.Query().Get("host"))
	count := parseIntQuery(r, "count", 20)
	res, err := s.State.ExternalPingValidation(host, count)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, res)
}

func (s *Server) reliabilityExternalTrace(w http.ResponseWriter, r *http.Request) {
	role, ok := s.requestRole(r)
	if !ok || normalizeRole(role) != "admin" {
		writeError(w, http.StatusForbidden, "diagnostica esterna disponibile solo Admin")
		return
	}
	host := strings.TrimSpace(r.URL.Query().Get("host"))
	res, err := s.State.ExternalTraceValidation(host)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, res)
}

func (s *Server) latencySummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.LatencySummary())
}
func (s *Server) latencyChanges(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.LatencyChanges(r.URL.Query().Get("since")))
}
func (s *Server) latencyMonitorsLight(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.LatencySnapshots(false))
}
func (s *Server) latencyMonitors(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("history") == "1" {
		s.writeSnapshotsWithHistory(w)
		return
	}
	writeJSON(w, s.State.LatencySnapshots(false))
}

// writeSnapshotsWithHistory streams one monitor at a time: building the whole
// answer took 1.4-2 GB with 380-533 monitors, and any session can ask for it.
func (s *Server) writeSnapshotsWithHistory(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := s.State.WriteLatencySnapshotsCompact(w); err != nil {
		s.State.SecurityEvent("WARN", "API", "invio storico interrotto: "+err.Error())
	}
}
func (s *Server) latencyAdd(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var cfg core.MonitorConfig
	if err := decode(r, &cfg); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	snap, err := s.State.AddMonitor(cfg)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, snap)
}
func (s *Server) latencyUpdate(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var cfg core.MonitorConfig
	if err := decode(r, &cfg); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if err := s.State.UpdateMonitor(cfg); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}
func (s *Server) latencyDelete(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req deleteMonitorReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if s.State.CreateBackup("delete_monitor") == "" {
		writeError(w, http.StatusInternalServerError, "backup configurazione non riuscito: operazione annullata")
		return
	}
	if err := s.State.DeleteMonitorWithOptions(req.ID, req.DeleteHistory); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}

func (s *Server) latencyDeleteBatch(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req deleteMonitorsBatchReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if len(req.IDs) == 0 {
		writeError(w, 400, "nessuna destinazione selezionata")
		return
	}
	// The API remains bounded, but accepts a full 2000+ target selection.
	const maxBatchDeleteIDs = 5000
	if len(req.IDs) > maxBatchDeleteIDs {
		writeError(w, http.StatusBadRequest, "troppi monitor selezionati (massimo 5000 per operazione)")
		return
	}
	if s.State.CreateBackup("delete_monitors_batch") == "" {
		writeError(w, http.StatusInternalServerError, "impossibile creare backup prima della rimozione")
		return
	}
	deleted, failed, err := s.State.DeleteMonitorsBatchWithOptions(req.IDs, req.DeleteHistory)
	resp := deleteMonitorsBatchResp{OK: len(failed) == 0 && err == nil, Deleted: len(deleted), DeletedIDs: deleted, Failed: failed}
	if err != nil {
		resp.Error = "rimozione applicata in memoria, ma salvataggio non riuscito: " + err.Error()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
	}
	writeJSON(w, resp)
}
func (s *Server) latencyDuplicate(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	snap, err := s.State.DuplicateMonitor(req.ID)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, snap)
}
func (s *Server) latencyImport(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req core.ImportRequest
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if s.State.CreateBackup("import_latency_csv") == "" {
		writeError(w, http.StatusInternalServerError, "backup configurazione non riuscito: operazione annullata")
		return
	}
	writeJSON(w, s.State.ImportMonitorsRequest(req))
}
func (s *Server) latencyMonitorReset(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if err := s.State.ResetMonitor(req.ID); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}
func (s *Server) latencyGroupAction(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req groupActionReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if req.Action == "reset" || req.Action == "delete" {
		if s.State.CreateBackup("group_action_"+req.Action) == "" {
			writeError(w, http.StatusInternalServerError, "backup configurazione non riuscito: operazione annullata")
			return
		}
	}
	n, err := s.State.GroupAction(req.Group, req.Action)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "affected": n})
}
func (s *Server) latencyGroupPause(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req groupActionReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	n, err := s.State.GroupAction(req.Group, "stop")
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "affected": n})
}
func (s *Server) latencyGroupResume(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req groupActionReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	n, err := s.State.GroupAction(req.Group, "start")
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "affected": n})
}

func (s *Server) targetsSuspensionState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.TargetSuspensionStatus())
}
func (s *Server) targetsSuspensionSuspendAll(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	writeJSON(w, s.State.SuspendRunningLatencyTargets())
}
func (s *Server) targetsSuspensionResume(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	writeJSON(w, s.State.ResumeSuspendedLatencyTargets())
}

func (s *Server) latencyStart(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	s.State.StartLatency()
	writeJSON(w, apiOK{true})
}
func (s *Server) latencyStop(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	s.State.StopLatency()
	writeJSON(w, apiOK{true})
}
func (s *Server) latencyMonitorStart(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	s.State.StartMonitor(req.ID)
	writeJSON(w, apiOK{true})
}
func (s *Server) latencyMonitorStop(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	s.State.StopMonitor(req.ID)
	writeJSON(w, apiOK{true})
}
func (s *Server) latencyStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.LatencyOverview())
}
func (s *Server) latencyEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.Events())
}
func (s *Server) latencyGraphsReset(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req resetGraphsReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if !req.All && len(req.IDs) == 0 {
		writeError(w, 400, "nessuna destinazione selezionata")
		return
	}
	if len(req.IDs) > 2000 {
		writeError(w, 400, "troppi monitor selezionati")
		return
	}
	if s.State.CreateBackup("reset_latency_graphs") == "" {
		writeError(w, http.StatusInternalServerError, "backup configurazione non riuscito: operazione annullata")
		return
	}
	writeJSON(w, s.State.ResetLatencyGraphs(req.IDs, req.All, req.DeleteEvents))
}

func (s *Server) latencyHistory(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("monitorId")
	period := r.URL.Query().Get("period")
	if id == "" {
		s.writeSnapshotsWithHistory(w)
		return
	}
	writeJSON(w, s.State.LatencyHistory(id, period))
}
func (s *Server) latencyMonitorAnalytics(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	period := strings.TrimSpace(r.URL.Query().Get("period"))
	if period != "" {
		res, rows, ok := s.State.MonitorAnalyticsForPeriod(id, period)
		if !ok {
			writeError(w, 404, "monitor non trovato")
			return
		}
		writeJSON(w, map[string]any{"snapshot": res.Snapshot, "windows": res.Windows, "history": rows, "serverTime": time.Now().UTC()})
		return
	}
	res, ok := s.State.MonitorAnalytics(id)
	if !ok {
		writeError(w, 404, "monitor non trovato")
		return
	}
	writeJSON(w, res)
}
func (s *Server) latencyMonitorEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.MonitorEvents(r.URL.Query().Get("id")))
}
func (s *Server) latencyMonitorHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.MonitorHealth(r.URL.Query().Get("id")))
}
func (s *Server) latencyMonitorStatus(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	snap := s.State.MonitorSnapshot(id)
	if snap.ID == "" {
		writeError(w, 404, "monitor non trovato")
		return
	}
	writeJSON(w, snap)
}

func (s *Server) latencyMonitorOverview(w http.ResponseWriter, r *http.Request) {
	res, ok := s.State.MonitorOverview(r.URL.Query().Get("id"))
	if !ok {
		writeError(w, 404, "monitor non trovato")
		return
	}
	writeJSON(w, res)
}
func (s *Server) latencyMonitorDetails(w http.ResponseWriter, r *http.Request) {
	res, ok := s.State.MonitorDetails(r.URL.Query().Get("id"))
	if !ok {
		writeError(w, 404, "monitor non trovato")
		return
	}
	writeJSON(w, res)
}
func (s *Server) latencyMonitorTimeline(w http.ResponseWriter, r *http.Request) {
	res, ok := s.State.MonitorTimeline(r.URL.Query().Get("id"), r.URL.Query().Get("period"))
	if !ok {
		writeError(w, 404, "monitor non trovato")
		return
	}
	writeJSON(w, res)
}
func (s *Server) latencyMonitorLastError(w http.ResponseWriter, r *http.Request) {
	res, ok := s.State.MonitorLastError(r.URL.Query().Get("id"))
	if !ok {
		writeError(w, 404, "monitor non trovato")
		return
	}
	writeJSON(w, res)
}
func (s *Server) latencyMonitorUptime(w http.ResponseWriter, r *http.Request) {
	u, ok := s.State.MonitorUptime(r.URL.Query().Get("id"), r.URL.Query().Get("period"))
	if !ok {
		writeError(w, 404, "monitor non trovato")
		return
	}
	writeJSON(w, u)
}
func (s *Server) latencyHistoryExportCSV(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ExportLatencyHistoryCSV(r.URL.Query().Get("monitorId"), r.URL.Query().Get("period"))
	download(w, name, "text/csv", data)
}
func (s *Server) latencyHistoryExportJSON(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("monitorId")
	period := r.URL.Query().Get("period")
	data, _ := json.MarshalIndent(s.State.LatencyHistory(id, period), "", "  ")
	download(w, "LatencyHistory.json", "application/json", data)
}

func (s *Server) latencyHistoryStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.LatencyHistoryStatus(r.URL.Query().Get("monitorId")))
}

func (s *Server) latencyViewState(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, s.State.LatencyViewState())
		return
	}
	if !method(w, r, http.MethodPost) {
		return
	}
	var req core.LatencyViewState
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	out, err := s.State.SaveLatencyViewState(req)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, out)
}

func (s *Server) latencyHistoryRetention(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, s.State.LatencyHistoryStatus(r.URL.Query().Get("monitorId")))
		return
	}
	if !method(w, r, "POST") {
		return
	}
	var req struct {
		RetentionDays int  `json:"retentionDays"`
		Enabled       bool `json:"enabled"`
		Compact       bool `json:"compact"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	st, err := s.State.SetHistoryRetention(req.RetentionDays, req.Enabled, req.Compact)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, st)
}

func (s *Server) latencyHistoryCompact(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	if err := s.State.FlushLatencyHistory(); err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}

func (s *Server) latencyGraphData(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("monitorId")
	period := r.URL.Query().Get("period")
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		metric = "latency"
	}
	rows := s.State.LatencyHistory(id, period)
	writeJSON(w, map[string]any{"ok": true, "monitorId": id, "period": period, "metric": metric, "points": rows})
}

func buildLatencyGraphCSV(id, period, metric string, snap core.MonitorSnapshot, rows []core.HistoryBucket) []byte {
	var b bytes.Buffer
	cw := csv.NewWriter(&b)
	_ = cw.Write([]string{"MonitorID", "MonitorName", "Host", "Period", "Metric", "Timestamp", "LatencyMs", "JitterMs", "PacketLoss", "Status", "Error", "Sent", "Received", "Lost", "MinLatencyMs", "MaxLatencyMs"})
	for _, row := range rows {
		lost := uint64(0)
		if row.Sent > row.Received {
			lost = row.Sent - row.Received
		}
		_ = cw.Write([]string{
			core.CSVSafe(id),
			core.CSVSafe(snap.Name),
			core.CSVSafe(snap.Host),
			core.CSVSafe(period),
			core.CSVSafe(metric),
			row.Start.Format("2006-01-02T15:04:05Z07:00"),
			fmt.Sprint(row.AvgLatencyMs),
			fmt.Sprint(row.AvgJitterMs),
			core.FormatPercent(row.LossPercent, 2),
			core.CSVSafe(row.Status),
			core.CSVSafe(snap.LastError),
			fmt.Sprint(row.Sent),
			fmt.Sprint(row.Received),
			fmt.Sprint(lost),
			fmt.Sprint(row.MinLatencyMs),
			fmt.Sprint(row.MaxLatencyMs),
		})
	}
	cw.Flush()
	return b.Bytes()
}

func (s *Server) latencyGraphExportCSV(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("monitorId")
	period := r.URL.Query().Get("period")
	metric := r.URL.Query().Get("metric")
	if period == "" {
		period = "6h"
	}
	if metric == "" {
		metric = "latency"
	}
	snap := s.State.MonitorSnapshot(id)
	rows := s.State.LatencyHistory(id, period)
	name := fmt.Sprintf("LatencyGraph_%s_%s_%s.csv", strings.NewReplacer("/", "_", "\\", "_", ":", "_", " ", "_").Replace(snap.Host), period, metric)
	download(w, name, "text/csv", buildLatencyGraphCSV(id, period, metric, snap, rows))
}

func (s *Server) latencyGraphExportJSON(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("monitorId")
	period := r.URL.Query().Get("period")
	metric := r.URL.Query().Get("metric")
	if period == "" {
		period = "6h"
	}
	if metric == "" {
		metric = "latency"
	}
	snap := s.State.MonitorSnapshot(id)
	data, _ := json.MarshalIndent(map[string]any{"monitorId": id, "monitorName": snap.Name, "host": snap.Host, "period": period, "metric": metric, "points": s.State.LatencyHistory(id, period)}, "", "  ")
	name := fmt.Sprintf("LatencyGraph_%s_%s_%s.json", strings.NewReplacer("/", "_", "\\", "_", ":", "_", " ", "_").Replace(snap.Host), period, metric)
	download(w, name, "application/json", data)
}

func (s *Server) latencyReportMD(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ExportLatencyReportMD(r.URL.Query().Get("monitorId"), r.URL.Query().Get("period"))
	download(w, name, "text/markdown", data)
}
func (s *Server) latencyExportCSV(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ExportLatencyCSV()
	download(w, name, "text/csv", data)
}
func (s *Server) latencyExportJSON(w http.ResponseWriter, r *http.Request) {
	downloadHeaders(w, "LatencyHistory.json", "application/json")
	if err := s.State.WriteLatencySnapshotsJSON(w); err != nil {
		s.State.SecurityEvent("WARN", "Export", "export JSON interrotto: "+err.Error())
	}
}
func (s *Server) latencyExportTXT(w http.ResponseWriter, r *http.Request) {
	rows := s.State.LatencySnapshots(false)
	var b strings.Builder
	for _, r := range rows {
		fmt.Fprintf(&b, "%s %s %s latency=%dms loss=%s%% uptime=%s%%\n", r.Name, r.Host, r.State, r.LastLatencyMs, core.FormatPercent(r.LossPercent, 1), core.FormatPercent(r.UptimePercent, 1))
	}
	download(w, "LatencyMonitor.txt", "text/plain", []byte(b.String()))
}
func (s *Server) latencyEventsExportTXT(w http.ResponseWriter, r *http.Request) {
	data, name := s.State.ExportLatencyEventsTXT()
	download(w, name, "text/plain", data)
}

func (s *Server) mtrTargets(w http.ResponseWriter, r *http.Request) {
	include := r.URL.Query().Get("history") == "1"
	writeJSON(w, s.State.MTRTargetOverview(include))
}
func (s *Server) mtrTargetAdd(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var cfg core.MTRTargetConfig
	if err := decode(r, &cfg); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	snap, err := s.State.AddMTRTarget(cfg)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, snap)
}
func (s *Server) mtrTargetUpdate(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var cfg core.MTRTargetConfig
	if err := decode(r, &cfg); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if err := s.State.UpdateMTRTarget(cfg); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}
func (s *Server) mtrTargetDelete(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if err := s.State.DeleteMTRTarget(req.ID); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}
func (s *Server) mtrTargetDuplicate(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	snap, err := s.State.DuplicateMTRTarget(req.ID)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, snap)
}
func (s *Server) mtrTargetImport(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req core.ImportRequest
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, s.State.ImportMTRTargets(req.Content))
}
func (s *Server) mtrTargetStart(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if err := s.State.StartMTRTarget(req.ID); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}
func (s *Server) mtrTargetStop(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	if err := decode(r, &req); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if err := s.State.StopMTRTarget(req.ID); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}
func (s *Server) mtrStartAll(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	writeJSON(w, map[string]any{"ok": true, "affected": s.State.StartAllMTRTargets()})
}
func (s *Server) mtrStopAll(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	writeJSON(w, map[string]any{"ok": true, "affected": s.State.StopAllMTRTargets()})
}
func (s *Server) mtrStatus(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("multi") == "1" {
		writeJSON(w, s.State.MTRTargetOverview(true))
		return
	}
	writeJSON(w, s.State.MTRStatus())
}
func (s *Server) mtrStart(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var cfg core.MTRConfig
	if err := decode(r, &cfg); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if err := s.State.StartMTR(cfg); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, apiOK{true})
}
func (s *Server) mtrStop(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	s.State.StopMTR()
	writeJSON(w, apiOK{true})
}
func (s *Server) mtrReset(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	s.State.ResetMTR()
	writeJSON(w, apiOK{true})
}
func (s *Server) mtrHops(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.MTRStatus().Hops)
}
func (s *Server) mtrReport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	id := r.URL.Query().Get("id")
	_, _ = w.Write([]byte(s.State.MTRReportForTarget(id, "txt")))
}
func (s *Server) mtrSession(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.MTRStatus())
}
func (s *Server) mtrSessions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.State.MTRSessions())
}
func (s *Server) mtrSessionSave(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var req idReq
	_ = decode(r, &req)
	var name string
	var err error
	if req.ID != "" {
		name, err = s.State.SaveMTRTargetSession(req.ID)
	} else {
		name, err = s.State.SaveMTRSession()
	}
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "name": name})
}
func (s *Server) mtrExportCSV(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("targets") == "1" {
		data, name := s.State.ExportMTRTargetsCSV()
		download(w, name, "text/csv", data)
		return
	}
	data, name := s.State.ExportMTRCSV()
	download(w, name, "text/csv", data)
}
func (s *Server) mtrExportJSON(w http.ResponseWriter, r *http.Request) {
	data, _ := json.MarshalIndent(s.State.MTRStatus(), "", "  ")
	download(w, "WinMTR_Session.json", "application/json", data)
}
func (s *Server) mtrExportTXT(w http.ResponseWriter, r *http.Request) {
	download(w, "WinMTR_Report.txt", "text/plain", []byte(s.State.MTRReportForTarget(r.URL.Query().Get("id"), "txt")))
}
func (s *Server) mtrExportMD(w http.ResponseWriter, r *http.Request) {
	download(w, "WinMTR_Report.md", "text/markdown", []byte(s.State.MTRReportForTarget(r.URL.Query().Get("id"), "md")))
}

func download(w http.ResponseWriter, name, contentType string, data []byte) {
	downloadHeaders(w, name, contentType)
	_, _ = w.Write(data)
}

func downloadHeaders(w http.ResponseWriter, name, contentType string) {
	name = sanitizeDownloadName(name)
	w.Header().Set("Content-Type", contentType+"; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
}

func sanitizeDownloadName(name string) string {
	name = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(name, "\\", "_"), "/", "_"))
	if name == "" || name == "." || name == ".." {
		return "export.dat"
	}
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "._-")
	if out == "" {
		out = "export.dat"
	}
	if len(out) > 120 {
		out = out[:120]
	}
	return out
}
