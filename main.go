package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"nocmaterialpro.local/suite/internal/core"
	"nocmaterialpro.local/suite/internal/server"
)

//go:embed web/*
var embeddedFiles embed.FS

func main() {
	webFS, err := fs.Sub(embeddedFiles, "web")
	if err != nil {
		log.Fatal(err)
	}

	dataDir := core.DefaultDataDir()
	safeMode := hasArg("--security-safe-mode")
	noBrowser := safeMode || hasArg("--no-browser")
	releaseInstance, acquiredInstance, guardErr := acquireSingleInstance()
	if guardErr != nil {
		fmt.Printf("Avviso single-instance guard non disponibile: %v. Continuo senza bloccare l'avvio.\n", guardErr)
	} else if !acquiredInstance {
		existingURL := configuredPrimaryLocalURLFromDisk(dataDir)
		fmt.Printf("NOC Atlas risulta gia in esecuzione. Non avvio una seconda istanza. Dashboard: %s\n", existingURL)
		if !noBrowser {
			_ = openBrowser(existingURL)
		}
		return
	} else if releaseInstance != nil {
		defer releaseInstance()
	}
	// The mutex above is per Windows session. A second session (RDP, fast user
	// switching) starting the same folder would write the same files.
	releaseData, dataFree := acquireDataDirLock(dataDir)
	if !dataFree {
		existingURL := configuredPrimaryLocalURLFromDisk(dataDir)
		fmt.Printf("La cartella dati e gia in uso da un'altra istanza di NOC Atlas. Dashboard: %s\n", existingURL)
		if !noBrowser {
			_ = openBrowser(existingURL)
		}
		return
	}
	defer releaseData()
	// Initialize the application state only after the single-instance lock has
	// been acquired. A duplicate launch therefore cannot start writers, create
	// migration backups or touch the live runtime state before it exits.
	state := core.NewAppState(dataDir)
	strictPort := hasArg("--strict-port") || hasArg("--no-port-fallback")
	lanPlugPlay := hasArg("--lan-plug-play") || hasArg("--lan-auto")
	if safeMode {
		fmt.Printf("Security Safe Mode attivo: bind forzato su 127.0.0.1, token rigenerato, browser automatico disabilitato.\n")
	}
	shutdown := make(chan struct{})
	var shutdownOnce sync.Once
	token, err := randomToken()
	if err != nil {
		log.Fatalf("impossibile generare token API sicuro: %v", err)
	}

	applyStartupSetup(state, safeMode)
	settingsAtStart := state.Settings()
	accessMode := strings.ToLower(settingsAtStart.DashboardAccessMode)
	if accessMode == "" {
		accessMode = "local"
	}

	bindIP, port := desiredBind(settingsAtStart, safeMode)
	if (hasArg("--lan") || hasArg("--lan-8080") || lanPlugPlay) && !safeMode {
		bindIP = "0.0.0.0"
		accessMode = "lan"
		if hasArg("--lan-8080") || lanPlugPlay {
			if port == 0 {
				port = 8080
			}
		}
	}
	if v := argValue("--access-mode="); v != "" && !safeMode {
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "local" || v == "lan" || v == "remote" {
			accessMode = v
		}
	}
	if v := argValue("--bind="); v != "" && !safeMode {
		bindIP = v
		if v != "127.0.0.1" && v != "localhost" && accessMode != "remote" {
			accessMode = "lan"
		}
	}
	if v := argValue("--port="); v != "" && !safeMode {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 65535 {
			port = n
		}
	}
	advertisedLANIP := strings.TrimSpace(os.Getenv("NOC_LAN_IP"))
	if v := argValue("--lan-ip="); v != "" && !safeMode {
		advertisedLANIP = strings.TrimSpace(v)
	}
	// NOC Atlas v1.0.0 HTTPS-only transport closure:
	// plaintext HTTP is not started, not exposed on loopback, and cannot be
	// re-enabled by settings or command-line compatibility flags.
	transportMode := "https"
	httpsPort := port
	if v := argValue("--https-port="); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 65535 {
			httpsPort = n
		}
	}
	// --port remains a compatibility alias for the single HTTPS listener.
	if v := argValue("--port="); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 65535 {
			httpsPort = n
		}
	}
	tlsCertFile := strings.TrimSpace(settingsAtStart.DashboardTLSCertFile)
	tlsKeyFile := strings.TrimSpace(settingsAtStart.DashboardTLSKeyFile)
	if v := argValue("--tls-cert="); v != "" {
		tlsCertFile = strings.TrimSpace(v)
	}
	if v := argValue("--tls-key="); v != "" {
		tlsKeyFile = strings.TrimSpace(v)
	}
	bindIP, httpsPort, accessMode, lanSafetyFallback := enforceSafeLANAccess(bindIP, httpsPort, accessMode, state.Settings(), safeMode)
	if lanSafetyFallback {
		fmt.Printf("Accesso LAN richiesto senza Password Admin configurata: fallback sicuro su 127.0.0.1. Imposta prima la Password Admin oppure usa AVVIA_LAN_PRODUZIONE.cmd.\n")
	}

	httpsLn, listenLog, err := listenHTTPSDashboard(bindIP, httpsPort, strictPort || hasArg("--https-strict-port"))
	if err != nil {
		log.Fatalf("impossibile aprire listener HTTPS su %s:%d: %v", bindIP, httpsPort, err)
	}
	httpsActualPort := listenerPort(httpsLn)
	actualHTTPSBind := effectiveBindFromAddr(httpsLn.Addr().String(), bindIP)
	lanCandidates := lanIPv4Candidates()
	lanHost := selectLANHost(advertisedLANIP, lanCandidates)
	httpsLocalURL := fmt.Sprintf("https://127.0.0.1:%s/", httpsActualPort)
	httpsLANURL := ""
	if actualHTTPSBind != "127.0.0.1" && lanHost != "" {
		httpsLANURL = fmt.Sprintf("https://%s:%s/", lanHost, httpsActualPort)
	}
	if actualHTTPSBind == "127.0.0.1" {
		accessMode = "local"
	} else if accessMode == "" || accessMode == "local" {
		accessMode = "lan"
	}

	tlsSettings := settingsAtStart
	tlsSettings.DashboardTLSCertFile = tlsCertFile
	tlsSettings.DashboardTLSKeyFile = tlsKeyFile
	certFile, keyFile, tlsMode, tlsRegenerated, err := tlsMaterialForSettings(tlsSettings, dataDir, advertisedLANIP)
	if err != nil {
		_ = httpsLn.Close()
		log.Fatalf("HTTPS obbligatorio: TLS non inizializzato: %v", err)
	}
	tlsCertFile = certFile
	tlsKeyFile = keyFile

	httpsPortInt, _ := strconv.Atoi(httpsActualPort)
	st := state.Settings()
	settingsChanged := false
	if st.DashboardTransportMode != "https" || !st.DashboardHTTPSEnabled || st.DashboardPort != 0 {
		st.DashboardTransportMode = "https"
		st.DashboardHTTPSEnabled = true
		st.DashboardPort = 0
		settingsChanged = true
	}
	if httpsPortInt > 0 && st.DashboardHTTPSPort != httpsPortInt {
		st.DashboardHTTPSPort = httpsPortInt
		settingsChanged = true
	}
	if st.DashboardAccessMode != accessMode || st.DashboardBindIP != actualHTTPSBind {
		st.DashboardAccessMode = accessMode
		st.DashboardBindIP = actualHTTPSBind
		settingsChanged = true
	}
	if settingsChanged {
		if err := state.UpdateSettings(st); err != nil {
			fmt.Printf("Avviso: impostazioni HTTPS effettive non salvate: %v\n", err)
		}
	}

	preferredLocalURL := httpsLocalURL
	preferredLANURL := httpsLANURL
	// Keep the bootstrap secret out of the request target: URL fragments are
	// never sent to the server or the Service Worker request cache.
	bootstrapURL := preferredLocalURL + "#token=" + token

	srv := server.New(state, webFS, token, func() { shutdownOnce.Do(func() { close(shutdown) }) })
	srv.URL = preferredLocalURL
	srv.LocalURL = httpsLocalURL
	srv.LANURL = httpsLANURL
	srv.HTTPSURL = httpsLocalURL
	srv.HTTPSLocalURL = httpsLocalURL
	srv.HTTPSLANURL = httpsLANURL
	srv.BindIP = actualHTTPSBind
	srv.AccessMode = accessMode
	appHandler := srv.Handler()
	httpsServer := &http.Server{
		Handler:           appHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       3 * time.Minute,
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       75 * time.Second,
		MaxHeaderBytes:    1 << 20,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}

	go func() {
		if err := httpsServer.ServeTLS(httpsLn, tlsCertFile, tlsKeyFile); err != nil && err != http.ErrServerClosed {
			log.Printf("server HTTPS error: %v", err)
		}
	}()

	paths := state.Paths()
	writeLANAccessLog(paths.LogDir, listenLog, actualHTTPSBind, httpsLocalURL, httpsLANURL, httpsLocalURL, httpsLANURL, preferredLocalURL, preferredLANURL, lanHost, lanCandidates, accessMode, transportMode)
	fmt.Printf("NOC Atlas %s\n", core.Version)
	fmt.Printf("Transport mode: HTTPS only\n")
	fmt.Printf("GUI locale HTTPS: %s (%s", httpsLocalURL, tlsMode)
	if tlsRegenerated {
		fmt.Printf(", certificato locale generato/aggiornato")
	}
	fmt.Printf(")\n")
	if accessMode != "local" {
		if httpsLANURL != "" {
			fmt.Printf("Dashboard LAN HTTPS: %s (certificato locale/custom)\n", httpsLANURL)
		}
		fmt.Printf("Accesso LAN/VPN principale: %s\n", preferredLANURL)
		fmt.Printf("Tailscale: accesso diretto HTTPS tramite IP Tailscale o MagicDNS sulla porta %s; nessun backend HTTP e attivo.\n", httpsActualPort)
		if advertisedLANIP != "" {
			fmt.Printf("LAN IP forzato: %s\n", advertisedLANIP)
		}
		if len(lanCandidates) > 0 {
			fmt.Printf("IP LAN rilevati: %s\n", strings.Join(lanCandidates, ", "))
		}
		fmt.Printf("Accesso remoto sicuro: usare VPN privata, Tailscale, WireGuard o ZeroTier.\n")
	}
	fmt.Printf("Server HTTPS bind: %s\n", actualHTTPSBind)
	fmt.Printf("Access mode effettiva: %s\n", accessMode)
	fmt.Printf("Data dir: %s\n", paths.DataDir)
	fmt.Printf("Export dir: %s\n", paths.ExportDir)
	fmt.Printf("Reports dir: %s\n", paths.ReportsDir)
	fmt.Printf("Token bootstrap locale monouso attivo.\n")
	if !noBrowser {
		if err := openBrowser(bootstrapURL); err != nil {
			fmt.Printf("Non riesco ad aprire automaticamente il browser: %v\nApri manualmente con bootstrap monouso: %s\n", err, bootstrapURL)
		}
	} else {
		fmt.Printf("Browser automatico disabilitato. Apri manualmente con bootstrap monouso: %s\n", bootstrapURL)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	select {
	case <-stop:
	case <-shutdown:
	}
	// Stop accepting new requests first, but let in-flight API/export operations
	// finish cleanly before stopping engines and persisting state.
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	_ = httpsServer.Shutdown(shutdownCtx)
	cancelShutdown()
	state.StopLatency()
	state.StopMTR()
	if err := state.Save(); err != nil {
		log.Printf("salvataggio finale incompleto: %v", err)
	}
}

