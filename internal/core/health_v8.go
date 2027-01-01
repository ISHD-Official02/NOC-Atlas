package core

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

type memoryHealthSample struct {
	Time    time.Time
	Private uint64
	Heap    uint64
}

type storageHealthSnapshot struct {
	HistoryBytes int64
	LogBytes     int64
	ReportBytes  int64
	FreeBytes    uint64
	CachedAt     time.Time
}

// storageHealth returns cached directory metrics. Traversing a multi-day
// history tree on every dashboard refresh would create avoidable disk I/O and
// allocations, so production health refreshes the storage view at most once
// per minute.
func (s *AppState) storageHealth(dataDir, historyDir, logDir, reportsDir string, now time.Time) storageHealthSnapshot {
	s.healthStorageMu.Lock()
	defer s.healthStorageMu.Unlock()
	if !s.healthStorageCachedAt.IsZero() && now.Sub(s.healthStorageCachedAt) < time.Minute {
		return storageHealthSnapshot{
			HistoryBytes: s.healthHistoryBytes,
			LogBytes:     s.healthLogBytes,
			ReportBytes:  s.healthReportBytes,
			FreeBytes:    s.healthFreeDiskBytes,
			CachedAt:     s.healthStorageCachedAt,
		}
	}
	s.healthHistoryBytes = directorySize(historyDir)
	s.healthLogBytes = directorySize(logDir)
	s.healthReportBytes = directorySize(reportsDir)
	s.healthFreeDiskBytes = freeDiskBytes(dataDir)
	s.healthStorageCachedAt = now
	return storageHealthSnapshot{
		HistoryBytes: s.healthHistoryBytes,
		LogBytes:     s.healthLogBytes,
		ReportBytes:  s.healthReportBytes,
		FreeBytes:    s.healthFreeDiskBytes,
		CachedAt:     s.healthStorageCachedAt,
	}
}

