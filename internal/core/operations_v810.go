package core

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"net"
	"sort"
	"strings"
	"time"
)

type opsClass struct {
	Category          string
	Severity          string
	Reason            string
	Status            string
	WarningLatencyMs  int64
	CriticalLatencyMs int64
	Geographic        bool
	RealWarning       bool
}

type opsCounters struct {
	Total             int
	Online            int
	Offline           int
	WarningReal       int
	WarningGeographic int
	DNSError          int
	NoSample          int
	Late              int
	Never             int
	LossPersistent    int
	AvgLatencyMs      int64
	LatencyAvailable  bool
	LossAvailable     bool
	AvgLoss           float64
	HealthScore       int
	HealthStatus      string
	HealthIssue       string
	HealthReasons     []string
}

func opsLowerParts(parts ...string) string {
	return strings.ToLower(strings.Join(parts, " "))
}

func opsCategoryForTarget(name, group, host string) string {
	v := opsLowerParts(name, group, host)
	isVPN := strings.Contains(v, "vpn") || strings.Contains(v, "mullvad") || strings.Contains(v, "proton") || strings.Contains(v, "avg secure") || strings.Contains(v, "dicy")
	isCloud := strings.Contains(v, "aws") || strings.Contains(v, "azure") || strings.Contains(v, "microsoft") || strings.Contains(v, "ovh") || strings.Contains(v, "cloud")
	if strings.Contains(v, "italia") || strings.Contains(v, " milano") || strings.Contains(v, " roma") || strings.Contains(v, " linate") || strings.Contains(v, " malpensa") || strings.Contains(v, " it ") || strings.HasSuffix(v, " it") || strings.Contains(v, "vodafone") || strings.Contains(v, "fastweb") || strings.Contains(v, "eolo") || strings.Contains(v, "dimensione") || strings.Contains(v, "garr") {
		if strings.Contains(v, "dns") {
			return "Italia / ISP / DNS"
		}
		return "Italia / ISP"
	}
	if strings.Contains(v, "australia") || strings.Contains(v, "nuova zelanda") || strings.Contains(v, "sydney") || strings.Contains(v, "melbourne") || strings.Contains(v, "perth") || strings.Contains(v, "adelaide") || strings.Contains(v, "brisbane") || strings.Contains(v, "auckland") {
		if isVPN {
			return "VPN Mondo"
		}
		return "Australia / Nuova Zelanda"
	}
	if strings.Contains(v, "giappone") || strings.Contains(v, "corea") || strings.Contains(v, "taiwan") || strings.Contains(v, "thailandia") || strings.Contains(v, "malaysia") || strings.Contains(v, "indonesia") || strings.Contains(v, "filippine") || strings.Contains(v, "tokyo") || strings.Contains(v, "seoul") || strings.Contains(v, "bangkok") || strings.Contains(v, "jakarta") {
		if isVPN {
			return "VPN Mondo"
		}
		return "Asia"
	}
	if strings.Contains(v, "stati uniti") || strings.Contains(v, "canada") || strings.Contains(v, "ashburn") || strings.Contains(v, "calgary") || strings.Contains(v, "montr") || strings.Contains(v, "reston") || strings.Contains(v, "usa") {
		if isVPN {
			return "VPN Mondo"
		}
		return "USA / Canada"
	}
	if strings.Contains(v, "brasile") || strings.Contains(v, "argentina") || strings.Contains(v, "colombia") || strings.Contains(v, "messico") || strings.Contains(v, "bogot") || strings.Contains(v, "buenos") || strings.Contains(v, "quer") {
		if isVPN {
			return "VPN Mondo"
		}
		return "Sud America"
	}
	if isVPN {
		if strings.Contains(v, "albania") || strings.Contains(v, "austria") || strings.Contains(v, "belgio") || strings.Contains(v, "bulgaria") || strings.Contains(v, "croazia") || strings.Contains(v, "copen") || strings.Contains(v, "danimarca") || strings.Contains(v, "estonia") || strings.Contains(v, "finlandia") || strings.Contains(v, "francia") || strings.Contains(v, "germania") || strings.Contains(v, "grecia") || strings.Contains(v, "ungheria") || strings.Contains(v, "irlanda") || strings.Contains(v, "lettonia") || strings.Contains(v, "norvegia") || strings.Contains(v, "polonia") || strings.Contains(v, "portogallo") || strings.Contains(v, "regno unito") || strings.Contains(v, "romania") || strings.Contains(v, "serbia") || strings.Contains(v, "slovacchia") || strings.Contains(v, "slovenia") || strings.Contains(v, "spagna") || strings.Contains(v, "svezia") || strings.Contains(v, "svizzera") || strings.Contains(v, "turchia") || strings.Contains(v, "islanda") {
			return "VPN Europa"
		}
		return "VPN Mondo"
	}
	if isCloud {
		if strings.Contains(v, "germania") || strings.Contains(v, "francia") || strings.Contains(v, "svizzera") || strings.Contains(v, "paesi bassi") || strings.Contains(v, "austria") || strings.Contains(v, "irlanda") || strings.Contains(v, "svezia") || strings.Contains(v, "regno unito") || strings.Contains(v, "spagna") || strings.Contains(v, "europa") {
			return "Cloud Europa"
		}
		return "Cloud Mondo"
	}
	if strings.Contains(v, "germania") || strings.Contains(v, "francia") || strings.Contains(v, "paesi bassi") || strings.Contains(v, "belgio") || strings.Contains(v, "austria") || strings.Contains(v, "polonia") || strings.Contains(v, "spagna") || strings.Contains(v, "svezia") || strings.Contains(v, "regno unito") || strings.Contains(v, "svizzera") || strings.Contains(v, "europa") {
		return "Europa"
	}
	if strings.Contains(v, "dns") {
		return "DNS"
	}
	return "Custom"
}

