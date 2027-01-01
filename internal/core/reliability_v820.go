package core

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ReliabilityDecision struct {
	Confidence          string   `json:"confidence"`
	Reason              string   `json:"reason"`
	PossibleSelfInduced bool     `json:"possibleSelfInduced"`
	Conclusion          string   `json:"conclusion"`
	Evidence            []string `json:"evidence"`
}

func measurementConfidenceForRuntime(m *monitorRuntime, historyLen int) string {
	if m.sent == 0 && m.dnsErrorCount == 0 && historyLen == 0 {
		return "Non verificata"
	}
	if possibleSelfInducedLossForRuntime(m) {
		return "Bassa"
	}
	if m.backpressureSkipCount > 0 || m.schedulerDelay > 2*time.Second || m.maxSchedulerDelay > 5*time.Second || m.lateSampleCount > 0 {
		return "Media"
	}
	if m.sent >= 3 || m.received >= 1 || m.dnsErrorCount > 0 {
		return "Alta"
	}
	return "Media"
}

func measurementConfidenceReasonForRuntime(m *monitorRuntime) string {
	if m.sent == 0 && m.dnsErrorCount == 0 && len(m.history) == 0 {
		return "Nessun campione ancora disponibile"
	}
	if possibleSelfInducedLossForRuntime(m) {
		return "Possibile falso positivo: backpressure, ritardo scheduler o burst locale rilevato"
	}
	if m.backpressureSkipCount > 0 {
		return "Alcuni test sono stati saltati dallo scheduler e non conteggiati come packet loss RAW"
	}
	if m.schedulerDelay > 2*time.Second || m.maxSchedulerDelay > 5*time.Second {
		return "Scheduler delay elevato: misura da verificare"
	}
	if m.dnsErrorCount > 0 && m.sent == 0 {
		return "Errore DNS: nessun pacchetto ICMP inviato, loss RAW non incrementato"
	}
	return "Scheduler regolare, contatori Sent/Recv coerenti"
}

func possibleSelfInducedLossForRuntime(m *monitorRuntime) bool {
	if m.sent == 0 {
		return false
	}
	loss := rawLossPercent(m.sent, m.received)
	if loss <= 0 {
		return false
	}
	return m.backpressureSkipCount > 0 || m.schedulerDelay > 3*time.Second || m.maxSchedulerDelay > 6*time.Second || m.lateSampleCount > 0
}

func reliabilityDecisionForSnapshot(m MonitorSnapshot) ReliabilityDecision {
	evidence := []string{
		fmt.Sprintf("Sent RAW: %d", m.Sent),
		fmt.Sprintf("Recv RAW: %d", m.Received),
		fmt.Sprintf("Lost RAW: %d", rawLostPackets(m.Sent, m.Received)),
		fmt.Sprintf("Loss RAW: %s", percentCell(m.LossPercent, m.Sent)),
	}
	if m.DNSErrorCount > 0 {
		evidence = append(evidence, fmt.Sprintf("DNS error: %d", m.DNSErrorCount))
	}
	if m.TimeoutCount > 0 || m.TimeoutConsecutive > 0 {
		evidence = append(evidence, fmt.Sprintf("Timeout RAW: %d / consecutivi %d", m.TimeoutCount, m.TimeoutConsecutive))
	}
	if m.BackpressureSkipCount > 0 || m.SchedulerSkipCount > 0 {
		evidence = append(evidence, fmt.Sprintf("Skip scheduler/backpressure: %d/%d", m.SchedulerSkipCount, m.BackpressureSkipCount))
	}
	if m.SchedulerDelayMs > 0 || m.MaxSchedulerDelayMs > 0 {
		evidence = append(evidence, fmt.Sprintf("Scheduler delay ms: last %d / max %d", m.SchedulerDelayMs, m.MaxSchedulerDelayMs))
	}
	confidence := strings.TrimSpace(m.MeasurementConfidence)
	if confidence == "" {
		confidence = "Non verificata"
	}
	reason := strings.TrimSpace(m.MeasurementConfidenceReason)
	if reason == "" {
		reason = "Nessun dettaglio affidabilità disponibile"
	}
	possible := m.PossibleSelfInducedLoss
	classification, conclusion := classifyPacketLoss(m)
	if classification != "" {
		evidence = append(evidence, "Classificazione: "+classification)
	}
	return ReliabilityDecision{Confidence: confidence, Reason: reason, PossibleSelfInduced: possible, Conclusion: conclusion, Evidence: evidence}
}