func configuredPrimaryLocalURLFromDisk(dataDir string) string {
	var st core.Settings
	b, err := os.ReadFile(filepath.Join(dataDir, "settings.json"))
	if err == nil {
		_ = json.Unmarshal(b, &st)
	}
	return configuredPrimaryLocalURL(st)
}

func configuredPrimaryLocalURL(st core.Settings) string {
	port := st.DashboardHTTPSPort
	if port <= 0 || port > 65535 {
		port = 55281
	}
	return fmt.Sprintf("https://127.0.0.1:%d/", port)
}
func applyStartupSetup(state *core.AppState, safeMode bool) {
	if safeMode || !hasArg("--lan-setup") {
		return
	}
	password := strings.TrimSpace(os.Getenv("NOC_ADMIN_PASSWORD"))
	defer os.Unsetenv("NOC_ADMIN_PASSWORD")
	if password == "" {
		fmt.Printf("--lan-setup richiesto, ma variabile NOC_ADMIN_PASSWORD vuota: password admin non aggiornata.\n")
		return
	}
	st := state.Settings()
	st.DashboardAccessMode = "lan"
	st.DashboardBindIP = "0.0.0.0"
	st.DashboardRequireAuth = true
	st.DashboardAdminPassword = password
	if v := argValue("--port="); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 65535 {
			st.DashboardHTTPSPort = n
		}
	}
	if v := argValue("--https-port="); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 65535 {
			st.DashboardHTTPSPort = n
		}
	}
	if hasArg("--lan-8080") {
		st.DashboardHTTPSPort = 8080
	}
	st.DashboardPort = 0
	st.DashboardTransportMode = "https"
	st.DashboardHTTPSEnabled = true
	if err := state.UpdateSettings(st); err != nil {
		fmt.Printf("LAN setup non salvato: %v\n", err)
		return
	}
	fmt.Printf("LAN setup salvato: bind 0.0.0.0, porta HTTPS %d, password admin configurata.\n", st.DashboardHTTPSPort)
}