func opsThresholdForCategory(category string) (warning, critical int64, geographic bool) {
	switch strings.ToLower(category) {
	case "italia / isp / dns", "italia / isp", "dns":
		return 60, 120, false
	case "europa", "cloud europa", "vpn europa":
		return 100, 180, false
	case "usa / canada":
		return 180, 260, true
	case "asia":
		return 250, 360, true
	case "australia / nuova zelanda":
		return 300, 420, true
	case "sud america":
		return 220, 340, true
	case "vpn mondo":
		return 300, 460, true
	case "cloud mondo":
		return 220, 340, true
	default:
		return 150, 260, false
	}
}

func opsLatencyMs(m MonitorSnapshot) int64 {
	// 0 ms is a valid RTT on a LAN: availability decides, not the value. Falling
	// back to the average classified a recovered target as still slow.
	if m.CurrentRTTAvailable || m.LastLatencyMs > 0 {
		return m.LastLatencyMs
	}
	if m.AvgLatencyMs > 0 {
		return m.AvgLatencyMs
	}
	return 0
}

func opsClassifyMonitor(m MonitorSnapshot) opsClass {
	cat := opsCategoryForTarget(m.Name, m.Group, m.Host)
	warning, critical, geographicCategory := opsThresholdForCategory(cat)
	state := strings.ToUpper(m.State)
	latency := opsLatencyMs(m)
	loss := m.LossPercent
	cls := opsClass{Category: cat, Severity: "OK", Status: "OK", Reason: "Valori nella soglia del gruppo", WarningLatencyMs: warning, CriticalLatencyMs: critical, Geographic: false, RealWarning: false}
	if m.Sent == 0 && m.LastCheck.IsZero() {
		cls.Severity, cls.Status, cls.Reason = "INFO", "NO SAMPLE", "Nessun campione ricevuto"
		return cls
	}
	if state == stateDNSError || m.DNSErrorConsecutive >= 2 {
		cls.Severity, cls.Status, cls.Reason, cls.RealWarning = "DNS ERROR", "DNS Error", "Errore DNS persistente", true
		return cls
	}
	if state == stateDown || state == stateTimeout || m.TimeoutConsecutive >= 3 || loss >= 90 {
		cls.Severity, cls.Status, cls.Reason, cls.RealWarning = "CRITICAL", "Offline confermato", "Timeout/down confermato o packet loss molto elevato", true
		return cls
	}
	if loss >= 20 {
		cls.Severity, cls.Status, cls.Reason, cls.RealWarning = "DEGRADED", "Degraded", fmt.Sprintf("Packet loss %s%% sopra soglia", FormatPercent(loss, 1)), true
		return cls
	}
	if loss >= 5 {
		cls.Severity, cls.Status, cls.Reason, cls.RealWarning = "WARNING", "Warning", fmt.Sprintf("Packet loss %s%% da verificare", FormatPercent(loss, 1)), true
		return cls
	}
	if latency >= critical && latency > 0 {
		if geographicCategory && m.TimeoutConsecutive == 0 && loss < 1 {
			cls.Severity, cls.Status, cls.Reason, cls.Geographic = "GEOGRAPHIC WARNING", "Warning geografico", fmt.Sprintf("Latenza %d ms alta ma coerente con gruppo %s", latency, cat), true
			return cls
		}
		cls.Severity, cls.Status, cls.Reason, cls.RealWarning = "CRITICAL", "Critical", fmt.Sprintf("Latenza %d ms oltre soglia critica %d ms", latency, critical), true
		return cls
	}
	if latency >= warning && latency > 0 {
		if geographicCategory && m.TimeoutConsecutive == 0 && loss < 1 {
			cls.Severity, cls.Status, cls.Reason, cls.Geographic = "GEOGRAPHIC WARNING", "Warning geografico", fmt.Sprintf("Latenza %d ms sopra soglia geografica %d ms", latency, warning), true
			return cls
		}
		cls.Severity, cls.Status, cls.Reason, cls.RealWarning = "WARNING", "Warning", fmt.Sprintf("Latenza %d ms oltre soglia gruppo %d ms", latency, warning), true
		return cls
	}
	if state == stateHighLatency || state == stateWarning {
		if geographicCategory {
			cls.Severity, cls.Status, cls.Reason, cls.Geographic = "GEOGRAPHIC WARNING", "Warning geografico", "Warning raw classificato come geografico dal gruppo", true
		} else {
			cls.Severity, cls.Status, cls.Reason, cls.RealWarning = "WARNING", "Warning", "Warning raw da verificare", true
		}
	}
	return cls
}