func directorySize(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		if info, infoErr := entry.Info(); infoErr == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func freeDiskBytes(path string) uint64 {
	free := platformFreeDiskBytes(path)
	// Some container/virtual filesystems report sentinel-scale capacities. Do
	// not present those values as real disk capacity in diagnostics.
	if free > 1<<60 {
		return 0
	}
	return free
}

// ApplicationHealth returns bounded runtime counters only. It never exposes
// passwords, tokens, raw configuration files or profiling endpoints.
func (s *AppState) ApplicationHealth() map[string]any {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	processPrivate, processWorkingSet := processMemoryBytes()
	now := time.Now()

	s.mu.Lock()
	monitorCount := len(s.monitors)
	activeMonitors := 0
	pausedMonitors := 0
	residentSamples := 0
	pendingSamples := 0
	mtrActive := 0
	mtrResident := 0
	mtrEvents := len(s.mtrEvents)
	for _, monitor := range s.monitors {
		residentSamples += len(monitor.history)
		if monitor.running {
			activeMonitors++
		} else {
			pausedMonitors++
		}
	}
	for _, rows := range s.pendingHistory {
		pendingSamples += len(rows)
	}
	for _, target := range s.mtrTargets {
		mtrResident += len(target.history)
		mtrEvents += len(target.events)
		if target.running {
			mtrActive++
		}
	}
	if len(s.memorySamples) == 0 || now.Sub(s.memorySamples[len(s.memorySamples)-1].Time) >= time.Minute {
		s.memorySamples = append(s.memorySamples, memoryHealthSample{Time: now, Private: processPrivate, Heap: mem.HeapInuse})
		if len(s.memorySamples) > 60 {
			copy(s.memorySamples, s.memorySamples[len(s.memorySamples)-60:])
			s.memorySamples = s.memorySamples[:60]
		}
	}
	growthPerHour := int64(0)
	if len(s.memorySamples) >= 2 {
		first := s.memorySamples[0]
		last := s.memorySamples[len(s.memorySamples)-1]
		seconds := last.Time.Sub(first.Time).Seconds()
		if seconds >= 60 {
			growthPerHour = int64(float64(int64(last.Private)-int64(first.Private)) * 3600 / seconds)
		}
	}
	flushRunning := s.historyFlushRunning
	persisted := s.historyPersisted
	compacted := s.historyCompacted
	dropped := s.historyDropped
	migrated := s.historyMigrated
	lastSave := s.lastHistorySave
	lastCompaction := s.lastHistoryCompaction
	uptime := now.Sub(s.startedAt)
	settings := s.settings
	activeWorkers := s.activePings
	queuedWorkers := s.queuedPings
	completed := s.completedPings
	delayed := s.delayedChecks
	skipped := s.skippedPings
	burstMax := s.schedulerBurstMax
	burstTarget := schedulerBurstTarget(s.settings, monitorCount)
	performanceProfile := s.settings.PerformanceProfile
	uiRefreshMs := adaptiveUIRefreshMs(s.settings, monitorCount)
	targetClass := targetScaleClass(monitorCount)
	errorCount := s.errorCount
	lastError := s.lastError
	dataDir := s.dataDir
	historyDir := s.historyDir()
	logDir := s.logDir
	reportsDir := s.reportsDir
	s.mu.Unlock()

	memoryState := "Stabile"
	warnings := make([]string, 0, 4)
	if uptime < 10*time.Minute {
		memoryState = "Riscaldamento"
	}
	if growthPerHour > 256*1024*1024 && uptime >= 15*time.Minute {
		memoryState = "Crescita da verificare"
		warnings = append(warnings, "La memoria privata mostra una crescita superiore a 256 MB/ora nel campione disponibile.")
	}
	if dropped > 0 {
		warnings = append(warnings, "Campioni storico scartati dalla coda RAM durante un errore o rallentamento prolungato del disco: verificare storage e log.")
	}
	if pendingSamples > maxInt(5000, monitorCount*100) || processPrivate > 4*1024*1024*1024 {
		memoryState = "Pressione memoria"
		warnings = append(warnings, "Coda storico o memoria privata sopra la soglia operativa consigliata.")
	}
	if pendingSamples > maxInt(20000, monitorCount*500) || processPrivate > 8*1024*1024*1024 {
		memoryState = "Critico"
		warnings = append(warnings, "Richiesto controllo immediato di disco, writer storico e client LAN.")
	}

	storage := s.storageHealth(dataDir, historyDir, logDir, reportsDir, now)
	historySize := storage.HistoryBytes
	logSize := storage.LogBytes
	reportsSize := storage.ReportBytes
	free := storage.FreeBytes
	storageState := "OK"
	if free > 0 && free < 2*1024*1024*1024 {
		storageState = "LOW_SPACE"
		warnings = append(warnings, "Spazio disco libero inferiore a 2 GB.")
	}
	if _, err := os.Stat(dataDir); err != nil {
		storageState = "ERROR"
		warnings = append(warnings, "Cartella dati non disponibile.")
	}
	snaps := s.LatencySnapshots(false)
	operationCoverage := s.targetCoverage(snaps)
	operationHealth := s.operationHealth(snaps)
	schedulerAudit := s.schedulerAudit(operationCoverage)

	return map[string]any{
		"ok":                         storageState != "ERROR",
		"version":                    Version,
		"uptimeSec":                  int64(uptime.Seconds()),
		"processPrivateBytes":        processPrivate,
		"processWorkingSetBytes":     processWorkingSet,
		"heapAllocBytes":             mem.HeapAlloc,
		"heapInuseBytes":             mem.HeapInuse,
		"heapSysBytes":               mem.HeapSys,
		"heapIdleBytes":              mem.HeapIdle,
		"stackInuseBytes":            mem.StackInuse,
		"gcCycles":                   mem.NumGC,
		"goroutines":                 runtime.NumGoroutine(),
		"memoryGrowthBytesPerHour":   growthPerHour,
		"memoryState":                memoryState,
		"monitorCount":               monitorCount,
		"activeMonitors":             activeMonitors,
		"pausedMonitors":             pausedMonitors,
		"residentHistoryPoints":      residentSamples,
		"pendingHistoryPoints":       pendingSamples,
		"persistedHistoryThisRun":    persisted,
		"compactedHistoryThisRun":    compacted,
		"droppedHistoryThisRun":      dropped,
		"legacyHistoryMigratedFiles": migrated,
		"historyFlushRunning":        flushRunning,
		"lastHistorySave":            lastSave,
		"lastHistoryCompaction":      lastCompaction,
		"mtrActiveTargets":           mtrActive,
		"mtrResidentHistoryPoints":   mtrResident,
		"mtrResidentEvents":          mtrEvents,
		"activePingWorkers":          activeWorkers,
		"queuedPingWorkers":          queuedWorkers,
		"completedPings":             completed,
		"delayedChecks":              delayed,
		"skippedBackpressure":        skipped,
		"schedulerBurstMax":          burstMax,
		"schedulerBurstTarget":       burstTarget,
		"performanceProfile":         performanceProfile,
		"targetScaleClass":           targetClass,
		"adaptiveUIRefreshMs":        uiRefreshMs,
		"historyMemoryLimit":         memoryHistoryLimitFor(settings, monitorCount),
		"mtrHistoryMemoryLimit":      settings.MTRHistoryMemoryLimit,
		"eventMemoryLimit":           settings.EventMemoryLimit,
		"maxLanClients":              settings.MaxLANClients,
		"historyStorageBytes":        historySize,
		"logStorageBytes":            logSize,
		"reportStorageBytes":         reportsSize,
		"diskFreeBytes":              free,
		"storageState":               storageState,
		"storageMetricsCachedAt":     storage.CachedAt,
		"errorCount":                 errorCount,
		"lastError":                  lastError,
		"operationCoverage":          operationCoverage,
		"operationHealth":            operationHealth,
		"schedulerAudit":             schedulerAudit,
		"warnings":                   warnings,
		"updatedAt":                  now,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