func listenNetworkForBind(bindIP string) string {
	bind := strings.TrimSpace(strings.ToLower(bindIP))
	if bind == "" {
		return "tcp"
	}
	if bind == "localhost" || bind == "127.0.0.1" || bind == "0.0.0.0" {
		return "tcp4"
	}
	if ip := net.ParseIP(strings.Trim(bind, "[]")); ip != nil {
		if ip.To4() != nil {
			return "tcp4"
		}
		return "tcp6"
	}
	return "tcp"
}

func listenHTTPSDashboard(bindIP string, port int, strictPort bool) (net.Listener, []string, error) {
	if port < 0 || port > 65535 {
		port = 55281
	}
	attempts := []string{fmt.Sprintf("Avvio listener HTTPS richiesto bind=%s porta=%d strict=%v", bindIP, port, strictPort)}
	try := func(p int) (net.Listener, error) {
		return net.Listen(listenNetworkForBind(bindIP), net.JoinHostPort(bindIP, strconv.Itoa(p)))
	}
	ln, err := try(port)
	if err == nil {
		attempts = append(attempts, fmt.Sprintf("OK bind %s:%d", bindIP, port))
		return ln, attempts, nil
	}
	attempts = append(attempts, fmt.Sprintf("KO bind %s:%d: %v", bindIP, port, err))
	if strictPort {
		return nil, attempts, err
	}
	for _, candidate := range []int{55281, 5443, 18443, 28443} {
		if candidate == port {
			continue
		}
		ln, err = try(candidate)
		if err == nil {
			attempts = append(attempts, fmt.Sprintf("OK fallback bind %s:%d", bindIP, candidate))
			return ln, attempts, nil
		}
		attempts = append(attempts, fmt.Sprintf("KO fallback bind %s:%d: %v", bindIP, candidate, err))
	}
	ln, err = net.Listen(listenNetworkForBind(bindIP), net.JoinHostPort(bindIP, "0"))
	if err == nil {
		attempts = append(attempts, fmt.Sprintf("OK fallback bind %s:%s", bindIP, listenerPort(ln)))
		return ln, attempts, nil
	}
	attempts = append(attempts, fmt.Sprintf("KO fallback bind %s:0: %v", bindIP, err))
	return nil, attempts, err
}