func (s *AppState) ReliabilitySummary() map[string]any {
	snaps := s.LatencySnapshots(false)
	sched := s.schedulerAudit(s.targetCoverage(snaps))
	out := map[string]any{"version": Version, "updated": time.Now(), "scheduler": sched}
	var high, medium, low, unverified, possible, confirmedLoss, suspiciousLoss int
	rows := []map[string]any{}
	for _, m := range snaps {
		dec := reliabilityDecisionForSnapshot(m)
		switch dec.Confidence {
		case "Alta":
			high++
		case "Media":
			medium++
		case "Bassa":
			low++
		default:
			unverified++
		}
		if dec.PossibleSelfInduced {
			possible++
		}
		if m.LossPercent > 0 && !dec.PossibleSelfInduced && dec.Confidence == "Alta" {
			confirmedLoss++
		} else if m.LossPercent > 0 {
			suspiciousLoss++
		}
		if dec.PossibleSelfInduced || m.LossPercent > 0 || m.DNSErrorCount > 0 || m.BackpressureSkipCount > 0 || strings.EqualFold(dec.Confidence, "Bassa") {
			rows = append(rows, map[string]any{"id": m.ID, "name": m.Name, "host": m.Host, "group": m.Group, "state": m.State, "sent": m.Sent, "received": m.Received, "loss": m.LossPercent, "confidence": dec.Confidence, "reason": dec.Reason, "conclusion": dec.Conclusion, "possibleSelfInduced": dec.PossibleSelfInduced, "schedulerDelayMs": m.SchedulerDelayMs, "backpressureSkip": m.BackpressureSkipCount, "dnsError": m.DNSErrorCount, "timeout": m.TimeoutCount})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		li, _ := rows[i]["loss"].(float64)
		lj, _ := rows[j]["loss"].(float64)
		if li != lj {
			return li > lj
		}
		return fmt.Sprint(rows[i]["name"]) < fmt.Sprint(rows[j]["name"])
	})
	if len(rows) > 40 {
		rows = rows[:40]
	}
	out["total"] = len(snaps)
	out["highConfidence"] = high
	out["mediumConfidence"] = medium
	out["lowConfidence"] = low
	out["unverified"] = unverified
	out["possibleSelfInducedLoss"] = possible
	out["confirmedLossTargets"] = confirmedLoss
	out["suspiciousLossTargets"] = suspiciousLoss
	active := intFromAny(sched["activeWorkers"])
	queued := intFromAny(sched["queueLength"])
	maxConc := intFromAny(sched["maxConcurrentPings"])
	var globalMaxDelay int64
	for _, m := range snaps {
		if m.MaxSchedulerDelayMs > globalMaxDelay {
			globalMaxDelay = m.MaxSchedulerDelayMs
		}
	}
	out["schedulerConfidence"] = schedulerConfidenceFromDiagnostics(active, queued, maxConc, globalMaxDelay, uint64(intFromAny(sched["skippedBackpressure"])))
	out["maxSchedulerDelayMs"] = globalMaxDelay
	out["definition"] = "Packet Loss RAW = solo ICMP realmente inviati e non ricevuti"
	out["targets"] = rows
	return out
}

func (s *AppState) TargetReliability(id string) (map[string]any, bool) {
	m := s.MonitorSnapshot(id)
	if m.ID == "" {
		return nil, false
	}
	dec := reliabilityDecisionForSnapshot(m)
	analytics, _ := s.MonitorAnalytics(id)
	return map[string]any{"target": m, "decision": dec, "windows": analytics.Windows, "raw": map[string]any{"sent": m.Sent, "received": m.Received, "lost": rawLostPackets(m.Sent, m.Received), "lossPercent": m.LossPercent, "timeoutCount": m.TimeoutCount, "dnsErrorCount": m.DNSErrorCount, "schedulerSkipCount": m.SchedulerSkipCount, "backpressureSkipCount": m.BackpressureSkipCount, "lateSampleCount": m.LateSampleCount, "expiredBeforeSendCount": m.ExpiredBeforeSendCount, "noSampleCount": m.NoSampleCount, "lossAvailable": m.LossAvailable, "classification": m.PacketLossClassification, "conclusion": m.PacketLossConclusion}, "timing": map[string]any{"configuredIntervalSec": m.EffectiveIntervalSec, "lastScheduledAt": m.LastScheduledAt, "lastSentAt": m.LastSentAt, "lastReceivedAt": m.LastReceivedAt, "lastCompletedAt": m.LastCompletedAt, "nextCheck": m.NextCheck, "schedulerDelayMs": m.SchedulerDelayMs, "maxSchedulerDelayMs": m.MaxSchedulerDelayMs}, "updated": time.Now()}, true
}

