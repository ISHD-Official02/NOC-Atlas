package core

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"nocmaterialpro.local/suite/internal/network"
)

const Version = "1.0.0-stable"

const (
	stateUP          = "UP"
	stateDown        = "DOWN"
	stateWarning     = "WARNING"
	stateTimeout     = "TIMEOUT"
	stateDNSError    = "DNS ERROR"
	stateHighLatency = "HIGH LATENCY"
	statePaused      = "PAUSED"
	stateWait        = "WAIT"
	stateUnknown     = "UNKNOWN"
)

type monitorRuntime struct {
	cfg                    MonitorConfig
	state                  string
	lastLatency            int64
	lastLatencyExact       float64
	currentRTTAvailable    bool
	rttSource              string
	currentJitterAvailable bool
	minLatency             int64
	minLatencyExact        float64
	maxLatency             int64
	maxLatencyExact        float64
	totalLatency           int64
	totalLatencyExact      float64
	jitter                 int64
	jitterExact            float64
	prevLatency            int64
	prevLatencyExact       float64
	sent                   uint64
	received               uint64
	failureStreak          int
	downtime               time.Duration
	lastDownStarted        time.Time
	lastCheck              time.Time
	nextCheck              time.Time
	lastError              string
	resolvedIP             string
	ipFamily               string
	timeoutStreak          int
	dnsErrorStreak         int
	downEvents             int
	timeoutCount           uint64
	dnsErrorCount          uint64
	schedulerSkipCount     uint64
	backpressureSkipCount  uint64
	lateSampleCount        uint64
	expiredBeforeSendCount uint64
	noSampleCount          uint64
	lastScheduledAt        time.Time
	lastSentAt             time.Time
	lastReceivedAt         time.Time
	lastCompletedAt        time.Time
	schedulerDelay         time.Duration
	maxSchedulerDelay      time.Duration
	jitterTotal            int64
	jitterTotalExact       float64
	jitterCount            uint64
	maxJitter              int64
	maxJitterExact         float64
	stateSince             time.Time
	history                []HistoryPoint
	cancel                 context.CancelFunc
	running                bool
	inFlight               bool
	waitingFirstSample     bool
	// epoch identifies the configuration a probe was sent for; historyResetAt
	// is the boundary before which queued samples must not reach the disk.
	epoch          uint64
	historyResetAt time.Time
	resident       *residentCache
}

type hopRuntime struct {
	FinalEcho        bool
	UnconfirmedSent  uint64
	Hop              int
	Hostname         string
	IP               string
	Sent             uint64
	Received         uint64
	BestMs           int64
	WorstMs          int64
	TotalMs          int64
	LastMs           int64
	PrevMs           int64
	JitterMs         int64
	BestMsExact      float64
	WorstMsExact     float64
	TotalMsExact     float64
	LastMsExact      float64
	PrevMsExact      float64
	PreviousRTTValid bool
	JitterAvailable  bool
	JitterMsExact    float64
	Status           string
	LastError        string
	RouteChanges     int
	Responders       []hopResponder
}

// mtrTargetRuntime is the V1.2 multi-target WinMTR runtime. Each target owns its
// cancellation context, hop table, history ring and events.
type mtrTargetRuntime struct {
	// End-to-end evidence is accumulated once per completed trace, separately
	// from TTL-specific rows. An unconfirmed trace is not a lost target probe.
	endToEnd         mtrEndToEnd
	cycleEvidence    mtrCycleEvidence
	lastConfirmedTTL int
	cfg              MTRTargetConfig
	cancel           context.CancelFunc
	running          bool
	status           MTRStatus
	hops             map[int]*hopRuntime
	events           []MTREvent
	history          []MTRPoint
	lastError        string
	stoppedAt        time.Time
	retentionTimer   *time.Timer
}

type logWriteRequest struct {
	LogDir   string
	FileName string
	Line     string
	Level    string
}

type mtrDNSCacheEntry struct {
	Hostname  string
	ExpiresAt time.Time
}

type AppState struct {
	saveMu     sync.Mutex
	mu         sync.RWMutex
	dataDir    string
	exportDir  string
	reportsDir string
	backupDir  string
	logDir     string
	startedAt  time.Time
	settings   Settings
	monitors   map[string]*monitorRuntime
	events     []Event
	running    bool

	// v10.0.23: Safe Target Suspension Controls. This is intentionally
	// separate from StopLatency/StartLatency and remembers only targets that
	// were actually running when the manual suspension was requested. It keeps
	// destination configs, history and Packet Loss RAW counters untouched.
	targetSuspensionActive      bool
	targetSuspensionIDs         map[string]bool
	targetSuspensionChangedAt   time.Time
	targetSuspensionLastMessage string

	sem       chan struct{}
	alertLast map[string]time.Time

	mtrCancel           context.CancelFunc
	mtrStatus           MTRStatus
	mtrEndToEnd         mtrEndToEnd
	mtrCycleEvidence    mtrCycleEvidence
	mtrLastConfirmedTTL int
	mtrStoppedAt        time.Time
	mtrHops             map[int]*hopRuntime
	mtrEvents           []MTREvent

	mtrTargets     map[string]*mtrTargetRuntime
	mtrActiveID    string
	mtrSem         chan struct{}
	mtrActivePings int
	mtrQueuedPings int
	mtrDNSMu       sync.Mutex
	mtrDNSCache    map[string]mtrDNSCacheEntry
	mtrDNSPending  map[string]bool

	lastHistoryFlush                    time.Time
	lastHistorySave                     time.Time
	lastHistoryCompaction               time.Time
	historyIOMu                         sync.Mutex
	pendingHistory                      map[string][]HistoryPoint
	historyFlushRunning                 bool
	historyPersisted                    uint64
	historyCompacted                    uint64
	historyDropped                      uint64
	historyMigrated                     int
	memorySamples                       []memoryHealthSample
	healthStorageMu                     sync.Mutex
	healthStorageCachedAt               time.Time
	healthHistoryBytes                  int64
	healthLogBytes                      int64
	healthReportBytes                   int64
	healthFreeDiskBytes                 uint64
	activePings                         int
	queuedPings                         int
	completedPings                      uint64
	delayedChecks                       uint64
	skippedPings                        uint64
	lastBackpressureAt                  time.Time
	schedulerBurstMax                   int
	latencySchedulerCancel              context.CancelFunc
	latencySchedulerRunning             bool
	schedulerSamplesPlanned             uint64
	schedulerSamplesSent                uint64
	schedulerSamplesReplied             uint64
	schedulerSamplesTimeout             uint64
	schedulerSamplesDNSError            uint64
	schedulerSamplesExpired             uint64
	schedulerSpacing                    time.Duration
	schedulerCycleDuration              time.Duration
	schedulerCycleOverrun               uint64
	schedulerCycles                     uint64
	schedulerStartedAt                  time.Time
	schedulerGeneration                 uint64
	schedulerExpectedSpacing            time.Duration
	schedulerEffectiveSpacing           time.Duration
	schedulerCurrentCycleTargetCount    int
	schedulerPlannedThisCycle           uint64
	schedulerCompletedThisCycle         uint64
	schedulerSamplesSkippedScheduler    uint64
	schedulerSamplesSkippedBackpressure uint64
	schedulerSamplesNoSample            uint64
	schedulerSamplesAlreadyInFlight     uint64
	schedulerSamplesWaitingFirstSample  uint64
	schedulerSamplesDNSPending          uint64
	importBatchActive                   bool
	warmupActive                        bool
	lastReplanReason                    string
	lastReplanAt                        time.Time
	schedulerWatchdogRepairs            uint64
	schedulerWatchdogLastRepair         time.Time
	logQueue                            chan logWriteRequest
	logDropped                          uint64

	lastAPIAt  time.Time
	errorCount int
	lastError  string

	eventsRevision      uint64
	eventsSavedRevision uint64
	monitorEpoch        uint64
	// deletedHistory marks monitors removed while a history batch was being
	// written. At most one batch exists, so it is cleared when that batch ends.
	deletedHistory map[string]bool
}

func NewAppState(dataDir string) *AppState {
	s := &AppState{
		dataDir:             dataDir,
		exportDir:           filepath.Join(dataDir, "exports"),
		reportsDir:          filepath.Join(dataDir, "reports"),
		backupDir:           filepath.Join(dataDir, "backup"),
		logDir:              filepath.Join(dataDir, "logs"),
		startedAt:           time.Now(),
		settings:            defaultSettings(),
		monitors:            map[string]*monitorRuntime{},
		events:              make([]Event, 0, defaultSettings().EventMemoryLimit),
		targetSuspensionIDs: map[string]bool{},
		pendingHistory:      map[string][]HistoryPoint{},
		sem:                 make(chan struct{}, defaultSettings().MaxConcurrentPings),
		alertLast:           map[string]time.Time{},
		mtrHops:             map[int]*hopRuntime{},
		mtrEvents:           make([]MTREvent, 0, 200),
		mtrStatus:           MTRStatus{Config: MTRConfig{IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, ResolveDNS: false, Mode: "auto", PacketSize: 32}},
		mtrTargets:          map[string]*mtrTargetRuntime{},
		mtrSem:              make(chan struct{}, defaultSettings().MaxConcurrentMTR),
		mtrDNSCache:         map[string]mtrDNSCacheEntry{},
		mtrDNSPending:       map[string]bool{},
	}
	_ = s.ensureDirs()
	if !strings.HasSuffix(os.Args[0], ".test") {
		s.logQueue = make(chan logWriteRequest, 4096)
		go s.logWriter()
	}
	s.prepareV8MigrationBackup()
	_ = s.Load()
	// A fresh portable install must keep the complete runtime data scaffold
	// (settings/events/export/screenshots/history/log paths) while starting with
	// zero user destinations. Create only missing state files and never overwrite
	// an existing installation.
	_ = s.ensureBaselineDataFiles()
	if !strings.HasSuffix(os.Args[0], ".test") {
		s.startLatencySchedulerContinuityWatchdog()
		s.startStorageMaintenance()
	}
	return s
}

func defaultSettings() Settings {
	return Settings{Language: "it", LayoutMode: "Comfortable", UITheme: "hybrid", SidebarMode: "expanded", SidebarWidthPx: 236, DefaultLatencyIntervalSec: 30, MaxConcurrentPings: 24, UIRefreshMs: 1000, HistoryLimit: 3000, InMemoryHistoryPoints: 2400, EventMemoryLimit: 500, MTRHistoryMemoryLimit: 600, MTRCompletedRetentionMin: 60, LogRetentionDays: 14, MaxLANClients: 12, PerformanceProfile: "Balanced", ReliabilityMode: true, HighLatencyMs: 150, LossThreshold: 20, AlertAfterFailures: 2, AlertCooldownSec: 60, EnableSound: false, MaxConcurrentMTR: 2, GraphPoints: 220, ChartXAxisMode: "clean", ChartYAxisMode: "auto", MonitorView: "standard", MTRTableLayout: "auto", SaveLatencyHistory: true, HistoryRetentionDays: 30, CompactOldHistory: true, DashboardAccessMode: "local", DashboardBindIP: "127.0.0.1", DashboardPort: 0, DashboardTransportMode: "https", DashboardHTTPSEnabled: true, DashboardHTTPSPort: 55281, DashboardSessionTimeoutMin: 60, DashboardRequireAuth: false, EnableAutoTrace: false, MaxConcurrentAutoTrace: 2, MobileNavMode: "autohide"}
}

func randomSalt() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

const dashboardPBKDF2Iterations = 210000

func passwordHash(salt, password string) string {
	sum := sha256.Sum256([]byte(salt + ":" + password))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	if iter <= 0 {
		iter = dashboardPBKDF2Iterations
	}
	key, err := pbkdf2.Key(sha256.New, string(password), salt, iter, keyLen)
	if err != nil {
		return nil // callers treat a missing key as a failed verification
	}
	return key
}

func hashDashboardPassword(password string) (salt, hash string) {
	saltBytes := make([]byte, 16)
	if _, err := rand.Read(saltBytes); err != nil {
		return "", ""
	}
	derived := pbkdf2SHA256([]byte(password), saltBytes, dashboardPBKDF2Iterations, 32)
	if len(derived) != 32 {
		return "", ""
	}
	salt = "pbkdf2-v1"
	hash = fmt.Sprintf("pbkdf2-sha256$v1$iter=%d$%s$%s", dashboardPBKDF2Iterations, base64.RawURLEncoding.EncodeToString(saltBytes), base64.RawURLEncoding.EncodeToString(derived))
	return salt, hash
}

func dashboardPasswordOK(password, salt, hash string) bool {
	ok, _ := dashboardPasswordOKWithLegacy(password, salt, hash)
	return ok
}

func dashboardPasswordOKWithLegacy(password, salt, hash string) (bool, bool) {
	if strings.TrimSpace(password) == "" || hash == "" {
		return false, false
	}
	if strings.HasPrefix(hash, "pbkdf2-sha256$") {
		parts := strings.Split(hash, "$")
		if len(parts) != 5 || parts[1] != "v1" || !strings.HasPrefix(parts[2], "iter=") {
			return false, false
		}
		iter, err := strconv.Atoi(strings.TrimPrefix(parts[2], "iter="))
		if err != nil || iter < 100000 || iter > 1000000 {
			return false, false
		}
		saltBytes, err := base64.RawURLEncoding.DecodeString(parts[3])
		if err != nil || len(saltBytes) < 8 {
			return false, false
		}
		expected, err := base64.RawURLEncoding.DecodeString(parts[4])
		if err != nil || len(expected) == 0 {
			return false, false
		}
		calc := pbkdf2SHA256([]byte(password), saltBytes, iter, len(expected))
		return subtle.ConstantTimeCompare(calc, expected) == 1, false
	}
	if salt == "" {
		return false, false
	}
	calc := passwordHash(salt, password)
	if len(calc) != len(hash) {
		return false, true
	}
	return subtle.ConstantTimeCompare([]byte(calc), []byte(hash)) == 1, true
}

func DefaultDataDir() string {
	exe, err := os.Executable()
	if err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "data")
		if os.MkdirAll(candidate, 0755) == nil {
			test := filepath.Join(candidate, ".write_test")
			if os.WriteFile(test, []byte("ok"), 0644) == nil {
				_ = os.Remove(test)
				return candidate
			}
		}
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		cfg = os.TempDir()
	}
	return filepath.Join(cfg, "NOCMaterialProSuite")
}

func (s *AppState) ensureDirs() error {
	for _, d := range []string{s.dataDir, filepath.Join(s.dataDir, "settings"), s.exportDir, s.reportsDir, filepath.Join(s.reportsDir, "sessions"), filepath.Join(s.dataDir, "history"), filepath.Join(s.dataDir, "history", "monitors"), filepath.Join(s.exportDir, "screenshots"), s.backupDir, s.logDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}
	return nil
}

// ensureBaselineDataFiles keeps the portable data directory structurally
// complete from the first launch without seeding demo/default destinations.
// Existing files are deliberately never replaced: this function is safe for
// in-place upgrades and preserves the user's monitors, WinMTR targets, events
// and settings.
func (s *AppState) ensureBaselineDataFiles() error {
	if err := s.ensureDirs(); err != nil {
		return err
	}
	type baselineFile struct {
		name  string
		value any
	}
	files := []baselineFile{
		{name: "settings.json", value: s.settings},
		{name: "monitors.json", value: []MonitorConfig{}},
		{name: "mtr_targets.json", value: []MTRTargetConfig{}},
		{name: "events.json", value: []Event{}},
	}
	for _, item := range files {
		path := filepath.Join(s.dataDir, item.name)
		if _, err := os.Stat(path); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := writeJSONAtomic(path, item.value); err != nil {
			return err
		}
	}
	return nil
}

func (s *AppState) prepareV8MigrationBackup() {
	marker := filepath.Join(s.backupDir, ".v8_migration_backup_done")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	hasData := false
	for _, name := range []string{"settings.json", "monitors.json", "mtr_targets.json", "events.json"} {
		if _, err := os.Stat(filepath.Join(s.dataDir, name)); err == nil {
			hasData = true
			break
		}
	}
	backupPath := ""
	if hasData {
		backupPath = s.CreateBackup("v7.0.6_pre_v8_migration")
		if backupPath == "" {
			return
		}
	}
	message := "No existing configuration files required backup."
	if backupPath != "" {
		message = "Pre-v8 configuration backup: " + backupPath + "\nLegacy history files are backed up individually during JSONL migration."
	}
	_ = os.WriteFile(marker, []byte(message+"\n"), 0644)
}

func cleanupFilesOlderThan(dir string, days int) {
	if days <= 0 {
		return
	}
	cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
}

func (s *AppState) Paths() PathsInfo {
	return PathsInfo{DataDir: s.dataDir, ExportDir: s.exportDir, ReportsDir: s.reportsDir, BackupDir: s.backupDir, LogDir: s.logDir}
}

func sanitizeLogText(v string) string {
	v = strings.ReplaceAll(v, "\r", " ")
	v = strings.ReplaceAll(v, "\n", " ")
	if len(v) > 1000 {
		v = truncateUTF8(v, 1000) + "..."
	}
	return v
}

func (s *AppState) SecurityEvent(level, module, message string) {
	line := fmt.Sprintf("%s [%s] %s %s\n", time.Now().Format(time.RFC3339), strings.ToUpper(level), module, sanitizeLogText(message))
	// v9.0.3: security/access events are best-effort and non-blocking too.
	// A burst of unauthorized requests must never stall the monitor engine/API.
	if s.logQueue != nil {
		req := logWriteRequest{LogDir: s.logDir, FileName: "security.log", Line: line, Level: strings.ToUpper(level)}
		select {
		case s.logQueue <- req:
		default:
			s.mu.Lock()
			s.logDropped++
			s.mu.Unlock()
		}
		return
	}
	appendLogLine(s.logDir, "security.log", line)
}

func (s *AppState) log(level, module, monitorID, monitor, status, format string, args ...any) {
	ev := Event{Time: time.Now(), Level: strings.ToUpper(level), Module: module, MonitorID: monitorID, Monitor: monitor, Status: status, Message: fmt.Sprintf(format, args...)}
	// Newest first, shifted in place: readers always receive a copy.
	s.events = append(s.events, Event{})
	copy(s.events[1:], s.events)
	s.events[0] = ev
	s.eventsRevision++
	limit := s.settings.EventMemoryLimit
	if limit <= 0 {
		limit = 500
	}
	if len(s.events) > limit {
		s.events = s.events[:limit]
	}
	if ev.Level == "ERROR" || ev.Level == "CRITICAL" {
		s.errorCount++
		s.lastError = ev.Message
	}
	line := fmt.Sprintf("%s [%s] %s %s %s\n", ev.Time.Format(time.RFC3339), ev.Level, ev.Module, sanitizeLogText(ev.Monitor), sanitizeLogText(ev.Message))
	// v9.0.3: never perform disk I/O while callers may hold the main state lock.
	// The in-memory event list above remains synchronous; file writes are best-effort
	// and non-blocking so a burst of 300+ state changes cannot stall ICMP scheduling/API.
	if s.logQueue != nil {
		req := logWriteRequest{LogDir: s.logDir, FileName: "events.log", Line: line, Level: ev.Level}
		select {
		case s.logQueue <- req:
		default:
			s.logDropped++
		}
	}
}

func (s *AppState) logWriter() {
	for req := range s.logQueue {
		primary := strings.TrimSpace(req.FileName)
		if primary == "" {
			primary = "events.log"
		}
		appendLogLine(req.LogDir, primary, req.Line)
		if primary != "app.log" {
			appendLogLine(req.LogDir, "app.log", req.Line)
		}
		if (req.Level == "ERROR" || req.Level == "CRITICAL") && primary != "errors.log" {
			appendLogLine(req.LogDir, "errors.log", req.Line)
		}
	}
}

func appendLogLine(logDir, file, line string) {
	_ = os.MkdirAll(logDir, 0755)
	path := filepath.Join(logDir, file)
	if info, err := os.Stat(path); err == nil && info.Size() > 5*1024*1024 {
		_ = os.Remove(path + ".5")
		for i := 4; i >= 1; i-- {
			old := fmt.Sprintf("%s.%d", path, i)
			if _, err := os.Stat(old); err == nil {
				_ = os.Rename(old, fmt.Sprintf("%s.%d", path, i+1))
			}
		}
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}
func (s *AppState) RecordError(module string, err any) {
	msg := fmt.Sprintf("%v", err)
	s.mu.Lock()
	s.log("ERROR", module, "", "", "PANIC", "%s", msg)
	s.mu.Unlock()
}

func (s *AppState) TouchAPI() {
	s.mu.Lock()
	s.lastAPIAt = time.Now()
	s.mu.Unlock()
}

func (s *AppState) LastAPIAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastAPIAt
}

func (s *AppState) alert(level, module, key, monitorID, monitor, status, msg string) {
	cool := time.Duration(s.settings.AlertCooldownSec) * time.Second
	if cool <= 0 {
		cool = 60 * time.Second
	}
	alertKey := module + ":" + key + ":" + status
	if t, ok := s.alertLast[alertKey]; ok && time.Since(t) < cool && level != "RECOVERY" {
		return
	}
	s.alertLast[alertKey] = time.Now()
	s.log(level, module, monitorID, monitor, status, "%s", msg)
}

func (s *AppState) backupFile(path string) {
	if _, err := os.Stat(path); err != nil {
		return
	}
	_ = os.MkdirAll(s.backupDir, 0755)
	name := filepath.Base(path) + "." + time.Now().Format("20060102_150405") + ".bak"
	in, err := os.Open(path)
	if err != nil {
		return
	}
	defer in.Close()
	out, err := os.Create(filepath.Join(s.backupDir, name))
	if err != nil {
		return
	}
	defer out.Close()
	_, _ = io.Copy(out, in)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func (s *AppState) readJSONWithBackup(path string, v any) error {
	b, err := readFileRetry(path)
	if errors.Is(err, os.ErrNotExist) && recoverInterruptedReplace(path) {
		b, err = readFileRetry(path)
	}
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// Present but unreadable: use the last good copy, touch nothing.
			if bak, bakErr := os.ReadFile(path + ".bak"); bakErr == nil && json.Unmarshal(bak, v) == nil {
				return nil
			}
		}
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		// First try a same-folder .bak copy. This is important for history/view-state
		// files because they are restored during startup without user interaction.
		if bak, bakErr := os.ReadFile(path + ".bak"); bakErr == nil {
			if unmarshalErr := json.Unmarshal(bak, v); unmarshalErr == nil {
				s.backupFile(path)
				_ = os.Rename(path, path+".corrupt."+time.Now().Format("20060102_150405"))
				// Restore the main file now: a crash before the next Save
				// would otherwise leave no active copy.
				_ = copyFile(path+".bak", path)
				return nil
			}
		}
		s.backupFile(path)
		_ = os.Rename(path, path+".corrupt."+time.Now().Format("20060102_150405"))
		return err
	}
	return nil
}

func (s *AppState) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.ensureDirs()
	var settings Settings
	if err := s.readJSONWithBackup(filepath.Join(s.dataDir, "settings.json"), &settings); err == nil {
		s.settings = normalizeSettings(settings)
	} else {
		s.settings = normalizeSettings(s.settings)
	}
	s.sem = make(chan struct{}, s.settings.MaxConcurrentPings)

	var cfgs []MonitorConfig
	if err := s.readJSONWithBackup(filepath.Join(s.dataDir, "monitors.json"), &cfgs); err == nil {
		for _, cfg := range cfgs {
			normalizeMonitor(&cfg, s.settings)
			s.monitors[cfg.ID] = newMonitor(cfg, memoryHistoryLimitFor(s.settings, len(s.monitors)))
		}
	}
	s.loadPersistentLatencyHistoryLocked()
	var targets []MTRTargetConfig
	if err := s.readJSONWithBackup(filepath.Join(s.dataDir, "mtr_targets.json"), &targets); err == nil {
		for _, cfg := range targets {
			normalizeMTRTarget(&cfg)
			s.mtrTargets[cfg.ID] = newMTRTarget(cfg, s.settings.MTRHistoryMemoryLimit)
			if s.mtrActiveID == "" {
				s.mtrActiveID = cfg.ID
			}
		}
	}

	var events []Event
	if err := s.readJSONWithBackup(filepath.Join(s.dataDir, "events.json"), &events); err == nil {
		limit := s.settings.EventMemoryLimit
		if limit <= 0 {
			limit = 500
		}
		if len(events) > limit {
			events = events[:limit]
		}
		s.events = events
	}
	cleanupFilesOlderThan(s.logDir, s.settings.LogRetentionDays)
	return nil
}

func (s *AppState) Save() error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.mu.RLock()
	settings := s.settings
	cfgs := make([]MonitorConfig, 0, len(s.monitors))
	for _, m := range s.monitors {
		cfgs = append(cfgs, m.cfg)
	}
	targets := make([]MTRTargetConfig, 0, len(s.mtrTargets))
	for _, t := range s.mtrTargets {
		targets = append(targets, t.cfg)
	}
	events := append([]Event(nil), s.events...)
	eventsRevision := s.eventsRevision
	s.mu.RUnlock()
	sort.Slice(cfgs, func(i, j int) bool { return strings.ToLower(cfgs[i].Name) < strings.ToLower(cfgs[j].Name) })
	sort.Slice(targets, func(i, j int) bool { return strings.ToLower(targets[i].Name) < strings.ToLower(targets[j].Name) })
	if err := s.ensureDirs(); err != nil {
		return err
	}
	historyErr := s.FlushLatencyHistory()
	if historyErr != nil {
		s.mu.Lock()
		s.log("ERROR", "History", "", "", "SAVE", "flush storico fallito: %v", historyErr)
		s.mu.Unlock()
	}
	eventsErr := writeJSONAtomic(filepath.Join(s.dataDir, "events.json"), events)
	if eventsErr == nil {
		s.mu.Lock()
		s.eventsSavedRevision = eventsRevision
		s.mu.Unlock()
	}
	return firstErr(
		historyErr,
		writeJSONAtomic(filepath.Join(s.dataDir, "settings.json"), settings),
		writeJSONAtomic(filepath.Join(s.dataDir, "monitors.json"), cfgs),
		writeJSONAtomic(filepath.Join(s.dataDir, "mtr_targets.json"), targets),
		eventsErr,
	)
}

func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func writeJSONAtomic(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, b, 0600)
}

// writeFileAtomic is intentionally conservative for the portable Windows build:
// it writes to a same-folder temp file, fsyncs it, keeps a .bak copy when a
// previous file exists, and replaces the destination in a single step.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		if err := copyFile(path, path+".bak"); err != nil {
			return err
		}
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
	if err := replaceFileAtomic(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (s *AppState) historyDir() string {
	return filepath.Join(s.dataDir, "history", "monitors")
}

func (s *AppState) historyFile(id string) string {
	return filepath.Join(s.historyDir(), safeFileName(id)+"_history.json")
}

func (s *AppState) latencyViewStateFile() string {
	return filepath.Join(s.dataDir, "settings", "latency_view_state.json")
}

func normalizeLatencyViewState(st LatencyViewState) LatencyViewState {
	switch strings.ToLower(st.SelectedPeriod) {
	case "15m", "1h", "3h", "6h", "12h", "24h", "7d", "30d":
		st.SelectedPeriod = strings.ToLower(st.SelectedPeriod)
	default:
		if _, _, ok := CustomHistoryRange(st.SelectedPeriod); !ok {
			st.SelectedPeriod = "6h"
		}
	}
	switch strings.ToLower(st.AnimationMode) {
	case "auto", "reduced", "off":
		st.AnimationMode = strings.ToLower(st.AnimationMode)
	default:
		st.AnimationMode = "auto"
	}
	if st.LastOpenedAt.IsZero() {
		st.LastOpenedAt = time.Now()
	}
	return st
}

func (s *AppState) LatencyViewState() LatencyViewState {
	st := LatencyViewState{SelectedPeriod: "6h", AnimationMode: "auto", LastOpenedAt: time.Now()}
	if err := s.readJSONWithBackup(s.latencyViewStateFile(), &st); err != nil {
		st.Message = "Stato vista Latenze non ancora generato."
	}
	st = normalizeLatencyViewState(st)
	s.mu.RLock()
	defer s.mu.RUnlock()
	if st.SelectedMonitorID != "" {
		if _, ok := s.monitors[st.SelectedMonitorID]; !ok {
			st.SelectedMonitorID = ""
			st.Message = "Monitor precedente non disponibile: seleziona un monitor."
		}
	}
	if st.SelectedMonitorID == "" && len(s.monitors) > 0 {
		ids := make([]string, 0, len(s.monitors))
		for id := range s.monitors {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		st.SelectedMonitorID = ids[0]
	}
	return st
}

func (s *AppState) SaveLatencyViewState(st LatencyViewState) (LatencyViewState, error) {
	st = normalizeLatencyViewState(st)
	st.LastOpenedAt = time.Now()
	s.mu.RLock()
	if st.SelectedMonitorID != "" {
		if _, ok := s.monitors[st.SelectedMonitorID]; !ok {
			st.SelectedMonitorID = ""
		}
	}
	s.mu.RUnlock()
	path := s.latencyViewStateFile()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return st, err
	}
	if _, err := os.Stat(path); err == nil {
		_ = copyFile(path, path+".bak")
	}
	return st, writeJSONAtomic(path, st)
}

func (s *AppState) historyStreamFile(id string) string {
	return filepath.Join(s.historyDir(), safeFileName(id)+"_history.jsonl")
}

func memoryHistoryLimitFor(st Settings, monitorCount int) int {
	limit := st.InMemoryHistoryPoints
	if limit <= 0 {
		limit = 2400
	}
	// Automatic safety ceiling for large installations. Older samples remain on
	// disk and are loaded only for the selected monitor/time range.
	if monitorCount >= 300 && limit > 900 {
		limit = 900
	} else if monitorCount >= 200 && limit > 1200 {
		limit = 1200
	} else if monitorCount >= 100 && limit > 1800 {
		limit = 1800
	}
	if limit < 120 {
		limit = 120
	}
	if limit > 20000 {
		limit = 20000
	}
	return limit
}

func appendBoundedHistory(points []HistoryPoint, point HistoryPoint, limit int) []HistoryPoint {
	if limit <= 0 {
		limit = 2400
	}
	// Respect a lower scale limit, including the actual backing store.
	if cap(points) > limit {
		n := minInt(len(points), limit-1)
		bounded := make([]HistoryPoint, n, limit)
		copy(bounded, points[len(points)-n:])
		points = bounded
	}
	if len(points) < limit {
		if len(points) == cap(points) {
			capacity := minInt(limit, maxInt(1, 2*cap(points)))
			grown := make([]HistoryPoint, len(points), capacity)
			copy(grown, points)
			points = grown
		}
		return append(points, point)
	}
	copy(points, points[1:])
	points[len(points)-1] = point
	return points
}

func normalizeHistoryPoint(p HistoryPoint, cfg MonitorConfig) HistoryPoint {
	if p.MonitorID == "" {
		p.MonitorID = cfg.ID
	}
	if p.MonitorName == "" {
		p.MonitorName = cfg.Name
	}
	if p.Host == "" {
		p.Host = cfg.Host
	}
	if p.IntervalSec <= 0 {
		p.IntervalSec = cfg.IntervalMs / 1000
	}
	return p
}

func (s *AppState) loadPersistentLatencyHistoryLocked() {
	if !s.settings.SaveLatencyHistory {
		return
	}
	limit := memoryHistoryLimitFor(s.settings, len(s.monitors))
	for id, m := range s.monitors {
		if migrated, err := s.migrateLegacyHistoryToJSONL(id, m.cfg); err == nil && migrated {
			s.historyMigrated++
		}
		points, err := readHistoryTailJSONL(s.historyStreamFile(id), limit, m.cfg, s.settings)
		if err != nil {
			continue
		}
		m.history = points
		if len(points) > 0 {
			last := points[len(points)-1]
			m.lastCheck = last.Time
			m.lastLatency = last.Latency
			m.lastLatencyExact = last.LatencyExactMs
			m.currentRTTAvailable = historyPointICMPReceived(last) && last.Latency >= 0
			m.rttSource = last.RTTSource
			m.state = last.Status
			m.lastError = last.Error
			m.ipFamily = last.IPFamily
		}
	}
}

func normalizeHistoryPoints(points []HistoryPoint, cfg MonitorConfig, st Settings) []HistoryPoint {
	if len(points) == 0 {
		return points
	}
	cutoff := time.Now().Add(-time.Duration(st.HistoryRetentionDays) * 24 * time.Hour)
	limit := memoryHistoryLimitFor(st, 0)
	out := make([]HistoryPoint, 0, minInt(len(points), limit))
	for _, p := range points {
		if p.Time.IsZero() || p.Time.Before(cutoff) {
			continue
		}
		p = normalizeHistoryPoint(p, cfg)
		out = appendBoundedHistory(out, p, limit)
	}
	return out
}

func persistentHistoryLimit(cfg MonitorConfig, st Settings) int {
	// Kept for compatibility with the existing call sites. In v8 this is the
	// recent in-memory window only; full retention is provided by JSONL storage.
	return memoryHistoryLimitFor(st, 0)
}

func (s *AppState) migrateLegacyHistoryToJSONL(id string, cfg MonitorConfig) (bool, error) {
	streamPath := s.historyStreamFile(id)
	if info, err := os.Stat(streamPath); err == nil && info.Size() > 0 {
		return false, nil
	}
	legacyPath := s.historyFile(id)
	in, err := os.Open(legacyPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(streamPath), 0755); err != nil {
		return false, err
	}
	_ = copyFile(legacyPath, legacyPath+".v7.0.6.rollback.bak")
	tmp, err := os.CreateTemp(filepath.Dir(streamPath), ".history-migrate-*.tmp")
	if err != nil {
		return false, err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		_ = tmp.Close()
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	dec := json.NewDecoder(bufio.NewReaderSize(in, 256*1024))
	tok, err := dec.Token()
	if err != nil {
		return false, fmt.Errorf("lettura storico legacy: %w", err)
	}
	if tok != json.Delim('[') {
		return false, fmt.Errorf("formato storico legacy non valido: atteso array JSON")
	}
	writer := bufio.NewWriterSize(tmp, 256*1024)
	enc := json.NewEncoder(writer)
	cutoff := time.Now().Add(-time.Duration(s.settings.HistoryRetentionDays) * 24 * time.Hour)
	for dec.More() {
		var point HistoryPoint
		if err := dec.Decode(&point); err != nil {
			return false, err
		}
		if point.Time.IsZero() || point.Time.Before(cutoff) {
			continue
		}
		point = normalizeHistoryPoint(point, cfg)
		if err := enc.Encode(point); err != nil {
			return false, err
		}
	}
	if _, err := dec.Token(); err != nil {
		return false, err
	}
	if err := writer.Flush(); err != nil {
		return false, err
	}
	if err := tmp.Sync(); err != nil {
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}
	if err := replaceFileAtomic(tmpName, streamPath); err != nil {
		return false, err
	}
	ok = true
	return true, nil
}

func readHistoryTailJSONL(path string, limit int, cfg MonitorConfig, st Settings) ([]HistoryPoint, error) {
	if limit <= 0 {
		limit = 2400
	}
	cutoff := time.Now().Add(-time.Duration(st.HistoryRetentionDays) * 24 * time.Hour)
	reverse := make([]HistoryPoint, 0, minInt(16, limit))
	shared := historyInterner{}
	_, err := streamHistoryJSONL(path, cutoff, func(point HistoryPoint) bool {
		point = normalizeHistoryPoint(point, cfg)
		shared.point(&point)
		reverse = append(reverse, point)
		return len(reverse) < limit
	})
	if err != nil {
		return nil, err
	}
	out := make([]HistoryPoint, len(reverse))
	for i := range reverse {
		out[len(reverse)-1-i] = reverse[i]
	}
	return out, nil
}

func pendingHistoryLimitFor(st Settings, monitorCount int) int {
	// The disk writer normally drains only a few points per monitor. This bound
	// exists for prolonged disk failures or a stalled storage device, preventing
	// the recovery queue itself from becoming a memory leak. It still retains a
	// generous recent backlog (at least 600 points per monitor).
	limit := memoryHistoryLimitFor(st, monitorCount)
	if limit < 600 {
		limit = 600
	}
	if limit > 2400 {
		limit = 2400
	}
	return limit
}

func (s *AppState) queueHistoryPointLocked(id string, point HistoryPoint) {
	if !s.settings.SaveLatencyHistory {
		return
	}
	if s.pendingHistory == nil {
		s.pendingHistory = map[string][]HistoryPoint{}
	}
	limit := pendingHistoryLimitFor(s.settings, len(s.monitors))
	rows := s.pendingHistory[id]
	if len(rows) >= limit {
		s.historyDropped += uint64(len(rows) - limit + 1)
	}
	s.pendingHistory[id] = appendBoundedHistory(rows, point, limit)
}

// Apply the existing overflow policy on retry as well as enqueue.
func (s *AppState) restorePendingHistoryLocked(batch map[string][]HistoryPoint) {
	limit := pendingHistoryLimitFor(s.settings, len(s.monitors))
	for id, older := range batch {
		if s.deletedHistory[id] {
			continue // deleted meanwhile: do not write it back
		}
		newer := s.pendingHistory[id]
		total := len(older) + len(newer)
		if total == 0 {
			continue
		}
		drop := maxInt(0, total-limit)
		s.historyDropped += uint64(drop)
		rows := make([]HistoryPoint, 0, total-drop)
		if drop < len(older) {
			rows = append(rows, older[drop:]...)
			rows = append(rows, newer...)
		} else {
			rows = append(rows, newer[drop-len(older):]...)
		}
		s.pendingHistory[id] = rows
	}
}

func (s *AppState) takePendingHistoryLocked() map[string][]HistoryPoint {
	if len(s.pendingHistory) == 0 {
		return nil
	}
	batch := s.pendingHistory
	s.pendingHistory = make(map[string][]HistoryPoint, len(batch))
	return batch
}

func (s *AppState) historyFlushIntervalLocked() time.Duration {
	if strings.Contains(strings.ToLower(s.settings.PerformanceProfile), "large scale") || len(s.monitors) >= 100 {
		return 60 * time.Second
	}
	return 30 * time.Second
}

func (s *AppState) maybeFlushLatencyHistoryLocked() {
	if !s.settings.SaveLatencyHistory || s.historyFlushRunning || len(s.pendingHistory) == 0 {
		return
	}
	if time.Since(s.lastHistoryFlush) < s.historyFlushIntervalLocked() {
		return
	}
	batch := s.takePendingHistoryLocked()
	if len(batch) == 0 {
		return
	}
	s.historyFlushRunning = true
	s.lastHistoryFlush = time.Now()
	go s.runHistoryFlush(batch)
}

func (s *AppState) runHistoryFlush(batch map[string][]HistoryPoint) {
	s.historyIOMu.Lock()
	s.dropDiscardedHistory(batch)
	before := countHistoryBatch(batch)
	err := appendLatencyHistoryBatch(s.historyDir(), batch)
	s.historyIOMu.Unlock()
	persisted := before - countHistoryBatch(batch)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.historyFlushRunning = false
	s.historyPersisted += persisted
	if err != nil {
		s.restorePendingHistoryLocked(batch)
	}
	s.deletedHistory = nil
	if err != nil {
		s.log("ERROR", "History", "", "", "SAVE", "salvataggio incrementale storico fallito: %v", err)
		return
	}
	s.lastHistorySave = time.Now()
	// If the writer was busy for a long time, immediately schedule the batch that
	// accumulated meanwhile. There can never be more than one writer goroutine.
	if len(s.pendingHistory) > 0 && time.Since(s.lastHistoryFlush) >= s.historyFlushIntervalLocked() {
		s.maybeFlushLatencyHistoryLocked()
	}
}

// dropDiscardedHistory removes samples of deleted monitors and samples older
// than a graph reset. It runs under historyIOMu, right before writing.
func (s *AppState) dropDiscardedHistory(batch map[string][]HistoryPoint) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for id, rows := range batch {
		if s.deletedHistory[id] {
			delete(batch, id)
			continue
		}
		m, ok := s.monitors[id]
		if !ok || m.historyResetAt.IsZero() {
			continue
		}
		keep := rows[:0]
		for _, p := range rows {
			if p.Time.After(m.historyResetAt) {
				keep = append(keep, p)
			}
		}
		batch[id] = keep
	}
}

func countHistoryBatch(batch map[string][]HistoryPoint) (n uint64) {
	for _, rows := range batch {
		n += uint64(len(rows))
	}
	return
}

// A successfully synced file is removed from the retry batch. On a failed append,
// truncate back to the original length before returning the error.
func appendLatencyHistoryBatch(dir string, batch map[string][]HistoryPoint) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	ids := make([]string, 0, len(batch))
	for id := range batch {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var first error
	for _, id := range ids {
		rows := batch[id]
		if len(rows) == 0 {
			delete(batch, id)
			continue
		}
		path := filepath.Join(dir, safeFileName(id)+"_history.jsonl")
		if err := appendHistoryFile(path, rows); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		delete(batch, id)
	}
	return first
}
func appendHistoryFile(path string, rows []HistoryPoint) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	start, err := f.Seek(0, 2)
	if err != nil {
		return err
	}
	// Isolate an incomplete tail left by a previous crash; never overwrite
	// complete records and never stop persisting this monitor.
	if start > 0 {
		var last [1]byte
		if _, err = f.ReadAt(last[:], start-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			if start, err = repairHistoryTail(f, start, path); err != nil {
				return err
			}
			if _, err = f.Seek(start, io.SeekStart); err != nil {
				return err
			}
		}
	}
	writer := bufio.NewWriterSize(f, 256*1024)
	enc := json.NewEncoder(writer)
	for _, point := range rows {
		if err = enc.Encode(point); err != nil {
			break
		}
	}
	if err == nil {
		err = writer.Flush()
	}
	if err == nil {
		err = f.Sync()
	}
	if err != nil {
		if rollback := f.Truncate(start); rollback != nil {
			return fmt.Errorf("history append: %v; rollback: %w", err, rollback)
		}
		if rollback := f.Sync(); rollback != nil {
			return fmt.Errorf("history append: %v; rollback sync: %w", err, rollback)
		}
		return err
	}
	return nil
}

func (s *AppState) FlushLatencyHistory() error {
	// Serialize a final synchronous flush with the single background writer.
	// This intentionally avoids a WaitGroup Add/Wait race because Save may be
	// requested while monitoring is still active.
	for {
		s.mu.Lock()
		if !s.settings.SaveLatencyHistory {
			s.mu.Unlock()
			return nil
		}
		if s.historyFlushRunning {
			s.mu.Unlock()
			time.Sleep(10 * time.Millisecond)
			continue
		}
		batch := s.takePendingHistoryLocked()
		if len(batch) == 0 {
			s.mu.Unlock()
			return nil
		}
		s.historyFlushRunning = true
		s.mu.Unlock()

		s.historyIOMu.Lock()
		s.dropDiscardedHistory(batch)
		before := countHistoryBatch(batch)
		err := appendLatencyHistoryBatch(s.historyDir(), batch)
		s.historyIOMu.Unlock()
		s.mu.Lock()
		s.historyFlushRunning = false
		s.historyPersisted += before - countHistoryBatch(batch)
		if err == nil {
			s.lastHistorySave = time.Now()
		} else {
			s.restorePendingHistoryLocked(batch)
		}
		s.deletedHistory = nil
		s.mu.Unlock()
		return err
	}
}

func (s *AppState) LatencyHistoryStatus(id string) LatencyHistoryStatus {
	s.mu.RLock()
	ret := LatencyHistoryStatus{Enabled: s.settings.SaveLatencyHistory, MonitorID: id, RetentionDays: s.settings.HistoryRetentionDays, LastSave: s.lastHistorySave, StoragePath: s.historyDir()}
	if !ret.Enabled {
		s.mu.RUnlock()
		ret.Message = "Storico disattivato"
		return ret
	}
	count := 0
	var first, last time.Time
	collect := func(rows []HistoryPoint) {
		for _, p := range rows {
			if count == 0 || p.Time.Before(first) {
				first = p.Time
			}
			if count == 0 || p.Time.After(last) {
				last = p.Time
			}
			count++
		}
	}
	if id != "" {
		m, ok := s.monitors[id]
		if !ok {
			s.mu.RUnlock()
			ret.Message = "Monitor non trovato"
			return ret
		}
		collect(m.history)
	} else {
		for _, m := range s.monitors {
			collect(m.history)
		}
	}

	pending := 0
	if id != "" {
		pending = len(s.pendingHistory[id])
	} else {
		for _, rows := range s.pendingHistory {
			pending += len(rows)
		}
	}
	s.mu.RUnlock()
	if count == 0 {
		ret.Message = fmt.Sprintf("Storico attivo · archivio JSONL su disco · %d campioni in coda", pending)
		return ret
	}
	ret.AvailableFrom = first
	ret.AvailableTo = last
	ret.AvailablePeriod = last.Sub(first).Round(time.Second).String()
	ret.PointCount = count
	ret.Message = fmt.Sprintf("Storico attivo · %d campioni recenti in RAM · %d in coda · archivio completo JSONL su disco", count, pending)
	return ret
}

func (s *AppState) SetHistoryRetention(days int, enabled bool, compact bool) (Settings, error) {
	if days < 1 {
		days = 30
	}
	if days > 90 {
		days = 90
	}
	s.mu.Lock()
	s.settings.SaveLatencyHistory = enabled
	s.settings.HistoryRetentionDays = days
	s.settings.CompactOldHistory = compact
	for _, m := range s.monitors {
		m.history = normalizeHistoryPoints(m.history, m.cfg, s.settings)
	}
	st := s.settings
	s.mu.Unlock()
	if err := s.Save(); err != nil {
		return st, err
	}
	if enabled && compact {
		go s.compactAllHistoryFiles()
	}
	return st, nil
}

func (s *AppState) compactAllHistoryFiles() {
	if err := s.FlushLatencyHistory(); err != nil {
		return
	}
	s.compactHistoryPass(0)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func newMonitor(cfg MonitorConfig, historyLimit int) *monitorRuntime {
	return &monitorRuntime{cfg: cfg, state: statePaused, stateSince: time.Now(), minLatency: math.MaxInt64, history: nil, waitingFirstSample: true, resident: &residentCache{}}
}

func stableMonitorID(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		h = fmt.Sprintf("empty_%d", time.Now().UnixNano())
	}
	sum := sha256.Sum256([]byte(h))
	return fmt.Sprintf("m_%x", sum[:10])
}

func nextAvailableMonitorIDLocked(monitors map[string]*monitorRuntime, host string) string {
	base := stableMonitorID(host)
	if _, exists := monitors[base]; !exists {
		return base
	}
	// IDs are server-owned and are identities, not mutable host keys. A monitor
	// may keep its original ID after its host is edited; in that case the old
	// host must still be addable later without overwriting the existing monitor.
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s_%d", base, suffix)
		if _, exists := monitors[candidate]; !exists {
			return candidate
		}
	}
}

func normalizeMonitor(cfg *MonitorConfig, st Settings) {
	cfg.Name = cleanLabel(cfg.Name, 220)
	cfg.Host = strings.TrimSpace(cfg.Host)
	cfg.Group = cleanLabel(cfg.Group, 60)
	cfg.Tags = cleanLabel(cfg.Tags, 160)
	cfg.Notes = cleanLabel(cfg.Notes, 500)
	if cfg.ID == "" {
		cfg.ID = stableMonitorID(cfg.Host)
	}
	if cfg.Name == "" {
		cfg.Name = cfg.Host
	}
	if cfg.UseGlobalInterval || cfg.IntervalMs <= 0 {
		cfg.IntervalMs = st.DefaultLatencyIntervalSec * 1000
	}
	if cfg.IntervalMs < 1000 {
		cfg.IntervalMs = 1000
	}
	if cfg.IntervalMs > 3600*1000 {
		cfg.IntervalMs = 3600 * 1000
	}
	if cfg.TimeoutMs < 100 {
		cfg.TimeoutMs = 1000
	}
	if cfg.TimeoutMs > 30000 {
		cfg.TimeoutMs = 30000
	}
	if cfg.PacketSize < 8 {
		cfg.PacketSize = 32
	}
	if cfg.PacketSize > 1400 {
		cfg.PacketSize = 1400
	}
	if cfg.HighLatencyMs <= 0 {
		cfg.HighLatencyMs = st.HighLatencyMs
		if cfg.HighLatencyMs <= 0 {
			cfg.HighLatencyMs = 150
		}
	}
	if cfg.LossThreshold <= 0 {
		cfg.LossThreshold = st.LossThreshold
		if cfg.LossThreshold <= 0 {
			cfg.LossThreshold = 20
		}
	}
	if cfg.Mode == "" {
		cfg.Mode = "auto"
	}
	cfg.Mode = strings.ToLower(cfg.Mode)
	if cfg.Mode != "auto" && cfg.Mode != "ipv4" && cfg.Mode != "ipv6" {
		cfg.Mode = "auto"
	}
	cfg.Enabled = true
}

func normalizeSettings(ns Settings) Settings {
	def := defaultSettings()
	if ns.Language == "" {
		ns.Language = def.Language
	}
	if ns.HistoryRetentionDays == 0 && !ns.SaveLatencyHistory {
		ns.SaveLatencyHistory = def.SaveLatencyHistory
	}
	if !ns.CompactOldHistory && ns.HistoryRetentionDays == 0 {
		ns.CompactOldHistory = def.CompactOldHistory
	}
	ns.Language = strings.ToLower(ns.Language)
	if ns.Language != "it" && ns.Language != "en" {
		ns.Language = "it"
	}
	if ns.LayoutMode == "" {
		ns.LayoutMode = def.LayoutMode
	}
	if ns.UITheme == "" {
		ns.UITheme = def.UITheme
	}
	ns.UITheme = strings.ToLower(ns.UITheme)
	if ns.UITheme != "light" && ns.UITheme != "dark" && ns.UITheme != "hybrid" && ns.UITheme != "deepblue" && ns.UITheme != "auto" {
		ns.UITheme = def.UITheme
	}
	if ns.SidebarWidthPx <= 0 {
		ns.SidebarWidthPx = def.SidebarWidthPx
	}
	if ns.SidebarWidthPx < 208 {
		ns.SidebarWidthPx = 208
	}
	if ns.SidebarWidthPx > 340 {
		ns.SidebarWidthPx = 340
	}
	if ns.DefaultLatencyIntervalSec <= 0 {
		ns.DefaultLatencyIntervalSec = def.DefaultLatencyIntervalSec
	}
	if ns.DefaultLatencyIntervalSec < 1 {
		ns.DefaultLatencyIntervalSec = 1
	}
	if ns.DefaultLatencyIntervalSec > 3600 {
		ns.DefaultLatencyIntervalSec = 3600
	}
	if ns.MaxConcurrentPings <= 0 {
		ns.MaxConcurrentPings = def.MaxConcurrentPings
	}
	if ns.MaxConcurrentPings > 1024 {
		ns.MaxConcurrentPings = 1024
	}
	if ns.UIRefreshMs < 250 {
		ns.UIRefreshMs = def.UIRefreshMs
	}
	if ns.HistoryLimit < 20 {
		ns.HistoryLimit = def.HistoryLimit
	}
	if ns.HistoryLimit > 100000 {
		ns.HistoryLimit = 100000
	}
	if ns.InMemoryHistoryPoints <= 0 {
		ns.InMemoryHistoryPoints = def.InMemoryHistoryPoints
	}
	if ns.InMemoryHistoryPoints < 120 {
		ns.InMemoryHistoryPoints = 120
	}
	if ns.InMemoryHistoryPoints > 20000 {
		ns.InMemoryHistoryPoints = 20000
	}
	if ns.EventMemoryLimit <= 0 {
		ns.EventMemoryLimit = def.EventMemoryLimit
	}
	if ns.EventMemoryLimit < 100 {
		ns.EventMemoryLimit = 100
	}
	if ns.EventMemoryLimit > 5000 {
		ns.EventMemoryLimit = 5000
	}
	if ns.MTRHistoryMemoryLimit <= 0 {
		ns.MTRHistoryMemoryLimit = def.MTRHistoryMemoryLimit
	}
	if ns.MTRHistoryMemoryLimit < 120 {
		ns.MTRHistoryMemoryLimit = 120
	}
	if ns.MTRHistoryMemoryLimit > 10000 {
		ns.MTRHistoryMemoryLimit = 10000
	}
	if ns.MTRCompletedRetentionMin <= 0 {
		ns.MTRCompletedRetentionMin = def.MTRCompletedRetentionMin
	}
	if ns.MTRCompletedRetentionMin > 1440 {
		ns.MTRCompletedRetentionMin = 1440
	}
	if ns.LogRetentionDays <= 0 {
		ns.LogRetentionDays = def.LogRetentionDays
	}
	if ns.LogRetentionDays > 365 {
		ns.LogRetentionDays = 365
	}
	if ns.MaxLANClients <= 0 {
		ns.MaxLANClients = def.MaxLANClients
	}
	if ns.MaxLANClients > 128 {
		ns.MaxLANClients = 128
	}
	if ns.HistoryRetentionDays <= 0 {
		ns.HistoryRetentionDays = def.HistoryRetentionDays
	}
	if ns.HistoryRetentionDays > 90 {
		ns.HistoryRetentionDays = 90
	}
	if ns.PerformanceProfile == "" {
		ns.PerformanceProfile = def.PerformanceProfile
	}
	if ns.HighLatencyMs <= 0 {
		ns.HighLatencyMs = def.HighLatencyMs
	}
	if ns.LossThreshold <= 0 {
		ns.LossThreshold = def.LossThreshold
	}
	if ns.AlertAfterFailures <= 0 {
		ns.AlertAfterFailures = def.AlertAfterFailures
	}
	if ns.AlertCooldownSec <= 0 {
		ns.AlertCooldownSec = def.AlertCooldownSec
	}
	if ns.MaxConcurrentMTR <= 0 {
		ns.MaxConcurrentMTR = def.MaxConcurrentMTR
	}
	if ns.MaxConcurrentMTR > 16 {
		ns.MaxConcurrentMTR = 16
	}
	if ns.GraphPoints <= 0 {
		ns.GraphPoints = def.GraphPoints
	}
	if ns.GraphPoints > 2000 {
		ns.GraphPoints = 2000
	}
	if ns.MonitorView == "" {
		ns.MonitorView = def.MonitorView
	}
	ns.MonitorView = strings.ToLower(ns.MonitorView)
	validViews := map[string]bool{"card": true, "standard": true, "advanced": true, "compact": true}
	if !validViews[ns.MonitorView] {
		ns.MonitorView = def.MonitorView
	}

	if ns.MTRTableLayout == "" {
		ns.MTRTableLayout = def.MTRTableLayout
	}
	ns.MTRTableLayout = strings.ToLower(ns.MTRTableLayout)
	validMTRLayouts := map[string]bool{"auto": true, "compact": true, "expanded": true}
	if !validMTRLayouts[ns.MTRTableLayout] {
		ns.MTRTableLayout = def.MTRTableLayout
	}
	ns.DashboardAccessMode = strings.ToLower(strings.TrimSpace(ns.DashboardAccessMode))
	if ns.DashboardAccessMode == "" {
		ns.DashboardAccessMode = def.DashboardAccessMode
	}
	validAccessModes := map[string]bool{"local": true, "lan": true, "remote": true}
	if !validAccessModes[ns.DashboardAccessMode] {
		ns.DashboardAccessMode = def.DashboardAccessMode
	}
	if ns.DashboardBindIP == "" {
		if ns.DashboardAccessMode == "local" {
			ns.DashboardBindIP = "127.0.0.1"
		} else {
			ns.DashboardBindIP = "0.0.0.0"
		}
	}
	if ns.DashboardAccessMode == "local" {
		ns.DashboardBindIP = "127.0.0.1"
		ns.DashboardRequireAuth = false
	} else {
		ns.DashboardRequireAuth = true
		if ns.DashboardBindIP == "127.0.0.1" || ns.DashboardBindIP == "localhost" {
			ns.DashboardBindIP = "0.0.0.0"
		}
	}
	// v1.0.0 HTTPS-only closure: legacy HTTP transport fields are retained only
	// for settings-file/API compatibility. They can no longer enable plaintext
	// listeners or a downgrade path.
	ns.DashboardPort = 0
	ns.DashboardTransportMode = "https"
	ns.DashboardHTTPSEnabled = true
	if ns.DashboardHTTPSPort <= 0 || ns.DashboardHTTPSPort > 65535 {
		ns.DashboardHTTPSPort = def.DashboardHTTPSPort
	}
	ns.DashboardTLSCertFile = strings.TrimSpace(ns.DashboardTLSCertFile)
	ns.DashboardTLSKeyFile = strings.TrimSpace(ns.DashboardTLSKeyFile)
	if ns.DashboardSessionTimeoutMin <= 0 {
		ns.DashboardSessionTimeoutMin = def.DashboardSessionTimeoutMin
	}
	if ns.DashboardSessionTimeoutMin > 1440 {
		ns.DashboardSessionTimeoutMin = 1440
	}
	ns.MobileNavMode = strings.ToLower(strings.TrimSpace(ns.MobileNavMode))
	if ns.MobileNavMode == "" {
		ns.MobileNavMode = def.MobileNavMode
	}
	validMobileNavModes := map[string]bool{"fixed": true, "autohide": true, "static": true}
	if !validMobileNavModes[ns.MobileNavMode] {
		ns.MobileNavMode = def.MobileNavMode
	}
	if strings.TrimSpace(ns.DashboardAdminPassword) != "" {
		ns.DashboardAdminPasswordSalt, ns.DashboardAdminPasswordHash = hashDashboardPassword(ns.DashboardAdminPassword)
		ns.DashboardAdminPassword = ""
	}
	if strings.TrimSpace(ns.DashboardReadOnlyPassword) != "" {
		ns.DashboardReadOnlyPasswordSalt, ns.DashboardReadOnlyPasswordHash = hashDashboardPassword(ns.DashboardReadOnlyPassword)
		ns.DashboardReadOnlyPassword = ""
	}
	if ns.MaxConcurrentAutoTrace <= 0 {
		ns.MaxConcurrentAutoTrace = def.MaxConcurrentAutoTrace
	}
	if ns.MaxConcurrentAutoTrace > 16 {
		ns.MaxConcurrentAutoTrace = 16
	}
	ns.ChartXAxisMode = strings.ToLower(strings.TrimSpace(ns.ChartXAxisMode))
	if ns.ChartXAxisMode == "" {
		ns.ChartXAxisMode = def.ChartXAxisMode
	}
	if ns.ChartXAxisMode != "clean" && ns.ChartXAxisMode != "realtime" && ns.ChartXAxisMode != "samples" {
		ns.ChartXAxisMode = def.ChartXAxisMode
	}
	ns.ChartYAxisMode = strings.ToLower(strings.TrimSpace(ns.ChartYAxisMode))
	if ns.ChartYAxisMode == "" {
		ns.ChartYAxisMode = def.ChartYAxisMode
	}
	if ns.ChartYAxisMode != "auto" && ns.ChartYAxisMode != "thresholds" && ns.ChartYAxisMode != "manual" {
		ns.ChartYAxisMode = def.ChartYAxisMode
	}
	switch ns.PerformanceProfile {
	case "Performance":
		if ns.UIRefreshMs < 750 {
			ns.UIRefreshMs = 750
		}
		if ns.HistoryLimit > 500 {
			ns.HistoryLimit = 500
		}
	case "Realtime":
		if ns.UIRefreshMs > 300 {
			ns.UIRefreshMs = 300
		}
	case "Low CPU":
		if ns.UIRefreshMs < 1500 {
			ns.UIRefreshMs = 1500
		}
		if ns.MaxConcurrentPings > 16 {
			ns.MaxConcurrentPings = 16
		}
		if ns.HistoryLimit > 240 {
			ns.HistoryLimit = 240
		}
		if ns.GraphPoints > 120 {
			ns.GraphPoints = 120
		}
	case "Large Scale / 2000+ Targets", "Large Scale / 2000+ IP":
		ns.PerformanceProfile = "Large Scale / 2000+ Targets"
		if ns.DefaultLatencyIntervalSec < 30 {
			ns.DefaultLatencyIntervalSec = 30
		}
		if ns.UIRefreshMs < 6000 {
			ns.UIRefreshMs = 6000
		}
		// 2,000 targets / 30 s = 66.7 samples/s. A bounded 128-worker
		// ceiling gives timeout headroom; real throughput is NOT guaranteed.
		ns.MaxConcurrentPings = 128
		ns.EnableAutoTrace = false
		if ns.GraphPoints > 100 {
			ns.GraphPoints = 100
		}
		if ns.HistoryLimit > 500 {
			ns.HistoryLimit = 500
		}
		if ns.InMemoryHistoryPoints > 500 {
			ns.InMemoryHistoryPoints = 500
		}
		if ns.AlertAfterFailures < 3 {
			ns.AlertAfterFailures = 3
		}
		if ns.AlertCooldownSec < 180 {
			ns.AlertCooldownSec = 180
		}
		if ns.MonitorView == "card" {
			ns.MonitorView = "standard"
		}
	case "Large Scale / 1000+ Targets", "Large Scale / 1000+ IP":
		ns.PerformanceProfile = "Large Scale / 1000+ Targets"
		if ns.DefaultLatencyIntervalSec < 30 {
			ns.DefaultLatencyIntervalSec = 30
		}
		if ns.UIRefreshMs < 4500 {
			ns.UIRefreshMs = 4500
		}
		// 1,000 destinations / 30 s = 33.3 samples/s. A 64-worker ceiling
		// allows headroom for typical 1 s timeouts without spawning 1,000 workers.
		// Actual cadence is measured by scheduler diagnostics, not guaranteed.
		ns.MaxConcurrentPings = 64
		ns.EnableAutoTrace = false
		if ns.GraphPoints > 100 {
			ns.GraphPoints = 100
		}
		if ns.HistoryLimit > 600 {
			ns.HistoryLimit = 600
		}
		if ns.InMemoryHistoryPoints > 700 {
			ns.InMemoryHistoryPoints = 700
		}
		if ns.AlertAfterFailures < 3 {
			ns.AlertAfterFailures = 3
		}
		if ns.AlertCooldownSec < 180 {
			ns.AlertCooldownSec = 180
		}
		if ns.MonitorView == "card" {
			ns.MonitorView = "standard"
		}
	case "Large Scale / 500+ Targets", "Large Scale / 500+ IP":
		ns.PerformanceProfile = "Large Scale / 500+ Targets"
		if ns.DefaultLatencyIntervalSec < 30 {
			ns.DefaultLatencyIntervalSec = 30
		}
		if ns.UIRefreshMs < 3200 {
			ns.UIRefreshMs = 3200
		}
		if ns.MaxConcurrentPings <= 0 || ns.MaxConcurrentPings > 20 {
			ns.MaxConcurrentPings = 20
		}
		if ns.GraphPoints > 120 {
			ns.GraphPoints = 120
		}
		if ns.HistoryLimit > 600 {
			ns.HistoryLimit = 600
		}
		if ns.InMemoryHistoryPoints > 700 {
			ns.InMemoryHistoryPoints = 700
		}
		if ns.AlertAfterFailures < 3 {
			ns.AlertAfterFailures = 3
		}
		if ns.AlertCooldownSec < 180 {
			ns.AlertCooldownSec = 180
		}
		if ns.MonitorView == "card" {
			ns.MonitorView = "standard"
		}
	case "Large Scale / 300+ Targets", "Large Scale / 300+ IP":
		ns.PerformanceProfile = "Large Scale / 300+ Targets"
		if ns.DefaultLatencyIntervalSec < 30 {
			ns.DefaultLatencyIntervalSec = 30
		}
		if ns.UIRefreshMs < 2600 {
			ns.UIRefreshMs = 2600
		}
		if ns.MaxConcurrentPings <= 0 || ns.MaxConcurrentPings != 32 {
			ns.MaxConcurrentPings = 32
		}
		if ns.UIRefreshMs < 3000 {
			ns.UIRefreshMs = 3000
		}
		ns.EnableAutoTrace = false
		if ns.GraphPoints > 150 {
			ns.GraphPoints = 150
		}
		if ns.HistoryLimit > 900 {
			ns.HistoryLimit = 900
		}
		if ns.InMemoryHistoryPoints > 900 {
			ns.InMemoryHistoryPoints = 900
		}
		if ns.AlertAfterFailures < 3 {
			ns.AlertAfterFailures = 3
		}
		if ns.AlertCooldownSec < 120 {
			ns.AlertCooldownSec = 120
		}
		if ns.MonitorView == "card" {
			ns.MonitorView = "standard"
		}
	case "Large Scale / 200+ Targets", "Large Scale / 200+ IP":
		ns.PerformanceProfile = "Large Scale / 200+ Targets"
		if ns.DefaultLatencyIntervalSec < 20 {
			ns.DefaultLatencyIntervalSec = 20
		}
		if ns.UIRefreshMs < 1800 {
			ns.UIRefreshMs = 1800
		}
		if ns.MaxConcurrentPings <= 0 || ns.MaxConcurrentPings > 48 {
			ns.MaxConcurrentPings = 32
		}
		if ns.GraphPoints > 180 {
			ns.GraphPoints = 180
		}
		if ns.MonitorView == "card" {
			ns.MonitorView = "standard"
		}
	case "Large Scale / 100+ IP", "Large Scale":
		ns.PerformanceProfile = "Large Scale / 100+ IP"
		if ns.DefaultLatencyIntervalSec < 20 {
			ns.DefaultLatencyIntervalSec = 20
		}
		if ns.UIRefreshMs < 1000 {
			ns.UIRefreshMs = 1000
		}
		if ns.MaxConcurrentPings <= 0 || ns.MaxConcurrentPings > 20 {
			ns.MaxConcurrentPings = 20
		}
		if ns.GraphPoints > 200 {
			ns.GraphPoints = 200
		}
		if ns.MonitorView == "card" {
			ns.MonitorView = "standard"
		}
	}
	if ns.ReliabilityMode {
		largeScale := strings.Contains(strings.ToLower(ns.PerformanceProfile), "large scale / 300+") || strings.Contains(strings.ToLower(ns.PerformanceProfile), "large scale / 500+") || strings.Contains(strings.ToLower(ns.PerformanceProfile), "large scale / 1000+") || strings.Contains(strings.ToLower(ns.PerformanceProfile), "large scale / 2000+")
		if ns.DefaultLatencyIntervalSec < 30 {
			ns.DefaultLatencyIntervalSec = 30
		}
		if !largeScale && (ns.MaxConcurrentPings <= 0 || ns.MaxConcurrentPings > 18) {
			ns.MaxConcurrentPings = 18
		}
		if largeScale && ns.MaxConcurrentPings <= 0 {
			ns.MaxConcurrentPings = 32
		}
		if ns.UIRefreshMs < 2600 {
			ns.UIRefreshMs = 2600
		}
		if largeScale && ns.UIRefreshMs < 3000 {
			ns.UIRefreshMs = 3000
		}
		if ns.AlertAfterFailures < 3 {
			ns.AlertAfterFailures = 3
		}
	}
	return ns
}

func (s *AppState) AddMonitor(cfg MonitorConfig) (MonitorSnapshot, error) {
	return s.addMonitor(cfg, false)
}

func (s *AppState) addMonitor(cfg MonitorConfig, allowDuplicateHost bool) (MonitorSnapshot, error) {
	// CREATE semantics: the server owns monitor identifiers. Client-provided IDs
	// are deliberately ignored so an authenticated caller cannot overwrite an
	// unrelated monitor by selecting an existing map key. Existing IDs remain
	// preserved by Load/Update paths for backward compatibility.
	cfg.ID = ""
	settings := s.Settings()
	normalizeMonitor(&cfg, settings)
	if cfg.Host == "" {
		return MonitorSnapshot{}, errors.New("host obbligatorio")
	}
	if err := validateTarget(cfg.Host); err != nil {
		return MonitorSnapshot{}, err
	}
	s.mu.Lock()
	if !allowDuplicateHost {
		for _, m := range s.monitors {
			if strings.EqualFold(m.cfg.Host, cfg.Host) {
				s.mu.Unlock()
				return MonitorSnapshot{}, errors.New("monitor già presente per questo host")
			}
		}
	}
	cfg.ID = nextAvailableMonitorIDLocked(s.monitors, cfg.Host)
	m := newMonitor(cfg, memoryHistoryLimitFor(s.settings, len(s.monitors)))
	s.monitors[cfg.ID] = m
	delete(s.deletedHistory, cfg.ID)
	running := s.running
	s.log("INFO", "Latency", cfg.ID, cfg.Name, statePaused, "Monitor aggiunto: %s (%s)", cfg.Name, cfg.Host)
	s.mu.Unlock()
	if err := s.Save(); err != nil {
		return MonitorSnapshot{}, fmt.Errorf("monitor applicato ma salvataggio persistente fallito: %w", err)
	}
	// FIX 1.2.1: a newly added monitor now starts immediately. In V1.2 a monitor
	// could remain PAUSED until the global Start button was pressed, which made the
	// monitoring appear broken to users.
	if cfg.Enabled || running {
		s.StartMonitor(cfg.ID)
	}
	return s.MonitorSnapshot(cfg.ID), nil
}

func isValidHostname(host string) bool {
	if host == "localhost" {
		return true
	}
	if len(host) == 0 || len(host) > 255 {
		return false
	}
	labels := strings.Split(host, ".")
	for _, label := range labels {
		if label == "" || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
				continue
			}
			return false
		}
	}
	return true
}

func validateTarget(host string) error {
	host = strings.TrimSpace(host)
	if host == "" || len(host) > 255 {
		return errors.New("host non valido")
	}
	if strings.Contains(host, "://") || strings.ContainsAny(host, " \t\r\n/\\@?#[]") {
		// IPv6 letterale senza parentesi è consentito; URL, path e caratteri da path traversal no.
		if net.ParseIP(host) == nil {
			return errors.New("host contiene caratteri non consentiti")
		}
	}
	if ip := net.ParseIP(host); ip != nil {
		return nil
	}
	if strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || !isValidHostname(host) {
		return errors.New("hostname non valido")
	}
	return nil
}

func (s *AppState) UpdateMonitor(cfg MonitorConfig) error {
	cfg.ID = strings.TrimSpace(cfg.ID)
	if cfg.ID == "" {
		return errors.New("id monitor obbligatorio per l'aggiornamento")
	}
	settings := s.Settings()
	normalizeMonitor(&cfg, settings)
	if err := validateTarget(cfg.Host); err != nil {
		return err
	}
	s.mu.Lock()
	m, ok := s.monitors[cfg.ID]
	if !ok {
		s.mu.Unlock()
		return errors.New("monitor non trovato")
	}
	if !strings.EqualFold(m.cfg.Host, cfg.Host) {
		for id, other := range s.monitors {
			if id != cfg.ID && strings.EqualFold(other.cfg.Host, cfg.Host) {
				s.mu.Unlock()
				return errors.New("monitor già presente per questo host")
			}
		}
	}
	wasRunning := m.running
	if m.cancel != nil {
		m.cancel()
	}
	// Results still in flight were sent with the previous configuration.
	s.invalidateMonitorProbesLocked(m)
	if !strings.EqualFold(m.cfg.Host, cfg.Host) {
		// Session statistics describe one destination. The history on disk is
		// kept; each record carries the host it was measured against.
		resetMonitorGraphRuntimeLocked(m, s.settings)
		m.resolvedIP = ""
		m.ipFamily = ""
	}
	m.cfg = cfg
	m.state = statePaused
	m.running = false
	m.lastError = ""
	m.stateSince = time.Now()
	s.log("INFO", "Latency", cfg.ID, cfg.Name, statePaused, "Monitor aggiornato: %s", cfg.Name)
	s.mu.Unlock()
	if err := s.Save(); err != nil {
		return fmt.Errorf("monitor aggiornato ma salvataggio persistente fallito: %w", err)
	}
	if wasRunning {
		s.StartMonitor(cfg.ID)
	}
	return nil
}

func (s *AppState) forgetPendingHistoryLocked(id string) {
	delete(s.pendingHistory, id)
	if s.historyFlushRunning {
		if s.deletedHistory == nil {
			s.deletedHistory = map[string]bool{}
		}
		s.deletedHistory[id] = true
	}
}

func (s *AppState) invalidateMonitorProbesLocked(m *monitorRuntime) {
	s.monitorEpoch++
	m.epoch = s.monitorEpoch
	m.inFlight = false
}

func (s *AppState) DeleteMonitor(id string) error {
	return s.DeleteMonitorWithOptions(id, false)
}

func (s *AppState) DeleteMonitorWithOptions(id string, deleteHistory bool) error {
	s.mu.Lock()
	m, ok := s.monitors[id]
	if !ok {
		s.mu.Unlock()
		return errors.New("monitor non trovato")
	}
	if m.cancel != nil {
		m.cancel()
	}
	delete(s.monitors, id)
	s.forgetPendingHistoryLocked(id)
	s.log("INFO", "Latency", id, m.cfg.Name, "DELETED", "Monitor eliminato: %s", m.cfg.Name)
	s.mu.Unlock()
	if deleteHistory {
		// Wait for any ongoing history write before removing files.
		s.historyIOMu.Lock()
		legacyPath := s.historyFile(id)
		streamPath := s.historyStreamFile(id)
		for _, path := range []string{legacyPath, legacyPath + ".bak", legacyPath + ".v7.0.6.rollback.bak", streamPath, streamPath + ".bak"} {
			_ = os.Remove(path)
		}
		s.historyIOMu.Unlock()
	}
	return s.Save()
}

// DeleteMonitorsBatchWithOptions removes a bounded selection with a single
// persistence pass. This avoids rewriting the entire monitor inventory once per
// target (potentially thousands of disk writes with large-scale profiles).
// Invalid/nonexistent IDs are reported separately, while valid IDs are deleted.
func (s *AppState) DeleteMonitorsBatchWithOptions(ids []string, deleteHistory bool) (deleted []string, failed []string, saveErr error) {
	seen := make(map[string]struct{}, len(ids))
	s.mu.Lock()
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" {
			continue
		}
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		seen[id] = struct{}{}
		m, ok := s.monitors[id]
		if !ok {
			failed = append(failed, id+": monitor non trovato")
			continue
		}
		if m.cancel != nil {
			m.cancel()
		}
		delete(s.monitors, id)
		s.forgetPendingHistoryLocked(id)
		s.log("INFO", "Latency", id, m.cfg.Name, "DELETED", "Monitor eliminato: %s", m.cfg.Name)
		deleted = append(deleted, id)
	}
	s.mu.Unlock()
	if len(deleted) == 0 {
		return deleted, failed, nil
	}
	if deleteHistory {
		// Wait for any ongoing history write before removing files.
		s.historyIOMu.Lock()
		for _, id := range deleted {
			legacyPath := s.historyFile(id)
			streamPath := s.historyStreamFile(id)
			for _, path := range []string{legacyPath, legacyPath + ".bak", legacyPath + ".v7.0.6.rollback.bak", streamPath, streamPath + ".bak"} {
				if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
					failed = append(failed, id+": impossibile rimuovere storico: "+err.Error())
				}
			}
		}
		s.historyIOMu.Unlock()
	}
	// Persist once at the end. A failing Save is returned explicitly because
	// the in-memory removals have already taken place.
	return deleted, failed, s.Save()
}

func (s *AppState) DuplicateMonitor(id string) (MonitorSnapshot, error) {
	s.mu.RLock()
	m, ok := s.monitors[id]
	if !ok {
		s.mu.RUnlock()
		return MonitorSnapshot{}, errors.New("monitor non trovato")
	}
	cfg := m.cfg
	s.mu.RUnlock()
	cfg.Name = cfg.Name + " copia"
	return s.addMonitor(cfg, true)
}

func (s *AppState) ResetMonitor(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.monitors[id]
	if !ok {
		return errors.New("monitor non trovato")
	}
	cfg := m.cfg
	wasRunning := m.running
	if m.cancel != nil {
		m.cancel()
	}
	*s.monitors[id] = *newMonitor(cfg, memoryHistoryLimitFor(s.settings, len(s.monitors)))
	s.monitors[id].running = false
	s.invalidateMonitorProbesLocked(s.monitors[id])
	s.log("INFO", "Latency", id, cfg.Name, "RESET", "Statistiche monitor resettate")
	if wasRunning {
		go s.StartMonitor(id)
	}
	return nil
}

type GraphResetResult struct {
	OK            bool     `json:"ok"`
	Requested     int      `json:"requested"`
	Reset         int      `json:"reset"`
	Failed        []string `json:"failed,omitempty"`
	BackupFile    string   `json:"backupFile,omitempty"`
	DeletedEvents int      `json:"deletedEvents,omitempty"`
	Message       string   `json:"message"`
}

// createLatencyHistoryBackup returns an error unless every history file has been
// copied and the archive is complete on disk: the caller deletes the originals.
func (s *AppState) createLatencyHistoryBackup(ids []string) (path string, err error) {
	if err = os.MkdirAll(s.backupDir, 0755); err != nil {
		return "", err
	}
	path = filepath.Join(s.backupDir, "latency_graph_reset_"+time.Now().Format("20060102_150405.000")+".zip")
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	defer func() {
		if e := out.Close(); err == nil {
			err = e
		}
		if err != nil {
			_ = os.Remove(path)
			path = ""
		}
	}()
	zw := zip.NewWriter(out)
	manifest, err := json.MarshalIndent(map[string]any{"createdAt": time.Now().Format(time.RFC3339), "kind": "latency_graph_reset_backup", "monitorIds": ids}, "", "  ")
	if err != nil {
		return path, err
	}
	// The manifest alone keeps an audit trail when no history exists yet.
	w, err := zw.Create("manifest.json")
	if err != nil {
		return path, err
	}
	if _, err = w.Write(manifest); err != nil {
		return path, err
	}
	addFile := func(src, name string) error {
		in, err := os.Open(src)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer in.Close()
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, in)
		return err
	}
	for _, id := range ids {
		if err = addFile(s.historyStreamFile(id), "history/"+safeFileName(id)+"_history.jsonl"); err != nil {
			return path, err
		}
		if err = addFile(s.historyFile(id), "history/"+safeFileName(id)+"_history.v7.0.6.json"); err != nil {
			return path, err
		}
	}
	if err = zw.Close(); err != nil {
		return path, err
	}
	return path, out.Sync()
}

func resetMonitorGraphRuntimeLocked(m *monitorRuntime, st Settings) {
	running := m.running
	cancel := m.cancel
	nextCheck := m.nextCheck
	m.history = nil
	m.lastLatency = 0
	m.lastLatencyExact = 0
	m.currentRTTAvailable = false
	m.currentJitterAvailable = false
	m.rttSource = ""
	m.minLatency = math.MaxInt64
	m.minLatencyExact = 0
	m.maxLatency = 0
	m.maxLatencyExact = 0
	m.totalLatency = 0
	m.totalLatencyExact = 0
	m.jitter = 0
	m.jitterExact = 0
	m.prevLatency = 0
	m.prevLatencyExact = 0
	m.sent = 0
	m.received = 0
	m.failureStreak = 0
	m.downtime = 0
	m.lastDownStarted = time.Time{}
	m.lastCheck = time.Time{}
	m.lastError = ""
	m.timeoutStreak = 0
	m.dnsErrorStreak = 0
	m.downEvents = 0
	// Every counter of the previous window restarts together, otherwise
	// timeouts could exceed the probes sent.
	m.timeoutCount = 0
	m.dnsErrorCount = 0
	m.schedulerSkipCount = 0
	m.backpressureSkipCount = 0
	m.lateSampleCount = 0
	m.expiredBeforeSendCount = 0
	m.noSampleCount = 0
	m.schedulerDelay = 0
	m.maxSchedulerDelay = 0
	m.jitterTotal = 0
	m.jitterTotalExact = 0
	m.jitterCount = 0
	m.maxJitter = 0
	m.maxJitterExact = 0
	m.stateSince = time.Now()
	if running {
		m.state = stateWait
	} else {
		m.state = statePaused
	}
	m.running = running
	m.cancel = cancel
	m.nextCheck = nextCheck
}

// ResetLatencyGraphs clears graph/history data without deleting monitor destinations.
// It is intentionally separate from DeleteMonitor: monitor configuration, groups,
// tags, thresholds and intervals are preserved.
func (s *AppState) ResetLatencyGraphs(ids []string, all bool, deleteEvents bool) GraphResetResult {
	_ = s.FlushLatencyHistory()

	s.mu.RLock()
	if all {
		ids = make([]string, 0, len(s.monitors))
		for id := range s.monitors {
			ids = append(ids, id)
		}
	}
	seen := map[string]bool{}
	targets := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		if _, ok := s.monitors[id]; ok {
			targets = append(targets, id)
		}
	}
	s.mu.RUnlock()

	res := GraphResetResult{OK: true, Requested: len(ids), Message: "Grafici resettati"}
	if len(targets) == 0 {
		res.OK = false
		res.Message = "Nessuna destinazione valida da resettare"
		return res
	}
	// No history writer may run between the backup and the removal.
	s.historyIOMu.Lock()
	backup, backupErr := s.createLatencyHistoryBackup(targets)
	if backupErr != nil {
		s.historyIOMu.Unlock()
		res.OK = false
		res.Message = "Reset annullato, storico intatto: backup non riuscito (" + backupErr.Error() + ")"
		s.mu.Lock()
		s.log("ERROR", "Latency", "", "", "GRAPH_RESET", "%s", res.Message)
		s.mu.Unlock()
		return res
	}
	res.BackupFile = backup

	s.mu.Lock()
	resetAt := time.Now()
	for _, id := range targets {
		m, ok := s.monitors[id]
		if !ok {
			res.Failed = append(res.Failed, id+": monitor non trovato")
			continue
		}
		resetMonitorGraphRuntimeLocked(m, s.settings)
		m.historyResetAt = resetAt
		delete(s.pendingHistory, id)
		res.Reset++
	}
	if deleteEvents {
		keep := s.events[:0]
		targetSet := map[string]bool{}
		for _, id := range targets {
			targetSet[id] = true
		}
		for _, ev := range s.events {
			if targetSet[ev.MonitorID] {
				res.DeletedEvents++
				continue
			}
			keep = append(keep, ev)
		}
		s.events = keep
	}
	s.log("INFO", "Latency", "", "", "GRAPH_RESET", "Reset grafici completato: %d destinazioni, backup=%s", res.Reset, res.BackupFile)
	s.mu.Unlock()

	for _, id := range targets {
		legacyPath := s.historyFile(id)
		streamPath := s.historyStreamFile(id)
		for _, path := range []string{legacyPath, legacyPath + ".bak", streamPath, streamPath + ".bak"} {
			_ = os.Remove(path)
		}
	}
	s.historyIOMu.Unlock()
	_ = s.FlushLatencyHistory()
	if len(res.Failed) > 0 {
		res.OK = false
		res.Message = "Reset completato con alcuni errori"
	}
	return res
}

func (s *AppState) GroupAction(group, action string) (int, error) {
	group = strings.TrimSpace(group)
	if group == "" {
		return 0, errors.New("gruppo obbligatorio")
	}
	s.mu.RLock()
	ids := []string{}
	for id, m := range s.monitors {
		if strings.EqualFold(m.cfg.Group, group) {
			ids = append(ids, id)
		}
	}
	s.mu.RUnlock()
	for _, id := range ids {
		switch action {
		case "start":
			s.StartMonitor(id)
		case "stop":
			s.StopMonitor(id)
		case "reset":
			_ = s.ResetMonitor(id)
		}
	}
	return len(ids), nil
}

func (s *AppState) ImportMonitorsRequest(req ImportRequest) ImportResult {
	content, err := importContentFromRequest(req)
	if err != nil {
		return ImportResult{Errors: []string{err.Error()}}
	}
	return s.ImportMonitorsWithFilename(content, req.Filename)
}

func importContentFromRequest(req ImportRequest) (string, error) {
	const maxImportBytes = 16 << 20
	const maxTextImportBytes = 8 << 20
	name := strings.ToLower(strings.TrimSpace(req.Filename))
	mime := strings.ToLower(strings.TrimSpace(req.MimeType))
	if req.ContentBase64 != "" {
		data, err := base64.StdEncoding.DecodeString(req.ContentBase64)
		if err != nil {
			return "", fmt.Errorf("file base64 non valido: %w", err)
		}
		if len(data) > maxImportBytes {
			return "", fmt.Errorf("file import troppo grande: massimo %d MB", maxImportBytes>>20)
		}
		if strings.HasSuffix(name, ".docx") || strings.Contains(mime, "wordprocessingml") || looksLikeZip(data) {
			if text, err := extractDOCXText(data); err == nil && strings.TrimSpace(text) != "" {
				return text, nil
			} else if strings.HasSuffix(name, ".docx") || strings.Contains(mime, "wordprocessingml") {
				if err != nil {
					return "", fmt.Errorf("impossibile leggere DOCX: %w", err)
				}
			}
		}
		if len(data) > maxTextImportBytes && !strings.HasSuffix(name, ".docx") && !looksLikeZip(data) {
			return "", fmt.Errorf("contenuto import testuale troppo grande: massimo %d MB", maxTextImportBytes>>20)
		}
		return string(data), nil
	}
	if strings.TrimSpace(req.Content) == "" {
		return "", errors.New("contenuto import vuoto")
	}
	if len(req.Content) > maxTextImportBytes {
		return "", fmt.Errorf("contenuto import troppo grande: massimo %d MB", maxTextImportBytes>>20)
	}
	return req.Content, nil
}

func looksLikeZip(data []byte) bool {
	return len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && (data[2] == 3 || data[2] == 5 || data[2] == 7) && (data[3] == 4 || data[3] == 6 || data[3] == 8)
}

func extractDOCXText(data []byte) (string, error) {
	const maxDocxEntries = 256
	const maxDocxEntrySize = 8 << 20
	const maxDocxTotalSize = 24 << 20
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	if len(zr.File) > maxDocxEntries {
		return "", errors.New("DOCX con troppe entry ZIP")
	}
	var total uint64
	var doc *zip.File
	for _, f := range zr.File {
		clean := filepath.Clean(f.Name)
		if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) || strings.Contains(clean, "\\") {
			return "", errors.New("DOCX contiene path ZIP non consentito")
		}
		if f.UncompressedSize64 > maxDocxEntrySize {
			return "", errors.New("DOCX contiene entry troppo grande")
		}
		total += f.UncompressedSize64
		if total > maxDocxTotalSize {
			return "", errors.New("DOCX troppo grande dopo decompressione")
		}
		if f.Name == "word/document.xml" {
			doc = f
		}
	}
	if doc == nil {
		return "", errors.New("word/document.xml non trovato")
	}
	rc, err := doc.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()
	dec := xml.NewDecoder(rc)
	var b strings.Builder
	lastWasSpace := false
	writeText := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		if b.Len() > 0 && !lastWasSpace {
			b.WriteByte(' ')
		}
		b.WriteString(v)
		lastWasSpace = false
	}
	writeBreak := func() {
		out := b.String()
		if strings.HasSuffix(out, "\n") {
			lastWasSpace = true
			return
		}
		b.WriteByte('\n')
		lastWasSpace = true
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.CharData:
			writeText(string(t))
		case xml.EndElement:
			if t.Name.Local == "p" || t.Name.Local == "tr" {
				writeBreak()
			} else if t.Name.Local == "tc" {
				if !strings.HasSuffix(b.String(), " | ") && !strings.HasSuffix(b.String(), "\n") {
					b.WriteString(" | ")
				}
			}
		case xml.StartElement:
			if t.Name.Local == "tab" {
				b.WriteString(" | ")
			}
		}
	}
	lines := strings.Split(b.String(), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(strings.Trim(line, "| "))
		line = strings.ReplaceAll(line, " | | ", " | ")
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	return strings.Join(cleaned, "\n"), nil
}

func (s *AppState) ImportMonitors(content string) ImportResult {
	return s.ImportMonitorsWithFilename(content, "")
}

func (s *AppState) ImportMonitorsWithFilename(content, filename string) ImportResult {
	res := ImportResult{Errors: []string{}}
	content = strings.TrimSpace(strings.TrimPrefix(content, "\ufeff"))
	if content == "" {
		res.Errors = append(res.Errors, "contenuto vuoto")
		return res
	}

	s.mu.RLock()
	existing := make(map[string][]string, len(s.monitors))
	settings := s.settings
	for id, m := range s.monitors {
		key := strings.ToLower(m.cfg.Host)
		existing[key] = append(existing[key], id)
	}
	s.mu.RUnlock()

	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	toAdd := make([]MonitorConfig, 0, len(lines))
	toUpdate := make(map[string]MonitorConfig)
	seenInFile := map[string]bool{}
	groupsDetected := map[string]bool{}
	groupsCount := map[string]int{}
	newTargets := 0
	duplicatesInCSV := 0
	duplicatesExisting := 0
	for idx, raw := range lines {
		line := strings.TrimSpace(strings.TrimPrefix(raw, "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		fields := parseImportLine(line)
		if len(fields) == 0 || isImportHeader(fields) || isImportSectionLine(fields) {
			continue
		}
		res.RowsRead++
		cfg, err := monitorConfigFromImportFields(fields, settings)
		if err != nil {
			res.Skipped++
			if len(res.Errors) < 50 {
				res.Errors = append(res.Errors, fmt.Sprintf("riga %d: %v (%s)", idx+1, err, line))
			}
			continue
		}
		res.ValidTargets++
		if strings.Contains(cfg.Name, "|") || len([]rune(cfg.Name)) > 40 {
			res.NamesPreserved++
		}
		if isIPv4Literal(cfg.Host) {
			res.IPv4Targets++
			if strings.HasSuffix(cfg.Host, ".0") {
				res.SuspiciousIPs++
			}
		} else {
			res.FQDNTargets++
		}
		if cfg.Group != "" {
			groupsDetected[cfg.Group] = true
			groupsCount[cfg.Group]++
		}
		if cfg.IntervalMs > 0 {
			sec := cfg.IntervalMs / 1000
			if res.IntervalSec == 0 {
				res.IntervalSec = sec
			} else if res.IntervalSec != sec {
				res.IntervalSec = -1
			}
		}
		key := strings.ToLower(cfg.Host)
		if seenInFile[key] {
			duplicatesInCSV++
			res.Duplicates++
			res.Skipped++
			continue
		}
		seenInFile[key] = true
		if ids := existing[key]; len(ids) > 0 {
			duplicatesExisting++
			if len(ids) > 1 {
				// A CSV row identifies an existing monitor only by Host. When the
				// user intentionally created multiple monitors for the same host via
				// Duplicate, choosing one map entry would be non-deterministic. Fail
				// safe instead of updating an arbitrary duplicate.
				res.Duplicates++
				res.Skipped++
				if len(res.Errors) < 50 {
					res.Errors = append(res.Errors, fmt.Sprintf("riga %d: host ambiguo %q: %d monitor esistenti, aggiornamento saltato", idx+1, cfg.Host, len(ids)))
				}
				continue
			}
			id := ids[0]
			cfg.ID = id
			toUpdate[id] = cfg
			continue
		}
		newTargets++
		toAdd = append(toAdd, cfg)
	}
	res.GroupsDetected = len(groupsDetected)
	if res.IntervalSec < 0 {
		res.IntervalSec = 0
	}

	s.mu.Lock()
	wasRunning := s.running
	pausedBeforeImport := make(map[string]bool, len(s.monitors))
	for id, m := range s.monitors {
		if m.cfg.Enabled && (!m.running || m.state == statePaused) {
			pausedBeforeImport[id] = true
		}
	}
	shouldRunAfter := wasRunning
	for _, cfg := range toAdd {
		if cfg.Enabled {
			shouldRunAfter = true
			break
		}
	}
	if !shouldRunAfter {
		for _, cfg := range toUpdate {
			if cfg.Enabled {
				shouldRunAfter = true
				break
			}
		}
	}
	res.Updated = len(toUpdate)
	now := time.Now()
	s.importBatchActive = true
	// v9.0.3: CSV import is atomic from the scheduler perspective. All targets
	// are applied first, then one single replan/restart is performed. We never
	// StartMonitor each row one by one because that creates a dirty partial first
	// cycle with wrong spacing on 300+ imports.
	if s.latencySchedulerCancel != nil {
		s.latencySchedulerCancel()
		s.latencySchedulerCancel = nil
	}
	s.latencySchedulerRunning = false
	s.warmupActive = false
	s.lastReplanReason = "stop latency"
	s.lastReplanAt = now
	for id, cfg := range toUpdate {
		m, ok := s.monitors[id]
		if !ok {
			continue
		}
		if m.cancel != nil {
			m.cancel()
		}
		cfg.ID = id
		if !cfg.Enabled {
			cfg.Enabled = m.cfg.Enabled
		}
		normalizeMonitor(&cfg, settings)
		m.cfg = cfg
		m.cancel = nil
		m.inFlight = false
		m.waitingFirstSample = true
		m.lastError = "in attesa primo campione dopo import"
		m.nextCheck = time.Time{}
		if shouldRunAfter && cfg.Enabled && !pausedBeforeImport[id] {
			m.running = true
			m.state = stateWait
			m.stateSince = now
		} else {
			m.running = false
			m.waitingFirstSample = false
			if pausedBeforeImport[id] {
				m.state = statePaused
				m.lastError = "target pausato preservato durante import"
			}
		}
		res.Imported++
	}
	for _, cfg := range toAdd {
		// Import CREATE semantics must use the same server-owned, collision-safe
		// identity allocation as AddMonitor. Import rows are parsed before this
		// critical section, so a deterministic ID carried in cfg can be stale when
		// an existing monitor kept that ID after its host was edited. Never write
		// directly with that stale key: allocate against the live map instead.
		cfg.ID = nextAvailableMonitorIDLocked(s.monitors, cfg.Host)
		m := newMonitor(cfg, memoryHistoryLimitFor(settings, len(s.monitors)))
		m.waitingFirstSample = true
		m.lastError = "in attesa primo campione dopo import"
		m.nextCheck = time.Time{}
		if shouldRunAfter && cfg.Enabled {
			m.running = true
			m.state = stateWait
			m.stateSince = now
		}
		s.monitors[cfg.ID] = m
		delete(s.deletedHistory, cfg.ID)
		res.Imported++
	}
	if shouldRunAfter {
		s.running = true
		for id, m := range s.monitors {
			if m.cfg.Enabled {
				m.inFlight = false
				m.nextCheck = time.Time{}
				if pausedBeforeImport[id] {
					m.running = false
					m.waitingFirstSample = false
					m.state = statePaused
					m.lastError = "target pausato preservato durante import"
					continue
				}
				m.running = true
				if m.state == statePaused || m.state == stateUnknown || m.state == "" {
					m.state = stateWait
					m.stateSince = now
				}
				if m.sent == 0 && m.dnsErrorCount == 0 {
					m.waitingFirstSample = true
				}
			}
		}
	}
	totalAfter := len(s.monitors)
	enabledAfter := 0
	scheduledAfter := 0
	for _, m := range s.monitors {
		if m.cfg.Enabled {
			enabledAfter++
			if m.running {
				scheduledAfter++
			}
		}
	}
	if res.ProfileHint == "" {
		if enabledAfter >= 2000 {
			res.ProfileHint = "Large Scale / 2000+ Targets"
		} else if enabledAfter >= 1000 {
			res.ProfileHint = "Large Scale / 1000+ Targets"
		} else if enabledAfter >= 500 {
			res.ProfileHint = "Large Scale / 500+ Targets"
		} else if enabledAfter >= 300 {
			res.ProfileHint = "Large Scale / 300+ Targets"
		}
	}
	res.Audit = map[string]any{
		"filename": filename, "rowsRead": res.RowsRead, "validTargets": res.ValidTargets, "newTargets": newTargets, "updatedTargets": res.Updated, "duplicatesInCsv": duplicatesInCSV, "duplicatesExisting": duplicatesExisting, "duplicates": res.Duplicates, "skipped": res.Skipped, "invalidRows": maxInt(0, res.Skipped-res.Duplicates), "intervalSec": res.IntervalSec, "groupsDetected": res.GroupsDetected, "groups": groupsCount, "enabledTargets": enabledAfter, "scheduledTargets": scheduledAfter, "totalTargetsAfterImport": totalAfter, "profileHint": res.ProfileHint, "importAtomic": true,
	}
	if shouldRunAfter {
		s.applyLargeScaleRuntimeProfileLocked()
		s.warmupActive = enabledAfter >= 250
		s.replanLatencySchedulerLocked("csv import atomico")
	}
	audit := CSVImportAudit{Filename: filename, ImportedAt: time.Now(), RowsRead: res.RowsRead, ValidTargets: res.ValidTargets, Imported: res.Imported, Updated: res.Updated, NewTargets: newTargets, Duplicates: res.Duplicates, DuplicatesInCSV: duplicatesInCSV, DuplicatesExisting: duplicatesExisting, Skipped: res.Skipped, InvalidRows: maxInt(0, res.Skipped-res.Duplicates), IPv4Targets: res.IPv4Targets, FQDNTargets: res.FQDNTargets, SuspiciousIPs: res.SuspiciousIPs, IntervalSec: res.IntervalSec, GroupsDetected: res.GroupsDetected, NamesPreserved: res.NamesPreserved, EnabledTargets: enabledAfter, ScheduledTargets: scheduledAfter, ProfileHint: res.ProfileHint, Errors: append([]string(nil), res.Errors...), Groups: groupsCount}
	s.log("INFO", "Import", "", "", "IMPORT", "Import atomico completato: %d caricati/aggiornati, %d scartati, enabled=%d", res.Imported, res.Skipped, enabledAfter)
	s.importBatchActive = false
	s.mu.Unlock()
	if err := s.Save(); err != nil {
		msg := fmt.Sprintf("salvataggio persistente import fallito: %v", err)
		res.Errors = append(res.Errors, msg)
		audit.Errors = append(audit.Errors, msg)
	}
	s.writeLastImportAudit(audit)
	return res
}

func parseImportLine(line string) []string {
	line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
	if line == "" {
		return nil
	}
	// Supporta file esportati da Excel/LibreOffice, TXT consigliati, righe copiate da Word
	// e tabelle testuali con separatore pipe: Provider | Paese | Città | Host/IP.
	if strings.Contains(line, ";") {
		if fields := readCSVLine(line, ';'); len(fields) > 0 {
			return cleanImportFields(fields)
		}
	}
	if strings.Contains(line, "\t") {
		return cleanImportFields(strings.Split(line, "\t"))
	}
	// v8.1.0: import-ready CSV usa nomi completi con pipe nel campo Nome;
	// in quel caso la virgola resta il separatore reale e deve avere priorità.
	if strings.Contains(line, ",") {
		if fields := readCSVLine(line, ','); len(fields) > 0 {
			return cleanImportFields(fields)
		}
	}
	if strings.Contains(line, "|") {
		return cleanImportFields(strings.Split(line, "|"))
	}
	return cleanImportFields(strings.Fields(line))
}

func monitorConfigFromImportFields(fields []string, settings Settings) (MonitorConfig, error) {
	cfg := MonitorConfig{UseGlobalInterval: true, IntervalMs: settings.DefaultLatencyIntervalSec * 1000, TimeoutMs: 1000, PacketSize: 32, HighLatencyMs: settings.HighLatencyMs, LossThreshold: settings.LossThreshold, Mode: "auto", Enabled: true}
	if len(fields) == 0 {
		return cfg, errors.New("riga vuota")
	}
	host, hostIdx, ok := bestHostFromFields(fields)
	if !ok {
		return cfg, errors.New("host/IP non trovato")
	}
	cfg.Host = host

	// Formato completo consigliato: Nome,Host,Gruppo,Tag,IntervalloSec,TimeoutMs,WarningMs,Note
	// oppure Nome;Host;Gruppo;Tag;IntervalloSec;TimeoutMs;WarningMs;Note.
	if len(fields) >= 2 && hostIdx == 1 {
		cfg.Name = cleanLabel(fields[0], 220)
		if len(fields) > 2 {
			cfg.Group = cleanLabel(fields[2], 60)
		}
		if len(fields) > 3 {
			possibleInterval := parseIntervalMsOrSec(fields[3], 0)
			if possibleInterval > 0 && len(fields) == 4 {
				cfg.IntervalMs = possibleInterval
				cfg.UseGlobalInterval = false
			} else {
				cfg.Tags = cleanLabel(fields[3], 160)
			}
		}
		if len(fields) > 4 {
			cfg.IntervalMs = parseIntervalMsOrSec(fields[4], cfg.IntervalMs)
			cfg.UseGlobalInterval = false
		}
		if len(fields) > 5 {
			cfg.TimeoutMs = parseIntOrDefault(fields[5], cfg.TimeoutMs)
		}
		if len(fields) > 6 {
			cfg.HighLatencyMs = parseIntOrDefault(fields[6], cfg.HighLatencyMs)
		}
		if len(fields) > 7 {
			cfg.Notes = cleanLabel(strings.Join(fields[7:], " "), 500)
		}
	} else {
		cfg.Name = buildImportName(fields, hostIdx, host)
		cfg.Group = buildImportGroup(fields, hostIdx)
		cfg.Tags = buildImportTags(fields, hostIdx)
		// Se in una riga libera è presente un numero finale tipo 30s/30/sec, lo usa come intervallo.
		if iv := findLooseInterval(fields, hostIdx); iv > 0 {
			cfg.IntervalMs = iv
			cfg.UseGlobalInterval = false
		}
	}
	if cfg.Name == "" {
		cfg.Name = cfg.Host
	}
	if cfg.Group == "" {
		cfg.Group = "Import"
	}
	if err := validateTarget(cfg.Host); err != nil {
		return cfg, err
	}
	normalizeMonitor(&cfg, settings)
	return cfg, nil
}

func readCSVLine(line string, comma rune) []string {
	r := csv.NewReader(strings.NewReader(line))
	r.Comma = comma
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1
	fields, err := r.Read()
	if err == nil && len(fields) > 0 {
		return fields
	}
	return nil
}

func cleanImportFields(fields []string) []string {
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(strings.TrimPrefix(f, "\ufeff"))
		f = strings.Trim(f, "\"'")
		out = append(out, f)
	}
	return out
}

func isImportHeader(fields []string) bool {
	if len(fields) < 2 {
		return false
	}
	first := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(fields[0]), "\ufeff"))
	second := strings.ToLower(strings.TrimSpace(fields[1]))
	joined := strings.ToLower(strings.Join(fields, ","))
	return (first == "nome" || first == "name" || strings.Contains(joined, "nome")) && (second == "host" || strings.Contains(joined, "host"))
}

func isImportSectionLine(fields []string) bool {
	cleaned := []string{}
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" {
			cleaned = append(cleaned, f)
		}
	}
	if len(cleaned) == 0 {
		return true
	}
	joined := strings.ToLower(strings.Join(cleaned, " "))
	if strings.HasPrefix(joined, "lista server") || strings.HasPrefix(joined, "(") {
		return true
	}
	if strings.EqualFold(cleaned[0], "server") {
		return true
	}
	_, _, ok := bestHostFromFields(cleaned)
	return !ok
}

func bestHostFromFields(fields []string) (string, int, bool) {
	// v8.1.0: nel CSV import-ready il campo 0 è il nome completo e può contenere
	// l'IP come parte del titolo; il campo 1 è l'Host reale da usare.
	if len(fields) > 1 {
		preferred := cleanImportHost(fields[1])
		if preferred != "" {
			if err := validateTarget(preferred); err == nil {
				return preferred, 1, true
			}
		}
	}
	bestHost := ""
	bestIdx := -1
	bestScore := 0
	multi := len(fields) > 1
	for idx, f := range fields {
		for _, cand := range hostCandidatesFromField(f) {
			if err := validateTarget(cand); err != nil {
				continue
			}
			score := hostScore(cand, multi)
			if score > bestScore {
				bestScore = score
				bestHost = cand
				bestIdx = idx
			}
		}
	}
	return bestHost, bestIdx, bestScore > 0
}

func hostCandidatesFromField(v string) []string {
	v = strings.TrimSpace(strings.TrimPrefix(v, "\ufeff"))
	v = strings.Trim(v, "\"'")
	if v == "" {
		return nil
	}
	out := []string{}
	add := func(x string) {
		x = cleanImportHost(x)
		if x == "" {
			return
		}
		for _, ex := range out {
			if strings.EqualFold(ex, x) {
				return
			}
		}
		out = append(out, x)
	}
	add(v)
	seps := func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == ',' || r == ';' || r == '|' || r == '(' || r == ')' || r == '<' || r == '>'
	}
	for _, tok := range strings.FieldsFunc(v, seps) {
		add(tok)
	}
	return out
}

func hostScore(host string, multi bool) int {
	h := strings.TrimSpace(host)
	if h == "" {
		return 0
	}
	if ip := net.ParseIP(h); ip != nil {
		return 120
	}
	if strings.EqualFold(h, "localhost") {
		if multi {
			return 5
		}
		return 60
	}
	if strings.Contains(h, ".") {
		return 80 + strings.Count(h, ".")
	}
	// Evita di interpretare provider, paesi o città come host nelle righe tabellari.
	if multi {
		return 0
	}
	return 30
}

func buildImportName(fields []string, hostIdx int, host string) string {
	// V4: keep the display name clean. Do not concatenate host, group, tags,
	// country and provider into one unreadable label. The host is shown in a
	// separate GUI field, while provider/country/tag remain metadata.
	parts := []string{}
	seen := map[string]bool{}
	for i, raw := range fields {
		f := cleanLabel(raw, 46)
		lf := strings.ToLower(strings.TrimSpace(f))
		if f == "" || i == hostIdx || looksLikeCountryCode(f) || strings.EqualFold(f, "Server") {
			continue
		}
		if strings.EqualFold(f, host) || isLikelyHostToken(f) || looksLikeIntervalToken(f) {
			continue
		}
		if seen[lf] {
			continue
		}
		seen[lf] = true
		parts = append(parts, f)
		if len(parts) >= 2 {
			break
		}
	}
	if len(parts) == 0 {
		return host
	}
	return cleanLabel(strings.Join(parts, " "), 80)
}

func isLikelyHostToken(v string) bool {
	v = strings.TrimSpace(strings.Trim(v, "[]"))
	if v == "" {
		return false
	}
	if net.ParseIP(v) != nil {
		return true
	}
	if strings.Count(v, ".") >= 1 && !strings.Contains(v, " ") {
		return true
	}
	return false
}

func looksLikeIntervalToken(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return false
	}
	if strings.HasSuffix(v, "s") || strings.HasSuffix(v, "sec") || strings.HasSuffix(v, "secondi") {
		v = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(v, "secondi"), "sec"), "s")
	}
	if _, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
		return true
	}
	return false
}

func buildImportGroup(fields []string, hostIdx int) string {
	for i, f := range fields {
		f = cleanLabel(f, 60)
		if f == "" || i == hostIdx || looksLikeCountryCode(f) {
			continue
		}
		if strings.EqualFold(f, "Server") {
			continue
		}
		return f
	}
	return "Import"
}

func buildImportTags(fields []string, hostIdx int) string {
	parts := []string{}
	for i, f := range fields {
		f = cleanLabel(f, 40)
		if f == "" || i == hostIdx {
			continue
		}
		if strings.EqualFold(f, "Server") {
			continue
		}
		parts = append(parts, f)
	}
	return cleanLabel(strings.Join(parts, ","), 160)
}

func looksLikeCountryCode(v string) bool {
	v = strings.TrimSpace(v)
	if len(v) != 2 {
		return false
	}
	for _, r := range v {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func findLooseInterval(fields []string, hostIdx int) int {
	for i := len(fields) - 1; i >= 0; i-- {
		if i == hostIdx {
			continue
		}
		f := strings.ToLower(strings.TrimSpace(fields[i]))
		if strings.HasSuffix(f, "s") || strings.HasSuffix(f, "sec") || strings.HasSuffix(f, "ms") {
			if n := parseIntervalMsOrSec(f, 0); n > 0 {
				return n
			}
		}
	}
	return 0
}

func cleanImportHost(v string) string {
	h := strings.TrimSpace(strings.TrimPrefix(v, "\ufeff"))
	h = strings.Trim(h, "\"'")
	if strings.Contains(h, "://") {
		if u, err := url.Parse(h); err == nil {
			if u.Hostname() != "" {
				h = u.Hostname()
			} else if u.Path != "" {
				h = u.Path
			}
		}
	}
	if host, _, err := net.SplitHostPort(h); err == nil && host != "" {
		h = host
	}
	h = strings.TrimPrefix(strings.TrimSuffix(h, "]"), "[")
	h = strings.TrimSuffix(h, ".")
	h = strings.TrimSpace(h)
	if net.ParseIP(h) != nil || strings.Contains(h, ".") || strings.EqualFold(h, "localhost") {
		return h
	}
	// Estrae il primo token host-like da campi misti, es. "217.74.8.251 AT".
	for _, tok := range strings.FieldsFunc(h, func(r rune) bool { return r == ' ' || r == '\t' || r == ',' || r == ';' || r == '|' }) {
		tok = strings.Trim(tok, "[]()<>\"'")
		if net.ParseIP(tok) != nil || strings.Contains(tok, ".") || strings.EqualFold(tok, "localhost") {
			return strings.TrimSuffix(tok, ".")
		}
	}
	return h
}

func parseIntervalMsOrSec(v string, def int) int {
	s := strings.ToLower(strings.TrimSpace(v))
	s = strings.TrimSuffix(s, ".0")
	if s == "" {
		return def
	}
	if strings.HasSuffix(s, "ms") {
		return parseIntOrDefault(strings.TrimSuffix(s, "ms"), def)
	}
	if strings.HasSuffix(s, "sec") {
		n := parseIntOrDefault(strings.TrimSuffix(s, "sec"), 0)
		if n > 0 {
			return n * 1000
		}
		return def
	}
	if strings.HasSuffix(s, "s") {
		n := parseIntOrDefault(strings.TrimSuffix(s, "s"), 0)
		if n > 0 {
			return n * 1000
		}
		return def
	}
	n := parseIntOrDefault(s, def)
	// I file import usano IntervalloSec: 30 significa 30 secondi. Per compatibilità,
	// valori >= 1000 vengono trattati come millisecondi espliciti.
	if n > 0 && n < 1000 {
		return n * 1000
	}
	return n
}

func parseIntOrDefault(v string, def int) int {
	v = strings.TrimSpace(strings.TrimSuffix(strings.ToLower(v), "ms"))
	if v == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil || n <= 0 {
		return def
	}
	return n
}

// TargetSuspensionStatus describes the conservative v10.0.23 manual control.
// It does not represent backend availability: the backend can be online while
// all latency destinations are manually suspended.
type TargetSuspensionStatus struct {
	OK                bool      `json:"ok"`
	Active            bool      `json:"active"`
	State             string    `json:"state"`
	TotalTargets      int       `json:"totalTargets"`
	EnabledTargets    int       `json:"enabledTargets"`
	RunningTargets    int       `json:"runningTargets"`
	PausedTargets     int       `json:"pausedTargets"`
	RememberedTargets int       `json:"rememberedTargets"`
	LastChanged       time.Time `json:"lastChanged,omitempty"`
	Message           string    `json:"message"`
	Affected          int       `json:"affected,omitempty"`
}

func (s *AppState) clearTargetSuspensionIDsLocked() {
	if s.targetSuspensionIDs == nil {
		s.targetSuspensionIDs = map[string]bool{}
		return
	}
	for id := range s.targetSuspensionIDs {
		delete(s.targetSuspensionIDs, id)
	}
}

func (s *AppState) targetSuspensionStatusLocked(message string, affected int) TargetSuspensionStatus {
	st := TargetSuspensionStatus{OK: true, Active: s.targetSuspensionActive, State: "active", LastChanged: s.targetSuspensionChangedAt, Message: message, Affected: affected}
	if st.Message == "" {
		st.Message = s.targetSuspensionLastMessage
	}
	if st.Message == "" {
		st.Message = "Monitoraggio destinazioni attivo"
	}
	if s.targetSuspensionIDs != nil {
		st.RememberedTargets = len(s.targetSuspensionIDs)
	}
	st.TotalTargets = len(s.monitors)
	for _, m := range s.monitors {
		if m.cfg.Enabled {
			st.EnabledTargets++
			if m.running {
				st.RunningTargets++
			} else {
				st.PausedTargets++
			}
		}
	}
	if s.targetSuspensionActive {
		st.State = "suspended"
		if st.Message == "" || st.Message == "Monitoraggio destinazioni attivo" {
			st.Message = "Monitoraggio destinazioni sospeso manualmente"
		}
	} else if st.EnabledTargets == 0 {
		st.State = "empty"
		if st.Message == "" || st.Message == "Monitoraggio destinazioni attivo" {
			st.Message = "Nessuna destinazione abilitata"
		}
	} else if st.RunningTargets == 0 {
		st.State = "paused"
		if st.Message == "" || st.Message == "Monitoraggio destinazioni attivo" {
			st.Message = "Destinazioni abilitate ma non programmate"
		}
	}
	return st
}

func (s *AppState) TargetSuspensionStatus() TargetSuspensionStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.targetSuspensionStatusLocked("", 0)
}

// SuspendRunningLatencyTargets conservatively pauses only destinations that were
// already running. It does not call StopLatency, does not rewrite MonitorConfig,
// does not clear history/graphs and does not mark targets as DOWN or Packet Loss.
func (s *AppState) SuspendRunningLatencyTargets() TargetSuspensionStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if s.targetSuspensionIDs == nil {
		s.targetSuspensionIDs = map[string]bool{}
	}
	if s.targetSuspensionActive && len(s.targetSuspensionIDs) > 0 {
		return s.targetSuspensionStatusLocked("Monitoraggio destinazioni già sospeso", 0)
	}
	// A new manual suspension snapshot always reflects the current running set.
	s.clearTargetSuspensionIDsLocked()
	affected := 0
	for id, m := range s.monitors {
		if !m.cfg.Enabled || !m.running {
			continue
		}
		if m.cancel != nil {
			m.cancel()
		}
		m.cancel = nil
		m.running = false
		m.inFlight = false
		m.waitingFirstSample = false
		// Stopping/suspending is an observation boundary, never downtime.
		m.lastDownStarted = time.Time{}
		m.state = statePaused
		m.stateSince = now
		m.lastError = "sospeso manualmente dalla pagina Destinazioni"
		m.nextCheck = time.Time{}
		s.targetSuspensionIDs[id] = true
		affected++
	}
	if affected > 0 {
		if s.latencySchedulerCancel != nil {
			s.latencySchedulerCancel()
			s.latencySchedulerCancel = nil
		}
		// Invalida eventuali ping già pianificati dalla generazione precedente:
		// eventuali risultati tardivi vengono scartati come stale/no-sample e non
		// aumentano Packet Loss RAW.
		s.schedulerGeneration++
		s.latencySchedulerRunning = false
		s.running = false
		s.warmupActive = false
		s.lastReplanReason = "safe target suspension"
		s.lastReplanAt = now
		s.targetSuspensionActive = true
		s.targetSuspensionChangedAt = now
		s.targetSuspensionLastMessage = fmt.Sprintf("Monitoraggio sospeso manualmente: %d destinazioni fermate", affected)
		s.log("INFO", "Target Suspension", "", "", statePaused, "Sospensione manuale sicura: %d destinazioni", affected)
		return s.targetSuspensionStatusLocked(s.targetSuspensionLastMessage, affected)
	}
	s.targetSuspensionActive = false
	s.targetSuspensionChangedAt = now
	s.targetSuspensionLastMessage = "Nessuna destinazione running da sospendere"
	return s.targetSuspensionStatusLocked(s.targetSuspensionLastMessage, 0)
}

// ResumeSuspendedLatencyTargets resumes only the destinations remembered by the
// last safe suspension operation. Targets that were already paused before the
// suspension remain paused.
func (s *AppState) ResumeSuspendedLatencyTargets() TargetSuspensionStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if s.targetSuspensionIDs == nil || len(s.targetSuspensionIDs) == 0 {
		s.targetSuspensionActive = false
		s.targetSuspensionChangedAt = now
		s.targetSuspensionLastMessage = "Nessuna sospensione manuale da ripristinare"
		return s.targetSuspensionStatusLocked(s.targetSuspensionLastMessage, 0)
	}
	affected := 0
	for id := range s.targetSuspensionIDs {
		m, ok := s.monitors[id]
		if !ok || !m.cfg.Enabled {
			delete(s.targetSuspensionIDs, id)
			continue
		}
		if m.cancel != nil {
			m.cancel()
		}
		m.cancel = nil
		m.running = true
		m.inFlight = false
		m.waitingFirstSample = true
		m.nextCheck = time.Time{}
		if m.state == statePaused || m.state == stateUnknown || m.state == "" {
			m.state = stateWait
			m.stateSince = now
		}
		m.lastError = "ripresa dopo sospensione manuale"
		affected++
	}
	s.clearTargetSuspensionIDsLocked()
	s.targetSuspensionActive = false
	s.targetSuspensionChangedAt = now
	s.targetSuspensionLastMessage = fmt.Sprintf("Monitoraggio ripreso: %d destinazioni riattivate", affected)
	if affected > 0 {
		s.running = true
		s.applyLargeScaleRuntimeProfileLocked()
		s.warmupActive = affected >= 250
		s.replanLatencySchedulerLocked("safe target suspension resume")
		s.log("INFO", "Target Suspension", "", "", "RUNNING", "Ripresa manuale sicura: %d destinazioni", affected)
	}
	return s.targetSuspensionStatusLocked(s.targetSuspensionLastMessage, affected)
}

func (s *AppState) StartLatency() {
	s.mu.Lock()
	now := time.Now()
	s.running = true
	s.targetSuspensionActive = false
	s.clearTargetSuspensionIDsLocked()
	s.targetSuspensionChangedAt = now
	s.targetSuspensionLastMessage = "Monitoraggio avviato dal controllo globale"
	for _, m := range s.monitors {
		if !m.cfg.Enabled {
			continue
		}
		if m.cancel != nil {
			// Cancella eventuali loop legacy per-monitor: dalla v9.0.2/v9.0.3 il motore
			// usa un unico Central Paced Scheduler.
			m.cancel()
		}
		m.cancel = nil
		m.running = true
		if m.state == statePaused || m.state == stateUnknown {
			m.state = stateWait
		}
		m.stateSince = now
		m.inFlight = false
		if m.sent == 0 && m.dnsErrorCount == 0 {
			m.waitingFirstSample = true
		}
		// Warm-up controllato: il primo ciclo viene distribuito dal pacer centrale,
		// senza marcare DOWN/LOSS prima del primo campione reale.
		m.nextCheck = time.Time{}
	}
	s.applyLargeScaleRuntimeProfileLocked()
	s.resizeIdlePingSemaphoreLocked()
	s.warmupActive = true
	s.replanLatencySchedulerLocked("start latency")
	s.log("INFO", "Latency", "", "", "RUNNING", "Monitoraggio Latency avviato con Central Paced Scheduler")
	s.mu.Unlock()
}

// resizeIdlePingSemaphoreLocked applies a saved ping limit as soon as no worker
// is using the current channel.
func (s *AppState) resizeIdlePingSemaphoreLocked() {
	if limit := s.settings.MaxConcurrentPings; limit > 0 && s.activePings == 0 && s.queuedPings == 0 && cap(s.sem) != limit {
		s.sem = make(chan struct{}, limit)
	}
}

func (s *AppState) StopLatency() {
	s.mu.Lock()
	now := time.Now()
	s.running = false
	s.targetSuspensionActive = false
	s.clearTargetSuspensionIDsLocked()
	s.targetSuspensionChangedAt = now
	s.targetSuspensionLastMessage = "Monitoraggio fermato dal controllo globale"
	if s.latencySchedulerCancel != nil {
		s.latencySchedulerCancel()
		s.latencySchedulerCancel = nil
	}
	// Stop is a hard observation boundary: invalidate every ping already
	// scheduled by the previous generation so a late cancellation/result cannot
	// move a PAUSED monitor back to WARNING or append post-stop history.
	s.schedulerGeneration++
	s.latencySchedulerRunning = false
	s.warmupActive = false
	s.lastReplanReason = "stop latency"
	s.lastReplanAt = time.Now()
	for _, m := range s.monitors {
		if m.cancel != nil {
			m.cancel()
		}
		m.cancel = nil
		m.running = false
		m.inFlight = false
		m.waitingFirstSample = false
		// Stopping/suspending is an observation boundary, never downtime.
		m.lastDownStarted = time.Time{}
		m.state = statePaused
		m.stateSince = now
	}
	s.log("INFO", "Latency", "", "", statePaused, "Monitoraggio Latency fermato")
	s.mu.Unlock()
}

func (s *AppState) StartMonitor(id string) {
	s.mu.Lock()
	m, ok := s.monitors[id]
	if !ok || m.running {
		s.mu.Unlock()
		return
	}
	if m.cancel != nil {
		m.cancel()
	}
	m.cancel = nil
	m.running = true
	m.cfg.Enabled = true
	s.running = true
	if m.state == statePaused || m.state == stateUnknown {
		m.state = stateWait
	}
	m.stateSince = time.Now()
	m.nextCheck = time.Time{}
	m.inFlight = false
	m.waitingFirstSample = true
	s.applyLargeScaleRuntimeProfileLocked()
	s.replanLatencySchedulerLocked("start monitor")
	s.mu.Unlock()
}

func (s *AppState) StopMonitor(id string) {
	s.mu.Lock()
	if m, ok := s.monitors[id]; ok {
		if m.cancel != nil {
			m.cancel()
		}
		m.cancel = nil
		m.running = false
		m.inFlight = false
		m.waitingFirstSample = false
		// Stopping/suspending is an observation boundary, never downtime.
		m.lastDownStarted = time.Time{}
		m.state = statePaused
		m.stateSince = time.Now()
	}
	anyRunning := false
	for _, m := range s.monitors {
		if m.running {
			anyRunning = true
			break
		}
	}
	s.running = anyRunning
	if !anyRunning {
		if s.latencySchedulerCancel != nil {
			s.latencySchedulerCancel()
			s.latencySchedulerCancel = nil
		}
		// No replan follows when the last target stops, therefore explicitly
		// invalidate the current generation to reject any result still in flight.
		s.schedulerGeneration++
		s.latencySchedulerRunning = false
	} else {
		s.replanLatencySchedulerLocked("stop monitor")
	}
	s.mu.Unlock()
}

type pacedSchedulerTarget struct {
	ID         string
	Config     MonitorConfig
	Interval   time.Duration
	NextDue    time.Time
	Generation uint64
	Epoch      uint64
}

// schedulerContinuityThresholdLocked returns the maximum interval without any
// scheduling/completion progress before the central latency scheduler is treated
// as stalled. The threshold follows the fastest active target, while keeping a
// conservative two-minute floor so normal large-scale pacing can never trigger
// a false repair.
func (s *AppState) schedulerContinuityThresholdLocked() time.Duration {
	fastest := time.Duration(0)
	for _, m := range s.monitors {
		if !m.running || !m.cfg.Enabled {
			continue
		}
		interval := effectiveMonitorInterval(m.cfg, s.settings)
		if interval <= 0 {
			continue
		}
		if fastest == 0 || interval < fastest {
			fastest = interval
		}
	}
	if fastest <= 0 {
		fastest = time.Duration(maxInt(1, s.settings.DefaultLatencyIntervalSec)) * time.Second
	}
	// The central pacer intentionally never cycles faster than 30 s at 250+
	// targets. Mirror that rule here before deriving the stale threshold.
	active := 0
	for _, m := range s.monitors {
		if m.running && m.cfg.Enabled {
			active++
		}
	}
	if active >= 250 && fastest < 30*time.Second {
		fastest = 30 * time.Second
	}
	threshold := fastest*4 + 30*time.Second
	if threshold < 2*time.Minute {
		threshold = 2 * time.Minute
	}
	if threshold > 6*time.Hour {
		threshold = 6 * time.Hour
	}
	return threshold
}

func (s *AppState) latencySchedulerContinuityStateLocked(now time.Time) (bool, string, time.Duration) {
	if !s.running {
		return false, "", 0
	}
	active := 0
	var latest time.Time
	for _, m := range s.monitors {
		if !m.running || !m.cfg.Enabled {
			continue
		}
		active++
		for _, t := range []time.Time{m.lastScheduledAt, m.lastSentAt, m.lastCompletedAt, m.lastCheck} {
			if t.After(latest) {
				latest = t
			}
		}
	}
	if active == 0 {
		return false, "", 0
	}
	if !s.latencySchedulerRunning || s.latencySchedulerCancel == nil {
		return true, "scheduler non attivo mentre il motore risulta RUNNING", 0
	}
	baseline := latest
	if baseline.IsZero() || s.schedulerStartedAt.After(baseline) {
		baseline = s.schedulerStartedAt
	}
	if baseline.IsZero() || now.Before(baseline) {
		return false, "", 0
	}
	age := now.Sub(baseline)
	threshold := s.schedulerContinuityThresholdLocked()
	if age > threshold {
		return true, fmt.Sprintf("nessun avanzamento scheduler da %s (soglia %s)", age.Round(time.Second), threshold.Round(time.Second)), age
	}
	return false, "", age
}

// repairLatencySchedulerContinuity is deliberately narrow: it never changes
// destinations, counters, history, thresholds or user settings. It only clears
// stale in-flight/next-check runtime gates and replans the same enabled targets.
// This closes the failure mode where the UI can still report ENGINE RUNNING
// while the central scheduler has exited or stopped making progress, which
// otherwise appears as a large unexplained blank interval in every graph.
func (s *AppState) repairLatencySchedulerContinuity(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	broken, reason, _ := s.latencySchedulerContinuityStateLocked(now)
	if !broken {
		return false
	}
	for _, m := range s.monitors {
		if !m.running || !m.cfg.Enabled {
			continue
		}
		m.inFlight = false
		m.nextCheck = time.Time{}
	}
	s.schedulerWatchdogRepairs++
	s.schedulerWatchdogLastRepair = now
	s.log("WARN", "Scheduler", "", "", "CONTINUITY REPAIR", "Ripristino automatico continuità monitoraggio: %s", reason)
	s.replanLatencySchedulerLocked("scheduler continuity watchdog")
	return true
}

func (s *AppState) startLatencySchedulerContinuityWatchdog() {
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for now := range ticker.C {
			s.repairLatencySchedulerContinuity(now)
		}
	}()
}

func (s *AppState) ensureLatencySchedulerLocked() {
	if s.latencySchedulerRunning && s.latencySchedulerCancel != nil {
		return
	}
	s.replanLatencySchedulerLocked("ensure scheduler")
}

func (s *AppState) replanLatencySchedulerLocked(reason string) {
	if s.latencySchedulerCancel != nil {
		s.latencySchedulerCancel()
		s.latencySchedulerCancel = nil
	}
	s.schedulerGeneration++
	s.lastReplanReason = reason
	s.lastReplanAt = time.Now()
	s.schedulerStartedAt = s.lastReplanAt
	s.schedulerPlannedThisCycle = 0
	s.schedulerCompletedThisCycle = 0
	s.schedulerCurrentCycleTargetCount = 0
	if !s.running {
		s.latencySchedulerRunning = false
		s.warmupActive = false
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.latencySchedulerCancel = cancel
	s.latencySchedulerRunning = true
	generation := s.schedulerGeneration
	go s.centralPacedLatencyScheduler(ctx, generation)
}

func (s *AppState) applyLargeScaleRuntimeProfileLocked() {
	active := 0
	for _, m := range s.monitors {
		if m.cfg.Enabled && m.running {
			active++
		}
	}
	if active < 250 {
		return
	}
	changed := false
	if active >= 2000 {
		if s.settings.PerformanceProfile != "Large Scale / 2000+ Targets" {
			s.settings.PerformanceProfile = "Large Scale / 2000+ Targets"
			changed = true
		}
		if s.settings.MaxConcurrentPings != 128 {
			s.settings.MaxConcurrentPings = 128
			changed = true
		}
		if s.settings.UIRefreshMs < 6000 {
			s.settings.UIRefreshMs = 6000
			changed = true
		}
	} else if active >= 1000 {
		if s.settings.PerformanceProfile != "Large Scale / 1000+ Targets" {
			s.settings.PerformanceProfile = "Large Scale / 1000+ Targets"
			changed = true
		}
		if s.settings.MaxConcurrentPings != 64 {
			s.settings.MaxConcurrentPings = 64
			changed = true
		}
		if s.settings.UIRefreshMs < 4500 {
			s.settings.UIRefreshMs = 4500
			changed = true
		}
	} else if active >= 500 {
		if s.settings.PerformanceProfile != "Large Scale / 500+ Targets" {
			s.settings.PerformanceProfile = "Large Scale / 500+ Targets"
			changed = true
		}
		if s.settings.MaxConcurrentPings != 32 {
			s.settings.MaxConcurrentPings = 32
			changed = true
		}
		if s.settings.UIRefreshMs < 3200 {
			s.settings.UIRefreshMs = 3200
			changed = true
		}
	} else {
		if s.settings.PerformanceProfile != "Large Scale / 300+ Targets" {
			s.settings.PerformanceProfile = "Large Scale / 300+ Targets"
			changed = true
		}
		if s.settings.MaxConcurrentPings != 32 {
			s.settings.MaxConcurrentPings = 32
			changed = true
		}
		if s.settings.UIRefreshMs < 3000 {
			s.settings.UIRefreshMs = 3000
			changed = true
		}
	}
	if s.settings.DefaultLatencyIntervalSec < 30 {
		s.settings.DefaultLatencyIntervalSec = 30
		changed = true
	}
	if s.settings.EnableAutoTrace {
		s.settings.EnableAutoTrace = false
		changed = true
	}
	if s.settings.GraphPoints > 150 && active < 500 {
		s.settings.GraphPoints = 150
		changed = true
	}
	if s.settings.GraphPoints > 100 && active >= 1000 {
		s.settings.GraphPoints = 100
		changed = true
	} else if s.settings.GraphPoints > 120 && active >= 500 {
		s.settings.GraphPoints = 120
		changed = true
	}
	if s.settings.HistoryLimit > 900 && active < 500 {
		s.settings.HistoryLimit = 900
		changed = true
	}
	if s.settings.HistoryLimit > 500 && active >= 2000 {
		s.settings.HistoryLimit = 500
		changed = true
	} else if s.settings.HistoryLimit > 600 && active >= 500 {
		s.settings.HistoryLimit = 600
		changed = true
	}
	if s.settings.InMemoryHistoryPoints > 500 && active >= 2000 {
		s.settings.InMemoryHistoryPoints = 500
		changed = true
	}
	if s.activePings == 0 && s.queuedPings == 0 && cap(s.sem) != s.settings.MaxConcurrentPings {
		s.sem = make(chan struct{}, s.settings.MaxConcurrentPings)
		changed = true
	}
	if s.mtrActivePings == 0 && s.mtrQueuedPings == 0 && cap(s.mtrSem) != s.settings.MaxConcurrentMTR {
		s.mtrSem = make(chan struct{}, s.settings.MaxConcurrentMTR)
		changed = true
	}
	if changed {
		s.log("INFO", "Scheduler", "", "", "300+ STABLE", "Profilo runtime protetto attivo: Central Paced Scheduler, max ping %d, WinMTR max %d, UI refresh %d ms", s.settings.MaxConcurrentPings, s.settings.MaxConcurrentMTR, s.settings.UIRefreshMs)
	}
}

func (s *AppState) centralPacedLatencyScheduler(ctx context.Context, generation uint64) {
	defer s.recoverWorker("Central Paced Latency Scheduler")
	defer func() {
		s.mu.Lock()
		if s.schedulerGeneration == generation {
			s.latencySchedulerRunning = false
		}
		s.mu.Unlock()
	}()
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		targets, st := s.pacedSchedulerTargets()
		if len(targets) == 0 {
			if !sleepWithContext(ctx, 500*time.Millisecond) {
				return
			}
			continue
		}
		cycleInterval := pacedCycleInterval(targets, st)
		spacing := pacedSpacing(cycleInterval, len(targets))
		cycleStart := time.Now()
		plan := planSchedulerCycle(targets, cycleStart, cycleInterval, spacing)
		s.mu.Lock()
		s.schedulerExpectedSpacing = cycleInterval / time.Duration(len(targets))
		s.schedulerEffectiveSpacing = spacing
		s.schedulerSpacing = spacing
		s.schedulerCurrentCycleTargetCount = len(plan)
		s.schedulerPlannedThisCycle = 0
		s.schedulerCompletedThisCycle = 0
		s.schedulerCycles++
		s.mu.Unlock()
		for _, probe := range plan {
			if !waitUntilWithContext(ctx, probe.At) {
				return
			}
			if !s.trySchedulePingWithin(probe.Target.ID, probe.At, cycleTolerance(probe.Target.Interval, cycleInterval)) {
				continue
			}
			go s.executeScheduledPing(ctx, probe.Target, probe.At)
		}
		elapsed := time.Since(cycleStart)
		s.mu.Lock()
		s.schedulerCycleDuration = elapsed
		if elapsed > cycleInterval+spacing {
			s.schedulerCycleOverrun++
		}
		if s.schedulerCompletedThisCycle >= uint64(len(plan)) || !s.anyWaitingFirstSampleLocked() {
			s.warmupActive = false
		}
		s.mu.Unlock()
		if !waitUntilWithContext(ctx, cycleStart.Add(cycleInterval)) {
			return
		}
	}
}

type plannedProbe struct {
	Target pacedSchedulerTarget
	At     time.Time
}

// planSchedulerCycle decides when each target is probed in the cycle.
//
// Slots spread the targets over the cycle, but the order changes when intervals
// differ. A slot earlier than the due time used to drop the probe for a whole
// cycle (up to 27% of the probes of the fastest target were never sent), and a
// target with a longer interval was rounded up to the next cycle. Now it is
// probed when it is due. A target that is not due before the next cycle is left
// out: it is not a skipped probe and must not be counted as one.
func planSchedulerCycle(targets []pacedSchedulerTarget, start time.Time, cycle, spacing time.Duration) []plannedProbe {
	plan := make([]plannedProbe, 0, len(targets))
	end := start.Add(cycle)
	for i, target := range targets {
		at := start.Add(time.Duration(i) * spacing)
		if due := target.NextDue; !due.IsZero() {
			switch {
			case at.Add(cycleTolerance(target.Interval, cycle)).Before(due):
				if !due.Before(end) {
					continue
				}
				at = due
			case target.Interval > cycle && at.After(due):
				at = due
				if at.Before(start) {
					at = start
				}
			}
		}
		plan = append(plan, plannedProbe{Target: target, At: at})
	}
	sort.SliceStable(plan, func(i, j int) bool { return plan[i].At.Before(plan[j].At) })
	return plan
}

func (s *AppState) pacedSchedulerTargets() ([]pacedSchedulerTarget, Settings) {
	s.mu.Lock()
	s.applyLargeScaleRuntimeProfileLocked()
	s.resizeIdlePingSemaphoreLocked()
	settings := s.settings
	generation := s.schedulerGeneration
	out := make([]pacedSchedulerTarget, 0, len(s.monitors))
	for id, m := range s.monitors {
		if !m.running || !m.cfg.Enabled {
			continue
		}
		cfg := m.cfg
		interval := effectiveMonitorInterval(cfg, settings)
		out = append(out, pacedSchedulerTarget{ID: id, Config: cfg, Interval: interval, NextDue: m.nextCheck, Generation: generation, Epoch: m.epoch})
	}
	s.mu.Unlock()
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].NextDue.IsZero() != out[j].NextDue.IsZero() {
			return out[i].NextDue.IsZero()
		}
		if !out[i].NextDue.Equal(out[j].NextDue) {
			return out[i].NextDue.Before(out[j].NextDue)
		}
		if out[i].Config.Group != out[j].Config.Group {
			return out[i].Config.Group < out[j].Config.Group
		}
		if out[i].Config.Name != out[j].Config.Name {
			return out[i].Config.Name < out[j].Config.Name
		}
		return out[i].ID < out[j].ID
	})
	return out, settings
}

func pacedCycleInterval(targets []pacedSchedulerTarget, st Settings) time.Duration {
	if len(targets) == 0 {
		return time.Duration(maxInt(1, st.DefaultLatencyIntervalSec)) * time.Second
	}
	cycle := time.Duration(maxInt(1, st.DefaultLatencyIntervalSec)) * time.Second
	for i, target := range targets {
		if target.Interval <= 0 {
			continue
		}
		if i == 0 || target.Interval < cycle {
			cycle = target.Interval
		}
	}
	if len(targets) >= 250 && cycle < 30*time.Second {
		cycle = 30 * time.Second
	}
	if cycle < time.Second {
		cycle = time.Second
	}
	return cycle
}

func pacedSpacing(cycle time.Duration, count int) time.Duration {
	if count <= 1 {
		return cycle
	}
	spacing := cycle / time.Duration(count)
	// Preserve the historical 20 ms floor for smaller installations.
	// 2,000 targets over 30 s need 15 ms; a 20 ms floor would
	// force a minimum 40 s cycle and permanently overrun.
	minimum := 20 * time.Millisecond
	if count >= 1500 {
		minimum = 5 * time.Millisecond
	}
	if spacing < minimum {
		spacing = minimum
	}
	if spacing > 2*time.Second {
		spacing = 2 * time.Second
	}
	return spacing
}

func (s *AppState) targetReadyForCentralSchedule(id string, scheduledAt time.Time) bool {
	s.mu.RLock()
	m, ok := s.monitors[id]
	if !ok || !m.running || !m.cfg.Enabled {
		s.mu.RUnlock()
		return false
	}
	if !m.nextCheck.IsZero() && scheduledAt.Add(250*time.Millisecond).Before(m.nextCheck) {
		s.mu.RUnlock()
		return false
	}
	s.mu.RUnlock()
	return true
}

func (s *AppState) executeScheduledPing(ctx context.Context, target pacedSchedulerTarget, scheduledAt time.Time) {
	defer s.recoverWorker("Central ping " + target.ID)
	if !s.sampleGenerationCurrent(target.ID, target.Generation) {
		s.discardStaleScheduledPing(target.ID, target.Generation)
		return
	}
	settings := s.Settings()
	interval := target.Interval
	if interval <= 0 {
		interval = effectiveMonitorInterval(target.Config, settings)
	}
	queueCtx, queueCancel := context.WithTimeout(ctx, schedulerQueueTimeout(settings, s.MonitorCount(), interval))
	if err := s.acquire(queueCtx); err != nil {
		queueCancel()
		if ctx.Err() != nil {
			s.clearInFlight(target.ID)
			return
		}
		s.mu.Lock()
		s.schedulerSamplesExpired++
		s.schedulerSamplesSkippedBackpressure++
		s.mu.Unlock()
		s.recordSkippedPing(target.ID, schedulerRetryDelay(settings, s.MonitorCount(), interval))
		return
	}
	queueCancel()
	if !s.targetReadyForSendGeneration(target.ID, target.Generation) {
		s.release()
		s.discardStaleScheduledPing(target.ID, target.Generation)
		return
	}
	s.markPingSent(target.ID, time.Now())
	s.mu.Lock()
	s.schedulerSamplesSent++
	s.mu.Unlock()
	res := runProbe(ctx, target.Config.Host, time.Duration(target.Config.TimeoutMs)*time.Millisecond, target.Config.PacketSize, 0, network.IPMode(target.Config.Mode))
	s.release()
	s.applyProbeResult(target.ID, target.Generation, target.Epoch, res)
}

func (s *AppState) targetReadyForSend(id string) bool {
	return s.targetReadyForSendGeneration(id, 0)
}

func (s *AppState) targetReadyForSendGeneration(id string, generation uint64) bool {
	s.mu.RLock()
	m, ok := s.monitors[id]
	ready := ok && m.running && m.cfg.Enabled
	if generation > 0 && s.schedulerGeneration != generation {
		ready = false
	}
	s.mu.RUnlock()
	return ready
}

func (s *AppState) sampleGenerationCurrent(id string, generation uint64) bool {
	if generation == 0 {
		return true
	}
	s.mu.RLock()
	_, ok := s.monitors[id]
	current := ok && s.schedulerGeneration == generation
	s.mu.RUnlock()
	return current
}

func (s *AppState) discardStaleScheduledPing(id string, generation uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation > 0 && s.schedulerGeneration == generation {
		return
	}
	if m, ok := s.monitors[id]; ok {
		if m.inFlight {
			m.inFlight = false
		}
		m.noSampleCount++
		m.lastError = "stale sample scartato dopo replan scheduler"
	}
	s.schedulerSamplesNoSample++
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		select {
		case <-ctx.Done():
			return false
		default:
			return true
		}
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func waitUntilWithContext(ctx context.Context, t time.Time) bool {
	return sleepWithContext(ctx, time.Until(t))
}

const scheduleTolerance = 250 * time.Millisecond

// cycleTolerance: a target whose interval equals the cycle is due once per
// cycle. Removing destinations widens the spacing and moves the others slightly
// earlier; treating that shift as "not due yet" skipped a whole cycle. Targets
// with a longer interval keep the strict tolerance, so their cadence is unchanged.
func cycleTolerance(interval, cycle time.Duration) time.Duration {
	if interval > 0 && interval <= cycle {
		return max(scheduleTolerance, interval/4)
	}
	return scheduleTolerance
}

func (s *AppState) trySchedulePing(id string, scheduledAt time.Time) bool {
	return s.trySchedulePingWithin(id, scheduledAt, scheduleTolerance)
}

func (s *AppState) trySchedulePingWithin(id string, scheduledAt time.Time, tolerance time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.monitors[id]
	if !ok || !m.running || !m.cfg.Enabled {
		s.schedulerSamplesNoSample++
		return false
	}
	if !m.nextCheck.IsZero() && scheduledAt.Add(tolerance).Before(m.nextCheck) {
		s.schedulerSamplesSkippedScheduler++
		m.schedulerSkipCount++
		m.noSampleCount++
		return false
	}
	if m.inFlight {
		s.schedulerSamplesAlreadyInFlight++
		m.schedulerSkipCount++
		m.noSampleCount++
		m.lastError = "target già in-flight: sample non duplicato"
		return false
	}
	m.inFlight = true
	m.lastScheduledAt = scheduledAt
	m.nextCheck = scheduledAt.Add(effectiveMonitorInterval(m.cfg, s.settings))
	s.schedulerSamplesPlanned++
	s.schedulerPlannedThisCycle++
	return true
}

func (s *AppState) finishScheduledPingLocked(m *monitorRuntime) {
	if m.inFlight {
		m.inFlight = false
	}
	if m.waitingFirstSample {
		m.waitingFirstSample = false
	}
	s.schedulerCompletedThisCycle++
	if s.schedulerCurrentCycleTargetCount > 0 && s.schedulerCompletedThisCycle >= uint64(s.schedulerCurrentCycleTargetCount) {
		s.warmupActive = false
	}
	if !s.anyWaitingFirstSampleLocked() {
		s.warmupActive = false
	}
}

func (s *AppState) anyWaitingFirstSampleLocked() bool {
	for _, m := range s.monitors {
		if m.running && m.cfg.Enabled && m.waitingFirstSample {
			return true
		}
	}
	return false
}

func (s *AppState) clearInFlight(id string) {
	s.mu.Lock()
	if m, ok := s.monitors[id]; ok {
		m.inFlight = false
	}
	s.mu.Unlock()
}

func (s *AppState) markPingScheduled(id string, scheduledAt time.Time) {
	s.mu.Lock()
	if m, ok := s.monitors[id]; ok {
		m.lastScheduledAt = scheduledAt
		if m.running {
			m.nextCheck = scheduledAt.Add(effectiveMonitorInterval(m.cfg, s.settings))
		}
	}
	s.mu.Unlock()
}

func (s *AppState) markPingSent(id string, sentAt time.Time) {
	s.mu.Lock()
	if m, ok := s.monitors[id]; ok {
		m.lastSentAt = sentAt
		if !m.lastScheduledAt.IsZero() {
			m.schedulerDelay = sentAt.Sub(m.lastScheduledAt)
			if m.schedulerDelay > m.maxSchedulerDelay {
				m.maxSchedulerDelay = m.schedulerDelay
			}
		}
	}
	s.mu.Unlock()
}

func (s *AppState) monitorLoop(ctx context.Context, id string) {
	defer s.recoverWorker("Latency monitor " + id)
	s.mu.RLock()
	initialCfg := MonitorConfig{}
	if m, ok := s.monitors[id]; ok {
		initialCfg = m.cfg
	}
	initialSettings := s.settings
	monitorCount := len(s.monitors)
	s.mu.RUnlock()
	// v6.0.1: deterministic spreading prevents 200+ destinations from starting
	// in the same second while keeping every monitor on its configured interval.
	jitter := monitorStartSpread(id, initialCfg, initialSettings, monitorCount)
	select {
	case <-ctx.Done():
		return
	case <-time.After(jitter):
	}
	for {
		s.mu.RLock()
		m, ok := s.monitors[id]
		if !ok {
			s.mu.RUnlock()
			return
		}
		cfg := m.cfg
		s.mu.RUnlock()
		settings := s.Settings()
		interval := effectiveMonitorInterval(cfg, settings)
		scheduledAt := time.Now()
		s.markPingScheduled(id, scheduledAt)
		queueCtx, queueCancel := context.WithTimeout(ctx, schedulerQueueTimeout(settings, s.MonitorCount(), interval))
		if err := s.acquire(queueCtx); err != nil {
			queueCancel()
			if ctx.Err() != nil {
				return
			}
			s.recordSkippedPing(id, schedulerRetryDelay(settings, s.MonitorCount(), interval))
			wait := schedulerRetryDelay(settings, s.MonitorCount(), interval)
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				return
			case <-timer.C:
			}
			continue
		}
		queueCancel()
		s.markPingSent(id, time.Now())
		res := runProbe(ctx, cfg.Host, time.Duration(cfg.TimeoutMs)*time.Millisecond, cfg.PacketSize, 0, network.IPMode(cfg.Mode))
		s.release()
		s.applyPingResult(id, res)
		wait := effectiveMonitorInterval(cfg, settings)
		s.mu.Lock()
		if m, ok := s.monitors[id]; ok {
			m.nextCheck = time.Now().Add(wait)
		}
		s.mu.Unlock()
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return
		case <-timer.C:
		}
	}
}

func effectiveMonitorInterval(cfg MonitorConfig, st Settings) time.Duration {
	ms := cfg.IntervalMs
	if cfg.UseGlobalInterval || ms <= 0 {
		ms = st.DefaultLatencyIntervalSec * 1000
	}
	if ms < 1000 {
		ms = 1000
	}
	if ms > 3600*1000 {
		ms = 3600 * 1000
	}
	return time.Duration(ms) * time.Millisecond
}

func rawLossPercent(sent, received uint64) float64 {
	if sent == 0 {
		return 0
	}
	if received >= sent {
		return 0
	}
	return float64(sent-received) * 100 / float64(sent)
}

func rawLostPackets(sent, received uint64) uint64 {
	if received >= sent {
		return 0
	}
	return sent - received
}

func historyPointICMPSent(p HistoryPoint) bool { return p.icmpSent() }

func (p *HistoryPoint) icmpSent() bool {
	if p.RawSampleVersion >= 2 {
		return p.ICMPSent
	}
	st := strings.ToUpper(strings.TrimSpace(p.Status))
	if st == "" {
		return p.Sent > 0 || p.Latency >= 0
	}
	switch st {
	case stateDNSError, statePaused, stateWait, stateUnknown, "ICMP ERROR", "ICMPV6 ERROR", "CANCELLED", "UNSUPPORTED", "IPV6 NON SUPPORTATO":
		return false
	}
	if p.NoSample || p.SchedulerSkip || p.BackpressureSkip || p.ExpiredBeforeSend {
		return false
	}
	return true
}

func historyPointICMPReceived(p HistoryPoint) bool { return p.icmpReceived() }

func (p *HistoryPoint) icmpReceived() bool {
	if p.RawSampleVersion >= 2 {
		return p.ICMPReceived
	}
	return p.Latency >= 0
}

func historyPointTimeoutAfterSend(p HistoryPoint) bool { return p.timedOutAfterSend() }

func (p *HistoryPoint) timedOutAfterSend() bool {
	if p.RawSampleVersion >= 2 {
		return p.TimeoutAfterSend
	}
	return p.icmpSent() && !p.icmpReceived() && strings.EqualFold(strings.TrimSpace(p.Status), stateTimeout)
}

func historyPointDNSError(p HistoryPoint) bool { return p.isDNSError() }

func (p *HistoryPoint) isDNSError() bool {
	if p.RawSampleVersion >= 2 {
		return p.DNSError
	}
	return strings.EqualFold(strings.TrimSpace(p.Status), stateDNSError)
}

func pingResultAttemptedICMP(res network.PingResult) bool {
	if res.RemoteError {
		return true // a node answered with an ICMP error: the probe left this host
	}
	status := strings.ToUpper(strings.TrimSpace(res.StatusText))
	if status == "" {
		return res.OK || res.TimedOut
	}
	// A resolved destination is not proof that an ICMP packet left the host.
	// Explicit local/API/DNS/cancel errors are excluded from RAW packet loss.
	switch status {
	case "DNS ERROR", "IPV6 NON SUPPORTATO", "UNSUPPORTED", "CANCELLED", "ICMP ERROR", "ICMPV6 ERROR":
		return false
	}
	return res.OK || res.TimedOut || status == "TIMEOUT" || strings.Contains(status, "UNREACH") || status == "TTL EXPIRED"
}

func monitorStartSpread(id string, cfg MonitorConfig, st Settings, monitorCount int) time.Duration {
	interval := effectiveMonitorInterval(cfg, st)
	if monitorCount <= 1 {
		return 0
	}
	spread := interval / 2
	switch {
	case monitorCount >= 2000 || st.PerformanceProfile == "Large Scale / 2000+ Targets":
		spread = interval * 99 / 100
	case monitorCount >= 1000 || st.PerformanceProfile == "Large Scale / 1000+ Targets":
		spread = interval * 98 / 100
	case monitorCount >= 500 || st.PerformanceProfile == "Large Scale / 500+ Targets":
		spread = interval * 95 / 100
	case monitorCount >= 300 || st.PerformanceProfile == "Large Scale / 300+ Targets":
		spread = interval * 92 / 100
	case monitorCount >= 200:
		spread = interval * 85 / 100
	case monitorCount >= 100:
		spread = interval * 70 / 100
	}
	maxSpread := interval - 500*time.Millisecond
	if maxSpread < 750*time.Millisecond {
		maxSpread = interval / 2
	}
	if spread > maxSpread {
		spread = maxSpread
	}
	if spread < 750*time.Millisecond {
		spread = 750 * time.Millisecond
	}
	sum := sha256.Sum256([]byte(id))
	seed := int(sum[0])<<16 | int(sum[1])<<8 | int(sum[2])
	return time.Duration(seed%int(spread/time.Millisecond+1)) * time.Millisecond
}

func schedulerQueueTimeout(st Settings, monitorCount int, interval time.Duration) time.Duration {
	profile := strings.ToLower(st.PerformanceProfile)
	if interval <= 0 {
		interval = time.Duration(st.DefaultLatencyIntervalSec) * time.Second
	}
	limit := interval / 3
	if strings.Contains(profile, "2000+") || monitorCount >= 2000 {
		limit = interval / 5
		if limit > 4*time.Second {
			limit = 4 * time.Second
		}
	} else if strings.Contains(profile, "1000+") || monitorCount >= 1000 {
		limit = interval / 5
		if limit > 4*time.Second {
			limit = 4 * time.Second
		}
	} else if strings.Contains(profile, "500+") || monitorCount >= 500 {
		limit = interval / 5
		if limit > 4*time.Second {
			limit = 4 * time.Second
		}
	} else if strings.Contains(profile, "300+") || monitorCount >= 300 {
		limit = interval / 4
		if limit > 5*time.Second {
			limit = 5 * time.Second
		}
	} else if limit > 8*time.Second {
		limit = 8 * time.Second
	}
	if limit < 750*time.Millisecond {
		limit = 750 * time.Millisecond
	}
	return limit
}

func schedulerRetryDelay(st Settings, monitorCount int, interval time.Duration) time.Duration {
	if interval <= 0 {
		interval = time.Duration(st.DefaultLatencyIntervalSec) * time.Second
	}
	denom := monitorCount / 10
	if denom < 8 {
		denom = 8
	}
	d := interval / time.Duration(denom)
	if d < 500*time.Millisecond {
		d = 500 * time.Millisecond
	}
	if d > 3*time.Second {
		d = 3 * time.Second
	}
	return d
}

func schedulerBurstTarget(st Settings, monitorCount int) int {
	capPings := st.MaxConcurrentPings
	if capPings <= 0 {
		capPings = defaultSettings().MaxConcurrentPings
	}
	profile := strings.ToLower(st.PerformanceProfile)
	switch {
	case strings.Contains(profile, "2000+") || monitorCount >= 2000:
		return maxInt(8, minInt(capPings, 96))
	case strings.Contains(profile, "1000+") || monitorCount >= 1000:
		return maxInt(8, minInt(capPings, 48))
	case strings.Contains(profile, "500+") || monitorCount >= 500:
		return maxInt(8, minInt(capPings, 20))
	case strings.Contains(profile, "300+") || monitorCount >= 300:
		return maxInt(10, minInt(capPings, 24))
	case strings.Contains(profile, "200+") || monitorCount >= 200:
		return maxInt(12, minInt(capPings, 32))
	default:
		return capPings
	}
}

func adaptiveUIRefreshMs(st Settings, monitorCount int) int {
	base := st.UIRefreshMs
	if base <= 0 {
		base = defaultSettings().UIRefreshMs
	}
	profile := strings.ToLower(st.PerformanceProfile)
	if (strings.Contains(profile, "2000+") || monitorCount >= 2000) && base < 6000 {
		return 6000
	}
	if (strings.Contains(profile, "1000+") || monitorCount >= 1000) && base < 4500 {
		return 4500
	}
	if (strings.Contains(profile, "500+") || monitorCount >= 500) && base < 3200 {
		return 3200
	}
	if (strings.Contains(profile, "300+") || monitorCount >= 300) && base < 3000 {
		return 3000
	}
	if monitorCount >= 200 && base < 1800 {
		return 1800
	}
	if monitorCount >= 100 && base < 1400 {
		return 1400
	}
	return base
}

func (s *AppState) recoverWorker(name string) {
	if r := recover(); r != nil {
		msg := fmt.Sprintf("panic worker %s: %v\n%s", name, r, string(debug.Stack()))
		s.mu.Lock()
		s.log("ERROR", "Worker", "", name, "PANIC", "%s", msg)
		s.mu.Unlock()
	}
}

func (s *AppState) acquire(ctx context.Context) error {
	// Coordinate semaphore selection with runtime profile changes. A queued or
	// active worker pins the current channel so it cannot be replaced underneath
	// an in-flight acquisition.
	s.mu.Lock()
	sem := s.sem
	select {
	case sem <- struct{}{}:
		s.activePings++
		if s.activePings > s.schedulerBurstMax {
			s.schedulerBurstMax = s.activePings
		}
		s.mu.Unlock()
		return nil
	default:
		s.queuedPings++
		s.delayedChecks++
		s.mu.Unlock()
	}

	select {
	case sem <- struct{}{}:
		s.mu.Lock()
		if s.queuedPings > 0 {
			s.queuedPings--
		}
		s.activePings++
		if s.activePings > s.schedulerBurstMax {
			s.schedulerBurstMax = s.activePings
		}
		s.mu.Unlock()
		return nil
	case <-ctx.Done():
		s.mu.Lock()
		if s.queuedPings > 0 {
			s.queuedPings--
		}
		s.mu.Unlock()
		return ctx.Err()
	}
}
func (s *AppState) release() {
	s.mu.Lock()
	sem := s.sem
	s.mu.Unlock()
	select {
	case <-sem:
		s.mu.Lock()
		if s.activePings > 0 {
			s.activePings--
		}
		s.completedPings++
		s.mu.Unlock()
	default:
	}
}

func (s *AppState) MonitorCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.monitors)
}

func (s *AppState) recordSkippedPing(id string, delay time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.skippedPings++
	now := time.Now()
	s.lastBackpressureAt = now
	if m, ok := s.monitors[id]; ok {
		// A scheduler/backpressure skip is explicitly a no-sample boundary.
		m.currentRTTAvailable = false
		m.currentJitterAvailable = false
		m.lastDownStarted = time.Time{}
		m.schedulerSkipCount++
		m.backpressureSkipCount++
		m.expiredBeforeSendCount++
		m.noSampleCount++
		m.inFlight = false
		s.schedulerSamplesNoSample++
		s.schedulerCompletedThisCycle++
		m.nextCheck = now.Add(delay)
		m.lastCompletedAt = now
		m.lastError = "scheduler backpressure: test non inviato"
		point := HistoryPoint{Time: now, SampleTimestamp: now, ScheduledAt: m.lastScheduledAt, CompletedAt: now, MonitorID: id, MonitorName: m.cfg.Name, Host: m.cfg.Host, Latency: -1, LatencyExactMs: -1, Status: stateWait, Loss: rawLossPercent(m.sent, m.received), Jitter: m.jitter, JitterExactMs: m.jitterExact, Sent: m.sent, Received: m.received, Lost: rawLostPackets(m.sent, m.received), RawSampleVersion: 2, ICMPSent: false, ICMPReceived: false, SchedulerSkip: true, BackpressureSkip: true, NoSample: true, ExpiredBeforeSend: true, SchedulerDelayMs: int64(m.schedulerDelay / time.Millisecond), QueueDelayMs: int64(m.schedulerDelay / time.Millisecond), MeasurementConfidence: measurementConfidenceForRuntime(m, len(m.history)), ReliabilityReason: measurementConfidenceReasonForRuntime(m), SelfInducedFlag: possibleSelfInducedLossForRuntime(m), Error: m.lastError, IntervalSec: m.cfg.IntervalMs / 1000, IPFamily: m.ipFamily}
		limit := memoryHistoryLimitFor(s.settings, len(s.monitors))
		m.history = appendBoundedHistory(m.history, point, limit)
		s.queueHistoryPointLocked(id, point)
	}
}

func (s *AppState) applyPingResult(id string, res network.PingResult) {
	s.applyPingResultWithGeneration(id, 0, res)
}

func (s *AppState) applyPingResultWithGeneration(id string, generation uint64, res network.PingResult) {
	s.mu.RLock()
	epoch := uint64(0)
	if m, ok := s.monitors[id]; ok {
		epoch = m.epoch
	}
	s.mu.RUnlock()
	s.applyProbeResult(id, generation, epoch, res)
}

// applyProbeResult accepts a result only for the scheduler generation and the
// monitor configuration it was sent for.
func (s *AppState) applyProbeResult(id string, generation, epoch uint64, res network.PingResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.monitors[id]
	if !ok {
		return
	}
	if m.epoch != epoch || (generation > 0 && s.schedulerGeneration != generation) {
		// Stale results are no-sample and therefore break measured continuity.
		m.lastDownStarted = time.Time{}
		if m.inFlight {
			m.inFlight = false
		}
		m.noSampleCount++
		m.lastError = "stale ping result ignorato dopo replan scheduler"
		s.schedulerSamplesNoSample++
		return
	}
	s.finishScheduledPingLocked(m)
	oldState := m.state
	attemptedICMP := pingResultAttemptedICMP(res)
	if attemptedICMP {
		m.sent++
	}
	if res.OK {
		s.schedulerSamplesReplied++
	} else if strings.EqualFold(res.StatusText, "DNS ERROR") {
		s.schedulerSamplesDNSError++
	} else if attemptedICMP && (res.TimedOut || strings.EqualFold(res.StatusText, "TIMEOUT")) {
		s.schedulerSamplesTimeout++
	}
	now := time.Now()
	m.lastCompletedAt = now
	m.lastCheck = now
	m.lastError = res.Error
	m.resolvedIP = res.IP
	if res.IP != "" {
		if strings.Contains(res.IP, ":") {
			m.ipFamily = "IPv6"
		} else {
			m.ipFamily = "IPv4"
		}
	} else if m.ipFamily == "" {
		m.ipFamily = strings.ToUpper(m.cfg.Mode)
	}
	state := stateDown
	latency := int64(-1)
	latencyExact := -1.0
	dnsError := strings.EqualFold(res.StatusText, "DNS ERROR")
	localNoSample := !res.OK && !attemptedICMP && !dnsError
	previousValid := m.currentRTTAvailable && m.received > 0
	m.currentRTTAvailable = false
	m.currentJitterAvailable = false
	if res.OK {
		m.received++
		m.lastReceivedAt = now
		m.failureStreak = 0
		latencyExact = res.MeasuredRTTMs()
		m.currentRTTAvailable = true
		m.rttSource = res.RTTSource
		latency = int64(math.Round(latencyExact))
		m.lastLatency = latency
		m.lastLatencyExact = latencyExact
		if latency < m.minLatency {
			m.minLatency = latency
		}
		if m.received == 1 || latencyExact < m.minLatencyExact {
			m.minLatencyExact = latencyExact
		}
		if latency > m.maxLatency {
			m.maxLatency = latency
		}
		if latencyExact > m.maxLatencyExact {
			m.maxLatencyExact = latencyExact
		}
		m.totalLatency += latency
		m.totalLatencyExact += latencyExact
		if previousValid {
			m.currentJitterAvailable = true
			m.jitter = abs64(latency - m.prevLatency)
			m.jitterExact = math.Abs(latencyExact - m.prevLatencyExact)
			m.jitterTotal += m.jitter
			m.jitterTotalExact += m.jitterExact
			m.jitterCount++
			if m.jitter > m.maxJitter {
				m.maxJitter = m.jitter
			}
			if m.jitterExact > m.maxJitterExact {
				m.maxJitterExact = m.jitterExact
			}
		}
		m.prevLatency = latency
		m.prevLatencyExact = latencyExact
		m.timeoutStreak = 0
		m.dnsErrorStreak = 0
		if !m.lastDownStarted.IsZero() {
			// Runtime downtime is sample-based in Stable: never add unobserved
			// wall-clock time between probes. A real failed probe already
			// contributed exactly one configured sampling interval below.
			m.lastDownStarted = time.Time{}
		}
		if latencyExact >= float64(m.cfg.HighLatencyMs) {
			state = stateHighLatency
		} else {
			state = stateUP
		}
	} else if localNoSample {
		// Local/API/cancel/unsupported failures are not evidence that the remote
		// destination is down. Keep them outside RAW loss and measured downtime.
		// They also break measurement continuity so an earlier DOWN incident
		// cannot keep accumulating across an unobserved gap.
		m.lastDownStarted = time.Time{}
		m.noSampleCount++
		s.schedulerSamplesNoSample++
		state = oldState
		if state == "" || state == stateUnknown || state == stateWait || state == statePaused || state == stateUP {
			state = stateWarning
		}
	} else {
		m.failureStreak++
		// Only an ICMP probe that actually left the host contributes measured
		// downtime. Stable deliberately counts one configured sample interval per
		// failed real probe instead of wall-clock time, so pauses/backpressure/DNS
		// gaps can never inflate availability data.
		if attemptedICMP {
			if m.lastDownStarted.IsZero() {
				m.lastDownStarted = now
				m.downEvents++
			}
			sampleDuration := time.Duration(m.cfg.IntervalMs) * time.Millisecond
			if sampleDuration <= 0 {
				sampleDuration = time.Second
			}
			m.downtime += sampleDuration
		} else {
			// DNS/no-send is diagnostic only and breaks the continuity of an
			// earlier measured DOWN incident.
			m.lastDownStarted = time.Time{}
		}
		switch {
		case dnsError:
			m.dnsErrorCount++
			m.dnsErrorStreak++
			m.timeoutStreak = 0
			state = stateDNSError
		case res.TimedOut || strings.EqualFold(res.StatusText, "TIMEOUT"):
			m.timeoutCount++
			m.timeoutStreak++
			state = stateTimeout
		case strings.Contains(strings.ToUpper(res.StatusText), "IPV6"):
			state = stateWarning
		default:
			state = stateDown
		}
	}
	loss := 0.0
	if m.sent > 0 {
		loss = rawLossPercent(m.sent, m.received)
	}
	if oldState != state {
		m.stateSince = time.Now()
		s.log("INFO", "Latency", id, m.cfg.Name, state, "%s -> %s", m.cfg.Name, state)
	}
	if oldState != state && state == stateUP {
		message := fmt.Sprintf("%s tornato in stato normale", m.cfg.Name)
		if oldState == stateDown || oldState == stateTimeout || oldState == stateDNSError {
			message = fmt.Sprintf("%s tornato ONLINE", m.cfg.Name)
		}
		s.alert("RECOVERY", "Latency", id, id, m.cfg.Name, state, message)
	}
	if !localNoSample && state != stateUP && state != stateHighLatency && m.failureStreak >= s.settings.AlertAfterFailures {
		s.alert("CRITICAL", "Latency", id, id, m.cfg.Name, state, fmt.Sprintf("%s in stato %s: %s", m.cfg.Name, state, res.Error))
	}
	if state == stateHighLatency {
		s.alert("WARNING", "Latency", id+":latency", id, m.cfg.Name, state, fmt.Sprintf("%s alta latenza: %d ms", m.cfg.Name, latency))
	}
	if loss >= float64(m.cfg.LossThreshold) && m.sent > 5 {
		s.alert("WARNING", "Latency", id+":loss", id, m.cfg.Name, "LOSS", fmt.Sprintf("%s packet loss %s%%", m.cfg.Name, FormatPercent(loss, 1)))
	}
	m.state = state
	if m.schedulerDelay > time.Duration(maxInt(2, m.cfg.TimeoutMs/1000))*time.Second {
		m.lateSampleCount++
	}
	lost := rawLostPackets(m.sent, m.received)
	lateSample := m.schedulerDelay > time.Duration(maxInt(2, m.cfg.TimeoutMs/1000))*time.Second
	receivedAt := time.Time{}
	if res.OK {
		receivedAt = now
	}
	jitterSample, jitterSampleExact := int64(-1), -1.0
	if m.currentJitterAvailable {
		jitterSample, jitterSampleExact = m.jitter, m.jitterExact
	}
	point := HistoryPoint{Time: now, SampleTimestamp: now, ScheduledAt: m.lastScheduledAt, SentAt: m.lastSentAt, ReceivedAt: receivedAt, CompletedAt: now, MonitorID: id, MonitorName: m.cfg.Name, Host: m.cfg.Host, Latency: latency, LatencyExactMs: latencyExact, RTTSource: res.RTTSource, MinMs: max0(m.minLatency), MinExactMs: m.minLatencyExact, AvgMs: safeAvgLatency(m), AvgExactMs: safeAvgLatencyExact(m), MaxMs: m.maxLatency, MaxExactMs: m.maxLatencyExact, Status: state, Loss: loss, Jitter: jitterSample, JitterExactMs: jitterSampleExact, Sent: m.sent, Received: m.received, Lost: lost, RawSampleVersion: 2, ICMPSent: attemptedICMP, ICMPReceived: res.OK, TimeoutAfterSend: attemptedICMP && !res.OK && (res.TimedOut || strings.EqualFold(res.StatusText, "TIMEOUT")), DNSError: dnsError, NoSample: localNoSample, LateSample: lateSample, SchedulerDelayMs: int64(m.schedulerDelay / time.Millisecond), WorkerDelayMs: int64(now.Sub(m.lastSentAt) / time.Millisecond), QueueDelayMs: int64(m.schedulerDelay / time.Millisecond), MeasurementConfidence: measurementConfidenceForRuntime(m, len(m.history)), ReliabilityReason: measurementConfidenceReasonForRuntime(m), SelfInducedFlag: possibleSelfInducedLossForRuntime(m), Error: res.Error, IntervalSec: m.cfg.IntervalMs / 1000, IPFamily: m.ipFamily}
	limit := memoryHistoryLimitFor(s.settings, len(s.monitors))
	m.history = appendBoundedHistory(m.history, point, limit)
	s.queueHistoryPointLocked(id, point)
	s.maybeFlushLatencyHistoryLocked()
}

func safeAvgLatency(m *monitorRuntime) int64 {
	if m.received == 0 {
		return 0
	}
	return int64(math.Round(safeAvgLatencyExact(m)))
}

func safeAvgLatencyExact(m *monitorRuntime) float64 {
	if m.received == 0 {
		return 0
	}
	return m.totalLatencyExact / float64(m.received)
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

type historyWindowMetrics struct {
	AvgLatencyMs      int64
	AvgLatencyExactMs float64
	MinLatencyMs      int64
	MinLatencyExactMs float64
	MaxLatencyMs      int64
	MaxLatencyExactMs float64
	AvgJitterMs       int64
	AvgJitterExactMs  float64
	MaxJitterMs       int64
	MaxJitterExactMs  float64
	LossPercent       float64
	Sent              uint64
	Received          uint64
}

func computeHistoryWindow(hist []HistoryPoint, window time.Duration) historyWindowMetrics {
	return computeHistoryWindows(hist, time.Now(), window)[0]
}

// computeHistoryWindows evaluates several windows in one pass over the resident
// history. Records are visited in place and in order, so every sum is
// bit-identical to a separate scan per window.
func computeHistoryWindows(hist []HistoryPoint, now time.Time, windows ...time.Duration) []historyWindowMetrics {
	acc := make([]historyWindowAccumulator, len(windows))
	for i, w := range windows {
		acc[i].cutoff = now.Add(-w)
		acc[i].out.MinLatencyMs = math.MaxInt64
	}
	for i := range hist {
		p := &hist[i]
		classified, sent, received := false, false, false
		for k := range acc {
			a := &acc[k]
			if p.Time.Before(a.cutoff) {
				continue
			}
			if !classified {
				classified, sent, received = true, p.icmpSent(), p.icmpReceived()
			}
			a.add(p, sent, received)
		}
	}
	out := make([]historyWindowMetrics, len(acc))
	for i := range acc {
		out[i] = acc[i].result()
	}
	return out
}

type historyWindowAccumulator struct {
	cutoff            time.Time
	out               historyWindowMetrics
	totalJitter       int64
	totalLatencyExact float64
	totalJitterExact  float64
	latencyCount      int64
	jitterCount       int64
}

func (a *historyWindowAccumulator) add(p *HistoryPoint, sent, received bool) {
	out := &a.out
	if sent {
		out.Sent++
	}
	if received {
		out.Received++
	}
	if !received {
		return
	}
	if p.Latency >= 0 {
		latExact := p.LatencyExactMs
		if latExact <= 0 {
			latExact = float64(p.Latency)
		}
		a.totalLatencyExact += latExact
		a.latencyCount++
		if p.Latency < out.MinLatencyMs {
			out.MinLatencyMs = p.Latency
		}
		if a.latencyCount == 1 || latExact < out.MinLatencyExactMs {
			out.MinLatencyExactMs = latExact
		}
		if p.Latency > out.MaxLatencyMs {
			out.MaxLatencyMs = p.Latency
		}
		if latExact > out.MaxLatencyExactMs {
			out.MaxLatencyExactMs = latExact
		}
	}
	if p.Jitter >= 0 {
		jitterExact := p.JitterExactMs
		if jitterExact <= 0 {
			jitterExact = float64(p.Jitter)
		}
		a.totalJitter += p.Jitter
		a.totalJitterExact += jitterExact
		a.jitterCount++
		if p.Jitter > out.MaxJitterMs {
			out.MaxJitterMs = p.Jitter
		}
		if jitterExact > out.MaxJitterExactMs {
			out.MaxJitterExactMs = jitterExact
		}
	}
}

func (a *historyWindowAccumulator) result() historyWindowMetrics {
	out := a.out
	if a.latencyCount > 0 {
		out.AvgLatencyExactMs = a.totalLatencyExact / float64(a.latencyCount)
		out.AvgLatencyMs = int64(math.Round(out.AvgLatencyExactMs))
	}
	if out.MinLatencyMs == math.MaxInt64 {
		out.MinLatencyMs = 0
	}
	if a.jitterCount > 0 {
		out.AvgJitterMs = a.totalJitter / a.jitterCount
		out.AvgJitterExactMs = a.totalJitterExact / float64(a.jitterCount)
	}
	if out.Sent > 0 {
		out.LossPercent = rawLossPercent(out.Sent, out.Received)
	}
	return out
}

func computeMonitorHealthScore(avg, max int64, loss float64, jitter int64, downtime time.Duration, timeoutStreak, dnsStreak int, state string, configuredThreshold ...int) (int, string, string) {
	score := 100
	if state == stateDown || state == stateTimeout || state == stateDNSError {
		score -= 35
	}
	if state == stateHighLatency || state == stateWarning {
		score -= 12
	}
	score -= int(loss * 2)
	limit := int64(150)
	if len(configuredThreshold) > 0 && configuredThreshold[0] > 0 {
		limit = int64(configuredThreshold[0])
	}
	if avg > limit {
		score -= 18
	} else if float64(avg) > float64(limit)*80/150 {
		score -= 8
	}
	if float64(max) > float64(limit)*2 {
		score -= 12
	}
	if jitter > 80 {
		score -= 15
	} else if jitter > 30 {
		score -= 8
	}
	score -= timeoutStreak * 4
	score -= dnsStreak * 8
	if downtime > 5*time.Minute {
		score -= 12
	}
	if score < 0 {
		score = 0
	}
	status := "Ottima"
	issue := "Nessun problema rilevante"
	if score < 50 {
		status = "Critica"
		issue = "Packet loss, timeout o downtime elevato"
	} else if score < 75 {
		status = "Attenzione"
		issue = "Latenza, jitter o perdita pacchetti da controllare"
	} else if score < 90 {
		status = "Buona"
		issue = "Qualità generalmente buona"
	}
	return score, status, issue
}

func (s *AppState) MonitorSnapshot(id string) MonitorSnapshot { return s.monitorSnapshot(id, true) }

func (s *AppState) monitorSnapshot(id string, includeHistory bool) MonitorSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if m, ok := s.monitors[id]; ok {
		return snapshotMonitor(m, includeHistory)
	}
	return MonitorSnapshot{}
}

func availableRTT(v float64, available bool) *float64 {
	if !available {
		return nil
	}
	return &v
}

func snapshotMonitor(m *monitorRuntime, includeHistory bool) MonitorSnapshot {
	avg := int64(0)
	avgExact := 0.0
	if m.received > 0 {
		avgExact = m.totalLatencyExact / float64(m.received)
		avg = int64(math.Round(avgExact))
	}
	min := m.minLatency
	minExact := m.minLatencyExact
	if min == math.MaxInt64 {
		min = 0
	}
	if minExact <= 0 && min > 0 {
		minExact = float64(min)
	}
	loss := 0.0
	if m.sent > 0 {
		loss = rawLossPercent(m.sent, m.received)
	}
	uptime := 0.0
	if m.sent > 0 {
		uptime = float64(m.received) * 100 / float64(m.sent)
	}
	// Downtime is intentionally sample-based. Never grow it just because the
	// UI asks for a snapshot while no new ICMP evidence exists.
	downtime := m.downtime
	avgJitter := int64(0)
	avgJitterExact := 0.0
	if m.jitterCount > 0 {
		avgJitterExact = m.jitterTotalExact / float64(m.jitterCount)
		avgJitter = int64(math.Round(avgJitterExact))
	}
	now := time.Now()
	resident := m.residentSummaryLocked(now)
	metrics5m, metrics1h, metrics6h, metrics24h := resident.m5, resident.h1, resident.h6, resident.h24
	healthScore, healthStatus, healthIssue := computeMonitorHealthScore(avg, m.maxLatency, loss, avgJitter, downtime, m.timeoutStreak, m.dnsErrorStreak, m.state, m.cfg.HighLatencyMs)
	snap := MonitorSnapshot{MonitorConfig: m.cfg, Running: m.running, State: m.state, ResolvedIP: m.resolvedIP, IPFamily: m.ipFamily, LastLatencyMs: m.lastLatency, LastLatencyExactMs: m.lastLatencyExact, CurrentRTTAvailable: m.currentRTTAvailable, RTTSource: m.rttSource, CurrentJitterAvailable: m.currentJitterAvailable, JitterSamples: m.jitterCount, AvgLatencyMs: avg, AvgLatencyExactMs: avgExact, MinLatencyMs: min, MinLatencyExactMs: minExact, MaxLatencyMs: m.maxLatency, MaxLatencyExactMs: m.maxLatencyExact, AvgLatency5MinMs: metrics5m.AvgLatencyMs, AvgLatency5MinExactMs: availableRTT(metrics5m.AvgLatencyExactMs, metrics5m.Received > 0), AvgLatency1HourMs: metrics1h.AvgLatencyMs, AvgLatency1HourExactMs: availableRTT(metrics1h.AvgLatencyExactMs, metrics1h.Received > 0), AvgLatency6HourMs: metrics6h.AvgLatencyMs, AvgLatency6HourExactMs: availableRTT(metrics6h.AvgLatencyExactMs, metrics6h.Received > 0), AvgLatency24HourMs: metrics24h.AvgLatencyMs, AvgLatency24HourExactMs: availableRTT(metrics24h.AvgLatencyExactMs, metrics24h.Received > 0), JitterMs: m.jitter, JitterExactMs: m.jitterExact, AvgJitterMs: avgJitter, AvgJitterExactMs: avgJitterExact, MaxJitterMs: m.maxJitter, MaxJitterExactMs: m.maxJitterExact, LossPercent: loss, Loss5Min: metrics5m.LossPercent, Loss1Hour: metrics1h.LossPercent, Loss6Hour: metrics6h.LossPercent, Loss24Hour: metrics24h.LossPercent, Loss5MinAvailable: metrics5m.Sent > 0, Loss1HourAvailable: metrics1h.Sent > 0, Loss6HourAvailable: metrics6h.Sent > 0, Loss24HourAvailable: metrics24h.Sent > 0, Sent: m.sent, Received: m.received, TimeoutConsecutive: m.timeoutStreak, TimeoutCount: m.timeoutCount, DNSErrorConsecutive: m.dnsErrorStreak, DNSErrorCount: m.dnsErrorCount, SchedulerSkipCount: m.schedulerSkipCount, BackpressureSkipCount: m.backpressureSkipCount, LateSampleCount: m.lateSampleCount, ExpiredBeforeSendCount: m.expiredBeforeSendCount, NoSampleCount: m.noSampleCount, LossAvailable: m.sent > 0, RawLostPackets: rawLostPackets(m.sent, m.received), LastScheduledAt: m.lastScheduledAt, LastSentAt: m.lastSentAt, LastReceivedAt: m.lastReceivedAt, LastCompletedAt: m.lastCompletedAt, SchedulerDelayMs: int64(m.schedulerDelay / time.Millisecond), MaxSchedulerDelayMs: int64(m.maxSchedulerDelay / time.Millisecond), MeasurementConfidence: measurementConfidenceForRuntime(m, len(m.history)), MeasurementConfidenceReason: measurementConfidenceReasonForRuntime(m), PossibleSelfInducedLoss: possibleSelfInducedLossForRuntime(m), DownEvents: m.downEvents, UptimePercent: uptime, Downtime: downtime.Round(time.Second).String(), LastCheck: m.lastCheck, NextCheck: m.nextCheck, EffectiveIntervalSec: m.cfg.IntervalMs / 1000, LastError: m.lastError, StateSince: m.stateSince, CurrentDuration: time.Since(m.stateSince).Round(time.Second).String(), HealthScore: healthScore, HealthStatus: healthStatus, HealthIssue: healthIssue}
	applyResidentUptime(&snap, resident)
	snap.PacketLossClassification, snap.PacketLossConclusion = classifyPacketLoss(snap)
	if includeHistory {
		snap.History = append([]HistoryPoint(nil), m.history...)
	}
	return snap
}

func (s *AppState) LatencySnapshots(includeHistory bool) []MonitorSnapshot {
	s.mu.RLock()
	list := make([]MonitorSnapshot, 0, len(s.monitors))
	for _, m := range s.monitors {
		list = append(list, snapshotMonitor(m, includeHistory))
	}
	s.mu.RUnlock()
	// Keep latency monitor ordering deterministic even when multiple monitors
	// share the same display name.
	sort.SliceStable(list, func(i, j int) bool {
		nameI := strings.ToLower(strings.TrimSpace(list[i].Name))
		nameJ := strings.ToLower(strings.TrimSpace(list[j].Name))
		if nameI != nameJ {
			return nameI < nameJ
		}
		hostI := strings.ToLower(strings.TrimSpace(list[i].Host))
		hostJ := strings.ToLower(strings.TrimSpace(list[j].Host))
		if hostI != hostJ {
			return hostI < hostJ
		}
		groupI := strings.ToLower(strings.TrimSpace(list[i].Group))
		groupJ := strings.ToLower(strings.TrimSpace(list[j].Group))
		if groupI != groupJ {
			return groupI < groupJ
		}
		return list[i].ID < list[j].ID
	})
	return list
}

// WriteLatencySnapshotsJSON streams the full export one monitor at a time. The
// output equals json.MarshalIndent of all snapshots, which for hundreds of
// monitors needed several hundred MB at once.
func (s *AppState) WriteLatencySnapshotsJSON(w io.Writer) error {
	return s.streamLatencySnapshots(w, true)
}

// WriteLatencySnapshotsCompact is the same list without indentation, for the API.
func (s *AppState) WriteLatencySnapshotsCompact(w io.Writer) error {
	return s.streamLatencySnapshots(w, false)
}

func (s *AppState) streamLatencySnapshots(w io.Writer, indent bool) error {
	order := s.LatencySnapshots(false)
	bw := bufio.NewWriterSize(w, 256*1024)
	if len(order) == 0 {
		_, _ = bw.WriteString("[]")
		return bw.Flush()
	}
	sep := "[\n  "
	for i := range order {
		snap := s.MonitorSnapshot(order[i].ID)
		if snap.ID == "" {
			continue // deleted during the export
		}
		var b []byte
		var err error
		if indent {
			b, err = json.MarshalIndent(snap, "  ", "  ")
		} else {
			b, err = json.Marshal(snap)
		}
		if err != nil {
			return err
		}
		if _, err = bw.WriteString(sep); err != nil {
			return err
		}
		if _, err = bw.Write(b); err != nil {
			return err
		}
		sep = ",\n  "
	}
	if sep[0] == '[' {
		_, _ = bw.WriteString("[]")
		return bw.Flush()
	}
	_, _ = bw.WriteString("\n]")
	return bw.Flush()
}

func (s *AppState) LatencyOverview() LatencyOverview {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ov := LatencyOverview{Total: len(s.monitors), Running: s.running, UptimeApp: time.Since(s.startedAt).Round(time.Second).String(), ICMPEngine: network.EngineName()}
	totalAvg := 0.0
	avgCount := 0
	lossSum := 0.0
	uptimeSum := 0.0
	uptimeCount := 0
	for _, m := range s.monitors {
		switch m.state {
		case stateUP:
			ov.Online++
		case stateHighLatency, stateWarning:
			ov.Warning++
		case statePaused, stateWait:
			ov.Paused++
		default:
			ov.Offline++
		}
		if m.received > 0 {
			totalAvg += m.totalLatencyExact / float64(m.received)
			avgCount++
		}
		if m.sent > 0 {
			lossSum += float64(m.sent-m.received) * 100 / float64(m.sent)
			uptimeSum += float64(m.received) * 100 / float64(m.sent)
			uptimeCount++
		}
	}
	if avgCount > 0 {
		mean := totalAvg / float64(avgCount)
		ov.AvgLatencyExactMs = &mean
		ov.AvgLatencyMs = int64(math.Round(mean))

	}
	if uptimeCount > 0 {
		ov.GlobalUptime = uptimeSum / float64(uptimeCount)
		ov.AvgLoss = lossSum / float64(uptimeCount)
	}
	ov.HealthScore, ov.HealthStatus, ov.HealthIssue = computeHealth(ov)
	for _, ev := range s.events {
		if ev.Level == "CRITICAL" {
			ov.LastCritical = ev.Message
			break
		}
	}
	return ov
}

func operationalLabel(state string) string {
	s := strings.ToUpper(state)
	switch s {
	case stateUP:
		return "Operativo"
	case stateHighLatency, stateWarning:
		return "Prestazioni degradate"
	case statePaused, stateWait:
		return "Monitor in pausa"
	case stateTimeout:
		return "Timeout"
	case stateDNSError:
		return "Errore DNS"
	case stateDown:
		return "Non raggiungibile"
	default:
		return "Sconosciuto"
	}
}

func incidentTypeForState(state string) string {
	s := strings.ToUpper(state)
	switch s {
	case stateHighLatency, stateWarning:
		return "HIGH LATENCY"
	case stateTimeout:
		return "TIMEOUT"
	case stateDNSError:
		return "DNS ERROR"
	case stateDown:
		return "DOWN"
	default:
		return "INFO"
	}
}

func severityForState(state string) string {
	s := strings.ToUpper(state)
	switch s {
	case stateDown, stateTimeout, stateDNSError:
		return "CRITICAL"
	case stateHighLatency, stateWarning:
		return "WARNING"
	default:
		return "INFO"
	}
}

func timelineFromHistory(rows []HistoryBucket, max int) []string {
	if max <= 0 {
		max = 30
	}
	if len(rows) == 0 {
		return []string{}
	}
	if len(rows) > max {
		step := float64(len(rows)) / float64(max)
		out := make([]string, 0, max)
		for i := 0; i < max; i++ {
			out = append(out, rows[int(float64(i)*step)].Status)
		}
		return out
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Status)
	}
	return out
}

func (s *AppState) statusCardFromSnapshot(m MonitorSnapshot, events []Event) StatusMonitorCard {
	// V1.8: status cards stay lightweight for 100+ monitor dashboards.
	// Deep uptime windows are loaded only in monitor detail/history APIs.
	up24, up7, up30 := m.Uptime24h, m.Uptime7d, m.Uptime30d
	lastEvent := ""
	for _, e := range events {
		if e.MonitorID == m.ID {
			lastEvent = e.Message
			break
		}
	}
	spark := []int64{}
	for _, h := range m.History {
		if h.Latency >= 0 {
			spark = append(spark, h.Latency)
		}
		if len(spark) > 60 {
			spark = spark[len(spark)-60:]
		}
	}
	return StatusMonitorCard{ID: m.ID, Name: m.Name, Host: m.Host, Group: m.Group, State: m.State, Operational: operationalLabel(m.State), LatencyMs: m.LastLatencyMs, Uptime24h: up24, Uptime7d: up7, Uptime30d: up30, Loss24h: m.Loss24Hour, Uptime24hAvailable: m.Uptime24hAvailable, Uptime7dAvailable: m.Uptime7dAvailable, Uptime30dAvailable: m.Uptime30dAvailable, HistoryWindowScope: "resident", ResidentHistoryFrom: m.ResidentHistoryFrom, ResidentHistoryTo: m.ResidentHistoryTo, JitterMs: m.AvgJitterMs, HealthScore: m.HealthScore, LastCheck: m.LastCheck, LastEvent: lastEvent, Sparkline: spark}
}

func groupColor(name string) string {
	colors := []string{"#38BDF8", "#8B5CF6", "#22C55E", "#F59E0B", "#14B8A6", "#EF4444"}
	if strings.TrimSpace(name) == "" {
		return colors[0]
	}
	sum := 0
	for _, r := range strings.ToLower(name) {
		sum += int(r)
	}
	return colors[sum%len(colors)]
}

func (s *AppState) StatusGroups() []StatusGroup {
	return s.statusGroups(s.LatencySnapshots(false))
}

// The *(snaps) variants let one request evaluate every section on the same
// snapshot: consistent figures and a single scan of the resident history.
func (s *AppState) statusGroups(snaps []MonitorSnapshot) []StatusGroup {
	events := s.Events()
	by := map[string]*StatusGroup{}
	for _, m := range snaps {
		gname := strings.TrimSpace(m.Group)
		if gname == "" {
			gname = "Senza gruppo"
		}
		g := by[gname]
		if g == nil {
			g = &StatusGroup{HistoryWindowScope: "resident", Name: gname, Color: groupColor(gname), Description: "", Monitors: []StatusMonitorCard{}}
			by[gname] = g
		}
		card := s.statusCardFromSnapshot(m, events)
		g.Monitors = append(g.Monitors, card)
		g.MonitorCount++
		switch strings.ToUpper(m.State) {
		case stateUP:
			g.Online++
		case stateHighLatency, stateWarning:
			g.Warning++
		case statePaused, stateWait:
			g.Paused++
		default:
			g.Down++
		}
		if g.WorstMonitor == "" || card.HealthScore < 75 {
			g.WorstMonitor = card.Name
		}
	}
	out := make([]StatusGroup, 0, len(by))
	for _, g := range by {
		var up float64
		for _, c := range g.Monitors {
			if c.Uptime24hAvailable {
				up += c.Uptime24h
				g.Uptime24hSamples++
			}
		}
		if g.Uptime24hSamples > 0 {
			g.Uptime24h = up / float64(g.Uptime24hSamples)
		}
		sort.Slice(g.Monitors, func(i, j int) bool {
			return statusScoreForSort(g.Monitors[i].State) < statusScoreForSort(g.Monitors[j].State)
		})
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func statusScoreForSort(state string) int {
	s := strings.ToUpper(state)
	if s == stateDown || s == stateTimeout || s == stateDNSError {
		return 0
	}
	if s == stateHighLatency || s == stateWarning {
		return 1
	}
	if s == statePaused || s == stateWait {
		return 2
	}
	return 3
}

func (s *AppState) StatusSummary() StatusSummary {
	ov := s.LatencyOverview()
	snaps := s.LatencySnapshots(false)
	groups := s.statusGroups(snaps)
	health := s.operationHealth(snaps)
	coverage := s.targetCoverage(snaps)
	sum := StatusSummary{HistoryWindowScope: "resident", HealthScore: ov.HealthScore, HealthStatus: ov.HealthStatus, Online: ov.Online, Down: ov.Offline, Warning: ov.Warning, Paused: ov.Paused, Total: ov.Total, AvgLatencyMs: ov.AvgLatencyMs, AvgLoss: ov.AvgLoss, GlobalUptime24h: 0, LastUpdated: time.Now(), Groups: groups}
	for _, g := range groups {
		sum.GlobalUptime24h += g.Uptime24h * float64(g.Uptime24hSamples)
		sum.GlobalUptime24hSamples += g.Uptime24hSamples
	}
	if sum.GlobalUptime24hSamples > 0 {
		sum.GlobalUptime24h /= float64(sum.GlobalUptime24hSamples)
	}
	if score, ok := health["score"].(int); ok {
		sum.HealthScore = score
	}
	if status, ok := health["status"].(string); ok {
		sum.HealthStatus = status
	}
	if issue, ok := health["issue"].(string); ok {
		sum.HealthIssue = issue
	}
	if reasons, ok := health["reasons"].([]string); ok {
		sum.HealthReasons = reasons
	}
	if realWarn, ok := health["warningReal"].(int); ok {
		sum.WarningReal = realWarn
	}
	if geoWarn, ok := health["warningGeographic"].(int); ok {
		sum.WarningGeographic = geoWarn
	}
	if cov, ok := coverage["coverage60Percent"].(float64); ok {
		sum.CoveragePercent60 = cov
	}
	if late, ok := coverage["late"].(int); ok {
		sum.TargetsLate = late
	}
	if never, ok := coverage["neverTested"].(int); ok {
		sum.TargetsNeverTested = never
	}
	var jitSum int64
	var jitCount int
	for i := range snaps {
		m := &snaps[i]
		if m.AvgJitterMs > 0 {
			jitSum += m.AvgJitterMs
			jitCount++
		}
	}
	if jitCount > 0 {
		sum.AvgJitterMs = jitSum / int64(jitCount)
	}
	inc := s.incidents("open", snaps)
	if len(inc) > 8 {
		inc = inc[:8]
	}
	sum.RecentIncidents = inc
	return sum
}

func (s *AppState) StatusPage() map[string]any {
	summary := s.StatusSummary()
	return map[string]any{"summary": summary, "groups": summary.Groups, "incidents": s.Incidents("all"), "updated": time.Now(), "localOnly": true, "title": "NOC Atlas Status Page"}
}

func (s *AppState) Incidents(filter string) []Incident {
	return s.incidents(filter, s.LatencySnapshots(false))
}

func (s *AppState) incidents(filter string, snaps []MonitorSnapshot) []Incident {
	now := time.Now()
	out := []Incident{}
	for _, m := range snaps {
		state := strings.ToUpper(m.State)
		if state != stateUP && state != statePaused && state != stateWait && state != stateUnknown {
			started := m.StateSince
			if started.IsZero() {
				started = m.LastCheck
			}
			if started.IsZero() {
				started = now
			}
			cls := opsClassifyMonitor(m)
			severity := severityForState(state)
			typ := incidentTypeForState(state)
			if cls.Severity != "OK" && cls.Severity != "INFO" {
				severity = cls.Severity
			}
			if cls.Severity == "GEOGRAPHIC WARNING" {
				typ = "GEOGRAPHIC LATENCY"
			}
			out = append(out, Incident{ID: "open_" + m.ID + "_" + strings.ReplaceAll(typ, " ", "_"), MonitorID: m.ID, Monitor: m.Name, Host: m.Host, Group: m.Group, Category: cls.Category, Type: typ, Status: "OPEN", Severity: severity, StartedAt: started, Duration: now.Sub(started).Round(time.Second).String(), Message: fmt.Sprintf("%s: %s", m.Name, cls.Status), Reason: cls.Reason, RawValue: fmt.Sprintf("latency=%dms loss=%s%% jitter=%dms", opsLatencyMs(m), FormatPercent(m.LossPercent, 1), m.AvgJitterMs), AppliedThreshold: fmt.Sprintf("warning=%dms critical=%dms group=%s", cls.WarningLatencyMs, cls.CriticalLatencyMs, cls.Category), Metrics: fmt.Sprintf("latency=%dms loss=%s%% jitter=%dms health=%d", m.LastLatencyMs, FormatPercent(m.LossPercent, 1), m.AvgJitterMs, m.HealthScore)})
		}
	}
	if filter == "open" {
		return out
	}
	// Create lightweight resolved incidents from recent recovery/UP events.
	for _, e := range s.Events() {
		if strings.EqualFold(e.Level, "RECOVERY") || strings.EqualFold(e.Status, stateUP) {
			out = append(out, Incident{ID: "resolved_" + fmt.Sprintf("%d", e.Time.UnixNano()), MonitorID: e.MonitorID, Monitor: e.Monitor, Group: "", Type: "RECOVERY", Status: "RESOLVED", Severity: "RECOVERY", StartedAt: e.Time, ResolvedAt: e.Time, Duration: "0s", Message: e.Message, Metrics: "recovery"})
		}
		if len(out) > 200 {
			break
		}
	}
	if filter == "resolved" {
		res := []Incident{}
		for _, i := range out {
			if i.Status == "RESOLVED" {
				res = append(res, i)
			}
		}
		return res
	}
	return out
}

func (s *AppState) ExportIncidentsTXT() ([]byte, string) {
	var b strings.Builder
	for _, i := range s.Incidents("all") {
		fmt.Fprintf(&b, "%s [%s] %s %s %s %s\n", i.StartedAt.Format(time.RFC3339), i.Status, i.Severity, i.Type, i.Monitor, i.Message)
	}
	return []byte(b.String()), fmt.Sprintf("Incidents_%s.txt", time.Now().Format("20060102_150405"))
}

func (s *AppState) MonitorUptime(id, period string) (UptimeInfo, bool) {
	snap := s.MonitorSnapshot(id)
	if snap.ID == "" {
		return UptimeInfo{}, false
	}
	rows := s.LatencyHistory(id, period)
	if period == "" {
		period = "24h"
	}
	summary := summarizeBuckets(rows)
	var incidents int
	var downSec int64
	for _, r := range rows {
		if strings.ToUpper(r.Status) != stateUP && strings.ToUpper(r.Status) != stateHighLatency {
			incidents++
			downSec += r.DowntimeSeconds
		}
	}
	avg := "0s"
	if incidents > 0 {
		avg = (time.Duration(downSec/int64(incidents)) * time.Second).String()
	}
	return UptimeInfo{MonitorID: id, Period: period, UptimePercent: summary.UptimePercent, DowntimeSeconds: summary.DowntimeSeconds, IncidentCount: incidents, LastDowntime: snap.Downtime, AverageIncident: avg, Timeline: timelineFromHistory(rows, 30), LastUpdated: time.Now()}, true
}

func computeHealth(ov LatencyOverview) (int, string, string) {
	score := 100
	if ov.Total == 0 {
		return 100, "Nessun monitor", "Aggiungi host per calcolare lo stato rete"
	}
	score -= ov.Offline * 25
	score -= ov.Warning * 10
	score -= int(ov.AvgLoss * 2)
	if ov.AvgLatencyMs > 150 {
		score -= 15
	} else if ov.AvgLatencyMs > 80 {
		score -= 8
	}
	if score < 0 {
		score = 0
	}
	status := "Ottimo"
	issue := "Nessun problema rilevante"
	if score < 50 {
		status = "Critico"
		issue = "Host offline o packet loss elevato"
	} else if score < 80 {
		status = "Attenzione"
		issue = "Latenza, warning o perdita pacchetti"
	}
	return score, status, issue
}

func (s *AppState) Events() []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Event(nil), s.events...)
}
func (s *AppState) Settings() Settings { s.mu.RLock(); defer s.mu.RUnlock(); return s.settings }
func (s *AppState) UpdateSettings(ns Settings) error {
	adminPasswordRequested := strings.TrimSpace(ns.DashboardAdminPassword) != ""
	readOnlyPasswordRequested := strings.TrimSpace(ns.DashboardReadOnlyPassword) != ""
	ns = normalizeSettings(ns)
	if adminPasswordRequested && ns.DashboardAdminPasswordHash == "" {
		return errors.New("impossibile generare in sicurezza l'hash della Password Admin")
	}
	if readOnlyPasswordRequested && ns.DashboardReadOnlyPasswordHash == "" {
		return errors.New("impossibile generare in sicurezza l'hash della Password Read-only")
	}
	s.mu.Lock()
	oldSettings := s.settings
	if ns.DashboardAdminPasswordHash == "" && oldSettings.DashboardAdminPasswordHash != "" {
		ns.DashboardAdminPasswordHash = oldSettings.DashboardAdminPasswordHash
		ns.DashboardAdminPasswordSalt = oldSettings.DashboardAdminPasswordSalt
	}
	if ns.DashboardReadOnlyPasswordHash == "" && oldSettings.DashboardReadOnlyPasswordHash != "" {
		ns.DashboardReadOnlyPasswordHash = oldSettings.DashboardReadOnlyPasswordHash
		ns.DashboardReadOnlyPasswordSalt = oldSettings.DashboardReadOnlyPasswordSalt
	}
	if strings.ToLower(strings.TrimSpace(ns.DashboardAccessMode)) != "local" && ns.DashboardAdminPasswordHash == "" {
		s.mu.Unlock()
		return errors.New("per abilitare accesso LAN/remoto devi impostare una Password Admin")
	}
	oldPingCap := cap(s.sem)
	oldMTRCap := cap(s.mtrSem)
	s.settings = ns
	residentLimit := memoryHistoryLimitFor(ns, len(s.monitors))
	for _, m := range s.monitors {
		if m.cfg.UseGlobalInterval {
			m.cfg.IntervalMs = ns.DefaultLatencyIntervalSec * 1000
		}
		if cap(m.history) > residentLimit {
			n := minInt(len(m.history), residentLimit)
			rows := make([]HistoryPoint, n)
			copy(rows, m.history[len(m.history)-n:])
			m.history = rows
		}
	}
	if len(s.events) > ns.EventMemoryLimit {
		s.events = append([]Event(nil), s.events[:ns.EventMemoryLimit]...)
	}
	for id, target := range s.mtrTargets {
		if len(target.history) > ns.MTRHistoryMemoryLimit {
			target.history = append([]MTRPoint(nil), target.history[len(target.history)-ns.MTRHistoryMemoryLimit:]...)
		}
		if !target.running && !target.stoppedAt.IsZero() {
			s.scheduleMTRRetentionCleanupLocked(id, target.stoppedAt)
		}
	}
	if s.activePings == 0 && s.queuedPings == 0 {
		s.sem = make(chan struct{}, ns.MaxConcurrentPings)
	} else if oldPingCap != ns.MaxConcurrentPings {
		s.log("INFO", "Settings", "", "", "PENDING", "Il nuovo limite ping simultanei sarà applicato al prossimo riavvio del monitoraggio")
	}
	anyMTRRunning := false
	for _, t := range s.mtrTargets {
		if t.running {
			anyMTRRunning = true
			break
		}
	}
	if !anyMTRRunning && s.mtrActivePings == 0 && s.mtrQueuedPings == 0 {
		s.mtrSem = make(chan struct{}, ns.MaxConcurrentMTR)
	} else if oldMTRCap != ns.MaxConcurrentMTR {
		s.log("INFO", "Settings", "", "", "PENDING", "Nuovo limite WinMTR applicato ai nuovi probe; le sessioni attive non vengono interrotte")
	}
	retentionChanged := oldSettings.HistoryRetentionDays != ns.HistoryRetentionDays || oldSettings.CompactOldHistory != ns.CompactOldHistory
	s.mu.Unlock()
	err := s.Save()
	cleanupFilesOlderThan(s.logDir, ns.LogRetentionDays)
	if err == nil && retentionChanged && ns.SaveLatencyHistory && ns.CompactOldHistory {
		go s.compactAllHistoryFiles()
	}
	return err
}

func (s *AppState) ExportLatencyCSV() ([]byte, string) {
	rows := s.LatencySnapshots(false)
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"Name", "Host", "State", "LatencyMs", "AvgMs", "MinMs", "MaxMs", "JitterMs", "LossPercent", "Sent", "Received", "UptimePercent", "Downtime", "IntervalSec", "EffectiveIntervalSec", "LastCheck", "NextCheck", "Group", "Tags", "LastError"})
	for _, r := range rows {
		_ = w.Write([]string{csvSafe(r.Name), csvSafe(r.Host), csvSafe(r.State), mtrFormatMs(r.LastLatencyMs, r.LastLatencyExactMs, r.CurrentRTTAvailable), mtrFormatMs(r.AvgLatencyMs, r.AvgLatencyExactMs, r.Received > 0), mtrFormatMs(r.MinLatencyMs, r.MinLatencyExactMs, r.Received > 0), mtrFormatMs(r.MaxLatencyMs, r.MaxLatencyExactMs, r.Received > 0), mtrFormatMs(r.JitterMs, r.JitterExactMs, r.CurrentJitterAvailable), FormatPercent(r.LossPercent, 2), fmt.Sprint(r.Sent), fmt.Sprint(r.Received), FormatPercent(r.UptimePercent, 2), r.Downtime, fmt.Sprint(r.IntervalMs / 1000), fmt.Sprint(r.EffectiveIntervalSec), r.LastCheck.Format(time.RFC3339), r.NextCheck.Format(time.RFC3339), csvSafe(r.Group), csvSafe(r.Tags), csvSafe(r.LastError)})
	}
	w.Flush()
	return []byte(b.String()), fmt.Sprintf("LatencyMonitor_%s.csv", time.Now().Format("20060102_150405"))
}

func (s *AppState) ExportLatencyEventsTXT() ([]byte, string) {
	events := s.Events()
	var b strings.Builder
	for _, e := range events {
		fmt.Fprintf(&b, "%s [%s] %s %s %s\n", e.Time.Format(time.RFC3339), e.Level, e.Module, e.Monitor, e.Message)
	}
	return []byte(b.String()), fmt.Sprintf("LatencyEvents_%s.txt", time.Now().Format("20060102_150405"))
}

func (s *AppState) StartMTR(cfg MTRConfig) error {
	if strings.TrimSpace(cfg.Target) == "" {
		return errors.New("target obbligatorio")
	}
	if err := validateTarget(cfg.Target); err != nil {
		return err
	}
	if cfg.IntervalMs < 500 {
		cfg.IntervalMs = 1000
	}
	if cfg.TimeoutMs < 100 {
		cfg.TimeoutMs = 1000
	}
	if cfg.TimeoutMs > 30000 {
		cfg.TimeoutMs = 30000
	}
	if cfg.MaxHops <= 0 || cfg.MaxHops > 64 {
		cfg.MaxHops = 30
	}
	if cfg.PacketSize < 8 {
		cfg.PacketSize = 32
	}
	if cfg.PacketSize > 1400 {
		cfg.PacketSize = 1400
	}
	if cfg.Mode == "" {
		cfg.Mode = "auto"
	}
	s.StopMTR()
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.mtrCancel = cancel
	s.mtrHops = map[int]*hopRuntime{}
	s.mtrEvents = []MTREvent{}
	s.mtrEndToEnd = mtrEndToEnd{}
	s.mtrCycleEvidence = mtrCycleEvidence{}
	s.mtrLastConfirmedTTL = 0
	s.mtrStoppedAt = time.Time{}
	s.mtrStatus = MTRStatus{Running: true, Target: cfg.Target, StartedAt: time.Now(), Config: cfg}
	s.log("INFO", "WinMTR", "", cfg.Target, "RUNNING", "WinMTR avviato verso %s", cfg.Target)
	s.mu.Unlock()
	go s.mtrLoop(ctx, cfg)
	return nil
}

func (s *AppState) StopMTR() {
	s.mu.Lock()
	if s.mtrCancel != nil {
		s.mtrCancel()
		s.mtrCancel = nil
	}
	if s.mtrStatus.Running {
		s.mtrStoppedAt = time.Now()
		s.log("INFO", "WinMTR", "", s.mtrStatus.Target, "STOPPED", "WinMTR fermato")
	}
	s.mtrStatus.Running = false
	for _, t := range s.mtrTargets {
		if t.cancel != nil {
			t.cancel()
			t.cancel = nil
		}
		if t.running && t.stoppedAt.IsZero() {
			t.stoppedAt = time.Now()
		}
		t.running = false
		t.status.Running = false
	}
	s.mu.Unlock()
}
func (s *AppState) ResetMTR() {
	s.StopMTR()
	s.mu.Lock()
	s.mtrHops = map[int]*hopRuntime{}
	s.mtrEvents = []MTREvent{}
	s.mtrEndToEnd = mtrEndToEnd{}
	s.mtrCycleEvidence = mtrCycleEvidence{}
	s.mtrLastConfirmedTTL = 0
	s.mtrStoppedAt = time.Time{}
	s.mtrStatus = MTRStatus{Config: MTRConfig{IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, ResolveDNS: false, Mode: "auto", PacketSize: 32}}
	s.mu.Unlock()
}

func (s *AppState) mtrLoop(ctx context.Context, cfg MTRConfig) {
	defer s.recoverWorker("WinMTR legacy")
	ip, _, err := network.ResolveTarget(ctx, cfg.Target, network.IPMode(cfg.Mode))
	if err != nil {
		s.mu.Lock()
		if ctx.Err() != nil {
			s.mu.Unlock()
			return
		}
		s.mtrStatus.Error = err.Error()
		s.mtrStoppedAt = time.Now()
		s.mtrStatus.Running = false
		s.log("CRITICAL", "WinMTR", "", cfg.Target, "DNS ERROR", "DNS/target error: %s", err.Error())
		s.mu.Unlock()
		return
	}
	traceMode := network.ModeIPv4
	if ip.To4() == nil {
		traceMode = network.ModeIPv6
	}
	targetIP := ip.String()
	s.mu.Lock()
	if ctx.Err() != nil {
		s.mu.Unlock()
		return
	}
	s.mtrStatus.TargetIP = targetIP
	s.mtrStatus.Config.Mode = string(traceMode)
	s.mu.Unlock()
	for {
		reached := false
		for ttl := 1; ttl <= cfg.MaxHops; ttl++ {
			select {
			case <-ctx.Done():
				return
			default:
			}
			if wait, throttled := s.mtrThrottleDelay(); throttled {
				timer := time.NewTimer(wait)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
			}
			if err := s.acquireMTR(ctx); err != nil {
				return
			}
			res := runProbe(ctx, targetIP, time.Duration(cfg.TimeoutMs)*time.Millisecond, cfg.PacketSize, ttl, traceMode)
			s.releaseMTR()
			s.applyHop(ttl, res, cfg.ResolveDNS, ctx)
			if isMTREchoReply(res, targetIP) {
				reached = true
				break
			}
		}
		// A TTL-limited trace is not itself proof of final-target loss.
		if !reached {
			res, ok := s.mtrFinalEvidenceProbe(ctx, targetIP, cfg.TimeoutMs, cfg.PacketSize, traceMode)
			if !ok {
				return
			}
			s.mu.Lock()
			if ctx.Err() == nil {
				s.mtrCycleEvidence.observeDirect(res, targetIP)
			}
			s.mu.Unlock()
		}
		s.mu.Lock()
		if ctx.Err() != nil {
			s.mu.Unlock()
			return
		}
		s.mtrStatus.Cycle++
		if s.mtrEndToEnd.observeDistance(s.mtrCycleEvidence, &s.mtrLastConfirmedTTL) {
			s.mtrStatus.FinalTTLChanges++
			s.mtrStatus.LastRouteChange = time.Now()
		}
		s.mtrEndToEnd.commit(s.mtrCycleEvidence)
		s.mtrCycleEvidence = mtrCycleEvidence{}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(cfg.IntervalMs) * time.Millisecond):
		}
	}
}

func mtrRTTExactMs(res network.PingResult) float64 {
	return res.MeasuredRTTMs()
}

func mtrSnapshotLatencyMs(v int64, exact float64) (int64, float64) {
	if exact > 0 {
		return int64(math.Round(exact)), exact
	}
	if v > 0 {
		return v, float64(v)
	}
	return 0, 0
}

func mtrFormatMs(v int64, exact float64, available ...bool) string {
	if len(available) > 0 && !available[0] {
		return "N/D"
	}
	if exact > 0 {
		return fmt.Sprintf("%.1f", exact)
	}
	if v > 0 {
		return fmt.Sprintf("%.1f", float64(v))
	}
	if len(available) > 0 && available[0] {
		return "0.0"
	}
	return "N/D"
}

func (s *AppState) lookupMTRHostname(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ""
	}
	now := time.Now()
	s.mtrDNSMu.Lock()
	if entry, ok := s.mtrDNSCache[ip]; ok && now.Before(entry.ExpiresAt) {
		hostname := entry.Hostname
		s.mtrDNSMu.Unlock()
		return hostname
	}
	s.mtrDNSMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
	defer cancel()
	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	hostname := ""
	ttl := 2 * time.Minute
	if err == nil && len(names) > 0 {
		hostname = strings.TrimSuffix(strings.TrimSpace(names[0]), ".")
		ttl = time.Hour
	}

	s.mtrDNSMu.Lock()
	if s.mtrDNSCache == nil {
		s.mtrDNSCache = make(map[string]mtrDNSCacheEntry)
	}
	// Keep the cache bounded; MTR normally touches only a few dozen hop IPs.
	if len(s.mtrDNSCache) >= 512 {
		for key, entry := range s.mtrDNSCache {
			if now.After(entry.ExpiresAt) {
				delete(s.mtrDNSCache, key)
			}
		}
		if len(s.mtrDNSCache) >= 512 {
			for key := range s.mtrDNSCache {
				delete(s.mtrDNSCache, key)
				break
			}
		}
	}
	s.mtrDNSCache[ip] = mtrDNSCacheEntry{Hostname: hostname, ExpiresAt: now.Add(ttl)}
	s.mtrDNSMu.Unlock()
	return hostname
}

func (s *AppState) resolveMTRHostnameAsync(ip string, apply func(string)) {
	ip = strings.TrimSpace(ip)
	if ip == "" || apply == nil {
		return
	}
	now := time.Now()
	s.mtrDNSMu.Lock()
	if entry, ok := s.mtrDNSCache[ip]; ok && now.Before(entry.ExpiresAt) {
		hostname := entry.Hostname
		s.mtrDNSMu.Unlock()
		if hostname != "" {
			apply(hostname)
		}
		return
	}
	if s.mtrDNSPending == nil {
		s.mtrDNSPending = make(map[string]bool)
	}
	if s.mtrDNSPending[ip] {
		s.mtrDNSMu.Unlock()
		return
	}
	s.mtrDNSPending[ip] = true
	s.mtrDNSMu.Unlock()

	go func() {
		hostname := s.lookupMTRHostname(ip)
		s.mtrDNSMu.Lock()
		delete(s.mtrDNSPending, ip)
		s.mtrDNSMu.Unlock()
		if hostname != "" {
			apply(hostname)
		}
	}()
}

func (s *AppState) applyHop(ttl int, res network.PingResult, resolveDNS bool, session ...context.Context) {
	lookupIP := ""
	s.mu.Lock()
	if sessionCancelled(session) {
		s.mu.Unlock()
		return
	}
	h, ok := s.mtrHops[ttl]
	if !ok {
		h = &hopRuntime{Hop: ttl, BestMs: math.MaxInt64, Status: stateUnknown}
		s.mtrHops[ttl] = h
	}
	attemptedICMP := pingResultAttemptedICMP(res) || res.TTLExpired
	s.mtrCycleEvidence.observe(ttl, s.mtrStatus.ConfirmedFinalHop, res, s.mtrStatus.TargetIP)
	if attemptedICMP {
		h.Sent++
	}
	h.LastError = res.Error
	ip := mtrResponderIP(res)
	if ip != "" && h.IP != "" && !sameMTRIP(h.IP, ip) {
		h.Hostname = ""
		h.PreviousRTTValid = false
		h.JitterAvailable = false
		h.RouteChanges++
		s.mtrStatus.RouteChanges++
		s.mtrStatus.LastRouteChange = time.Now()
		s.mtrEvents = append([]MTREvent{{Time: time.Now(), Level: "WARNING", Message: fmt.Sprintf("Route change: hop %d cambiato da %s a %s", ttl, h.IP, ip)}}, s.mtrEvents...)
		if len(s.mtrEvents) > 200 {
			s.mtrEvents = s.mtrEvents[:200]
		}
		s.log("WARNING", "WinMTR", "", s.mtrStatus.Target, "ROUTE", "Hop %d cambiato da %s a %s", ttl, h.IP, ip)
	}
	// Do not mix samples from a previous final target with intermediate probes.
	// A timeout alone does not establish a new responder or role.
	echo := isMTREchoReply(res, s.mtrStatus.TargetIP)
	if h.FinalEcho && !echo && (res.TTLExpired || (ip != "" && !sameMTRIP(ip, s.mtrStatus.TargetIP))) {
		sent := uint64(0)
		if attemptedICMP {
			sent = 1
		}
		*h = hopRuntime{Hop: ttl, IP: ip, Sent: sent, BestMs: math.MaxInt64, RouteChanges: h.RouteChanges, LastError: res.Error}
	}
	if ip != "" {
		h.IP = ip
	}
	if h.FinalEcho && !echo && attemptedICMP && !res.OK && !res.TTLExpired {
		h.UnconfirmedSent++
	}
	if echo {
		h.UnconfirmedSent = 0
		if s.mtrStatus.ConfirmedFinalHop != ttl {
			s.mtrStatus.ConfirmedFinalHop = ttl
		}
		if !h.FinalEcho {
			// Per-TTL statistics describe this role; session target totals are separate.
			*h = hopRuntime{Hop: ttl, IP: ip, Sent: 1, BestMs: math.MaxInt64, RouteChanges: h.RouteChanges, FinalEcho: true}
		}
	} else if s.mtrStatus.ConfirmedFinalHop == ttl && (res.TTLExpired || (ip != "" && !sameMTRIP(ip, s.mtrStatus.TargetIP))) {
		s.mtrStatus.ConfirmedFinalHop = 0
	}
	if resolveDNS && h.IP != "" && h.Hostname == "" {
		lookupIP = h.IP
	}
	if !res.OK && !res.TTLExpired {
		h.PreviousRTTValid = false
		h.JitterAvailable = false
	}
	if res.OK || res.TTLExpired {
		h.Received++
		exactMs := mtrRTTExactMs(res)
		ms := int64(math.Round(exactMs))
		h.LastMs = ms
		h.LastMsExact = exactMs
		if ms < h.BestMs {
			h.BestMs = ms
		}
		if h.Received == 1 || exactMs < h.BestMsExact {
			h.BestMsExact = exactMs
		}
		if ms > h.WorstMs {
			h.WorstMs = ms
		}
		if exactMs > h.WorstMsExact {
			h.WorstMsExact = exactMs
		}
		h.TotalMs += ms
		if exactMs > 0 {
			h.TotalMsExact += exactMs
		}
		h.JitterAvailable = h.PreviousRTTValid
		if h.PreviousRTTValid {
			h.JitterMs = abs64(ms - h.PrevMs)
			h.JitterMsExact = math.Abs(exactMs - h.PrevMsExact)
		}
		h.PreviousRTTValid = true
		h.PrevMs = ms
		h.PrevMsExact = exactMs
		h.observeResponder(ip, exactMs)
		h.Status = "OK"
		if ms > 150 {
			h.Status = stateHighLatency
		}
	} else if attemptedICMP && (res.TimedOut || res.StatusText == "TIMEOUT") {
		h.Status = stateTimeout
	} else if attemptedICMP && strings.Contains(res.StatusText, "UNREACHABLE") {
		h.Status = "UNREACHABLE"
	} else if attemptedICMP {
		h.Status = "LOSS"
	} else {
		h.Status = "ERROR"
	}
	s.mu.Unlock()

	if lookupIP != "" {
		s.resolveMTRHostnameAsync(lookupIP, func(hostname string) {
			s.mu.Lock()
			if sessionCancelled(session) {
				s.mu.Unlock()
				return
			}
			if current, ok := s.mtrHops[ttl]; ok && current.IP == lookupIP && current.Hostname == "" {
				current.Hostname = hostname
			}
			s.mu.Unlock()
		})
	}
}

func sessionCancelled(session []context.Context) bool {
	return len(session) > 0 && session[0].Err() != nil
}
func sameMTRIP(a, b string) bool {
	x, y := net.ParseIP(a), net.ParseIP(b)
	return x != nil && y != nil && x.Equal(y)
}
func mtrResponderIP(res network.PingResult) string {
	ip := net.ParseIP(res.ReplyIP)
	if res.TimedOut || ip == nil || ip.IsUnspecified() {
		return ""
	}
	return ip.String()
}
func effectiveMTRProbeLimit(st Settings) int {
	if st.ReliabilityMode && strings.HasPrefix(st.PerformanceProfile, "Large Scale") {
		return 1
	}
	if st.MaxConcurrentMTR < 1 {
		return 1
	}
	return st.MaxConcurrentMTR
}
func isMTREchoReply(res network.PingResult, target string) bool {
	return res.OK && !res.TTLExpired && sameMTRIP(mtrResponderIP(res), target)
}
func applyMTRInterpretation(st *MTRStatus, aggregateSent, aggregateRecv uint64) {
	if st == nil {
		return
	}
	if strings.TrimSpace(st.WinMTRLoadState) == "" {
		st.WinMTRLoadState = "separate-worker-pool"
	}
	st.FinalHop = 0
	st.FinalHopSent = 0
	st.FinalHopReceived = 0
	st.FinalHopLoss = 0
	st.PacketLoss = 0
	st.RouteOK = false
	st.RouteDegraded = false
	st.IntermediateFilteredCount = 0
	st.IntermediateWarningCount = 0
	finalIdx := -1
	for i := range st.Hops {
		h := &st.Hops[i]
		h.IsFinalHop = false
		h.IntermediateFiltered = false
		h.Interpretation = ""
		if h.Hop == st.ConfirmedFinalHop && sameMTRIP(h.IP, st.TargetIP) {
			finalIdx = i
		}
	}

	laterReply := false
	laterReplies := make([]bool, len(st.Hops))
	for i := len(st.Hops) - 1; i >= 0; i-- {
		laterReplies[i] = laterReply
		if st.Hops[i].Received > 0 && (finalIdx < 0 || i <= finalIdx) {
			laterReply = true
		}
	}
	for i := range st.Hops {
		if finalIdx >= 0 && i > finalIdx {
			st.Hops[i].Interpretation = "Hop storico oltre il target corrente"
			continue
		}
		if i == finalIdx {
			st.Hops[i].IsFinalHop = true
		}
		if i != finalIdx && st.Hops[i].Sent > 0 && st.Hops[i].Received == 0 && laterReplies[i] {
			st.Hops[i].IntermediateFiltered = true
			st.Hops[i].Interpretation = "ICMP no reply: gli hop successivi rispondono; causa non determinata"
			if st.Hops[i].Status == stateTimeout || st.Hops[i].Status == "LOSS" || st.Hops[i].Status == stateUnknown {
				st.Hops[i].Status = "NO REPLY"
			}
			st.IntermediateFilteredCount++
		} else if i != finalIdx && st.Hops[i].LossPercent > 0 && laterReplies[i] {
			st.Hops[i].Interpretation = "Loss su hop intermedio: possibile rate limit/filtering, non end-to-end se il final hop è OK"
			st.IntermediateWarningCount++
		} else if i == finalIdx {
			st.Hops[i].Interpretation = "Final hop: riferimento principale per perdita end-to-end"
		}
	}
	if finalIdx >= 0 {
		fh := st.Hops[finalIdx]
		st.FinalHop = fh.Hop
		st.FinalHopSent = fh.Sent
		st.FinalHopReceived = fh.Received
		st.FinalHopLoss = rawLossPercent(fh.Sent, fh.Received)
		st.PacketLoss = st.FinalHopLoss
		st.AvgLatencyMs = fh.AvgMs
		st.AvgLatencyMsExact = fh.AvgMsExact
		st.BestMs = fh.BestMs
		st.BestMsExact = fh.BestMsExact
		st.WorstMs = fh.WorstMs
		st.WorstMsExact = fh.WorstMsExact
		switch {
		case fh.Sent == 0:
			st.EndToEndStatus = "UNKNOWN"
			st.WinMTRConfidence = "Non verificata"
			st.Explanation = "Campioni insufficienti sul final hop"
		case st.FinalHopLoss <= 0 && fh.Received > 0:
			st.EndToEndStatus = "OK"
			st.RouteOK = true
			if fh.Sent < 3 {
				st.WinMTRConfidence = "Media"
			} else {
				st.WinMTRConfidence = "Alta"
			}
			if st.IntermediateFilteredCount > 0 {
				st.Explanation = fmt.Sprintf("End-to-end OK: final hop senza loss; %d hop intermedi senza risposta ICMP", st.IntermediateFilteredCount)
			} else {
				st.Explanation = "End-to-end OK: final hop risponde senza perdita"
			}
		case st.FinalHopLoss > 0:
			st.EndToEndStatus = "DEGRADED"
			st.RouteDegraded = true
			if fh.Sent < 3 {
				st.WinMTRConfidence = "Bassa"
			} else {
				st.WinMTRConfidence = "Alta"
			}
			st.Explanation = fmt.Sprintf("Perdita confermata sul final hop: %s%%", FormatPercent(st.FinalHopLoss, 1))
		}
		return
	}
	st.AvgLatencyMs = 0
	st.AvgLatencyMsExact = 0
	st.BestMs = 0
	st.BestMsExact = 0
	st.WorstMs = 0
	st.WorstMsExact = 0
	st.EndToEndStatus = "UNKNOWN"
	st.WinMTRConfidence = "Bassa"
	st.Explanation = "Final hop non identificato: gli hop intermedi non bastano per dichiarare perdita end-to-end"
}

func (s *AppState) MTRStatus() MTRStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st := s.mtrStatus
	if !st.StartedAt.IsZero() {
		end := time.Now()
		if !st.Running && !s.mtrStoppedAt.IsZero() {
			end = s.mtrStoppedAt
		}
		st.Duration = end.Sub(st.StartedAt).Round(time.Second).String()
	}
	st.Hops = s.snapshotHopsLocked()
	st.BestMs = math.MaxInt64
	st.WorstMs = 0
	st.BestMsExact = 0
	st.WorstMsExact = 0
	st.AvgLatencyMsExact = 0
	var sent, recv uint64
	var totalAvg int64
	var totalAvgExact float64
	var avgCount int
	var worstScore float64
	st.RouteChanges = 0
	for _, h := range st.Hops {
		sent += h.Sent
		recv += h.Received
		if h.AvgMs > 0 {
			totalAvg += h.AvgMs
			if h.AvgMsExact > 0 {
				totalAvgExact += h.AvgMsExact
			}
			avgCount++
		}
		if h.BestMs > 0 && h.BestMs < st.BestMs {
			st.BestMs = h.BestMs
		}
		if h.BestMsExact > 0 && (st.BestMsExact == 0 || h.BestMsExact < st.BestMsExact) {
			st.BestMsExact = h.BestMsExact
		}
		if h.WorstMs > st.WorstMs {
			st.WorstMs = h.WorstMs
		}
		if h.WorstMsExact > st.WorstMsExact {
			st.WorstMsExact = h.WorstMsExact
		}
		score := h.LossPercent*2 + float64(h.AvgMs)/10
		if score > worstScore {
			worstScore = score
			st.WorstHop = h.Hop
		}
		st.RouteChanges += h.RouteChanges
	}
	if st.BestMs == math.MaxInt64 {
		st.BestMs = 0
	}
	if sent > 0 {
		st.PacketLoss = rawLossPercent(sent, recv)
	}
	if avgCount > 0 {
		st.AvgLatencyMs = totalAvg / int64(avgCount)
		if totalAvgExact > 0 {
			st.AvgLatencyMsExact = totalAvgExact / float64(avgCount)
		}
	}
	filterCurrentMTRHops(&st, s.mtrHops)
	applyMTRInterpretation(&st, sent, recv)
	st.RouteChanges += st.FinalTTLChanges
	s.mtrEndToEnd.apply(&st)
	selectMTRWorstHop(&st)
	return st
}

func (s *AppState) snapshotHopsLocked() []HopSnapshot {
	list := make([]HopSnapshot, 0, len(s.mtrHops))
	for _, h := range s.mtrHops {
		best := h.BestMs
		bestExact := h.BestMsExact
		if best == math.MaxInt64 {
			best = 0
		}
		avg := int64(0)
		avgExact := float64(0)
		if h.Received > 0 {
			avg = h.TotalMs / int64(h.Received)
			if h.TotalMsExact > 0 {
				avgExact = h.TotalMsExact / float64(h.Received)
			}
		}
		best, bestExact = mtrSnapshotLatencyMs(best, bestExact)
		worst, worstExact := mtrSnapshotLatencyMs(h.WorstMs, h.WorstMsExact)
		last, lastExact := mtrSnapshotLatencyMs(h.LastMs, h.LastMsExact)
		jitter, jitterExact := mtrSnapshotLatencyMs(h.JitterMs, h.JitterMsExact)
		if avgExact > 0 {
			avg = int64(math.Round(avgExact))
		}
		loss := 0.0
		if h.Sent > 0 {
			loss = rawLossPercent(h.Sent, h.Received)
		}
		list = append(list, HopSnapshot{Hop: h.Hop, Hostname: h.Hostname, IP: h.IP, LossPercent: loss, Sent: h.Sent, Received: h.Received, BestMs: best, AvgMs: avg, WorstMs: worst, LastMs: last, JitterMs: jitter, BestMsExact: bestExact, AvgMsExact: avgExact, WorstMsExact: worstExact, LastMsExact: lastExact, JitterMsExact: jitterExact, JitterAvailable: h.JitterAvailable, Status: h.Status, LastError: h.LastError, RouteChanges: h.RouteChanges, Responders: h.respondersSnapshot()})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Hop < list[j].Hop })
	return list
}

func (s *AppState) MTRReport() string         { return s.mtrReport("txt") }
func (s *AppState) MTRReportMarkdown() string { return s.mtrReport("md") }
func (s *AppState) mtrReport(format string) string {
	st := s.MTRStatus()
	var b strings.Builder
	if format == "md" {
		fmt.Fprintf(&b, "# NOC Atlas WinMTR Report\n\n**Target:** %s  \n**IP:** %s  \n**Durata:** %s  \n**Cicli:** %d  \n**Final hop loss:** %s  \n**End-to-End:** %s  \n**ICMP filtered intermedi:** %d  \n**Confidence:** %s  \n**Hop peggiore:** %d\n\n%s\n\n", st.Target, st.TargetIP, st.Duration, st.Cycle, finalLossText(st), st.EndToEndStatus, st.IntermediateFilteredCount, st.WinMTRConfidence, st.WorstHop, st.Explanation)
		fmt.Fprintf(&b, "| Hop | Hostname | IP | Loss %% | Sent | Recv | Best | Avg | Worst | Last | Jitter | Status | Interpretazione |\n|---:|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|\n")
		for _, h := range st.Hops {
			fmt.Fprintf(&b, "| %d | %s | %s | %s | %d | %d | %s | %s | %s | %s | %s | %s | %s |\n", h.Hop, h.Hostname, h.IP, lossText(h.LossPercent, h.Sent), h.Sent, h.Received, mtrFormatMs(h.BestMs, h.BestMsExact, h.Received > 0), mtrFormatMs(h.AvgMs, h.AvgMsExact, h.Received > 0), mtrFormatMs(h.WorstMs, h.WorstMsExact, h.Received > 0), mtrFormatMs(h.LastMs, h.LastMsExact, h.Received > 0), mtrFormatMs(h.JitterMs, h.JitterMsExact, h.JitterAvailable), h.Status, h.Interpretation)
		}
		return b.String()
	}
	fmt.Fprintf(&b, "NOC Atlas WinMTR Lite Report\nTarget: %s  IP: %s  Duration: %s  Cycles: %d  WorstHop: %d  FinalHopLoss: %s  EndToEnd: %s  Confidence: %s\n%s\n", st.Target, st.TargetIP, st.Duration, st.Cycle, st.WorstHop, finalLossText(st), st.EndToEndStatus, st.WinMTRConfidence, st.Explanation)
	fmt.Fprintf(&b, "Hop | Hostname | IP | Loss%% | Sent | Recv | Best | Avg | Worst | Last | Jitter | Status | Interpretation\n")
	for _, h := range st.Hops {
		fmt.Fprintf(&b, "%3d | %s | %s | %s | %d | %d | %s | %s | %s | %s | %s | %s | %s\n", h.Hop, h.Hostname, h.IP, lossText(h.LossPercent, h.Sent), h.Sent, h.Received, mtrFormatMs(h.BestMs, h.BestMsExact, h.Received > 0), mtrFormatMs(h.AvgMs, h.AvgMsExact, h.Received > 0), mtrFormatMs(h.WorstMs, h.WorstMsExact, h.Received > 0), mtrFormatMs(h.LastMs, h.LastMsExact, h.Received > 0), mtrFormatMs(h.JitterMs, h.JitterMsExact, h.JitterAvailable), h.Status, h.Interpretation)
	}
	return b.String()
}

func (s *AppState) ExportMTRCSV() ([]byte, string) {
	st := s.MTRStatus()
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"Hop", "Hostname", "IP", "LossPercent", "Sent", "Recv", "Best", "Avg", "Worst", "Last", "Jitter", "Status", "RouteChanges"})
	for _, h := range st.Hops {
		_ = w.Write([]string{fmt.Sprint(h.Hop), csvSafe(h.Hostname), csvSafe(h.IP), FormatPercent(h.LossPercent, 2), fmt.Sprint(h.Sent), fmt.Sprint(h.Received), mtrFormatMs(h.BestMs, h.BestMsExact, h.Received > 0), mtrFormatMs(h.AvgMs, h.AvgMsExact, h.Received > 0), mtrFormatMs(h.WorstMs, h.WorstMsExact, h.Received > 0), mtrFormatMs(h.LastMs, h.LastMsExact, h.Received > 0), mtrFormatMs(h.JitterMs, h.JitterMsExact, h.JitterAvailable), csvSafe(h.Status), fmt.Sprint(h.RouteChanges)})
	}
	w.Flush()
	return []byte(b.String()), fmt.Sprintf("WinMTR_Report_%s.csv", time.Now().Format("20060102_150405"))
}

func (s *AppState) SaveMTRSession() (string, error) {
	st := s.MTRStatus()
	if st.Target == "" {
		return "", errors.New("nessuna sessione WinMTR da salvare")
	}
	name := fmt.Sprintf("WinMTR_Session_%s.json", time.Now().Format("20060102_150405"))
	path := filepath.Join(s.reportsDir, name)
	if err := writeJSONAtomic(path, st); err != nil {
		return "", err
	}
	return name, nil
}

func (s *AppState) MTRSessions() []MTRSessionInfo {
	entries, err := os.ReadDir(s.reportsDir)
	if err != nil {
		return nil
	}
	out := []MTRSessionInfo{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "WinMTR_Session_") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, MTRSessionInfo{Name: e.Name(), Path: filepath.Join(s.reportsDir, e.Name()), Time: info.ModTime(), Size: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	return out
}

func stableMTRTargetID(target string) string {
	t := strings.ToLower(strings.TrimSpace(target))
	if t == "" {
		t = fmt.Sprintf("empty_%d", time.Now().UnixNano())
	}
	sum := sha256.Sum256([]byte(t))
	return fmt.Sprintf("t_%x", sum[:10])
}

func nextAvailableMTRTargetIDLocked(targets map[string]*mtrTargetRuntime, target string) string {
	base := stableMTRTargetID(target)
	if _, exists := targets[base]; !exists {
		return base
	}
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s_%d", base, suffix)
		if _, exists := targets[candidate]; !exists {
			return candidate
		}
	}
}

func normalizeMTRTarget(cfg *MTRTargetConfig) {
	cfg.Name = cleanLabel(cfg.Name, 220)
	cfg.Target = strings.TrimSpace(cfg.Target)
	cfg.Group = cleanLabel(cfg.Group, 60)
	if cfg.ID == "" {
		cfg.ID = stableMTRTargetID(cfg.Target)
	}
	if cfg.Name == "" {
		cfg.Name = cfg.Target
	}
	if cfg.IntervalMs < 500 {
		cfg.IntervalMs = 1000
	}
	if cfg.TimeoutMs < 100 {
		cfg.TimeoutMs = 1000
	}
	if cfg.TimeoutMs > 30000 {
		cfg.TimeoutMs = 30000
	}
	if cfg.MaxHops <= 0 || cfg.MaxHops > 64 {
		cfg.MaxHops = 30
	}
	if cfg.PacketSize < 8 {
		cfg.PacketSize = 32
	}
	if cfg.PacketSize > 1400 {
		cfg.PacketSize = 1400
	}
	cfg.Mode = strings.ToLower(cfg.Mode)
	if cfg.Mode == "" {
		cfg.Mode = "auto"
	}
	if cfg.Mode != "auto" && cfg.Mode != "ipv4" && cfg.Mode != "ipv6" {
		cfg.Mode = "auto"
	}
	cfg.Enabled = true
}

func newMTRTarget(cfg MTRTargetConfig, historyLimit int) *mtrTargetRuntime {
	normalizeMTRTarget(&cfg)
	return &mtrTargetRuntime{
		cfg:     cfg,
		status:  MTRStatus{Target: cfg.Target, Config: MTRConfig{Target: cfg.Target, IntervalMs: cfg.IntervalMs, TimeoutMs: cfg.TimeoutMs, MaxHops: cfg.MaxHops, ResolveDNS: cfg.ResolveDNS, Mode: cfg.Mode, PacketSize: cfg.PacketSize}},
		hops:    map[int]*hopRuntime{},
		events:  make([]MTREvent, 0, 200),
		history: make([]MTRPoint, 0, historyLimit),
	}
}

func (s *AppState) AddMTRTarget(cfg MTRTargetConfig) (MTRTargetSnapshot, error) {
	return s.addMTRTarget(cfg, false)
}

func (s *AppState) addMTRTarget(cfg MTRTargetConfig, allowDuplicateTarget bool) (MTRTargetSnapshot, error) {
	// CREATE semantics mirror latency monitors: IDs are generated by the server
	// and client-supplied map keys are ignored to prevent silent replacement.
	cfg.ID = ""
	normalizeMTRTarget(&cfg)
	if cfg.Target == "" {
		return MTRTargetSnapshot{}, errors.New("target obbligatorio")
	}
	if err := validateTarget(cfg.Target); err != nil {
		return MTRTargetSnapshot{}, err
	}
	s.mu.Lock()
	if !allowDuplicateTarget {
		for _, t := range s.mtrTargets {
			if strings.EqualFold(t.cfg.Target, cfg.Target) {
				s.mu.Unlock()
				return MTRTargetSnapshot{}, errors.New("target WinMTR già presente")
			}
		}
	}
	cfg.ID = nextAvailableMTRTargetIDLocked(s.mtrTargets, cfg.Target)
	t := newMTRTarget(cfg, s.settings.MTRHistoryMemoryLimit)
	s.mtrTargets[cfg.ID] = t
	if s.mtrActiveID == "" {
		s.mtrActiveID = cfg.ID
	}
	s.log("INFO", "WinMTR", cfg.ID, cfg.Name, "ADDED", "Target WinMTR aggiunto: %s", cfg.Target)
	s.mu.Unlock()
	if err := s.Save(); err != nil {
		return MTRTargetSnapshot{}, fmt.Errorf("target WinMTR applicato ma salvataggio persistente fallito: %w", err)
	}
	return s.MTRTargetSnapshot(cfg.ID, true), nil
}

func (s *AppState) UpdateMTRTarget(cfg MTRTargetConfig) error {
	cfg.ID = strings.TrimSpace(cfg.ID)
	if cfg.ID == "" {
		return errors.New("id target WinMTR obbligatorio per l'aggiornamento")
	}
	normalizeMTRTarget(&cfg)
	if err := validateTarget(cfg.Target); err != nil {
		return err
	}
	s.mu.Lock()
	t, ok := s.mtrTargets[cfg.ID]
	if !ok {
		s.mu.Unlock()
		return errors.New("target WinMTR non trovato")
	}
	if !strings.EqualFold(t.cfg.Target, cfg.Target) {
		for id, other := range s.mtrTargets {
			if id != cfg.ID && strings.EqualFold(other.cfg.Target, cfg.Target) {
				s.mu.Unlock()
				return errors.New("target WinMTR già presente")
			}
		}
	}
	wasRunning := t.running
	if t.cancel != nil {
		t.cancel()
	}
	if t.retentionTimer != nil {
		t.retentionTimer.Stop()
		t.retentionTimer = nil
	}
	t.cfg = cfg
	t.running = false
	t.endToEnd = mtrEndToEnd{}
	t.cycleEvidence = mtrCycleEvidence{}
	t.lastConfirmedTTL = 0
	t.status = MTRStatus{Target: cfg.Target, Config: MTRConfig{Target: cfg.Target, IntervalMs: cfg.IntervalMs, TimeoutMs: cfg.TimeoutMs, MaxHops: cfg.MaxHops, ResolveDNS: cfg.ResolveDNS, Mode: cfg.Mode, PacketSize: cfg.PacketSize}}
	t.hops = map[int]*hopRuntime{}
	t.events = nil
	t.history = nil
	s.mu.Unlock()
	if err := s.Save(); err != nil {
		return fmt.Errorf("target WinMTR aggiornato ma salvataggio persistente fallito: %w", err)
	}
	if wasRunning {
		return s.StartMTRTarget(cfg.ID)
	}
	return nil
}

func (s *AppState) DeleteMTRTarget(id string) error {
	s.mu.Lock()
	t, ok := s.mtrTargets[id]
	if !ok {
		s.mu.Unlock()
		return errors.New("target WinMTR non trovato")
	}
	if t.cancel != nil {
		t.cancel()
	}
	if t.retentionTimer != nil {
		t.retentionTimer.Stop()
	}
	delete(s.mtrTargets, id)
	if s.mtrActiveID == id {
		s.mtrActiveID = ""
		for tid := range s.mtrTargets {
			s.mtrActiveID = tid
			break
		}
	}
	s.log("INFO", "WinMTR", id, t.cfg.Name, "DELETED", "Target WinMTR eliminato: %s", t.cfg.Target)
	s.mu.Unlock()
	return s.Save()
}

func (s *AppState) DuplicateMTRTarget(id string) (MTRTargetSnapshot, error) {
	s.mu.RLock()
	t, ok := s.mtrTargets[id]
	if !ok {
		s.mu.RUnlock()
		return MTRTargetSnapshot{}, errors.New("target WinMTR non trovato")
	}
	cfg := t.cfg
	s.mu.RUnlock()
	cfg.Name = cfg.Name + " copia"
	return s.addMTRTarget(cfg, true)
}

func (s *AppState) ImportMTRTargets(content string) ImportResult {
	res := ImportResult{Errors: []string{}}
	content = strings.TrimSpace(content)
	if content == "" {
		res.Errors = append(res.Errors, "contenuto vuoto")
		return res
	}
	existing := map[string]bool{}
	s.mu.RLock()
	for _, t := range s.mtrTargets {
		existing[strings.ToLower(t.cfg.Target)] = true
	}
	s.mu.RUnlock()
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for idx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := parseImportLine(line)
		if len(fields) == 0 {
			continue
		}
		joined := strings.ToLower(strings.Join(fields, ","))
		if idx == 0 && strings.Contains(joined, "target") {
			continue
		}
		cfg := MTRTargetConfig{IntervalMs: 1000, TimeoutMs: 1000, MaxHops: 30, PacketSize: 32, Mode: "auto", Enabled: true}
		if len(fields) == 1 {
			cfg.Target = strings.TrimSpace(fields[0])
			cfg.Name = cfg.Target
		} else {
			cfg.Name = strings.TrimSpace(fields[0])
			cfg.Target = strings.TrimSpace(fields[1])
			if len(fields) > 2 {
				cfg.Group = strings.TrimSpace(fields[2])
			}
		}
		if err := validateTarget(cfg.Target); err != nil {
			res.Skipped++
			res.Errors = append(res.Errors, fmt.Sprintf("riga %d: %v", idx+1, err))
			continue
		}
		key := strings.ToLower(cfg.Target)
		if existing[key] {
			res.Skipped++
			continue
		}
		if _, err := s.AddMTRTarget(cfg); err != nil {
			res.Skipped++
			res.Errors = append(res.Errors, fmt.Sprintf("riga %d: %v", idx+1, err))
			continue
		}
		existing[key] = true
		res.Imported++
	}
	s.mu.Lock()
	s.log("INFO", "WinMTR", "", "", "IMPORT", "Import target WinMTR: %d importati, %d scartati", res.Imported, res.Skipped)
	s.mu.Unlock()
	if err := s.Save(); err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("salvataggio persistente import WinMTR fallito: %v", err))
	}
	return res
}

func (s *AppState) StartMTRTarget(id string) error {
	s.mu.Lock()
	t, ok := s.mtrTargets[id]
	if !ok {
		s.mu.Unlock()
		return errors.New("target WinMTR non trovato")
	}
	if t.running {
		s.mtrActiveID = id
		s.mu.Unlock()
		return nil
	}
	runningTargets := 0
	for _, other := range s.mtrTargets {
		if other.running {
			runningTargets++
		}
	}
	limit := s.settings.MaxConcurrentMTR
	if limit <= 0 {
		limit = 4
	}
	if runningTargets >= limit {
		s.mu.Unlock()
		return fmt.Errorf("limite target WinMTR simultanei raggiunto (%d)", limit)
	}
	cfg := t.cfg
	if t.retentionTimer != nil {
		t.retentionTimer.Stop()
		t.retentionTimer = nil
	}
	t.stoppedAt = time.Time{}
	ctx, cancel := context.WithCancel(context.Background())
	t.cancel = cancel
	t.running = true
	t.hops = map[int]*hopRuntime{}
	t.events = nil
	t.history = nil
	t.endToEnd = mtrEndToEnd{}
	t.cycleEvidence = mtrCycleEvidence{}
	t.lastConfirmedTTL = 0
	t.status = MTRStatus{Running: true, Target: cfg.Target, StartedAt: time.Now(), Config: MTRConfig{Target: cfg.Target, IntervalMs: cfg.IntervalMs, TimeoutMs: cfg.TimeoutMs, MaxHops: cfg.MaxHops, ResolveDNS: cfg.ResolveDNS, Mode: cfg.Mode, PacketSize: cfg.PacketSize}}
	s.mtrActiveID = id
	s.log("INFO", "WinMTR", id, cfg.Name, "RUNNING", "WinMTR target avviato: %s", cfg.Target)
	s.mu.Unlock()
	go s.mtrTargetLoop(ctx, id)
	return nil
}

func (s *AppState) StopMTRTarget(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.mtrTargets[id]
	if !ok {
		return errors.New("target WinMTR non trovato")
	}
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
	if t.running {
		s.log("INFO", "WinMTR", id, t.cfg.Name, "STOPPED", "WinMTR target fermato: %s", t.cfg.Target)
	}
	t.running = false
	t.status.Running = false
	if t.stoppedAt.IsZero() {
		t.stoppedAt = time.Now()
	}
	s.scheduleMTRRetentionCleanupLocked(id, t.stoppedAt)
	return nil
}

func (s *AppState) scheduleMTRRetentionCleanupLocked(id string, stoppedAt time.Time) {
	t := s.mtrTargets[id]
	if t == nil {
		return
	}
	if t.retentionTimer != nil {
		t.retentionTimer.Stop()
	}
	minutes := s.settings.MTRCompletedRetentionMin
	if minutes <= 0 {
		minutes = 60
	}
	t.retentionTimer = time.AfterFunc(time.Duration(minutes)*time.Minute, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		current := s.mtrTargets[id]
		if current == nil || current.running || !current.stoppedAt.Equal(stoppedAt) {
			return
		}
		current.history = nil
		current.events = trimRetainedMTREvents(current.events)
		current.retentionTimer = nil
	})
}

// trimRetainedMTREvents keeps the 50 most recent events; the list is newest first.
func trimRetainedMTREvents(events []MTREvent) []MTREvent {
	if len(events) <= 50 {
		return events
	}
	return append([]MTREvent(nil), events[:50]...)
}

func (s *AppState) StartAllMTRTargets() int {
	s.mu.RLock()
	ids := make([]string, 0, len(s.mtrTargets))
	for id := range s.mtrTargets {
		ids = append(ids, id)
	}
	s.mu.RUnlock()
	sort.Strings(ids)
	started := 0
	for _, id := range ids {
		if err := s.StartMTRTarget(id); err == nil {
			started++
		}
	}
	return started
}

func (s *AppState) StopAllMTRTargets() int {
	s.mu.RLock()
	ids := make([]string, 0, len(s.mtrTargets))
	for id := range s.mtrTargets {
		ids = append(ids, id)
	}
	s.mu.RUnlock()
	for _, id := range ids {
		_ = s.StopMTRTarget(id)
	}
	return len(ids)
}

func (s *AppState) ResetMTRTarget(id string) error {
	s.mu.Lock()
	t, ok := s.mtrTargets[id]
	if !ok {
		s.mu.Unlock()
		return errors.New("target WinMTR non trovato")
	}
	if t.cancel != nil {
		t.cancel()
	}
	if t.retentionTimer != nil {
		t.retentionTimer.Stop()
		t.retentionTimer = nil
	}
	cfg := t.cfg
	t.cancel = nil
	t.running = false
	t.stoppedAt = time.Time{}
	t.hops = map[int]*hopRuntime{}
	t.events = nil
	t.history = nil
	t.endToEnd = mtrEndToEnd{}
	t.cycleEvidence = mtrCycleEvidence{}
	t.lastConfirmedTTL = 0
	t.status = MTRStatus{Target: cfg.Target, Config: MTRConfig{Target: cfg.Target, IntervalMs: cfg.IntervalMs, TimeoutMs: cfg.TimeoutMs, MaxHops: cfg.MaxHops, ResolveDNS: cfg.ResolveDNS, Mode: cfg.Mode, PacketSize: cfg.PacketSize}}
	s.mu.Unlock()
	return nil
}

func (s *AppState) acquireMTR(ctx context.Context) error {
	s.mu.Lock()
	s.mtrQueuedPings++
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.mtrQueuedPings--; s.mu.Unlock() }()
	timer := time.NewTicker(15 * time.Millisecond)
	defer timer.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.mu.Lock()
		if s.mtrActivePings < effectiveMTRProbeLimit(s.settings) {
			s.mtrActivePings++
			s.mu.Unlock()
			return nil
		}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
}
func (s *AppState) releaseMTR() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mtrActivePings > 0 {
		s.mtrActivePings--
	}
}

func (s *AppState) mtrThrottleDelay() (time.Duration, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.settings.ReliabilityMode {
		return 0, false
	}
	if cap(s.sem) == 0 {
		return 250 * time.Millisecond, true
	}
	if s.queuedPings > 0 || s.activePings >= cap(s.sem) {
		return 350 * time.Millisecond, true
	}
	// Historical counters/maxima must not keep WinMTR throttled forever.
	// Protect latency only while pressure is current or very recent.
	if !s.lastBackpressureAt.IsZero() && time.Since(s.lastBackpressureAt) < 2*time.Second {
		return 300 * time.Millisecond, true
	}
	for _, m := range s.monitors {
		// Only a delay measured on a running monitor during the last cycle.
		if m.running && m.schedulerDelay > 3*time.Second && time.Since(m.lastSentAt) < 30*time.Second {
			return 250 * time.Millisecond, true
		}
	}
	return 0, false
}

func (s *AppState) markMTRTargetThrottled(id string, throttled bool, loadState string, session ...context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.mtrTargets[id]; ok && !sessionCancelled(session) {
		t.status.WinMTRThrottled = throttled
		t.status.WinMTRLoadState = loadState
	}
}

func (s *AppState) mtrTargetLoop(ctx context.Context, id string) {
	defer s.recoverWorker("WinMTR target " + id)
	s.mu.RLock()
	t, ok := s.mtrTargets[id]
	if !ok {
		s.mu.RUnlock()
		return
	}
	cfg := t.cfg
	s.mu.RUnlock()
	ip, _, err := network.ResolveTarget(ctx, cfg.Target, network.IPMode(cfg.Mode))
	if err != nil {
		s.mu.Lock()
		if t, ok := s.mtrTargets[id]; ok && ctx.Err() == nil {
			t.status.Error = err.Error()
			t.stoppedAt = time.Now()
			t.status.Running = false
			t.running = false
			s.log("CRITICAL", "WinMTR", id, t.cfg.Name, "DNS ERROR", "DNS/target error: %s", err.Error())
		}
		s.mu.Unlock()
		return
	}
	traceMode := network.ModeIPv4
	if ip.To4() == nil {
		traceMode = network.ModeIPv6
	}
	targetIP := ip.String()
	s.mu.Lock()
	if t, ok := s.mtrTargets[id]; ok && ctx.Err() == nil {
		t.status.TargetIP = targetIP
		t.status.Config.Mode = string(traceMode)
	}
	s.mu.Unlock()
	for {
		reached := false
		for ttl := 1; ttl <= cfg.MaxHops; ttl++ {
			select {
			case <-ctx.Done():
				return
			default:
			}
			if wait, throttled := s.mtrThrottleDelay(); throttled {
				s.markMTRTargetThrottled(id, true, "scheduler-priority-protection", ctx)
				timer := time.NewTimer(wait)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
			} else {
				s.markMTRTargetThrottled(id, false, "separate-worker-pool", ctx)
			}
			if err := s.acquireMTR(ctx); err != nil {
				return
			}
			res := runProbe(ctx, targetIP, time.Duration(cfg.TimeoutMs)*time.Millisecond, cfg.PacketSize, ttl, traceMode)
			s.releaseMTR()
			s.applyTargetHop(id, ttl, res, cfg.ResolveDNS, ctx)
			if isMTREchoReply(res, targetIP) {
				reached = true
				break
			}
		}
		if !reached {
			res, ok := s.mtrFinalEvidenceProbe(ctx, targetIP, cfg.TimeoutMs, cfg.PacketSize, traceMode)
			if !ok {
				return
			}
			s.mu.Lock()
			if t, ok := s.mtrTargets[id]; ok && ctx.Err() == nil && t.running {
				t.cycleEvidence.observeDirect(res, targetIP)
			}
			s.mu.Unlock()
		}
		s.updateMTRTargetCycle(id, ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(cfg.IntervalMs) * time.Millisecond):
		}
	}
}

func (s *AppState) applyTargetHop(id string, ttl int, res network.PingResult, resolveDNS bool, session ...context.Context) {
	lookupIP := ""
	s.mu.Lock()
	t, ok := s.mtrTargets[id]
	if !ok || sessionCancelled(session) || (!t.running && !t.stoppedAt.IsZero()) {
		s.mu.Unlock()
		return
	}
	h, ok := t.hops[ttl]
	if !ok {
		h = &hopRuntime{Hop: ttl, BestMs: math.MaxInt64, Status: stateUnknown}
		t.hops[ttl] = h
	}
	attemptedICMP := pingResultAttemptedICMP(res) || res.TTLExpired
	t.cycleEvidence.observe(ttl, t.status.ConfirmedFinalHop, res, t.status.TargetIP)
	if attemptedICMP {
		h.Sent++
	}
	h.LastError = res.Error
	ip := mtrResponderIP(res)
	if ip != "" && h.IP != "" && !sameMTRIP(h.IP, ip) {
		h.Hostname = ""
		h.PreviousRTTValid = false
		h.JitterAvailable = false
		h.RouteChanges++
		t.status.RouteChanges++
		t.status.LastRouteChange = time.Now()
		ev := MTREvent{Time: time.Now(), Level: "WARNING", Message: fmt.Sprintf("Route change: hop %d cambiato da %s a %s", ttl, h.IP, ip)}
		t.events = append([]MTREvent{ev}, t.events...)
		if len(t.events) > 200 {
			t.events = t.events[:200]
		}
		s.log("WARNING", "WinMTR", id, t.cfg.Name, "ROUTE", "%s", ev.Message)
	}
	// Do not mix samples from a previous final target with intermediate probes.
	// A timeout alone does not establish a new responder or role.
	echo := isMTREchoReply(res, t.status.TargetIP)
	if h.FinalEcho && !echo && (res.TTLExpired || (ip != "" && !sameMTRIP(ip, t.status.TargetIP))) {
		sent := uint64(0)
		if attemptedICMP {
			sent = 1
		}
		*h = hopRuntime{Hop: ttl, IP: ip, Sent: sent, BestMs: math.MaxInt64, RouteChanges: h.RouteChanges, LastError: res.Error}
	}
	if ip != "" {
		h.IP = ip
	}
	if h.FinalEcho && !echo && attemptedICMP && !res.OK && !res.TTLExpired {
		h.UnconfirmedSent++
	}
	if echo {
		h.UnconfirmedSent = 0
		if t.status.ConfirmedFinalHop != ttl {
			t.status.ConfirmedFinalHop = ttl
		}
		if !h.FinalEcho {
			// Per-TTL statistics describe this role; session target totals are separate.
			*h = hopRuntime{Hop: ttl, IP: ip, Sent: 1, BestMs: math.MaxInt64, RouteChanges: h.RouteChanges, FinalEcho: true}
		}
	} else if t.status.ConfirmedFinalHop == ttl && (res.TTLExpired || (ip != "" && !sameMTRIP(ip, t.status.TargetIP))) {
		t.status.ConfirmedFinalHop = 0
	}
	if resolveDNS && h.IP != "" && h.Hostname == "" {
		lookupIP = h.IP
	}
	if !res.OK && !res.TTLExpired {
		h.PreviousRTTValid = false
		h.JitterAvailable = false
	}
	if res.OK || res.TTLExpired {
		h.Received++
		exactMs := mtrRTTExactMs(res)
		ms := int64(math.Round(exactMs))
		h.LastMs = ms
		h.LastMsExact = exactMs
		if ms < h.BestMs {
			h.BestMs = ms
		}
		if h.Received == 1 || exactMs < h.BestMsExact {
			h.BestMsExact = exactMs
		}
		if ms > h.WorstMs {
			h.WorstMs = ms
		}
		if exactMs > h.WorstMsExact {
			h.WorstMsExact = exactMs
		}
		h.TotalMs += ms
		if exactMs > 0 {
			h.TotalMsExact += exactMs
		}
		h.JitterAvailable = h.PreviousRTTValid
		if h.PreviousRTTValid {
			h.JitterMs = abs64(ms - h.PrevMs)
			h.JitterMsExact = math.Abs(exactMs - h.PrevMsExact)
		}
		h.PreviousRTTValid = true
		h.PrevMs = ms
		h.PrevMsExact = exactMs
		h.observeResponder(ip, exactMs)
		h.Status = "OK"
		if ms > 150 {
			h.Status = stateHighLatency
		}
	} else if attemptedICMP && (res.TimedOut || res.StatusText == "TIMEOUT") {
		h.Status = stateTimeout
	} else if attemptedICMP && strings.Contains(res.StatusText, "UNREACHABLE") {
		h.Status = "UNREACHABLE"
	} else if attemptedICMP {
		h.Status = "LOSS"
	} else {
		h.Status = "ERROR"
	}
	s.mu.Unlock()

	if lookupIP != "" {
		s.resolveMTRHostnameAsync(lookupIP, func(hostname string) {
			s.mu.Lock()
			if sessionCancelled(session) {
				s.mu.Unlock()
				return
			}
			if target, ok := s.mtrTargets[id]; ok {
				if current, ok := target.hops[ttl]; ok && current.IP == lookupIP && current.Hostname == "" {
					current.Hostname = hostname
				}
			}
			s.mu.Unlock()
		})
	}
}

func (s *AppState) updateMTRTargetCycle(id string, session ...context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.mtrTargets[id]
	if !ok {
		return
	}
	if sessionCancelled(session) {
		return
	}
	t.status.Cycle++
	if t.endToEnd.observeDistance(t.cycleEvidence, &t.lastConfirmedTTL) {
		t.status.FinalTTLChanges++
		t.status.LastRouteChange = time.Now()
	}
	t.endToEnd.commit(t.cycleEvidence)
	t.cycleEvidence = mtrCycleEvidence{}
	st := snapshotMTRStatusFromTargetLocked(t)
	t.status.PacketLoss = st.PacketLoss
	t.status.AvgLatencyMs = st.AvgLatencyMs
	t.status.AvgLatencyMsExact = st.AvgLatencyMsExact
	t.status.BestMs = st.BestMs
	t.status.BestMsExact = st.BestMsExact
	t.status.WorstMs = st.WorstMs
	t.status.WorstMsExact = st.WorstMsExact
	t.status.WorstHop = st.WorstHop
	maxJitter := int64(0)
	for _, h := range st.Hops {
		if !h.IsFinalHop {
			continue
		}
		if h.JitterMs > maxJitter {
			maxJitter = h.JitterMs
		}
	}
	maxJitterExact := float64(0)
	for _, h := range st.Hops {
		if !h.IsFinalHop {
			continue
		}
		if h.JitterMsExact > maxJitterExact {
			maxJitterExact = h.JitterMsExact
		}
	}
	if st.EndToEndJitterSamples > 0 {
		maxJitterExact = st.EndToEndAvgJitterMs
		maxJitter = int64(math.Round(maxJitterExact))
	}
	point := MTRPoint{Time: time.Now(), AvgLatencyMs: st.AvgLatencyMs, AvgLatencyMsExact: st.AvgLatencyMsExact, PacketLoss: st.PacketLoss, WorstMs: st.WorstMs, WorstMsExact: st.WorstMsExact, JitterMs: maxJitter, JitterMsExact: maxJitterExact, NoReply: st.FinalHopReceived == 0}
	limit := s.settings.MTRHistoryMemoryLimit
	if limit <= 0 {
		limit = 600
	}
	if len(t.history) < limit {
		t.history = append(t.history, point)
	} else {
		copy(t.history, t.history[1:])
		t.history[len(t.history)-1] = point
	}
}

func snapshotHopsFromLocked(hops map[int]*hopRuntime) []HopSnapshot {
	list := make([]HopSnapshot, 0, len(hops))
	for _, h := range hops {
		best := h.BestMs
		bestExact := h.BestMsExact
		if best == math.MaxInt64 {
			best = 0
		}
		avg := int64(0)
		avgExact := float64(0)
		if h.Received > 0 {
			avg = h.TotalMs / int64(h.Received)
			if h.TotalMsExact > 0 {
				avgExact = h.TotalMsExact / float64(h.Received)
			}
		}
		best, bestExact = mtrSnapshotLatencyMs(best, bestExact)
		worst, worstExact := mtrSnapshotLatencyMs(h.WorstMs, h.WorstMsExact)
		last, lastExact := mtrSnapshotLatencyMs(h.LastMs, h.LastMsExact)
		jitter, jitterExact := mtrSnapshotLatencyMs(h.JitterMs, h.JitterMsExact)
		if avgExact > 0 {
			avg = int64(math.Round(avgExact))
		}
		loss := 0.0
		if h.Sent > 0 {
			loss = rawLossPercent(h.Sent, h.Received)
		}
		list = append(list, HopSnapshot{Hop: h.Hop, Hostname: h.Hostname, IP: h.IP, LossPercent: loss, Sent: h.Sent, Received: h.Received, BestMs: best, AvgMs: avg, WorstMs: worst, LastMs: last, JitterMs: jitter, BestMsExact: bestExact, AvgMsExact: avgExact, WorstMsExact: worstExact, LastMsExact: lastExact, JitterMsExact: jitterExact, JitterAvailable: h.JitterAvailable, Status: h.Status, LastError: h.LastError, RouteChanges: h.RouteChanges, Responders: h.respondersSnapshot()})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Hop < list[j].Hop })
	return list
}

func snapshotMTRStatusFromTargetLocked(t *mtrTargetRuntime) MTRStatus {
	st := t.status
	st.Running = t.running
	if !st.StartedAt.IsZero() {
		end := time.Now()
		if !t.running && !t.stoppedAt.IsZero() {
			end = t.stoppedAt
		}
		st.Duration = end.Sub(st.StartedAt).Round(time.Second).String()
	}
	st.Target = t.cfg.Target
	st.Config = MTRConfig{Target: t.cfg.Target, IntervalMs: t.cfg.IntervalMs, TimeoutMs: t.cfg.TimeoutMs, MaxHops: t.cfg.MaxHops, ResolveDNS: t.cfg.ResolveDNS, Mode: t.cfg.Mode, PacketSize: t.cfg.PacketSize}
	st.Hops = snapshotHopsFromLocked(t.hops)
	st.BestMs = math.MaxInt64
	st.WorstMs = 0
	st.BestMsExact = 0
	st.WorstMsExact = 0
	st.AvgLatencyMsExact = 0
	var sent, recv uint64
	var totalAvg int64
	var totalAvgExact float64
	var avgCount int
	var worstScore float64
	st.RouteChanges = 0
	for _, h := range st.Hops {
		sent += h.Sent
		recv += h.Received
		if h.AvgMs > 0 {
			totalAvg += h.AvgMs
			if h.AvgMsExact > 0 {
				totalAvgExact += h.AvgMsExact
			}
			avgCount++
		}
		if h.BestMs > 0 && h.BestMs < st.BestMs {
			st.BestMs = h.BestMs
		}
		if h.BestMsExact > 0 && (st.BestMsExact == 0 || h.BestMsExact < st.BestMsExact) {
			st.BestMsExact = h.BestMsExact
		}
		if h.WorstMs > st.WorstMs {
			st.WorstMs = h.WorstMs
		}
		if h.WorstMsExact > st.WorstMsExact {
			st.WorstMsExact = h.WorstMsExact
		}
		score := h.LossPercent*2 + float64(h.AvgMs)/10
		if score > worstScore {
			worstScore = score
			st.WorstHop = h.Hop
		}
		st.RouteChanges += h.RouteChanges
	}
	if st.BestMs == math.MaxInt64 {
		st.BestMs = 0
	}
	if sent > 0 {
		st.PacketLoss = rawLossPercent(sent, recv)
	}
	if avgCount > 0 {
		st.AvgLatencyMs = totalAvg / int64(avgCount)
		if totalAvgExact > 0 {
			st.AvgLatencyMsExact = totalAvgExact / float64(avgCount)
		}
	}
	filterCurrentMTRHops(&st, t.hops)
	applyMTRInterpretation(&st, sent, recv)
	st.RouteChanges += st.FinalTTLChanges
	t.endToEnd.apply(&st)
	selectMTRWorstHop(&st)
	return st
}

func (s *AppState) MTRTargetSnapshot(id string, includeHistory bool) MTRTargetSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if t, ok := s.mtrTargets[id]; ok {
		return snapshotMTRTargetLocked(t, includeHistory)
	}
	return MTRTargetSnapshot{}
}

func snapshotMTRTargetLocked(t *mtrTargetRuntime, includeHistory bool) MTRTargetSnapshot {
	snap := MTRTargetSnapshot{MTRTargetConfig: t.cfg, Status: snapshotMTRStatusFromTargetLocked(t), Events: append([]MTREvent(nil), t.events...)}
	if includeHistory {
		snap.History = append([]MTRPoint(nil), t.history...)
	}
	return snap
}

func (s *AppState) MTRTargets(includeHistory bool) []MTRTargetSnapshot {
	s.mu.RLock()
	list := make([]MTRTargetSnapshot, 0, len(s.mtrTargets))
	for _, t := range s.mtrTargets {
		list = append(list, snapshotMTRTargetLocked(t, includeHistory))
	}
	s.mu.RUnlock()
	// Keep WinMTR target ordering deterministic.
	// The previous sort compared only Name; when multiple targets had the
	// same name, Go map iteration could make equal items change order at every
	// refresh, producing a visible card jump/flicker in the UI.
	sort.SliceStable(list, func(i, j int) bool {
		nameI := strings.ToLower(strings.TrimSpace(list[i].Name))
		nameJ := strings.ToLower(strings.TrimSpace(list[j].Name))
		if nameI != nameJ {
			return nameI < nameJ
		}
		targetI := strings.ToLower(strings.TrimSpace(list[i].Target))
		targetJ := strings.ToLower(strings.TrimSpace(list[j].Target))
		if targetI != targetJ {
			return targetI < targetJ
		}
		groupI := strings.ToLower(strings.TrimSpace(list[i].Group))
		groupJ := strings.ToLower(strings.TrimSpace(list[j].Group))
		if groupI != groupJ {
			return groupI < groupJ
		}
		return list[i].ID < list[j].ID
	})
	return list
}

func (s *AppState) MTRTargetOverview(includeHistory bool) MTRTargetOverview {
	list := s.MTRTargets(includeHistory)
	ov := MTRTargetOverview{Total: len(list), Targets: list}
	s.mu.RLock()
	ov.ActiveID = s.mtrActiveID
	s.mu.RUnlock()
	for _, t := range list {
		if t.Status.Running {
			ov.Running++
		}
		if t.Status.PacketLoss > 0 {
			ov.Loss++
		}
		if t.Status.AvgLatencyMs > 150 || t.Status.PacketLoss >= 5 || t.Status.RouteChanges > 0 {
			ov.Warning++
		}
	}
	return ov
}

func (s *AppState) MTRReportForTarget(id, format string) string {
	snap := s.MTRTargetSnapshot(id, false)
	if snap.ID == "" {
		return s.mtrReport(format)
	}
	return mtrReportFromStatus(snap.Status, format)
}

func mtrReportFromStatus(st MTRStatus, format string) string {
	var b strings.Builder
	if format == "md" {
		fmt.Fprintf(&b, "# NOC Atlas WinMTR Report\n\n**Target:** %s  \n**IP:** %s  \n**Durata:** %s  \n**Cicli:** %d  \n**Final hop loss:** %s  \n**End-to-End:** %s  \n**ICMP filtered intermedi:** %d  \n**Confidence:** %s  \n**Hop peggiore:** %d\n\n%s\n\n", st.Target, st.TargetIP, st.Duration, st.Cycle, finalLossText(st), st.EndToEndStatus, st.IntermediateFilteredCount, st.WinMTRConfidence, st.WorstHop, st.Explanation)
		fmt.Fprintf(&b, "| Hop | Hostname | IP | Loss %% | Sent | Recv | Best | Avg | Worst | Last | Jitter | Status | Interpretazione |\n|---:|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|\n")
		for _, h := range st.Hops {
			fmt.Fprintf(&b, "| %d | %s | %s | %s | %d | %d | %s | %s | %s | %s | %s | %s | %s |\n", h.Hop, h.Hostname, h.IP, lossText(h.LossPercent, h.Sent), h.Sent, h.Received, mtrFormatMs(h.BestMs, h.BestMsExact, h.Received > 0), mtrFormatMs(h.AvgMs, h.AvgMsExact, h.Received > 0), mtrFormatMs(h.WorstMs, h.WorstMsExact, h.Received > 0), mtrFormatMs(h.LastMs, h.LastMsExact, h.Received > 0), mtrFormatMs(h.JitterMs, h.JitterMsExact, h.JitterAvailable), h.Status, h.Interpretation)
		}
		return b.String()
	}
	fmt.Fprintf(&b, "NOC Atlas WinMTR Lite Report\nTarget: %s  IP: %s  Duration: %s  Cycles: %d  WorstHop: %d  FinalHopLoss: %s  EndToEnd: %s  Confidence: %s\n%s\n", st.Target, st.TargetIP, st.Duration, st.Cycle, st.WorstHop, finalLossText(st), st.EndToEndStatus, st.WinMTRConfidence, st.Explanation)
	fmt.Fprintf(&b, "Hop | Hostname | IP | Loss%% | Sent | Recv | Best | Avg | Worst | Last | Jitter | Status | Interpretation\n")
	for _, h := range st.Hops {
		fmt.Fprintf(&b, "%3d | %s | %s | %s | %d | %d | %s | %s | %s | %s | %s | %s | %s\n", h.Hop, h.Hostname, h.IP, lossText(h.LossPercent, h.Sent), h.Sent, h.Received, mtrFormatMs(h.BestMs, h.BestMsExact, h.Received > 0), mtrFormatMs(h.AvgMs, h.AvgMsExact, h.Received > 0), mtrFormatMs(h.WorstMs, h.WorstMsExact, h.Received > 0), mtrFormatMs(h.LastMs, h.LastMsExact, h.Received > 0), mtrFormatMs(h.JitterMs, h.JitterMsExact, h.JitterAvailable), h.Status, h.Interpretation)
	}
	return b.String()
}

func (s *AppState) ExportMTRTargetsCSV() ([]byte, string) {
	rows := s.MTRTargets(false)
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"Name", "Target", "IP", "Running", "LossPercent", "AvgMs", "WorstMs", "WorstHop", "RouteChanges", "Group"})
	for _, r := range rows {
		_ = w.Write([]string{csvSafe(r.Name), csvSafe(r.Target), csvSafe(r.Status.TargetIP), fmt.Sprint(r.Status.Running), FormatPercent(r.Status.PacketLoss, 2), mtrFormatMs(r.Status.AvgLatencyMs, r.Status.AvgLatencyMsExact, r.Status.FinalHopReceived > 0), mtrFormatMs(r.Status.WorstMs, r.Status.WorstMsExact, r.Status.FinalHopReceived > 0), fmt.Sprint(r.Status.WorstHop), fmt.Sprint(r.Status.RouteChanges), csvSafe(r.Group)})
	}
	w.Flush()
	return []byte(b.String()), fmt.Sprintf("WinMTR_Targets_%s.csv", time.Now().Format("20060102_150405"))
}

func (s *AppState) SaveMTRTargetSession(id string) (string, error) {
	snap := s.MTRTargetSnapshot(id, true)
	if snap.ID == "" {
		return "", errors.New("target WinMTR non trovato")
	}
	name := fmt.Sprintf("WinMTR_Session_%s_%s.json", safeFileName(snap.Target), time.Now().Format("20060102_150405"))
	path := filepath.Join(s.reportsDir, "sessions", name)
	if err := writeJSONAtomic(path, snap); err != nil {
		return "", err
	}
	return name, nil
}

func safeFileName(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "._-")
	if out == "" {
		out = "target"
	}
	if len(out) > 80 {
		out = out[:80]
	}
	return out
}

func cleanLabel(s string, max int) string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " "))
	return truncateUTF8(s, max)
}

// truncateUTF8 limits the byte length without splitting a character.
func truncateUTF8(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	for limit > 0 && !utf8.RuneStart(s[limit]) {
		limit--
	}
	return s[:limit]
}

func CSVSafe(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " ")
	trim := strings.TrimLeft(s, " \t")
	if trim != "" && strings.ContainsAny(trim[:1], "=+-@") {
		return "'" + s
	}
	return s
}

func csvSafe(s string) string {
	return CSVSafe(s)
}

// CustomHistoryRange is a path-safe period token used consistently by history, reports and PNG jobs.
func CustomHistoryRange(period string) (time.Time, time.Time, bool) {
	parts := strings.Split(period, "-")
	if len(parts) != 3 || parts[0] != "custom" || len(parts[1]) != 10 || len(parts[2]) != 10 {
		return time.Time{}, time.Time{}, false
	}
	a, e1 := strconv.ParseInt(parts[1], 10, 64)
	b, e2 := strconv.ParseInt(parts[2], 10, 64)
	if e1 != nil || e2 != nil || a < 0 || b <= a || b-a > 30*86400 || b > time.Now().Unix()+60 {
		return time.Time{}, time.Time{}, false
	}
	return time.Unix(a, 0), time.Unix(b, 0), true
}
func ValidHistoryPeriod(period string) bool {
	switch period {
	case "live", "5m", "15m", "1h", "3h", "6h", "12h", "24h", "7d", "30d":
		return true
	}
	_, _, ok := CustomHistoryRange(period)
	return ok
}

func periodDuration(period string) time.Duration {
	if a, b, ok := CustomHistoryRange(period); ok {
		return b.Sub(a)
	}
	switch strings.ToLower(period) {
	case "live":
		return time.Hour
	case "5m":
		return 5 * time.Minute
	case "15m":
		return 15 * time.Minute
	case "1h":
		return time.Hour
	case "3h":
		return 3 * time.Hour
	case "12h":
		return 12 * time.Hour
	case "6h":
		return 6 * time.Hour
	case "24h":
		return 24 * time.Hour
	case "7d":
		return 7 * 24 * time.Hour
	case "30d":
		return 30 * 24 * time.Hour
	default:
		return 6 * time.Hour
	}
}

func bucketDuration(period string) time.Duration {
	if a, b, ok := CustomHistoryRange(period); ok {
		d := b.Sub(a)
		if d <= time.Hour {
			return 0
		}
		if d <= 24*time.Hour {
			return time.Minute
		}
		if d <= 7*24*time.Hour {
			return 5 * time.Minute
		}
		return 15 * time.Minute
	}
	switch strings.ToLower(period) {
	case "live", "5m", "15m", "1h":
		return 0
	case "3h", "6h", "12h":
		return time.Minute
	case "24h":
		return time.Minute
	case "7d":
		return 5 * time.Minute
	case "30d":
		return 15 * time.Minute
	default:
		return time.Minute
	}
}

func bucketDurationForAvailableSpan(period string, available time.Duration) time.Duration {
	base := bucketDuration(period)
	p := strings.ToLower(period)
	if available <= 0 || base <= 0 {
		return base
	}
	// v10.0.43: if the user requests 7d/30d but only has a short history,
	// do not pre-aggregate it as if the full long range existed. This keeps
	// 24h/7d/30d visually comparable when available data is still < ~36h.
	if (p == "7d" || p == "30d") && available <= 36*time.Hour {
		return time.Minute
	}
	if p == "30d" && available <= 10*24*time.Hour {
		return 5 * time.Minute
	}
	return base
}

func historyAvailableSpan(path string, memory []HistoryPoint, cutoff time.Time, enough time.Duration) time.Duration {
	var minT, maxT time.Time
	accept := func(t time.Time) {
		if t.IsZero() || t.Before(cutoff) {
			return
		}
		if minT.IsZero() || t.Before(minT) {
			minT = t
		}
		if maxT.IsZero() || t.After(maxT) {
			maxT = t
		}
	}
	for _, point := range memory {
		accept(point.Time)
	}
	// Only the scale selection uses this span. Once past its largest
	// threshold, further reading cannot change that selection.
	if enough <= 0 || minT.IsZero() || maxT.Sub(minT) <= enough {
		_, _ = streamHistoryJSONL(path, cutoff, func(point HistoryPoint) bool {
			accept(point.Time)
			return enough <= 0 || maxT.Sub(minT) <= enough
		})
	}
	if minT.IsZero() || maxT.IsZero() || !maxT.After(minT) {
		return 0
	}
	return maxT.Sub(minT)
}

func streamHistoryJSONL(path string, cutoff time.Time, fn func(HistoryPoint) bool) (time.Time, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return time.Time{}, nil
		}
		return time.Time{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return time.Time{}, err
	}

	// JSONL is append-only and chronological. Read it from the end so a 6h/24h
	// graph or startup tail does not scan every retained day. The callback sees
	// newest-to-oldest records and may stop once it has enough points.
	const blockSize int64 = 256 * 1024
	position := info.Size()
	if position == 0 {
		return time.Time{}, nil
	}
	carry := make([]byte, 0, 4096)
	chunk := make([]byte, blockSize)
	data := make([]byte, 0, blockSize+4096)
	var newest time.Time
	processLine := func(line []byte) (stop bool) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			return false
		}
		var point HistoryPoint
		if json.Unmarshal(line, &point) != nil || point.Time.IsZero() {
			return false
		}
		if newest.IsZero() || point.Time.After(newest) {
			newest = point.Time
		}
		if point.Time.Before(cutoff) {
			return true
		}
		return !fn(point)
	}

	for position > 0 {
		start := position - blockSize
		if start < 0 {
			start = 0
		}
		block := chunk[:position-start]
		if _, err := f.ReadAt(block, start); err != nil && err != io.EOF {
			return newest, err
		}
		data = append(data[:0], block...)
		data = append(data, carry...)
		end := len(data)
		for {
			sep := bytes.LastIndexByte(data[:end], '\n')
			if sep < 0 {
				break
			}
			if processLine(data[sep+1 : end]) {
				return newest, nil
			}
			end = sep
		}
		if start > 0 {
			carry = append(carry[:0], data[:end]...)
		} else if processLine(data[:end]) {
			return newest, nil
		}

		position = start
	}
	return newest, nil
}

func appendRawHistoryBounded(points []HistoryPoint, point HistoryPoint, max int) []HistoryPoint {
	if max <= 0 {
		max = 100000
	}
	return appendBoundedHistory(points, point, max)
}

func addHistoryPointToAggregate(m map[int64]*HistoryBucket, keys *[]int64, p *HistoryPoint, bucket time.Duration) {
	k := p.Time.Truncate(bucket).UnixNano()
	b, ok := m[k]
	if !ok {
		b = &HistoryBucket{}
		b.open(k, p, bucket)
		m[k] = b
		*keys = append(*keys, k)
	}
	b.addPoint(p, bucket)
}

func (b *HistoryBucket) open(key int64, p *HistoryPoint, bucket time.Duration) {
	st := time.Unix(0, key)
	*b = HistoryBucket{Start: st, End: st.Add(bucket), MinLatencyMs: math.MaxInt64, Status: p.Status}
}

func (b *HistoryBucket) addPoint(p *HistoryPoint, bucket time.Duration) {
	b.SampleCount++
	if p.NoSample || p.SchedulerSkip || p.BackpressureSkip || p.ExpiredBeforeSend {
		b.MissingCount++
	}
	if b.FirstSampleAt.IsZero() || p.Time.Before(b.FirstSampleAt) {
		b.FirstSampleAt = p.Time
	}
	if b.LastSampleAt.IsZero() || p.Time.After(b.LastSampleAt) {
		b.LastSampleAt = p.Time
	}
	if p.icmpSent() {
		b.Sent++
	}
	if p.icmpReceived() {
		b.Received++
	}
	if p.Latency >= 0 && p.icmpReceived() {
		b.AvgLatencyMs += p.Latency
		latExact := p.LatencyExactMs
		if latExact <= 0 {
			latExact = float64(p.Latency)
		}
		b.AvgLatencyExactMs += latExact
		if b.LastValidAt.IsZero() || p.Time.After(b.LastValidAt) {
			b.LastValidAt = p.Time
			b.LastValidLatencyExactMs = latExact
		}
		if p.Latency < b.MinLatencyMs {
			b.MinLatencyMs = p.Latency
		}
		if p.Latency > b.MaxLatencyMs {
			b.MaxLatencyMs = p.Latency
		}
		if b.Received == 1 || latExact < b.MinLatencyExactMs {
			b.MinLatencyExactMs = latExact
		}
		if b.MaxLatencyAt.IsZero() || latExact > b.MaxLatencyExactMs || (latExact == b.MaxLatencyExactMs && p.Time.Before(b.MaxLatencyAt)) {
			b.MaxLatencyAt = p.Time
			b.MaxLatencyExactMs = latExact
		}
	}
	if p.Jitter >= 0 && p.icmpReceived() {
		b.JitterSamples++
		b.AvgJitterMs += p.Jitter
		jitExact := p.JitterExactMs
		if jitExact <= 0 {
			jitExact = float64(p.Jitter)
		}
		b.AvgJitterExactMs += jitExact
		if p.Jitter > b.MaxJitterMs {
			b.MaxJitterMs = p.Jitter
		}
		if jitExact > b.MaxJitterExactMs {
			b.MaxJitterExactMs = jitExact
		}
	}
	if p.timedOutAfterSend() || p.Status == stateTimeout {
		b.TimeoutCount++
		if b.FirstTimeoutAt.IsZero() || p.Time.Before(b.FirstTimeoutAt) {
			b.FirstTimeoutAt = p.Time
		}
	}
	if p.timedOutAfterSend() {
		b.TimeoutAfterSend++
	}
	if p.isDNSError() {
		b.DNSErrorCount++
		if b.FirstDNSAt.IsZero() || p.Time.Before(b.FirstDNSAt) {
			b.FirstDNSAt = p.Time
		}
	}
	if p.SchedulerSkip {
		b.SchedulerSkipCount++
	}
	if p.BackpressureSkip {
		b.BackpressureSkip++
	}
	if p.NoSample {
		b.NoSampleCount++
	}
	if p.ExpiredBeforeSend {
		b.ExpiredBeforeSend++
	}
	if p.LateSample {
		b.LateSampleCount++
	}
	if p.Status != stateUP && p.Status != stateHighLatency && p.Status != stateWait {
		b.Status = p.Status
	}
	if p.icmpSent() && !p.icmpReceived() {
		sampleSeconds := int64(p.IntervalSec)
		if sampleSeconds <= 0 {
			sampleSeconds = 1
		}
		// A single failed 30 s sample inside a 15 min bucket is 30 s of
		// measured downtime, not 15 minutes.
		if maxBucket := int64(bucket.Seconds()); maxBucket > 0 && sampleSeconds > maxBucket {
			sampleSeconds = maxBucket
		}
		b.DowntimeSeconds += sampleSeconds
	}
}

func finalizeHistoryAggregate(m map[int64]*HistoryBucket, keys []int64) []HistoryBucket {
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	out := make([]HistoryBucket, 0, len(keys))
	for _, k := range keys {
		b := *m[k]
		b.finalize()
		out = append(out, b)
	}
	return out
}

func (b *HistoryBucket) finalize() {
	if b.Received > 0 {
		b.AvgLatencyExactMs /= float64(b.Received)
		b.AvgLatencyMs = int64(math.Round(b.AvgLatencyExactMs))
	} else {
		b.MinLatencyMs = 0
		b.MinLatencyExactMs = 0
		b.AvgLatencyMs = -1
		b.AvgLatencyExactMs = -1
	}
	if b.Sent > 0 {
		b.LossPercent = rawLossPercent(b.Sent, b.Received)
		b.PacketLossAvailable = true
	} else {
		b.LossPercent = 0
		b.PacketLossAvailable = false
	}
	if b.JitterSamples > 0 {
		b.AvgJitterExactMs /= float64(b.JitterSamples)
		b.AvgJitterMs = int64(math.Round(b.AvgJitterExactMs))
	} else {
		b.AvgJitterMs = -1
		b.AvgJitterExactMs = -1
	}
}

// The overlap key distinguishes late records and records sharing a timestamp.
// This does not deduplicate corrupt duplicates already present in the file.
func historyOverlapKey(point HistoryPoint, cfg MonitorConfig) HistoryPoint {
	point = normalizeHistoryPoint(point, cfg)
	point.Time = point.Time.UTC()
	point.SampleTimestamp = point.SampleTimestamp.UTC()
	point.ScheduledAt = point.ScheduledAt.UTC()
	point.SentAt = point.SentAt.UTC()
	point.ReceivedAt = point.ReceivedAt.UTC()
	point.CompletedAt = point.CompletedAt.UTC()
	return point
}

// historyWindowBounds returns the interval requested by period.
func historyWindowBounds(period string, now time.Time) (from, to time.Time) {
	if a, b, ok := CustomHistoryRange(period); ok {
		return a, b
	}
	return now.Add(-periodDuration(period)), now
}

// residentHistoryLocked answers fixed-bucket periods from RAM when the resident
// tail already reaches beyond the start of the window. New samples are always
// appended to it before they are queued for the disk, so in that case the JSONL
// file cannot contain anything else inside the window.
//
// scratch is reused for the returned rows when large enough.
func (s *AppState) residentHistoryLocked(m *monitorRuntime, period string, scratch []HistoryBucket) ([]HistoryBucket, bool) {
	switch strings.ToLower(period) {
	case "7d", "30d": // adaptive bucket size, needs the available span
		return nil, false
	}
	from, to := historyWindowBounds(period, time.Now())
	hist := m.history
	if len(hist) == 0 || !hist[0].Time.Before(from) {
		return nil, false
	}
	first := sort.Search(len(hist), func(i int) bool { return !hist[i].Time.Before(from) })
	for i := max(first, 1); i < len(hist); i++ {
		if hist[i].Time.Before(hist[i-1].Time) {
			return nil, false // the system clock went back: use the full path
		}
	}
	rows := hist[first:]
	last := sort.Search(len(rows), func(i int) bool { return rows[i].Time.After(to) })
	rows = rows[:last]
	bucket := bucketDuration(period)
	if bucket <= 0 {
		points := make([]HistoryPoint, len(rows))
		for i := range rows {
			points[i] = normalizeHistoryPoint(rows[i], m.cfg)
		}
		return historyPointsToBuckets(points), true
	}
	// Buckets are produced without a map. Records are visited newest first like
	// the JSONL reader: sums and the state shown for a bucket depend on order.
	out := scratch[:0]
	if want := int(to.Sub(from)/bucket) + 2; cap(out) < want {
		out = make([]HistoryBucket, 0, min(want, len(rows)))
	}
	current := int64(math.MinInt64)
	for i := len(rows) - 1; i >= 0; i-- {
		p := &rows[i]
		if p.IntervalSec <= 0 { // the only normalized field used by aggregation
			fixed := normalizeHistoryPoint(*p, m.cfg)
			p = &fixed
		}
		if k := p.Time.Truncate(bucket).UnixNano(); k != current {
			current = k
			out = append(out, HistoryBucket{})
			out[len(out)-1].open(k, p, bucket)
		}
		out[len(out)-1].addPoint(p, bucket)
	}
	slices.Reverse(out)
	for i := range out {
		out[i].finalize()
	}
	return out, true
}

func (s *AppState) LatencyHistory(monitorID, period string) []HistoryBucket {
	return s.latencyHistory(monitorID, period, nil)
}

func (s *AppState) latencyHistory(monitorID, period string, scratch []HistoryBucket) []HistoryBucket {
	s.mu.RLock()
	if m, ok := s.monitors[monitorID]; ok {
		if rows, resident := s.residentHistoryLocked(m, period, scratch); resident {
			s.mu.RUnlock()
			return rows
		}
	}
	s.mu.RUnlock()
	return s.latencyHistoryFromDisk(monitorID, period)
}

func (s *AppState) latencyHistoryFromDisk(monitorID, period string) []HistoryBucket {
	s.mu.RLock()
	m, ok := s.monitors[monitorID]
	if !ok {
		s.mu.RUnlock()
		return nil
	}
	cfg := m.cfg
	memory := append([]HistoryPoint(nil), m.history...)
	streamPath := s.historyStreamFile(monitorID)
	s.mu.RUnlock()

	window := periodDuration(period)
	bucket := bucketDuration(period)
	cutoff := time.Now().Add(-window)
	end := time.Now()
	if a, b, ok := CustomHistoryRange(period); ok {
		cutoff, end = a, b
	}
	// Only 7d and 30d have adaptive backend bucket sizes. No span scan
	// is needed for the fixed-size or raw intervals.
	switch strings.ToLower(period) {
	case "7d":
		bucket = bucketDurationForAvailableSpan(period, historyAvailableSpan(streamPath, memory, cutoff, 36*time.Hour))
	case "30d":
		bucket = bucketDurationForAvailableSpan(period, historyAvailableSpan(streamPath, memory, cutoff, 10*24*time.Hour))
	}
	// Match the exact persisted records against the bounded memory tail. A
	// timestamp watermark alone drops a late, not-yet-persisted sample.
	// Use canonical UTC instants (JSON round trips discard monotonic clocks).
	// Timestamp index into the snapshot; compare complete normalized records.
	// No full-size HistoryPoint keys duplicated in two hash maps.
	heads := make(map[int64]int, len(memory))
	next := make([]int, len(memory))
	matched := make([]bool, len(memory))
	for i := len(memory) - 1; i >= 0; i-- {
		p := memory[i]
		if p.Time.Before(cutoff) || p.Time.After(end) {
			continue
		}
		key := p.Time.UnixNano()
		next[i] = heads[key]
		heads[key] = i + 1
	}
	markDisk := func(point HistoryPoint) {
		index := heads[point.Time.UnixNano()]
		if index == 0 {
			return
		}
		key := historyOverlapKey(point, cfg)
		for index != 0 {
			i := index - 1
			if !matched[i] && historyOverlapKey(memory[i], cfg) == key {
				matched[i] = true
				return
			}
			index = next[i]
		}
	}

	if bucket <= 0 {
		diskReverse := make([]HistoryPoint, 0, minInt(256, len(memory)))
		_, _ = streamHistoryJSONL(streamPath, cutoff, func(point HistoryPoint) bool {
			if point.Time.After(end) {
				return true
			}
			markDisk(point)
			diskReverse = append(diskReverse, normalizeHistoryPoint(point, cfg))
			return len(diskReverse) < 100000
		})
		points := diskReverse
		for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
			points[i], points[j] = points[j], points[i]
		}
		for i, point := range memory {
			if point.Time.Before(cutoff) || point.Time.After(end) || matched[i] {
				continue
			}
			points = append(points, normalizeHistoryPoint(point, cfg))
		}
		sort.Slice(points, func(i, j int) bool { return points[i].Time.Before(points[j].Time) })
		if len(points) > 100000 {
			points = points[len(points)-100000:]
		}
		return historyPointsToBuckets(points)
	}

	buckets := map[int64]*HistoryBucket{}
	keys := make([]int64, 0, int(window/bucket)+2)
	_, _ = streamHistoryJSONL(streamPath, cutoff, func(point HistoryPoint) bool {
		if !point.Time.After(end) {
			markDisk(point)
			point = normalizeHistoryPoint(point, cfg)
			addHistoryPointToAggregate(buckets, &keys, &point, bucket)
		}
		return true
	})
	for i, point := range memory {
		if point.Time.Before(cutoff) || point.Time.After(end) || matched[i] {
			continue
		}
		point = normalizeHistoryPoint(point, cfg)
		addHistoryPointToAggregate(buckets, &keys, &point, bucket)
	}
	return finalizeHistoryAggregate(buckets, keys)
}

func historyPointsToBuckets(points []HistoryPoint) []HistoryBucket {
	out := make([]HistoryBucket, 0, len(points))
	for _, p := range points {
		sent := uint64(0)
		recv := uint64(0)
		if historyPointICMPSent(p) {
			sent = 1
		}
		if historyPointICMPReceived(p) {
			recv = 1
		}
		latExact := p.LatencyExactMs
		if latExact <= 0 && p.Latency >= 0 {
			latExact = float64(p.Latency)
		}
		jitExact := p.JitterExactMs
		if jitExact <= 0 && p.Jitter >= 0 {
			jitExact = float64(p.Jitter)
		}
		b := HistoryBucket{Start: p.Time, End: p.Time, Sent: sent, Received: recv, LossPercent: rawLossPercent(sent, recv), PacketLossAvailable: sent > 0, MinLatencyMs: max0(p.Latency), MinLatencyExactMs: latExact, AvgLatencyMs: p.Latency, AvgLatencyExactMs: latExact, MaxLatencyMs: max0(p.Latency), MaxLatencyExactMs: latExact, AvgJitterMs: p.Jitter, AvgJitterExactMs: jitExact, MaxJitterMs: p.Jitter, MaxJitterExactMs: jitExact, Status: p.Status}
		if recv > 0 && p.Jitter >= 0 {
			b.JitterSamples = 1
		} else {
			b.AvgJitterMs = -1
			b.AvgJitterExactMs = -1
		}
		b.ScheduledAt = p.ScheduledAt
		b.SentAt = p.SentAt
		b.ReceivedAt = p.ReceivedAt
		b.CompletedAt = p.CompletedAt
		b.SampleTimestamp = p.SampleTimestamp
		b.SchedulerDelayMs = p.SchedulerDelayMs
		b.MeasurementConfidence = p.MeasurementConfidence
		b.FirstSampleAt = p.Time
		b.LastSampleAt = p.Time
		b.SampleCount = 1
		if p.NoSample || p.SchedulerSkip || p.BackpressureSkip || p.ExpiredBeforeSend {
			b.MissingCount = 1
		}
		if recv > 0 {
			b.LastValidAt = p.Time
			b.LastValidLatencyExactMs = latExact
			b.MaxLatencyAt = p.Time
		}
		if sent > 0 && recv == 0 {
			b.DowntimeSeconds = int64(p.IntervalSec)
			if b.DowntimeSeconds <= 0 {
				b.DowntimeSeconds = 1
			}
		}
		if historyPointTimeoutAfterSend(p) || p.Status == stateTimeout {
			b.TimeoutCount = 1
			b.FirstTimeoutAt = p.Time
		}
		if historyPointTimeoutAfterSend(p) {
			b.TimeoutAfterSend = 1
		}
		if historyPointDNSError(p) {
			b.DNSErrorCount = 1
			b.FirstDNSAt = p.Time
		}
		if p.SchedulerSkip {
			b.SchedulerSkipCount = 1
		}
		if p.BackpressureSkip {
			b.BackpressureSkip = 1
		}
		if p.NoSample {
			b.NoSampleCount = 1
		}
		if p.ExpiredBeforeSend {
			b.ExpiredBeforeSend = 1
		}
		if p.LateSample {
			b.LateSampleCount = 1
		}
		out = append(out, b)
	}
	return out
}

func aggregateHistory(points []HistoryPoint, bucket time.Duration) []HistoryBucket {
	if len(points) == 0 {
		return nil
	}
	m := map[int64]*HistoryBucket{}
	keys := make([]int64, 0)
	for i := range points {
		addHistoryPointToAggregate(m, &keys, &points[i], bucket)
	}
	return finalizeHistoryAggregate(m, keys)
}

func max0(v int64) int64 {
	if v < 0 {
		return 0
	}
	return v
}

func (s *AppState) MonitorAnalytics(id string) (MonitorAnalytics, bool) {
	snap := s.MonitorSnapshot(id)
	if snap.ID == "" {
		return MonitorAnalytics{}, false
	}
	return MonitorAnalytics{Snapshot: snap, Windows: map[string]HistorySummary{
		"5m": summarizeBuckets(s.LatencyHistory(id, "5m")), "1h": summarizeBuckets(s.LatencyHistory(id, "1h")), "6h": summarizeBuckets(s.LatencyHistory(id, "6h")), "24h": summarizeBuckets(s.LatencyHistory(id, "24h")), "7d": summarizeBuckets(s.LatencyHistory(id, "7d")), "30d": summarizeBuckets(s.LatencyHistory(id, "30d")),
	}}, true
}

// MonitorAnalyticsForPeriod is the stable UI path: it scans the selected
// history window once and reuses those rows for both graph and summary.
func (s *AppState) MonitorAnalyticsForPeriod(id, period string) (MonitorAnalytics, []HistoryBucket, bool) {
	snap := s.monitorSnapshot(id, false) // rows carry the history: do not send it twice
	if snap.ID == "" {
		return MonitorAnalytics{}, nil, false
	}
	period = strings.ToLower(strings.TrimSpace(period))
	if !ValidHistoryPeriod(period) {
		period = "6h"
	}
	rows := s.LatencyHistory(id, period)
	return MonitorAnalytics{Snapshot: snap, Windows: map[string]HistorySummary{period: summarizeBuckets(rows)}}, rows, true
}

func summarizeBuckets(rows []HistoryBucket) HistorySummary {
	var out HistorySummary
	out.MinLatencyMs = math.MaxInt64
	var totalLat, totalJit int64
	var exactLat, exactJit float64
	var latencyWeight, jitterWeight uint64
	for _, b := range rows {
		out.Sent += b.Sent
		out.Received += b.Received
		if b.AvgLatencyMs >= 0 && b.Received > 0 {
			totalLat += b.AvgLatencyMs * int64(b.Received)
			v := b.AvgLatencyExactMs
			if v <= 0 {
				v = float64(b.AvgLatencyMs)
			}
			exactLat += v * float64(b.Received)
			lo, hi := b.MinLatencyExactMs, b.MaxLatencyExactMs
			if lo <= 0 {
				lo = float64(b.MinLatencyMs)
			}
			if hi <= 0 {
				hi = float64(b.MaxLatencyMs)
			}
			if latencyWeight == 0 || lo < out.MinLatencyExactMs {
				out.MinLatencyExactMs = lo
			}
			if hi > out.MaxLatencyExactMs {
				out.MaxLatencyExactMs = hi
			}
			latencyWeight += b.Received
			out.LatencySamples += int(b.Received)
			if b.MinLatencyMs < out.MinLatencyMs {
				out.MinLatencyMs = b.MinLatencyMs
			}
			if b.MaxLatencyMs > out.MaxLatencyMs {
				out.MaxLatencyMs = b.MaxLatencyMs
			}
		}
		if b.Received > 0 && b.AvgJitterMs >= 0 {
			w := b.JitterSamples
			if w == 0 {
				w = b.Received
			} // legacy derived buckets
			totalJit += b.AvgJitterMs * int64(w)
			v := b.AvgJitterExactMs
			if v <= 0 {
				v = float64(b.AvgJitterMs)
			}
			exactJit += v * float64(w)
			if b.MaxJitterExactMs > out.MaxJitterExactMs {
				out.MaxJitterExactMs = b.MaxJitterExactMs
			}
			jitterWeight += w
		}
		if b.MaxJitterMs > out.MaxJitterMs {
			out.MaxJitterMs = b.MaxJitterMs
		}
		out.TimeoutCount += b.TimeoutCount
		out.TimeoutAfterSend += b.TimeoutAfterSend
		out.DNSErrorCount += b.DNSErrorCount
		out.SchedulerSkipCount += b.SchedulerSkipCount
		out.BackpressureSkip += b.BackpressureSkip
		out.NoSampleCount += b.NoSampleCount
		out.ExpiredBeforeSend += b.ExpiredBeforeSend
		out.LateSampleCount += b.LateSampleCount
		out.DowntimeSeconds += b.DowntimeSeconds
	}
	if latencyWeight > 0 {
		out.AvgLatencyExactMs = exactLat / float64(latencyWeight)
		out.AvgLatencyMs = int64(math.Round(out.AvgLatencyExactMs))
	}
	if out.MinLatencyMs == math.MaxInt64 {
		out.MinLatencyMs = 0
	}
	if jitterWeight > 0 {
		out.JitterSamples = jitterWeight
		out.AvgJitterExactMs = exactJit / float64(jitterWeight)
		out.AvgJitterMs = int64(out.AvgJitterExactMs)
	} else {
		out.AvgJitterMs = -1
		out.AvgJitterExactMs = -1
	}
	if out.Sent > 0 {
		out.LossPercent = rawLossPercent(out.Sent, out.Received)
		out.UptimePercent = float64(out.Received) * 100 / float64(out.Sent)
		out.PacketLossAvailable = true
	}
	return out
}

func (s *AppState) MonitorEvents(id string) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []Event{}
	for _, e := range s.events {
		if e.MonitorID == id {
			out = append(out, e)
		}
	}
	return out
}

func (s *AppState) MonitorHealth(id string) map[string]any {
	snap := s.MonitorSnapshot(id)
	return map[string]any{"id": id, "healthScore": snap.HealthScore, "healthStatus": snap.HealthStatus, "healthIssue": snap.HealthIssue, "state": snap.State}
}

func (s *AppState) ExportLatencyHistoryCSV(id, period string) ([]byte, string) {
	rows := s.LatencyHistory(id, period)
	snap := s.MonitorSnapshot(id)
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"Start", "End", "SentICMP", "RecvICMP", "LossPercent", "MinLatencyMs", "AvgLatencyMs", "MaxLatencyMs", "AvgJitterMs", "MaxJitterMs", "Status", "TimeoutCount", "TimeoutAfterSend", "DNSErrorCount", "SchedulerSkip", "BackpressureSkip", "NoSample", "DowntimeSeconds"})
	for _, r := range rows {
		_ = w.Write([]string{r.Start.Format(time.RFC3339), r.End.Format(time.RFC3339), fmt.Sprint(r.Sent), fmt.Sprint(r.Received), FormatPercent(r.LossPercent, 2), mtrFormatMs(r.MinLatencyMs, r.MinLatencyExactMs, r.Received > 0), mtrFormatMs(r.AvgLatencyMs, r.AvgLatencyExactMs, r.Received > 0), mtrFormatMs(r.MaxLatencyMs, r.MaxLatencyExactMs, r.Received > 0), mtrFormatMs(r.AvgJitterMs, r.AvgJitterExactMs, r.JitterSamples > 0), mtrFormatMs(r.MaxJitterMs, r.MaxJitterExactMs, r.JitterSamples > 0), csvSafe(r.Status), fmt.Sprint(r.TimeoutCount), fmt.Sprint(r.TimeoutAfterSend), fmt.Sprint(r.DNSErrorCount), fmt.Sprint(r.SchedulerSkipCount), fmt.Sprint(r.BackpressureSkip), fmt.Sprint(r.NoSampleCount), fmt.Sprint(r.DowntimeSeconds)})
	}
	w.Flush()
	return []byte(b.String()), fmt.Sprintf("LatencyHistory_%s_%s_%s.csv", safeFileName(snap.Host), period, time.Now().Format("20060102_150405"))
}

func rttReportMs(v int64, exact float64, available bool) string {
	if !available {
		return "N/D"
	}
	return mtrFormatMs(v, exact, true) + " ms"
}

func (s *AppState) ExportLatencyReportMD(id, period string) ([]byte, string) {
	a, ok := s.MonitorAnalytics(id)
	if !ok {
		return []byte("Monitor non trovato"), "LatencyReport.md"
	}
	summary := summarizeBuckets(s.LatencyHistory(id, period))
	var b strings.Builder
	fmt.Fprintf(&b, "# Latency report - %s\n\n", a.Snapshot.Name)
	fmt.Fprintf(&b, "- Host: `%s`\n- IP: `%s`\n- Famiglia IP: `%s`\n- Periodo: `%s`\n- Stato: `%s`\n- Health score: **%d/100** (%s)\n\n", a.Snapshot.Host, a.Snapshot.ResolvedIP, a.Snapshot.IPFamily, period, a.Snapshot.State, a.Snapshot.HealthScore, a.Snapshot.HealthStatus)
	fmt.Fprintf(&b, "| Metrica | Valore |\n|---|---:|\n| Latenza min | %s |\n| Latenza media | %s |\n| Latenza max | %s |\n| Jitter medio | %s |\n| Packet loss | %s |\n| Uptime | %s |\n| Timeout | %d |\n| Errori DNS | %d |\n", rttReportMs(summary.MinLatencyMs, summary.MinLatencyExactMs, summary.LatencySamples > 0), rttReportMs(summary.AvgLatencyMs, summary.AvgLatencyExactMs, summary.LatencySamples > 0), rttReportMs(summary.MaxLatencyMs, summary.MaxLatencyExactMs, summary.LatencySamples > 0), rttReportMs(summary.AvgJitterMs, summary.AvgJitterExactMs, summary.JitterSamples > 0), percentCell(summary.LossPercent, summary.Sent), percentCell(summary.UptimePercent, summary.Sent), summary.TimeoutCount, summary.DNSErrorCount)
	return []byte(b.String()), fmt.Sprintf("LatencyReport_%s_%s.md", safeFileName(a.Snapshot.Host), time.Now().Format("20060102_150405"))
}

func (s *AppState) ResolveHost(host, mode string) map[string]any {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	info := network.ResolveInfo(ctx, host, network.IPMode(strings.ToLower(mode)))
	return map[string]any{"host": host, "mode": mode, "info": info}
}

func (s *AppState) IPCapabilities() map[string]any { return network.IPCapabilities() }

func (s *AppState) LatencySummary() map[string]any {
	ov := s.LatencyOverview()
	return map[string]any{
		"total":         ov.Total,
		"online":        ov.Online,
		"offline":       ov.Offline,
		"warning":       ov.Warning,
		"paused":        ov.Paused,
		"avgLatencyMs":  ov.AvgLatencyMs,
		"avgLoss":       ov.AvgLoss,
		"openIncidents": len(s.Incidents("open")),
		"healthScore":   ov.HealthScore,
		"healthStatus":  ov.HealthStatus,
		"updated":       time.Now(),
	}
}

func (s *AppState) LatencyChanges(since string) map[string]any {
	var t time.Time
	if since != "" {
		parsed, err := time.Parse(time.RFC3339Nano, since)
		if err == nil {
			t = parsed
		}
	}
	changed := []MonitorSnapshot{}
	for _, snap := range s.LatencySnapshots(false) {
		if t.IsZero() || snap.LastCheck.After(t) || snap.NextCheck.After(t) {
			changed = append(changed, snap)
		}
	}
	return map[string]any{"ok": true, "since": since, "updated": time.Now().Format(time.RFC3339Nano), "count": len(changed), "monitors": changed}
}

func pacedCycleIntervalForStats(st Settings, activeTargets int) time.Duration {
	cycle := time.Duration(maxInt(1, st.DefaultLatencyIntervalSec)) * time.Second
	if activeTargets >= 250 && cycle < 30*time.Second {
		cycle = 30 * time.Second
	}
	return cycle
}

func (s *AppState) SchedulerDiagnostics() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	uiRefresh := adaptiveUIRefreshMs(s.settings, len(s.monitors))
	activeTargets := 0
	enabledTargets := 0
	pausedTargets := 0
	disabledTargets := 0
	maxDelay := int64(0)
	avgDelayTotal := int64(0)
	avgDelayCount := int64(0)
	inFlightTargets := 0
	for _, m := range s.monitors {
		if m.cfg.Enabled {
			enabledTargets++
		} else {
			disabledTargets++
		}
		if m.running && m.cfg.Enabled {
			activeTargets++
		} else if !m.running && m.cfg.Enabled {
			pausedTargets++
		}
		if m.inFlight {
			inFlightTargets++
		}
		delay := int64(m.schedulerDelay / time.Millisecond)
		if delay > 0 {
			avgDelayTotal += delay
			avgDelayCount++
		}
		if md := int64(m.maxSchedulerDelay / time.Millisecond); md > maxDelay {
			maxDelay = md
		}
	}
	avgDelay := int64(0)
	if avgDelayCount > 0 {
		avgDelay = avgDelayTotal / avgDelayCount
	}
	dnsCacheSize, dnsInflight := network.DNSStats()
	logDepth := 0
	if s.logQueue != nil {
		logDepth = len(s.logQueue)
	}
	return map[string]any{
		"mode":                         "central-paced-scheduler-v9.0.3",
		"centralPaced":                 true,
		"centralPacedSchedulerEnabled": true,
		"activeTargets":                activeTargets,
		"enabledTargets":               enabledTargets,
		"pausedTargets":                pausedTargets,
		"disabledTargets":              disabledTargets,
		"activeWorkers":                s.activePings,
		"activePingWorkers":            s.activePings,
		"queueLength":                  s.queuedPings,
		"currentQueueDepth":            s.queuedPings,
		"maxQueueDepth":                s.schedulerBurstMax,
		"maxConcurrentPings":           cap(s.sem),
		"completedPings":               s.completedPings,
		"samplesPlanned":               s.schedulerSamplesPlanned,
		"samplesSent":                  s.schedulerSamplesSent,
		"samplesReplied":               s.schedulerSamplesReplied,
		"samplesTimeout":               s.schedulerSamplesTimeout,
		"samplesDnsError":              s.schedulerSamplesDNSError,
		"samplesDnsPending":            s.schedulerSamplesDNSPending,
		"samplesSkippedScheduler":      s.schedulerSamplesSkippedScheduler,
		"samplesSkippedBackpressure":   s.schedulerSamplesSkippedBackpressure,
		"samplesExpiredBeforeSend":     s.schedulerSamplesExpired,
		"samplesNoSample":              s.schedulerSamplesNoSample,
		"samplesWaitingFirstSample":    s.schedulerSamplesWaitingFirstSample,
		"samplesAlreadyInFlight":       s.schedulerSamplesAlreadyInFlight,
		"delayedChecks":                s.delayedChecks,
		"skippedBackpressure":          s.skippedPings,
		"burstMax":                     s.schedulerBurstMax,
		"burstTarget":                  schedulerBurstTarget(s.settings, len(s.monitors)),
		"intervalMs":                   int64(pacedCycleIntervalForStats(s.settings, activeTargets) / time.Millisecond),
		"expectedSpacingMs":            int64(s.schedulerExpectedSpacing / time.Millisecond),
		"effectiveSpacingMs":           int64(s.schedulerEffectiveSpacing / time.Millisecond),
		"schedulerSpacingMs":           int64(s.schedulerSpacing / time.Millisecond),
		"avgSchedulerDelayMs":          avgDelay,
		"maxSchedulerDelayMs":          maxDelay,
		"currentCycleTargetCount":      s.schedulerCurrentCycleTargetCount,
		"plannedTargetsThisCycle":      s.schedulerPlannedThisCycle,
		"completedTargetsThisCycle":    s.schedulerCompletedThisCycle,
		"perTargetInFlight":            inFlightTargets,
		"cycleDurationMs":              int64(s.schedulerCycleDuration / time.Millisecond),
		"cycleOverrunCount":            s.schedulerCycleOverrun,
		"cycles":                       s.schedulerCycles,
		"running":                      s.running,
		"schedulerRunning":             s.latencySchedulerRunning,
		"schedulerGeneration":          s.schedulerGeneration,
		"continuityRepairs":            s.schedulerWatchdogRepairs,
		"lastContinuityRepair":         s.schedulerWatchdogLastRepair,
		"monitorCount":                 len(s.monitors),
		"adaptiveUIRefreshMs":          uiRefresh,
		"schedulerProfile":             s.settings.PerformanceProfile,
		"profile":                      s.settings.PerformanceProfile,
		"dnsCacheSize":                 dnsCacheSize,
		"dnsQueueDepth":                dnsInflight,
		"logQueueDepth":                logDepth,
		"logDropped":                   s.logDropped,
		"importBatchActive":            s.importBatchActive,
		"warmupActive":                 s.warmupActive,
		"lastReplanReason":             s.lastReplanReason,
		"lastReplanAt":                 s.lastReplanAt,
	}
}

func (s *AppState) EngineStats() map[string]any {
	d := s.SchedulerDiagnostics()
	s.mu.RLock()
	settings := s.settings
	mtrRunning := 0
	for _, t := range s.mtrTargets {
		if t.running {
			mtrRunning++
		}
	}
	out := map[string]any{
		"ok":                      true,
		"version":                 Version,
		"engine":                  network.EngineName(),
		"scheduler":               d,
		"packetLossRawDefinition": "solo ICMP realmente inviati e senza risposta entro timeout",
		"dnsSeparatedFromLoss":    true,
		"skipSeparatedFromLoss":   true,
		"winMtrProtected":         effectiveMTRProbeLimit(settings) <= 1,
		"autoTraceEnabled":        settings.EnableAutoTrace,
		"mtrRunningTargets":       mtrRunning,
		"maxConcurrentMtr":        settings.MaxConcurrentMTR,
		"effectiveMtrProbeLimit":  effectiveMTRProbeLimit(settings),
		"updated":                 time.Now(),
	}
	s.mu.RUnlock()
	return out
}

func targetScaleClass(count int) string {
	switch {
	case count >= 500:
		return "500+"
	case count >= 300:
		return "300+"
	case count >= 200:
		return "200+"
	case count >= 100:
		return "100+"
	default:
		return "standard"
	}
}

func (s *AppState) PerformanceDiagnostics() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	monitorCount := len(s.monitors)
	mtrRunning := 0
	for _, t := range s.mtrTargets {
		if t.running {
			mtrRunning++
		}
	}
	return map[string]any{
		"version":                Version,
		"monitorCount":           monitorCount,
		"targetClass":            targetScaleClass(monitorCount),
		"schedulerMode":          "central-paced-scheduler-v9.0.3",
		"centralPaced":           true,
		"schedulerSpacingMs":     int64(s.schedulerSpacing / time.Millisecond),
		"cycleDurationMs":        int64(s.schedulerCycleDuration / time.Millisecond),
		"cycleOverrunCount":      s.schedulerCycleOverrun,
		"samplesPlanned":         s.schedulerSamplesPlanned,
		"samplesSent":            s.schedulerSamplesSent,
		"maxConcurrentPings":     cap(s.sem),
		"activePings":            s.activePings,
		"queuedPings":            s.queuedPings,
		"completedPings":         s.completedPings,
		"delayedChecks":          s.delayedChecks,
		"skippedBackpressure":    s.skippedPings,
		"burstMax":               s.schedulerBurstMax,
		"burstTarget":            schedulerBurstTarget(s.settings, monitorCount),
		"uiRefreshMs":            adaptiveUIRefreshMs(s.settings, monitorCount),
		"graphPoints":            s.settings.GraphPoints,
		"historyLimit":           s.settings.HistoryLimit,
		"mtrTargets":             len(s.mtrTargets),
		"mtrRunningTargets":      mtrRunning,
		"maxConcurrentMtr":       s.settings.MaxConcurrentMTR,
		"effectiveMtrProbeLimit": effectiveMTRProbeLimit(s.settings),
		"performanceProfile":     s.settings.PerformanceProfile,
		"optimizationGuarantee":  "visual layout and approved functions preserved; scheduler/rendering optimized internally",
	}
}

func (s *AppState) HealthSnapshot() map[string]any {
	s.mu.RLock()
	activeMTR := 0
	for _, t := range s.mtrTargets {
		if t.running {
			activeMTR++
		}
	}
	out := map[string]any{
		"ok":               true,
		"version":          Version,
		"uptimeSec":        int64(time.Since(s.startedAt).Seconds()),
		"serverTime":       time.Now().UTC().Format(time.RFC3339),
		"activeLatency":    s.running,
		"activeMtrTargets": activeMTR,
		"monitorCount":     len(s.monitors),
		"errorCount":       s.errorCount,
	}
	s.mu.RUnlock()
	return out
}

func (s *AppState) Diagnostics(port string, url string, tokenValid bool, tokenFingerprint string) map[string]any {
	s.mu.RLock()
	activeMon := 0
	for _, m := range s.monitors {
		if m.running {
			activeMon++
		}
	}
	activeMTR := 0
	for _, t := range s.mtrTargets {
		if t.running {
			activeMTR++
		}
	}
	paths := PathsInfo{DataDir: s.dataDir, ExportDir: s.exportDir, ReportsDir: s.reportsDir, BackupDir: s.backupDir, LogDir: s.logDir}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	scheduler := map[string]any{"activeWorkers": s.activePings, "queueLength": s.queuedPings, "maxConcurrentPings": cap(s.sem), "completedPings": s.completedPings, "delayedChecks": s.delayedChecks, "skippedBackpressure": s.skippedPings, "burstMax": s.schedulerBurstMax, "burstTarget": schedulerBurstTarget(s.settings, len(s.monitors)), "lastHistoryFlush": s.lastHistoryFlush, "lastHistorySave": s.lastHistorySave}
	out := map[string]any{
		"version":            Version,
		"uptimeSec":          int64(time.Since(s.startedAt).Seconds()),
		"port":               port,
		"url":                url,
		"paths":              paths,
		"monitorCount":       len(s.monitors),
		"activeMonitors":     activeMon,
		"mtrTargetCount":     len(s.mtrTargets),
		"activeMtrTargets":   activeMTR,
		"lastApiActivity":    s.lastAPIAt,
		"errorCount":         s.errorCount,
		"lastError":          s.lastError,
		"performanceProfile": s.settings.PerformanceProfile,
		"language":           s.settings.Language,
		"tokenValid":         tokenValid,
		"security":           map[string]any{"bind": s.settings.DashboardBindIP, "accessMode": s.settings.DashboardAccessMode, "remoteAccess": s.settings.DashboardAccessMode, "requireAuth": s.settings.DashboardRequireAuth, "adminPasswordSet": s.settings.DashboardAdminPasswordHash != "", "tokenFingerprint": tokenFingerprint, "logRotation": "5MB x5", "safeMode": "available"},
		"backendStatus":      "online",
		"scheduler":          scheduler,
		"goroutineCount":     runtime.NumGoroutine(),
		"memoryAllocBytes":   mem.Alloc,
		"memorySysBytes":     mem.Sys,
	}
	s.mu.RUnlock()
	return out
}

// V1.5.3 clean-ui/progressive-detail helpers: lightweight snapshots for dashboard/detail views.
func (s *AppState) WorstDestinations(period string, limit int) []map[string]any {
	if limit <= 0 || limit > 50 {
		limit = 5
	}
	if strings.TrimSpace(period) == "" {
		period = "6h"
	}
	snaps := s.LatencySnapshots(false)
	out := make([]map[string]any, 0, len(snaps))
	var rows []HistoryBucket // summarized and discarded: one buffer for all monitors
	for _, m := range snaps {
		rows = s.latencyHistory(m.ID, period, rows)
		summary := summarizeBuckets(rows)
		health := m.HealthScore
		if summary.LatencySamples > 0 {
			penalty := int(summary.LossPercent*2) + int(summary.AvgJitterMs/15)
			if summary.AvgLatencyMs > 150 {
				penalty += 18
			} else if summary.AvgLatencyMs > 80 {
				penalty += 8
			}
			if summary.DowntimeSeconds > 0 {
				penalty += 20
			}
			health = 100 - penalty
			if health < 0 {
				health = 0
			}
			if health > 100 {
				health = 100
			}
		}
		issue := m.HealthIssue
		if summary.DowntimeSeconds > 0 {
			issue = "downtime rilevato"
		} else if summary.LossPercent >= 5 {
			issue = "packet loss alto"
		} else if summary.AvgJitterMs >= 30 {
			issue = "jitter alto"
		} else if summary.AvgLatencyMs >= int64(m.HighLatencyMs) && m.HighLatencyMs > 0 {
			issue = "latenza alta"
		}
		out = append(out, map[string]any{"id": m.ID, "name": m.Name, "host": m.Host, "group": m.Group, "healthScore": health, "reason": issue, "avgLatencyMs": summary.AvgLatencyMs, "packetLoss": summary.LossPercent, "lossAvailable": summary.Sent > 0, "latencyAvailable": summary.LatencySamples > 0, "jitterMs": summary.AvgJitterMs, "downtimeSeconds": summary.DowntimeSeconds})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["healthScore"].(int) < out[j]["healthScore"].(int) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (s *AppState) RecentIncidents(limit int) []Incident {
	if limit <= 0 || limit > 100 {
		limit = 5
	}
	return recentIncidents(s.Incidents("all"), limit)
}

func recentIncidents(inc []Incident, limit int) []Incident {
	sort.Slice(inc, func(i, j int) bool { return inc[i].StartedAt.After(inc[j].StartedAt) })
	if len(inc) > limit {
		inc = inc[:limit]
	}
	return inc
}

func (s *AppState) MonitorOverview(id string) (map[string]any, bool) {
	snap := s.MonitorSnapshot(id)
	if snap.ID == "" {
		return nil, false
	}
	up24, _ := s.MonitorUptime(id, "24h")
	return map[string]any{"snapshot": snap, "uptime24h": up24, "lastError": snap.LastError, "summary": map[string]any{"status": snap.State, "healthScore": snap.HealthScore, "healthStatus": snap.HealthStatus, "latencyMs": snap.LastLatencyMs, "uptime24h": up24.UptimePercent, "loss24h": snap.Loss24Hour, "jitterMs": snap.AvgJitterMs, "lastCheck": snap.LastCheck, "nextCheck": snap.NextCheck, "intervalSec": snap.EffectiveIntervalSec, "group": snap.Group, "tags": snap.Tags}}, true
}

func (s *AppState) MonitorDetails(id string) (map[string]any, bool) {
	snap := s.MonitorSnapshot(id)
	if snap.ID == "" {
		return nil, false
	}
	analytics, _ := s.MonitorAnalytics(id)
	u24, _ := s.MonitorUptime(id, "24h")
	u7, _ := s.MonitorUptime(id, "7d")
	u30, _ := s.MonitorUptime(id, "30d")
	return map[string]any{"snapshot": snap, "analytics": analytics, "uptime": map[string]any{"24h": u24, "7d": u7, "30d": u30}, "incidents": s.IncidentsByMonitor(id), "events": s.MonitorEvents(id)}, true
}

func (s *AppState) MonitorTimeline(id, period string) (map[string]any, bool) {
	snap := s.MonitorSnapshot(id)
	if snap.ID == "" {
		return nil, false
	}
	if period == "" {
		period = "24h"
	}
	rows := s.LatencyHistory(id, period)
	return map[string]any{"monitorId": id, "period": period, "timeline": timelineFromHistory(rows, 60), "buckets": rows, "summary": summarizeBuckets(rows)}, true
}

func (s *AppState) MonitorLastError(id string) (map[string]any, bool) {
	snap := s.MonitorSnapshot(id)
	if snap.ID == "" {
		return nil, false
	}
	when := snap.LastCheck
	msg := snap.LastError
	if msg == "" {
		msg = "nessun errore recente"
	}
	return map[string]any{"monitorId": id, "lastError": msg, "time": when}, true
}

func (s *AppState) IncidentsByMonitor(id string) []Incident {
	all := s.Incidents("all")
	out := make([]Incident, 0, len(all))
	for _, inc := range all {
		if inc.MonitorID == id {
			out = append(out, inc)
		}
	}
	return out
}

// DashboardAccessInfo returns a sanitized view of the local/LAN dashboard settings.
func (s *AppState) DashboardAccessInfo(port string, localURL string, lanURL string, httpsPort string, httpsLocalURL string, httpsLANURL string) map[string]any {
	s.mu.RLock()
	st := s.settings
	s.mu.RUnlock()
	// HTTPS is the only supported transport. localURL/lanURL are kept in the
	// signature for compatibility with older callers, but the public status is
	// always derived from the native HTTPS listener.
	if strings.TrimSpace(httpsLocalURL) == "" {
		httpsLocalURL = localURL
	}
	if strings.TrimSpace(httpsLANURL) == "" {
		httpsLANURL = lanURL
	}
	if strings.TrimSpace(httpsPort) == "" {
		httpsPort = port
	}
	return map[string]any{
		"mode":                    st.DashboardAccessMode,
		"transportMode":           "https",
		"bindIp":                  st.DashboardBindIP,
		"port":                    httpsPort,
		"localUrl":                httpsLocalURL,
		"lanUrl":                  httpsLANURL,
		"primaryLocalUrl":         httpsLocalURL,
		"primaryLanUrl":           httpsLANURL,
		"httpExternalEnabled":     false,
		"httpLoopbackServiceOnly": false,
		"httpsEnabled":            true,
		"httpsPort":               httpsPort,
		"httpsLocalUrl":           httpsLocalURL,
		"httpsLanUrl":             httpsLANURL,
		"tlsCertificateMode":      map[bool]string{true: "custom", false: "automatic-local"}[st.DashboardTLSCertFile != "" && st.DashboardTLSKeyFile != ""],
		"requireAuth":             st.DashboardRequireAuth,
		"adminPasswordSet":        st.DashboardAdminPasswordHash != "",
		"readOnlyPasswordSet":     st.DashboardReadOnlyPasswordHash != "",
		"sessionTimeoutMin":       st.DashboardSessionTimeoutMin,
		"enableAutoTrace":         st.EnableAutoTrace,
		"maxConcurrentAutoTrace":  st.MaxConcurrentAutoTrace,
		"tailscaleServeHint":      "Tailscale: usare l'HTTPS nativo di NOC Atlas tramite IP Tailscale o MagicDNS sulla porta HTTPS configurata. Nessun backend HTTP e attivo.",
		"remoteHint":              "Usare LAN privata, VPN, Tailscale, WireGuard o ZeroTier. Nessuna esposizione Internet automatica.",
	}
}

func (s *AppState) DashboardPasswordConfigured() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.DashboardAdminPasswordHash != ""
}

func (s *AppState) CheckDashboardPassword(role, password string) bool {
	ok, _ := s.CheckDashboardPasswordAndMigrate(role, password)
	return ok
}

func (s *AppState) CheckDashboardPasswordAndMigrate(role, password string) (bool, bool) {
	s.mu.RLock()
	st := s.settings
	s.mu.RUnlock()
	role = strings.ToLower(strings.TrimSpace(role))
	useReadOnly := role == "readonly" || role == "read-only" || role == "read_only"
	field := "admin"
	salt := st.DashboardAdminPasswordSalt
	hash := st.DashboardAdminPasswordHash
	if useReadOnly && st.DashboardReadOnlyPasswordHash != "" {
		field = "readonly"
		salt = st.DashboardReadOnlyPasswordSalt
		hash = st.DashboardReadOnlyPasswordHash
	}
	ok, legacy := dashboardPasswordOKWithLegacy(password, salt, hash)
	if !ok {
		return false, false
	}
	if legacy {
		newSalt, newHash := hashDashboardPassword(password)
		if newSalt == "" || newHash == "" {
			// Authentication remains valid with the existing legacy hash; never
			// replace it with weak or empty material if crypto/rand is unavailable.
			return true, false
		}
		s.mu.Lock()
		if field == "readonly" {
			s.settings.DashboardReadOnlyPasswordSalt = newSalt
			s.settings.DashboardReadOnlyPasswordHash = newHash
		} else {
			s.settings.DashboardAdminPasswordSalt = newSalt
			s.settings.DashboardAdminPasswordHash = newHash
		}
		s.mu.Unlock()
		if err := s.Save(); err != nil {
			s.mu.Lock()
			s.log("ERROR", "Auth", "", "", "SAVE", "migrazione password valida ma non persistita: %v", err)
			s.mu.Unlock()
			return true, false
		}
		return true, true
	}
	return true, false
}

func (s *AppState) SanitizedSettings() Settings {
	st := s.Settings()
	st.DashboardAdminPassword = ""
	st.DashboardReadOnlyPassword = ""
	st.DashboardAdminPasswordHash = ""
	st.DashboardAdminPasswordSalt = ""
	st.DashboardReadOnlyPasswordHash = ""
	st.DashboardReadOnlyPasswordSalt = ""
	return st
}

func (s *AppState) CreateBackup(kind string) string {
	// Serialize against configuration Save so the ZIP cannot mix two commits.
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	kind = strings.NewReplacer("/", "_", "\\", "_", ":", "_", " ", "_").Replace(strings.TrimSpace(kind))
	if kind == "" {
		kind = "manual"
	}
	if err := s.ensureDirs(); err != nil {
		return ""
	}
	// A unique private temp file avoids collisions between same-second requests.
	out, err := os.CreateTemp(s.backupDir, ".noc-backup-*.tmp")
	if err != nil {
		return ""
	}
	tmp := out.Name()
	committed := false
	defer func() {
		_ = out.Close()
		if !committed {
			_ = os.Remove(tmp)
		}
	}()
	zw := zip.NewWriter(out)
	for _, file := range []string{"settings.json", "monitors.json", "mtr_targets.json", "events.json"} {
		b, err := os.ReadFile(filepath.Join(s.dataDir, file))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			_ = zw.Close()
			return ""
		}
		w, err := zw.Create(file)
		if err != nil {
			_ = zw.Close()
			return ""
		}
		if _, err = w.Write(b); err != nil {
			_ = zw.Close()
			return ""
		}
	}
	manifest, err := json.MarshalIndent(map[string]any{"createdAt": time.Now().Format(time.RFC3339), "kind": kind, "version": Version}, "", "  ")
	if err != nil {
		_ = zw.Close()
		return ""
	}
	w, err := zw.Create("manifest.json")
	if err != nil {
		_ = zw.Close()
		return ""
	}
	if _, err = w.Write(manifest); err != nil {
		_ = zw.Close()
		return ""
	}
	if err = zw.Close(); err != nil {
		return ""
	}
	if err = out.Sync(); err != nil {
		return ""
	}
	if err = out.Close(); err != nil {
		return ""
	}
	unique := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(tmp), ".noc-backup-"), ".tmp")
	path := filepath.Join(s.backupDir, fmt.Sprintf("NOC_Backup_%s_%s_%s.zip", kind, time.Now().Format("20060102_150405"), unique))
	if err = os.Rename(tmp, path); err != nil {
		return ""
	}
	committed = true
	return path
}