func listenerPort(ln net.Listener) string {
	_, p, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		return ""
	}
	return p
}

func writeLANAccessLog(logDir string, attempts []string, bindIP, localURL, lanURL, httpsLocalURL, httpsLANURL, primaryLocalURL, primaryLANURL, lanHost string, candidates []string, accessMode, transportMode string) {
	if logDir == "" {
		return
	}
	_ = os.MkdirAll(logDir, 0755)
	var b strings.Builder
	b.WriteString("============================================================\n")
	b.WriteString(time.Now().Format(time.RFC3339) + "\n")
	b.WriteString("version=" + core.Version + "\n")
	b.WriteString("accessMode=" + accessMode + "\n")
	b.WriteString("transportMode=" + transportMode + "\n")
	b.WriteString("bindFinal=" + bindIP + "\n")
	b.WriteString("localURL=" + localURL + "\n")
	b.WriteString("lanURL=" + lanURL + "\n")
	b.WriteString("httpsLocalURL=" + httpsLocalURL + "\n")
	b.WriteString("httpsLANURL=" + httpsLANURL + "\n")
	b.WriteString("primaryLocalURL=" + primaryLocalURL + "\n")
	b.WriteString("primaryLANURL=" + primaryLANURL + "\n")
	b.WriteString("lanHost=" + lanHost + "\n")
	b.WriteString("candidates=" + strings.Join(candidates, ", ") + "\n")
	for _, line := range attempts {
		b.WriteString(line + "\n")
	}
	_ = os.WriteFile(filepath.Join(logDir, "lan_access.log"), []byte(b.String()), 0644)
	f, err := os.OpenFile(filepath.Join(logDir, "lan_access_history.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		_, _ = f.WriteString(b.String())
		_ = f.Close()
	}
}

func effectiveBindFromAddr(addr string, requested string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return requested
	}
	if host == "" || host == "::" || host == "[::]" {
		if requested != "127.0.0.1" {
			return "0.0.0.0"
		}
		return "127.0.0.1"
	}
	return host
}