func opsHealthFromCounters(c opsCounters) opsCounters {
	score := 100
	if c.Total == 0 {
		c.HealthScore = 100
		c.HealthStatus = "Nessun monitor"
		c.HealthIssue = "Aggiungi destinazioni per calcolare lo stato operativo"
		return c
	}
	offPenalty := minInt(40, c.Offline*4)
	realWarnPenalty := minInt(25, int(math.Round(float64(c.WarningReal)*1.2)))
	geoPenalty := minInt(10, int(math.Round(float64(c.WarningGeographic)*0.25)))
	dnsPenalty := minInt(20, c.DNSError*5)
	latePenalty := minInt(10, c.Late)
	lossPenalty := minInt(20, int(math.Round(c.AvgLoss*2)))
	score -= offPenalty + realWarnPenalty + geoPenalty + dnsPenalty + latePenalty + lossPenalty
	if score < 0 {
		score = 0
	}
	c.HealthScore = score
	c.HealthStatus = "Ottimo"
	if score < 50 {
		c.HealthStatus = "Critico"
	} else if score < 75 {
		c.HealthStatus = "Attenzione"
	} else if score < 90 {
		c.HealthStatus = "Buono"
	}
	reasons := []string{}
	if c.Offline > 0 {
		reasons = append(reasons, fmt.Sprintf("%d target offline/timeout confermati", c.Offline))
	}
	if c.DNSError > 0 {
		reasons = append(reasons, fmt.Sprintf("%d target con DNS error", c.DNSError))
	}
	if c.WarningReal > 0 {
		reasons = append(reasons, fmt.Sprintf("%d warning reali", c.WarningReal))
	}
	if c.WarningGeographic > 0 {
		reasons = append(reasons, fmt.Sprintf("%d warning geografici pesati meno", c.WarningGeographic))
	}
	if c.Late > 0 {
		reasons = append(reasons, fmt.Sprintf("%d target in ritardo scheduler", c.Late))
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "Nessun problema operativo rilevante")
	}
	c.HealthReasons = reasons
	c.HealthIssue = strings.Join(reasons, " · ")
	return c
}

