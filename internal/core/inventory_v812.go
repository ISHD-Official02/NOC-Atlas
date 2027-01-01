package core

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// v8.1.3 inventory/CSV visibility audit. These helpers intentionally do not
// touch ICMP/WinMTR/scheduler logic: they only explain target counts.

func isIPv4Literal(host string) bool {
	ip := net.ParseIP(strings.TrimSpace(host))
	return ip != nil && ip.To4() != nil
}

type CSVImportAudit struct {
	Filename           string         `json:"filename,omitempty"`
	ImportedAt         time.Time      `json:"importedAt,omitempty"`
	RowsRead           int            `json:"rowsRead"`
	ValidTargets       int            `json:"validTargets"`
	Imported           int            `json:"imported"`
	Updated            int            `json:"updated"`
	NewTargets         int            `json:"newTargets"`
	Duplicates         int            `json:"duplicates"`
	DuplicatesInCSV    int            `json:"duplicatesInCsv"`
	DuplicatesExisting int            `json:"duplicatesExisting"`
	Skipped            int            `json:"skipped"`
	InvalidRows        int            `json:"invalidRows"`
	IPv4Targets        int            `json:"ipv4Targets"`
	FQDNTargets        int            `json:"fqdnTargets"`
	SuspiciousIPs      int            `json:"suspiciousIps"`
	IntervalSec        int            `json:"intervalSec,omitempty"`
	GroupsDetected     int            `json:"groupsDetected"`
	NamesPreserved     int            `json:"namesPreserved"`
	EnabledTargets     int            `json:"enabledTargets"`
	ScheduledTargets   int            `json:"scheduledTargets"`
	ProfileHint        string         `json:"profileHint,omitempty"`
	Warnings           []string       `json:"warnings,omitempty"`
	Errors             []string       `json:"errors,omitempty"`
	Groups             map[string]int `json:"groups,omitempty"`
}

func (s *AppState) lastImportAuditFile() string {
	return filepath.Join(s.dataDir, "settings", "last_import_audit.json")
}

func (s *AppState) writeLastImportAudit(a CSVImportAudit) {
	if a.ImportedAt.IsZero() {
		a.ImportedAt = time.Now()
	}
	_ = writeJSONAtomic(s.lastImportAuditFile(), a)
}

func (s *AppState) LastImportAudit() CSVImportAudit {
	var a CSVImportAudit
	_ = s.readJSONWithBackup(s.lastImportAuditFile(), &a)
	if a.Groups == nil {
		a.Groups = map[string]int{}
	}
	return a
}

func (s *AppState) TargetInventory(q, state, group string) map[string]any {
	return s.targetInventory(s.LatencySnapshots(false), q, state, group)
}

func (s *AppState) targetInventory(snaps []MonitorSnapshot, q, state, group string) map[string]any {
	q = strings.ToLower(strings.TrimSpace(q))
	state = strings.TrimSpace(state)
	group = strings.TrimSpace(group)

	var total, enabled, disabled, scheduled, unscheduled, visible, hidden int
	var rendered int
	groups := map[string]map[string]int{}
	rows := make([]map[string]any, 0, len(snaps))
	activeFilters := []string{}
	if q != "" {
		activeFilters = append(activeFilters, "ricerca="+q)
	}
	if state != "" && !strings.EqualFold(state, "all") {
		activeFilters = append(activeFilters, "stato="+state)
	}
	if group != "" && !strings.EqualFold(group, "all") {
		activeFilters = append(activeFilters, "gruppo="+group)
	}

	for _, m := range snaps {
		total++
		g := strings.TrimSpace(m.Group)
		if g == "" {
			g = "Senza gruppo"
		}
		if groups[g] == nil {
			groups[g] = map[string]int{"total": 0, "enabled": 0, "disabled": 0, "scheduled": 0, "visible": 0, "hiddenByFilters": 0}
		}
		groups[g]["total"]++
		if m.Enabled {
			enabled++
			groups[g]["enabled"]++
			if m.Running {
				scheduled++
				groups[g]["scheduled"]++
			} else {
				unscheduled++
			}
		} else {
			disabled++
			groups[g]["disabled"]++
		}

		match := true
		if q != "" {
			hay := strings.ToLower(strings.Join([]string{m.Name, m.Host, m.Group, m.Tags, m.State}, " "))
			match = strings.Contains(hay, q)
		}
		if match && state != "" && !strings.EqualFold(state, "all") {
			match = strings.EqualFold(m.State, state)
		}
		if match && group != "" && !strings.EqualFold(group, "all") {
			match = strings.EqualFold(m.Group, group)
		}
		if match {
			visible++
			groups[g]["visible"]++
		} else {
			hidden++
			groups[g]["hiddenByFilters"]++
		}
		if len(rows) < 500 {
			rows = append(rows, map[string]any{"id": m.ID, "name": m.Name, "host": m.Host, "group": m.Group, "enabled": m.Enabled, "scheduled": m.Enabled && m.Running, "visible": match, "state": m.State, "lastCheck": m.LastCheck, "nextCheck": m.NextCheck, "latencyMs": m.LastLatencyMs, "loss": m.LossPercent})
		}
	}
	if visible < 40 {
		rendered = visible
	} else {
		rendered = 40
	}
	groupRows := []map[string]any{}
	for name, vals := range groups {
		row := map[string]any{"name": name}
		for k, v := range vals {
			row[k] = v
		}
		groupRows = append(groupRows, row)
	}
	sort.Slice(groupRows, func(i, j int) bool { return fmt.Sprint(groupRows[i]["name"]) < fmt.Sprint(groupRows[j]["name"]) })

	audit := s.LastImportAudit()
	return map[string]any{
		"totalTargets":          total,
		"enabledTargets":        enabled,
		"disabledTargets":       disabled,
		"scheduledTargets":      scheduled,
		"unscheduledTargets":    unscheduled,
		"visibleTargets":        visible,
		"filteredTargets":       hidden,
		"hiddenByFilters":       hidden,
		"renderedTargets":       rendered,
		"virtualizedListActive": total > rendered,
		"activeFilters":         activeFilters,
		"groupsCount":           len(groups),
		"groupBreakdown":        groupRows,
		"targets":               rows,
		"lastCsvFilename":       audit.Filename,
		"lastCsvImportedAt":     audit.ImportedAt,
		"lastCsvRows":           audit.RowsRead,
		"lastCsvValidTargets":   audit.ValidTargets,
		"lastCsvImported":       audit.Imported,
		"lastCsvUpdated":        audit.Updated,
		"lastCsvNewTargets":     audit.NewTargets,
		"lastCsvDuplicates":     audit.Duplicates,
		"lastCsvSkipped":        audit.Skipped,
		"lastCsvInvalidRows":    audit.InvalidRows,
		"lastCsvIntervalSec":    audit.IntervalSec,
		"lastCsvGroupsDetected": audit.GroupsDetected,
		"lastCsvProfileHint":    audit.ProfileHint,
		"lastImportAudit":       audit,
		"updated":               time.Now(),
	}
}