func parseFirstFloat(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	var b strings.Builder
	seen := false
	for _, r := range s {
		if (r >= '0' && r <= '9') || r == '.' {
			b.WriteRune(r)
			seen = true
		} else if seen {
			break
		}
	}
	if b.Len() == 0 {
		return 0, false
	}
	v, err := strconv.ParseFloat(b.String(), 64)
	return v, err == nil
}

func parseExternalPingOutput(out string) ExternalValidationParsed {
	lower := strings.ToLower(out)
	p := ExternalValidationParsed{}
	// English: Packets: Sent = 20, Received = 20, Lost = 0 (0% loss)
	// Italian: Pacchetti: Trasmessi = 20, Ricevuti = 20, Persi = 0 (0% persi)
	for _, line := range strings.Split(out, "\n") {
		l := strings.ToLower(line)
		if strings.Contains(l, "sent") && strings.Contains(l, "received") || strings.Contains(l, "trasmessi") && strings.Contains(l, "ricevuti") {
			nums := []int{}
			for _, f := range strings.FieldsFunc(line, func(r rune) bool { return r < '0' || r > '9' }) {
				if f == "" {
					continue
				}
				if n, err := strconv.Atoi(f); err == nil {
					nums = append(nums, n)
				}
			}
			if len(nums) >= 2 {
				p.Sent, p.Received = nums[0], nums[1]
			}
			if len(nums) >= 4 {
				p.LossPercent = float64(nums[len(nums)-1])
			}
		}
		if strings.Contains(l, "minimum") && strings.Contains(l, "maximum") || strings.Contains(l, "minimo") && strings.Contains(l, "massimo") || strings.Contains(l, "min/avg/max") {
			vals := []float64{}
			for _, part := range strings.FieldsFunc(line, func(r rune) bool { return !(r >= '0' && r <= '9') && r != ',' && r != '.' }) {
				if v, ok := parseFirstFloat(part); ok {
					vals = append(vals, v)
				}
			}
			if len(vals) >= 3 {
				p.MinMs, p.AvgMs, p.MaxMs = vals[0], vals[1], vals[2]
				if !strings.Contains(l, "min/avg/max") {
					// ping.exe prints minimum, maximum, average.
					p.MaxMs, p.AvgMs = vals[1], vals[2]
				}
			}
		}
	}
	if p.Sent > 0 && p.Received >= 0 && p.LossPercent == 0 && p.Received < p.Sent {
		p.LossPercent = float64(p.Sent-p.Received) * 100 / float64(p.Sent)
	}
	// ping.exe counts "Destination host unreachable" and "TTL expired" among the
	// received packets although no Echo Reply arrived.
	if errors := countICMPErrorReplies(lower); errors > 0 && p.Sent > 0 {
		p.Received = max(0, p.Received-errors)
		p.LossPercent = float64(p.Sent-p.Received) * 100 / float64(p.Sent)
	}
	switch {
	case p.Sent == 0:
		p.Conclusion = "Non verificabile: parsing ping non completo"
	case p.LossPercent > 0:
		p.Conclusion = "Ping esterno segnala perdita: possibile conferma rete"
	case strings.Contains(lower, "could not find host") || strings.Contains(lower, "impossibile trovare"):
		p.Conclusion = "Host non risolto dal ping esterno"
	default:
		p.Conclusion = "Ping esterno senza perdita rilevata"
	}
	return p
}

// countICMPErrorReplies counts the reply lines of ping.exe (English and Italian)
// that carry an ICMP error instead of an Echo Reply.
func countICMPErrorReplies(lower string) int {
	n := 0
	for _, line := range strings.Split(lower, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "reply from") && !strings.HasPrefix(line, "risposta da") {
			continue
		}
		if strings.Contains(line, "unreachable") || strings.Contains(line, "non raggiungibile") ||
			strings.Contains(line, "ttl expired") || strings.Contains(line, "ttl scaduto") {
			n++
		}
	}
	return n
}