func (s *AppState) operationsCounters(snaps []MonitorSnapshot) opsCounters {
	now := time.Now()
	c := opsCounters{Total: len(snaps)}
	var latSum int64
	var latCount int64
	var lossSum float64
	var lossCount int
	for _, m := range snaps {
		cls := opsClassifyMonitor(m)
		switch cls.Severity {
		case "CRITICAL", "DNS ERROR":
			c.Offline++
		case "DEGRADED", "WARNING":
			c.WarningReal++
		case "GEOGRAPHIC WARNING":
			c.WarningGeographic++
		default:
			if strings.ToUpper(m.State) == statePaused || strings.ToUpper(m.State) == stateWait {
				// counted elsewhere in classic overview; operations health keeps it neutral
			} else if strings.ToUpper(m.State) == stateUP {
				c.Online++
			}
		}
		if cls.Severity == "DNS ERROR" {
			c.DNSError++
		}
		if m.Sent == 0 || m.LastCheck.IsZero() {
			c.Never++
		}
		lateGrace := time.Duration(maxInt(5, m.EffectiveIntervalSec/2)) * time.Second
		if !m.NextCheck.IsZero() && m.Running && now.After(m.NextCheck.Add(lateGrace)) {
			c.Late++
		}
		if m.CurrentRTTAvailable || m.LastLatencyMs > 0 {
			latSum += m.LastLatencyMs
			latCount++
		}
		if m.Sent > 0 {
			lossSum += m.LossPercent
			lossCount++
		}
		if m.LossPercent >= 5 {
			c.LossPersistent++
		}
	}
	if latCount > 0 {
		c.AvgLatencyMs = int64(math.Round(float64(latSum) / float64(latCount)))
		c.LatencyAvailable = true
	}
	if lossCount > 0 {
		c.AvgLoss = lossSum / float64(lossCount)
		c.LossAvailable = true
	}
	return opsHealthFromCounters(c)
}

func (s *AppState) OperationHealth() map[string]any {
	return s.operationHealth(s.LatencySnapshots(false))
}

func (s *AppState) operationHealth(snaps []MonitorSnapshot) map[string]any {
	c := s.operationsCounters(snaps)
	return map[string]any{"score": c.HealthScore, "status": c.HealthStatus, "issue": c.HealthIssue, "reasons": c.HealthReasons, "warningReal": c.WarningReal, "warningGeographic": c.WarningGeographic, "offline": c.Offline, "dnsError": c.DNSError, "late": c.Late, "neverTested": c.Never, "avgLatencyMs": c.AvgLatencyMs, "avgLoss": c.AvgLoss}
}

func (s *AppState) TargetCoverage() map[string]any {
	return s.targetCoverage(s.LatencySnapshots(false))
}