func desiredBind(st core.Settings, safeMode bool) (string, int) {
	if safeMode {
		// Security Safe Mode deliberately keeps an ephemeral HTTPS loopback port so
		// it cannot collide with the normal dashboard listener.
		return "127.0.0.1", 0
	}
	port := st.DashboardHTTPSPort
	if port <= 0 || port > 65535 {
		port = 55281
	}
	if strings.ToLower(st.DashboardAccessMode) == "local" || st.DashboardAccessMode == "" {
		return "127.0.0.1", port
	}
	if st.DashboardAdminPasswordHash == "" {
		fmt.Printf("Accesso LAN/remoto richiesto ma password admin non configurata. Fallback su 127.0.0.1.\n")
		return "127.0.0.1", port
	}
	bind := strings.TrimSpace(st.DashboardBindIP)
	if bind == "" || bind == "localhost" || bind == "127.0.0.1" {
		bind = "0.0.0.0"
	}
	return bind, port
}

func enforceSafeLANAccess(bindIP string, port int, accessMode string, st core.Settings, safeMode bool) (string, int, string, bool) {
	if safeMode {
		return "127.0.0.1", 0, "local", bindIP != "127.0.0.1" || strings.ToLower(strings.TrimSpace(accessMode)) != "local"
	}
	mode := strings.ToLower(strings.TrimSpace(accessMode))
	bind := strings.ToLower(strings.TrimSpace(bindIP))
	nonLocalMode := mode == "lan" || mode == "remote"
	nonLocalBind := bind != "" && bind != "127.0.0.1" && bind != "localhost"
	if (nonLocalMode || nonLocalBind) && strings.TrimSpace(st.DashboardAdminPasswordHash) == "" {
		// v10.0.39 security hardening: command-line LAN shortcuts must not
		// override the safer settings path. Without a configured Admin password,
		// never expose the dashboard on 0.0.0.0 or any LAN address.
		return "127.0.0.1", 0, "local", true
	}
	return bindIP, port, accessMode, false
}

type lanCandidate struct {
	IP    string
	Score int
}

func selectLANHost(forced string, candidates []string) string {
	forced = strings.TrimSpace(forced)
	if forced != "" {
		if ip := net.ParseIP(forced); ip != nil && ip.To4() != nil && !ip.IsLoopback() {
			return forced
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

func lanIPv4Candidates() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var found []lanCandidate
	seen := map[string]bool{}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(iface.Name)
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			v4 := ip.To4()
			if v4 == nil || v4.IsLoopback() {
				continue
			}
			if !v4.IsPrivate() && !(v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127) {
				continue
			}
			ipText := v4.String()
			if seen[ipText] {
				continue
			}
			seen[ipText] = true
			score := lanIPScore(v4, name, len(iface.HardwareAddr) > 0)
			found = append(found, lanCandidate{IP: ipText, Score: score})
		}
	}
	// Simple insertion sort keeps imports unchanged and ordering deterministic.
	for i := 1; i < len(found); i++ {
		j := i
		for j > 0 && found[j].Score > found[j-1].Score {
			found[j], found[j-1] = found[j-1], found[j]
			j--
		}
	}
	out := make([]string, 0, len(found))
	for _, c := range found {
		out = append(out, c.IP)
	}
	return out
}

func lanIPScore(ip net.IP, ifaceName string, hasMAC bool) int {
	v4 := ip.To4()
	if v4 == nil {
		return 0
	}
	score := 0
	// Prefer normal home/office LAN addresses. WSL/Hyper-V/Docker often expose
	// 172.16.0.0/12 first, which is reachable only from the PC and breaks phones.
	if v4[0] == 192 && v4[1] == 168 {
		score += 300
	} else if v4[0] == 10 {
		score += 260
	} else if v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31 {
		score += 120
	} else if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
		// Tailscale/CGNAT VPN address: useful, but not the first LAN URL.
		score += 80
	}
	if hasMAC {
		score += 30
	}
	virtualWords := []string{"virtual", "vethernet", "hyper-v", "wsl", "docker", "vmware", "virtualbox", "npcap", "loopback"}
	for _, w := range virtualWords {
		if strings.Contains(ifaceName, w) {
			score -= 250
		}
	}
	physicalWords := []string{"wi-fi", "wifi", "wireless", "wlan", "ethernet", "realtek", "intel", "marvell", "aqtion", "killer", "mediatek", "qualcomm"}
	for _, w := range physicalWords {
		if strings.Contains(ifaceName, w) {
			score += 80
			break
		}
	}
	return score
}

func hasArg(name string) bool {
	for _, arg := range os.Args[1:] {
		if arg == name {
			return true
		}
	}
	return false
}

func argValue(prefix string) string {
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, prefix) {
			return strings.TrimPrefix(arg, prefix)
		}
	}
	return ""
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto/rand: %w", err)
	}
	return hex.EncodeToString(b), nil
}