func parseExternalTraceOutput(out string) ExternalValidationParsed {
	p := ExternalValidationParsed{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if n, err := strconv.Atoi(strings.Trim(fields[0], " .")); err == nil && n > p.Hops {
			p.Hops = n
		}
	}
	if p.Hops > 0 {
		p.Conclusion = "Traceroute completato/parzialmente letto"
	} else {
		p.Conclusion = "Traceroute non verificabile"
	}
	return p
}

func sanitizeDiagnosticHost(host string) (string, error) {
	host = strings.TrimSpace(host)
	if host == "" || len(host) > 253 {
		return "", fmt.Errorf("host non valido")
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.String(), nil
	}
	// Same rule as monitored targets. It also rejects labels starting with '-',
	// which ping.exe/tracert.exe would interpret as options.
	if !isValidHostname(host) {
		return "", fmt.Errorf("fqdn non valido")
	}
	return host, nil
}

type ExternalValidationParsed struct {
	Sent        int     `json:"sent,omitempty"`
	Received    int     `json:"received,omitempty"`
	LossPercent float64 `json:"lossPercent,omitempty"`
	MinMs       float64 `json:"minMs,omitempty"`
	AvgMs       float64 `json:"avgMs,omitempty"`
	MaxMs       float64 `json:"maxMs,omitempty"`
	Hops        int     `json:"hops,omitempty"`
	Conclusion  string  `json:"conclusion,omitempty"`
}

type ExternalValidationResult struct {
	OK          bool                     `json:"ok"`
	Tool        string                   `json:"tool"`
	Host        string                   `json:"host"`
	Command     []string                 `json:"command"`
	Output      string                   `json:"output"`
	Parsed      ExternalValidationParsed `json:"parsed,omitempty"`
	ExitError   string                   `json:"exitError,omitempty"`
	StartedAt   time.Time                `json:"startedAt"`
	CompletedAt time.Time                `json:"completedAt"`
	TimedOut    bool                     `json:"timedOut,omitempty"`
	Note        string                   `json:"note,omitempty"`
}

func runExternalCommand(ctx context.Context, tool string, args ...string) ExternalValidationResult {
	started := time.Now()
	cmd := exec.CommandContext(ctx, SystemTool(tool), args...)
	hideConsoleWindow(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	res := ExternalValidationResult{OK: err == nil, Tool: tool, Command: append([]string{tool}, args...), Output: limitString(out.String(), 12000), StartedAt: started, CompletedAt: time.Now()}
	if err != nil {
		res.ExitError = err.Error()
	}
	if ctx.Err() == context.DeadlineExceeded {
		res.TimedOut = true
		res.Note = "timeout diagnostica esterna"
	}
	return res
}

func limitString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return truncateUTF8(s, max) + "\n...[output limitato]"
}

// externalFamilyFlag makes the external test use the IP family measured by the
// monitor; otherwise ping.exe prefers IPv6 on dual-stack names while an "auto"
// monitor measures IPv4, and the two results are not comparable.
func (s *AppState) externalFamilyFlag(host string) []string {
	if net.ParseIP(host) != nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.monitors {
		if strings.EqualFold(m.cfg.Host, host) {
			switch m.ipFamily {
			case "IPv4":
				return []string{"-4"}
			case "IPv6":
				return []string{"-6"}
			}
		}
	}
	return nil
}

func (s *AppState) ExternalPingValidation(host string, count int) (ExternalValidationResult, error) {
	clean, err := sanitizeDiagnosticHost(host)
	if err != nil {
		return ExternalValidationResult{}, err
	}
	if count <= 0 || count > 50 {
		count = 20
	}
	// One probe per second plus up to 4 s for each unanswered one.
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(max(45, count+15))*time.Second)
	defer cancel()
	var res ExternalValidationResult
	if runtime.GOOS == "windows" {
		res = runExternalCommand(ctx, "ping", append(s.externalFamilyFlag(clean), "-n", fmt.Sprint(count), clean)...)
	} else {
		res = runExternalCommand(ctx, "ping", "-c", fmt.Sprint(count), clean)
	}
	res.Host = clean
	res.Parsed = parseExternalPingOutput(res.Output)
	return res, nil
}