func (s *AppState) targetCoverage(snaps []MonitorSnapshot) map[string]any {
	s.mu.RLock()
	skippedPings := s.skippedPings
	s.mu.RUnlock()
	now := time.Now()
	out := map[string]any{}
	var total, enabled, disabled, scheduled, notScheduled, tested30, tested60, tested120, never, late, dnsErr, timeoutCount, offline, old, running int
	lateRows := []map[string]any{}
	for _, m := range snaps {
		total++
		if m.Enabled {
			enabled++
		} else {
			disabled++
		}
		if m.Enabled && m.Running {
			scheduled++
			running++
		} else if m.Enabled {
			notScheduled++
		}
		if !m.LastCheck.IsZero() {
			age := now.Sub(m.LastCheck)
			if age <= 30*time.Second {
				tested30++
			}
			if age <= 60*time.Second {
				tested60++
			}
			if age <= 120*time.Second {
				tested120++
			}
			if age > 2*time.Duration(maxInt(30, m.EffectiveIntervalSec))*time.Second {
				old++
			}
		} else {
			never++
		}
		st := strings.ToUpper(m.State)
		if st == stateDNSError || m.DNSErrorConsecutive > 0 {
			dnsErr++
		}
		if st == stateTimeout || m.TimeoutConsecutive > 0 {
			timeoutCount++
		}
		if st == stateDown || st == stateTimeout || st == stateDNSError {
			offline++
		}
		grace := time.Duration(maxInt(5, m.EffectiveIntervalSec/2)) * time.Second
		isLate := !m.NextCheck.IsZero() && m.Running && now.After(m.NextCheck.Add(grace))
		if isLate {
			late++
		}
		if isLate || m.LastCheck.IsZero() || (!m.LastCheck.IsZero() && now.Sub(m.LastCheck) > 120*time.Second) || st == stateDNSError || st == stateTimeout {
			cls := opsClassifyMonitor(m)
			lag := int64(0)
			if !m.NextCheck.IsZero() && now.After(m.NextCheck) {
				lag = int64(now.Sub(m.NextCheck).Seconds())
			}
			lastAge := int64(-1)
			if !m.LastCheck.IsZero() {
				lastAge = int64(now.Sub(m.LastCheck).Seconds())
			}
			lateRows = append(lateRows, map[string]any{"id": m.ID, "name": m.Name, "host": m.Host, "group": m.Group, "state": m.State, "schedulerStatus": schedulerStatusForMonitor(m, now), "lastCheck": m.LastCheck, "nextCheck": m.NextCheck, "delaySec": lag, "lastCheckAgeSec": lastAge, "reason": targetDelayReason(m, now), "intervalSec": m.EffectiveIntervalSec, "samples": m.Sent, "latencyMs": opsLatencyMs(m), "loss": m.LossPercent, "category": cls.Category, "severity": cls.Severity})
		}
	}
	sort.Slice(lateRows, func(i, j int) bool {
		return int64FromAny(lateRows[i]["delaySec"]) > int64FromAny(lateRows[j]["delaySec"])
	})
	pct30 := pctOf(tested30, maxInt(enabled, 1))
	pct60 := pctOf(tested60, maxInt(enabled, 1))
	pct120 := pctOf(tested120, maxInt(enabled, 1))
	out["imported"] = total
	out["total"] = total
	out["enabled"] = enabled
	out["disabled"] = disabled
	out["scheduled"] = scheduled
	out["notScheduled"] = notScheduled
	out["running"] = running
	out["tested30s"] = tested30
	out["tested60s"] = tested60
	out["tested120s"] = tested120
	out["coverage30Percent"] = pct30
	out["coverage60Percent"] = pct60
	out["coverage120Percent"] = pct120
	out["neverTested"] = never
	out["late"] = late
	out["skipped"] = skippedPings
	out["dnsError"] = dnsErr
	out["timeout"] = timeoutCount
	out["offline"] = offline
	out["oldLastCheck"] = old
	out["updated"] = now
	out["targets"] = lateRows
	if len(lateRows) > 40 {
		out["targets"] = lateRows[:40]
	}
	return out
}

func int64FromAny(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	default:
		return 0
	}
}

func pctOf(part, total int) float64 {
	if total <= 0 {
		return 100
	}
	return math.Round(float64(part)*1000/float64(total)) / 10
}

func schedulerStatusForMonitor(m MonitorSnapshot, now time.Time) string {
	if !m.Enabled {
		return "disabled"
	}
	if !m.Running {
		return "not scheduled"
	}
	if m.LastCheck.IsZero() {
		return "waiting first sample"
	}
	if !m.NextCheck.IsZero() && now.After(m.NextCheck.Add(time.Duration(maxInt(5, m.EffectiveIntervalSec/2))*time.Second)) {
		return "late"
	}
	return "scheduled"
}