func (s *AppState) ExportTargetInventoryMarkdown(q, state, group string) ([]byte, string) {
	inv := s.TargetInventory(q, state, group)
	var b strings.Builder
	fmt.Fprintf(&b, "# Target Inventory Visibility Report\n\n")
	fmt.Fprintf(&b, "Generato: %s\n\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(&b, "- Totali: %v\n", inv["totalTargets"])
	fmt.Fprintf(&b, "- Abilitati: %v\n", inv["enabledTargets"])
	fmt.Fprintf(&b, "- Schedulati: %v\n", inv["scheduledTargets"])
	fmt.Fprintf(&b, "- Visibili dopo filtri: %v\n", inv["visibleTargets"])
	fmt.Fprintf(&b, "- Nascosti da filtri: %v\n", inv["hiddenByFilters"])
	fmt.Fprintf(&b, "- Renderizzati ora: %v\n", inv["renderedTargets"])
	fmt.Fprintf(&b, "- Ultimo CSV: %v\n", inv["lastCsvFilename"])
	fmt.Fprintf(&b, "- Righe CSV lette: %v\n", inv["lastCsvRows"])
	fmt.Fprintf(&b, "- Target CSV validi: %v\n", inv["lastCsvValidTargets"])
	fmt.Fprintf(&b, "- Target importati/aggiornati: %v\n", inv["lastCsvImported"])
	fmt.Fprintf(&b, "- Duplicati CSV: %v\n", inv["lastCsvDuplicates"])
	fmt.Fprintf(&b, "- Scartati CSV: %v\n\n", inv["lastCsvSkipped"])
	fmt.Fprintf(&b, "## Target\n\n")
	fmt.Fprintf(&b, "| Nome | Host | Gruppo | Enabled | Scheduled | Visible | Stato | Last check | Next check |\n")
	fmt.Fprintf(&b, "|---|---|---|---:|---:|---:|---|---|---|\n")
	for _, row := range inv["targets"].([]map[string]any) {
		fmt.Fprintf(&b, "| %s | %s | %s | %v | %v | %v | %s | %v | %v |\n", markdownCell(fmt.Sprint(row["name"])), markdownCell(fmt.Sprint(row["host"])), markdownCell(fmt.Sprint(row["group"])), row["enabled"], row["scheduled"], row["visible"], markdownCell(fmt.Sprint(row["state"])), row["lastCheck"], row["nextCheck"])
	}
	return []byte(b.String()), fmt.Sprintf("TargetInventory_%s.md", time.Now().Format("20060102_150405"))
}

func (s *AppState) ExportTargetInventoryCSV(q, state, group string) ([]byte, string) {
	inv := s.TargetInventory(q, state, group)
	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write([]string{"Name", "Host", "Group", "Enabled", "Scheduled", "Visible", "State", "LastCheck", "NextCheck", "LatencyMs", "LossPercent"})
	for _, row := range inv["targets"].([]map[string]any) {
		_ = w.Write([]string{csvSafe(fmt.Sprint(row["name"])), csvSafe(fmt.Sprint(row["host"])), csvSafe(fmt.Sprint(row["group"])), fmt.Sprint(row["enabled"]), fmt.Sprint(row["scheduled"]), fmt.Sprint(row["visible"]), csvSafe(fmt.Sprint(row["state"])), fmt.Sprint(row["lastCheck"]), fmt.Sprint(row["nextCheck"]), fmt.Sprint(row["latencyMs"]), fmt.Sprint(row["loss"])})
	}
	w.Flush()
	return buf.Bytes(), fmt.Sprintf("TargetInventory_%s.csv", time.Now().Format("20060102_150405"))
}