func (s *AppState) ExternalTraceValidation(host string) (ExternalValidationResult, error) {
	clean, err := sanitizeDiagnosticHost(host)
	if err != nil {
		return ExternalValidationResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var res ExternalValidationResult
	if runtime.GOOS == "windows" {
		res = runExternalCommand(ctx, "tracert", append(s.externalFamilyFlag(clean), clean)...)
	} else {
		res = runExternalCommand(ctx, "traceroute", clean)
	}
	res.Host = clean
	res.Parsed = parseExternalTraceOutput(res.Output)
	return res, nil
}

func (s *AppState) ReliabilityReportMD(id string) ([]byte, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "# Target Reliability Report\n\n")
	fmt.Fprintf(&b, "- Versione: `%s`\n- Generato: `%s`\n\n", Version, time.Now().Format(time.RFC3339))
	if strings.TrimSpace(id) != "" {
		if rep, ok := s.TargetReliability(id); ok {
			m, _ := rep["target"].(MonitorSnapshot)
			dec, _ := rep["decision"].(ReliabilityDecision)
			fmt.Fprintf(&b, "## Target\n\n- Nome: `%s`\n- Host: `%s`\n- Gruppo: `%s`\n\n", markdownCell(m.Name), markdownCell(m.Host), markdownCell(m.Group))
			fmt.Fprintf(&b, "## Raw counters\n\n| Sent | Recv | Loss RAW | Timeout | DNS | Backpressure |\n|---:|---:|---:|---:|---:|---:|\n| %d | %d | %s | %d | %d | %d |\n\n", m.Sent, m.Received, percentCell(m.LossPercent, m.Sent), m.TimeoutCount, m.DNSErrorCount, m.BackpressureSkipCount)
			fmt.Fprintf(&b, "## Conclusione\n\n- Confidence: **%s**\n- Possibile falso positivo: **%v**\n- Conclusione: %s\n- Motivo: %s\n\n", markdownCell(dec.Confidence), dec.PossibleSelfInduced, markdownCell(dec.Conclusion), markdownCell(dec.Reason))
		}
	} else {
		summary := s.ReliabilitySummary()
		fmt.Fprintf(&b, "## Riepilogo\n\n| Metrica | Valore |\n|---|---:|\n")
		for _, k := range []string{"total", "highConfidence", "mediumConfidence", "lowConfidence", "unverified", "possibleSelfInducedLoss", "confirmedLossTargets", "suspiciousLossTargets"} {
			fmt.Fprintf(&b, "| %s | %v |\n", k, summary[k])
		}
	}
	return []byte(b.String()), fmt.Sprintf("TargetReliabilityReport_%s.md", time.Now().Format("20060102_150405"))
}

func (s *AppState) ExportReliabilityCSV() ([]byte, string) {
	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write([]string{"Nome", "Host", "Gruppo", "Sent", "Recv", "Lost", "LossRaw", "LossAvailable", "Timeout", "DNS", "SchedulerSkip", "Backpressure", "ExpiredBeforeSend", "NoSample", "Confidence", "Classificazione", "Conclusione"})
	for _, m := range s.LatencySnapshots(false) {
		dec := reliabilityDecisionForSnapshot(m)
		_ = w.Write([]string{csvSafe(m.Name), csvSafe(m.Host), csvSafe(m.Group), fmt.Sprint(m.Sent), fmt.Sprint(m.Received), fmt.Sprint(rawLostPackets(m.Sent, m.Received)), FormatPercent(m.LossPercent, 1), fmt.Sprint(m.LossAvailable), fmt.Sprint(m.TimeoutCount), fmt.Sprint(m.DNSErrorCount), fmt.Sprint(m.SchedulerSkipCount), fmt.Sprint(m.BackpressureSkipCount), fmt.Sprint(m.ExpiredBeforeSendCount), fmt.Sprint(m.NoSampleCount), csvSafe(dec.Confidence), csvSafe(m.PacketLossClassification), csvSafe(dec.Conclusion)})
	}
	w.Flush()
	return buf.Bytes(), fmt.Sprintf("ReliabilityInventory_%s.csv", time.Now().Format("20060102_150405"))
}