func targetDelayReason(m MonitorSnapshot, now time.Time) string {
	if !m.Enabled {
		return "disabilitato"
	}
	if !m.Running {
		return "non schedulato"
	}
	if m.LastCheck.IsZero() || m.Sent == 0 {
		return "nessun campione ancora ricevuto"
	}
	if m.DNSErrorConsecutive > 0 || strings.ToUpper(m.State) == stateDNSError {
		return "DNS error"
	}
	if m.TimeoutConsecutive > 0 || strings.ToUpper(m.State) == stateTimeout {
		return "timeout / host non raggiungibile"
	}
	if !m.NextCheck.IsZero() && now.After(m.NextCheck.Add(time.Duration(maxInt(5, m.EffectiveIntervalSec/2))*time.Second)) {
		return "ritardo scheduler o backpressure"
	}
	if !m.LastCheck.IsZero() && now.Sub(m.LastCheck) > 120*time.Second {
		return "ultimo check vecchio"
	}
	return "ciclo in corso"
}

func (s *AppState) SchedulerAudit() map[string]any {
	return s.schedulerAudit(s.TargetCoverage())
}

func (s *AppState) schedulerAudit(coverage map[string]any) map[string]any {
	sched := s.SchedulerDiagnostics()
	monitorCount := intFromAny(coverage["total"])
	completed := intFromAny(coverage["tested30s"])
	remaining := intFromAny(coverage["enabled"]) - completed
	if remaining < 0 {
		remaining = 0
	}
	interval := 30
	if s.Settings().DefaultLatencyIntervalSec > 0 {
		interval = s.Settings().DefaultLatencyIntervalSec
	}
	fairness := 100.0
	if enabled := intFromAny(coverage["enabled"]); enabled > 0 {
		fairness = pctOf(intFromAny(coverage["tested120s"]), enabled)
	}
	sched["targetIntervalSec"] = interval
	sched["activeTargets"] = intFromAny(coverage["scheduled"])
	sched["targetTotal"] = monitorCount
	sched["cycleCompleted"] = completed
	sched["cycleRemaining"] = remaining
	sched["coverage30Percent"] = coverage["coverage30Percent"]
	sched["coverage60Percent"] = coverage["coverage60Percent"]
	sched["coverage120Percent"] = coverage["coverage120Percent"]
	sched["lateTargets"] = coverage["late"]
	sched["neverTested"] = coverage["neverTested"]
	sched["fairnessScore"] = fairness
	sched["schedulerMode"] = "distributed-large-scale"
	sched["lastCycleCompleted"] = time.Now()
	return sched
}

func intFromAny(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func (s *AppState) GroupCoverage() []map[string]any {
	return s.groupCoverage(s.LatencySnapshots(false))
}

func (s *AppState) groupCoverage(snaps []MonitorSnapshot) []map[string]any {
	by := map[string][]MonitorSnapshot{}
	for _, m := range snaps {
		cat := opsCategoryForTarget(m.Name, m.Group, m.Host)
		if strings.TrimSpace(m.Group) != "" {
			cat = m.Group
		}
		by[cat] = append(by[cat], m)
	}
	out := []map[string]any{}
	now := time.Now()
	for group, rows := range by {
		c := s.operationsCounters(rows)
		var enabled, disabled, scheduled, notScheduled, tested30, tested60, late int
		for _, m := range rows {
			if m.Enabled {
				enabled++
			} else {
				disabled++
			}
			if m.Enabled && m.Running {
				scheduled++
			} else if m.Enabled {
				notScheduled++
			}
			if m.Enabled && !m.LastCheck.IsZero() && now.Sub(m.LastCheck) <= 30*time.Second {
				tested30++
			}
			if m.Enabled && !m.LastCheck.IsZero() && now.Sub(m.LastCheck) <= 60*time.Second {
				tested60++
			}
			if m.Enabled && !m.NextCheck.IsZero() && m.Running && now.After(m.NextCheck.Add(time.Duration(maxInt(5, m.EffectiveIntervalSec/2))*time.Second)) {
				late++
			}
		}
		out = append(out, map[string]any{"group": group, "total": len(rows), "enabled": enabled, "disabled": disabled, "scheduled": scheduled, "notScheduled": notScheduled, "tested30s": tested30, "tested60s": tested60, "late": late, "offline": c.Offline, "warningReal": c.WarningReal, "warningGeographic": c.WarningGeographic, "avgLatencyMs": c.AvgLatencyMs, "avgLoss": c.AvgLoss, "latencyAvailable": c.LatencyAvailable, "lossAvailable": c.LossAvailable, "healthScore": c.HealthScore, "healthStatus": c.HealthStatus, "healthIssue": c.HealthIssue})
	}
	sort.Slice(out, func(i, j int) bool { return intFromAny(out[i]["healthScore"]) < intFromAny(out[j]["healthScore"]) })
	return out
}

func (s *AppState) OperationTargets(filter string, limit int) []map[string]any {
	return operationTargets(s.TargetCoverage(), filter, limit)
}

func operationTargets(coverage map[string]any, filter string, limit int) []map[string]any {
	rows, _ := coverage["targets"].([]map[string]any)
	if rows == nil {
		return []map[string]any{}
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if strings.TrimSpace(filter) != "" && filter != "all" {
		f := strings.ToLower(filter)
		filtered := rows[:0]
		for _, r := range rows {
			if strings.Contains(strings.ToLower(fmt.Sprint(r["severity"], " ", r["reason"], " ", r["state"], " ", r["schedulerStatus"])), f) {
				filtered = append(filtered, r)
			}
		}
		rows = filtered
	}
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return rows
}

func (s *AppState) OperationsSummary() map[string]any {
	snaps := s.LatencySnapshots(false)
	coverage := s.targetCoverage(snaps)
	health := s.operationHealth(snaps)
	groups := s.groupCoverage(snaps)
	targets := operationTargets(coverage, "all", 20)
	inventory := s.targetInventory(snaps, "", "", "")
	return map[string]any{"ok": true, "version": Version, "updated": time.Now(), "health": health, "coverage": coverage, "inventory": inventory, "scheduler": s.schedulerAudit(coverage), "groups": groups, "targets": targets, "incidents": recentIncidents(s.incidents("all", snaps), 20), "profileHint": opsProfileHint(intFromAny(coverage["enabled"]))}
}

func opsProfileHint(count int) string {
	switch {
	case count >= 2000:
		return "Large Scale / 2000+ Targets"
	case count >= 1000:
		return "Large Scale / 1000+ Targets"
	case count >= 500:
		return "Large Scale / 500+ Targets"
	case count >= 300:
		return "Large Scale / 300+ Targets"
	case count >= 200:
		return "Large Scale / 200+ Targets"
	case count >= 100:
		return "Large Scale / 100+ IP"
	default:
		return "Balanced"
	}
}

func markdownCell(v any) string {
	s := fmt.Sprint(v)
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "`", "\\`")
	s = strings.TrimSpace(s)
	if s == "" || s == "<nil>" {
		return "N/D"
	}
	return s
}

func (s *AppState) OperationsReportMD() ([]byte, string) {
	ops := s.OperationsSummary()
	coverage, _ := ops["coverage"].(map[string]any)
	health, _ := ops["health"].(map[string]any)
	groups, _ := ops["groups"].([]map[string]any)
	targets, _ := ops["targets"].([]map[string]any)
	var b strings.Builder
	fmt.Fprintf(&b, "# Operations Report 300+\n\n")
	fmt.Fprintf(&b, "- Versione: `%s`\n- Generato: `%s`\n- Profilo consigliato: `%s`\n\n", Version, time.Now().Format(time.RFC3339), ops["profileHint"])
	fmt.Fprintf(&b, "## Health operativo\n\n- Score: **%v/100**\n- Stato: **%v**\n- Motivo: %v\n\n", health["score"], health["status"], health["issue"])
	fmt.Fprintf(&b, "## Copertura monitoraggio\n\n| Metrica | Valore |\n|---|---:|\n")
	for _, k := range []string{"total", "enabled", "scheduled", "tested30s", "tested60s", "tested120s", "neverTested", "late", "skipped", "dnsError", "timeout", "offline"} {
		fmt.Fprintf(&b, "| %s | %v |\n", k, coverage[k])
	}
	fmt.Fprintf(&b, "\n## Health per gruppo\n\n| Gruppo | Target | Health | Warning reali | Warning geografici | Offline | Latenza media |\n|---|---:|---:|---:|---:|---:|---:|\n")
	for _, g := range groups {
		fmt.Fprintf(&b, "| %s | %v | %v | %v | %v | %v | %v ms |\n", markdownCell(g["group"]), g["total"], g["healthScore"], g["warningReal"], g["warningGeographic"], g["offline"], g["avgLatencyMs"])
	}
	fmt.Fprintf(&b, "\n## Target non testati / in ritardo / problematici\n\n| Nome | Host | Stato | Motivo | Ultimo check | Ritardo |\n|---|---|---|---|---|---:|\n")
	for _, t := range targets {
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s | %s | %v s |\n", markdownCell(t["name"]), markdownCell(t["host"]), markdownCell(t["state"]), markdownCell(t["reason"]), markdownCell(t["lastCheck"]), t["delaySec"])
	}
	return []byte(b.String()), fmt.Sprintf("OperationsReport_300Plus_%s.md", time.Now().Format("20060102_150405"))
}

func (s *AppState) AuditImportContent(content string) map[string]any {
	settings := s.Settings()
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	rowsRead, valid, skipped, duplicates, ipv4Targets, fqdnTargets, suspicious, namesPreserved := 0, 0, 0, 0, 0, 0, 0, 0
	groups := map[string]bool{}
	seen := map[string]bool{}
	intervalDetected := 0
	errors := []string{}
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := parseImportLine(line)
		if len(fields) == 0 || isImportHeader(fields) || isImportSectionLine(fields) {
			continue
		}
		rowsRead++
		cfg, err := monitorConfigFromImportFields(fields, settings)
		if err != nil {
			skipped++
			if len(errors) < 10 {
				errors = append(errors, err.Error())
			}
			continue
		}
		key := strings.ToLower(strings.TrimSpace(cfg.Host))
		if seen[key] {
			duplicates++
		}
		seen[key] = true
		valid++
		if net.ParseIP(cfg.Host) != nil {
			ipv4Targets++
			if strings.HasSuffix(cfg.Host, ".0") {
				suspicious++
			}
		} else {
			fqdnTargets++
		}
		if strings.TrimSpace(cfg.Group) != "" {
			groups[cfg.Group] = true
		}
		if cfg.IntervalMs > 0 {
			intervalDetected = cfg.IntervalMs / 1000
		}
		if strings.Contains(cfg.Name, "|") || len(cfg.Name) > len(cfg.Host)+8 {
			namesPreserved++
		}
	}
	return map[string]any{"rowsRead": rowsRead, "validTargets": valid, "skipped": skipped, "duplicates": duplicates, "ipv4Targets": ipv4Targets, "fqdnTargets": fqdnTargets, "suspiciousIps": suspicious, "intervalSec": intervalDetected, "groupsDetected": len(groups), "namesPreserved": namesPreserved, "profileHint": opsProfileHint(valid), "errors": errors}
}

func csvLineCount(content string) int {
	r := csv.NewReader(bytes.NewBufferString(content))
	r.FieldsPerRecord = -1
	n := 0
	for {
		_, err := r.Read()
		if err != nil {
			break
		}
		n++
	}
	return n
}
