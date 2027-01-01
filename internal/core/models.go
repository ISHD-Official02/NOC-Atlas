package core

import "time"

type Settings struct {
	Language                      string   `json:"language"`
	LayoutMode                    string   `json:"layoutMode"`
	UITheme                       string   `json:"uiTheme"`
	SidebarMode                   string   `json:"sidebarMode"`
	SidebarWidthPx                int      `json:"sidebarWidthPx"`
	DefaultLatencyIntervalSec     int      `json:"defaultLatencyIntervalSec"`
	MaxConcurrentPings            int      `json:"maxConcurrentPings"`
	UIRefreshMs                   int      `json:"uiRefreshMs"`
	HistoryLimit                  int      `json:"historyLimit"`
	InMemoryHistoryPoints         int      `json:"inMemoryHistoryPoints"`
	EventMemoryLimit              int      `json:"eventMemoryLimit"`
	MTRHistoryMemoryLimit         int      `json:"mtrHistoryMemoryLimit"`
	MTRCompletedRetentionMin      int      `json:"mtrCompletedRetentionMin"`
	LogRetentionDays              int      `json:"logRetentionDays"`
	MaxLANClients                 int      `json:"maxLanClients"`
	PerformanceProfile            string   `json:"performanceProfile"`
	ReliabilityMode               bool     `json:"reliabilityMode"`
	HighLatencyMs                 int      `json:"highLatencyMs"`
	LossThreshold                 int      `json:"lossThreshold"`
	AlertAfterFailures            int      `json:"alertAfterFailures"`
	AlertCooldownSec              int      `json:"alertCooldownSec"`
	EnableSound                   bool     `json:"enableSound"`
	MaxConcurrentMTR              int      `json:"maxConcurrentMtr"`
	GraphPoints                   int      `json:"graphPoints"`
	ChartXAxisMode                string   `json:"chartXAxisMode"`
	ChartYAxisMode                string   `json:"chartYAxisMode"`
	MonitorView                   string   `json:"monitorView"`
	StandardColumns               []string `json:"standardColumns,omitempty"`
	AdvancedColumns               []string `json:"advancedColumns,omitempty"`
	MonitorSort                   string   `json:"monitorSort,omitempty"`
	MTRTableLayout                string   `json:"mtrTableLayout,omitempty"`
	MTRCompactRows                bool     `json:"mtrCompactRows,omitempty"`
	MTRPanelsCollapsed            bool     `json:"mtrPanelsCollapsed,omitempty"`
	SaveLatencyHistory            bool     `json:"saveLatencyHistory"`
	HistoryRetentionDays          int      `json:"historyRetentionDays"`
	CompactOldHistory             bool     `json:"compactOldHistory"`
	DashboardAccessMode           string   `json:"dashboardAccessMode"`
	DashboardBindIP               string   `json:"dashboardBindIp"`
	DashboardPort                 int      `json:"dashboardPort"`
	DashboardTransportMode        string   `json:"dashboardTransportMode"`
	DashboardHTTPSEnabled         bool     `json:"dashboardHttpsEnabled"`
	DashboardHTTPSPort            int      `json:"dashboardHttpsPort"`
	DashboardTLSCertFile          string   `json:"dashboardTlsCertFile,omitempty"`
	DashboardTLSKeyFile           string   `json:"dashboardTlsKeyFile,omitempty"`
	DashboardSessionTimeoutMin    int      `json:"dashboardSessionTimeoutMin"`
	DashboardRequireAuth          bool     `json:"dashboardRequireAuth"`
	DashboardAdminPasswordHash    string   `json:"dashboardAdminPasswordHash,omitempty"`
	DashboardAdminPasswordSalt    string   `json:"dashboardAdminPasswordSalt,omitempty"`
	DashboardReadOnlyPasswordHash string   `json:"dashboardReadOnlyPasswordHash,omitempty"`
	DashboardReadOnlyPasswordSalt string   `json:"dashboardReadOnlyPasswordSalt,omitempty"`
	DashboardAdminPassword        string   `json:"dashboardAdminPassword,omitempty"`
	DashboardReadOnlyPassword     string   `json:"dashboardReadOnlyPassword,omitempty"`
	EnableAutoTrace               bool     `json:"enableAutoTrace"`
	MaxConcurrentAutoTrace        int      `json:"maxConcurrentAutoTrace"`
	MobileNavMode                 string   `json:"mobileNavMode"`
}

type LatencyViewState struct {
	SelectedMonitorID string    `json:"selectedMonitorId"`
	SelectedPeriod    string    `json:"selectedPeriod"`
	AnimationMode     string    `json:"animationMode"`
	ShowAdvanced      bool      `json:"showAdvanced"`
	LastOpenedAt      time.Time `json:"lastOpenedAt"`
	Message           string    `json:"message,omitempty"`
}

type PathsInfo struct {
	DataDir    string `json:"dataDir"`
	ExportDir  string `json:"exportDir"`
	ReportsDir string `json:"reportsDir"`
	BackupDir  string `json:"backupDir"`
	LogDir     string `json:"logDir"`
}

type MonitorConfig struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Host              string `json:"host"`
	Group             string `json:"group"`
	Tags              string `json:"tags"`
	Notes             string `json:"notes"`
	IntervalMs        int    `json:"intervalMs"`
	UseGlobalInterval bool   `json:"useGlobalInterval"`
	TimeoutMs         int    `json:"timeoutMs"`
	PacketSize        int    `json:"packetSize"`
	HighLatencyMs     int    `json:"highLatencyMs"`
	LossThreshold     int    `json:"lossThreshold"`
	Mode              string `json:"mode"`
	Enabled           bool   `json:"enabled"`
}

type HistoryPoint struct {
	Time                  time.Time `json:"time"`
	MonitorID             string    `json:"monitorId,omitempty"`
	MonitorName           string    `json:"monitorName,omitempty"`
	Host                  string    `json:"host,omitempty"`
	SampleTimestamp       time.Time `json:"sampleTimestamp,omitempty"`
	ScheduledAt           time.Time `json:"scheduledAt,omitempty"`
	SentAt                time.Time `json:"sentAt,omitempty"`
	ReceivedAt            time.Time `json:"receivedAt,omitempty"`
	CompletedAt           time.Time `json:"completedAt,omitempty"`
	Latency               int64     `json:"latency"`
	LatencyExactMs        float64   `json:"latencyExactMs,omitempty"`
	RTTSource             string    `json:"rttSource,omitempty"`
	MinMs                 int64     `json:"minMs,omitempty"`
	MinExactMs            float64   `json:"minExactMs,omitempty"`
	AvgMs                 int64     `json:"avgMs,omitempty"`
	AvgExactMs            float64   `json:"avgExactMs,omitempty"`
	MaxMs                 int64     `json:"maxMs,omitempty"`
	MaxExactMs            float64   `json:"maxExactMs,omitempty"`
	Status                string    `json:"status"`
	Loss                  float64   `json:"loss"`
	Jitter                int64     `json:"jitter"`
	JitterExactMs         float64   `json:"jitterExactMs,omitempty"`
	Sent                  uint64    `json:"sent,omitempty"`
	Received              uint64    `json:"received,omitempty"`
	Lost                  uint64    `json:"lost,omitempty"`
	RawSampleVersion      int       `json:"rawSampleVersion,omitempty"`
	ICMPSent              bool      `json:"icmpSent,omitempty"`
	ICMPReceived          bool      `json:"icmpReceived,omitempty"`
	TimeoutAfterSend      bool      `json:"timeoutAfterSend,omitempty"`
	DNSError              bool      `json:"dnsError,omitempty"`
	SchedulerSkip         bool      `json:"schedulerSkip,omitempty"`
	BackpressureSkip      bool      `json:"backpressureSkip,omitempty"`
	NoSample              bool      `json:"noSample,omitempty"`
	ExpiredBeforeSend     bool      `json:"expiredBeforeSend,omitempty"`
	LateSample            bool      `json:"lateSample,omitempty"`
	SchedulerDelayMs      int64     `json:"schedulerDelayMs,omitempty"`
	WorkerDelayMs         int64     `json:"workerDelayMs,omitempty"`
	QueueDelayMs          int64     `json:"queueDelayMs,omitempty"`
	MeasurementConfidence string    `json:"measurementConfidence,omitempty"`
	ReliabilityReason     string    `json:"reliabilityReason,omitempty"`
	SelfInducedFlag       bool      `json:"selfInducedFlag,omitempty"`
	Error                 string    `json:"error,omitempty"`
	IntervalSec           int       `json:"intervalSec,omitempty"`
	IPFamily              string    `json:"ipFamily,omitempty"`
}

type MonitorSnapshot struct {
	Uptime24h           float64    `json:"uptime24h"`
	Uptime7d            float64    `json:"uptime7d"`
	Uptime30d           float64    `json:"uptime30d"`
	Uptime24hAvailable  bool       `json:"uptime24hAvailable"`
	Uptime7dAvailable   bool       `json:"uptime7dAvailable"`
	Uptime30dAvailable  bool       `json:"uptime30dAvailable"`
	HistoryWindowScope  string     `json:"historyWindowScope"`
	ResidentHistoryFrom *time.Time `json:"residentHistoryFrom,omitempty"`
	ResidentHistoryTo   *time.Time `json:"residentHistoryTo,omitempty"`
	MonitorConfig
	Running                     bool           `json:"running"`
	State                       string         `json:"state"`
	ResolvedIP                  string         `json:"resolvedIp"`
	IPFamily                    string         `json:"ipFamily"`
	LastLatencyMs               int64          `json:"lastLatencyMs"`
	LastLatencyExactMs          float64        `json:"lastLatencyExactMs,omitempty"`
	CurrentRTTAvailable         bool           `json:"currentRttAvailable"`
	RTTSource                   string         `json:"rttSource,omitempty"`
	CurrentJitterAvailable      bool           `json:"currentJitterAvailable"`
	JitterSamples               uint64         `json:"jitterSamples"`
	AvgLatencyMs                int64          `json:"avgLatencyMs"`
	AvgLatencyExactMs           float64        `json:"avgLatencyExactMs,omitempty"`
	MinLatencyMs                int64          `json:"minLatencyMs"`
	MinLatencyExactMs           float64        `json:"minLatencyExactMs,omitempty"`
	MaxLatencyMs                int64          `json:"maxLatencyMs"`
	MaxLatencyExactMs           float64        `json:"maxLatencyExactMs,omitempty"`
	AvgLatency5MinMs            int64          `json:"avgLatency5MinMs"`
	AvgLatency5MinExactMs       *float64       `json:"avgLatency5MinExactMs"`
	AvgLatency1HourMs           int64          `json:"avgLatency1HourMs"`
	AvgLatency1HourExactMs      *float64       `json:"avgLatency1HourExactMs"`
	AvgLatency6HourMs           int64          `json:"avgLatency6HourMs"`
	AvgLatency6HourExactMs      *float64       `json:"avgLatency6HourExactMs"`
	AvgLatency24HourMs          int64          `json:"avgLatency24HourMs"`
	AvgLatency24HourExactMs     *float64       `json:"avgLatency24HourExactMs"`
	JitterMs                    int64          `json:"jitterMs"`
	JitterExactMs               float64        `json:"jitterExactMs,omitempty"`
	AvgJitterMs                 int64          `json:"avgJitterMs"`
	AvgJitterExactMs            float64        `json:"avgJitterExactMs,omitempty"`
	MaxJitterMs                 int64          `json:"maxJitterMs"`
	MaxJitterExactMs            float64        `json:"maxJitterExactMs,omitempty"`
	LossPercent                 float64        `json:"lossPercent"`
	Loss5Min                    float64        `json:"loss5Min"`
	Loss1Hour                   float64        `json:"loss1Hour"`
	Loss6Hour                   float64        `json:"loss6Hour"`
	Loss24Hour                  float64        `json:"loss24Hour"`
	Loss5MinAvailable           bool           `json:"loss5MinAvailable"`
	Loss1HourAvailable          bool           `json:"loss1HourAvailable"`
	Loss6HourAvailable          bool           `json:"loss6HourAvailable"`
	Loss24HourAvailable         bool           `json:"loss24HourAvailable"`
	Sent                        uint64         `json:"sent"`
	Received                    uint64         `json:"received"`
	TimeoutConsecutive          int            `json:"timeoutConsecutive"`
	TimeoutCount                uint64         `json:"timeoutCount,omitempty"`
	DNSErrorConsecutive         int            `json:"dnsErrorConsecutive"`
	DNSErrorCount               uint64         `json:"dnsErrorCount,omitempty"`
	SchedulerSkipCount          uint64         `json:"schedulerSkipCount,omitempty"`
	BackpressureSkipCount       uint64         `json:"backpressureSkipCount,omitempty"`
	LateSampleCount             uint64         `json:"lateSampleCount,omitempty"`
	ExpiredBeforeSendCount      uint64         `json:"expiredBeforeSendCount,omitempty"`
	NoSampleCount               uint64         `json:"noSampleCount,omitempty"`
	LossAvailable               bool           `json:"lossAvailable"`
	RawLostPackets              uint64         `json:"rawLostPackets,omitempty"`
	PacketLossClassification    string         `json:"packetLossClassification,omitempty"`
	PacketLossConclusion        string         `json:"packetLossConclusion,omitempty"`
	LastScheduledAt             time.Time      `json:"lastScheduledAt,omitempty"`
	LastSentAt                  time.Time      `json:"lastSentAt,omitempty"`
	LastReceivedAt              time.Time      `json:"lastReceivedAt,omitempty"`
	LastCompletedAt             time.Time      `json:"lastCompletedAt,omitempty"`
	SchedulerDelayMs            int64          `json:"schedulerDelayMs,omitempty"`
	MaxSchedulerDelayMs         int64          `json:"maxSchedulerDelayMs,omitempty"`
	MeasurementConfidence       string         `json:"measurementConfidence,omitempty"`
	MeasurementConfidenceReason string         `json:"measurementConfidenceReason,omitempty"`
	PossibleSelfInducedLoss     bool           `json:"possibleSelfInducedLoss,omitempty"`
	DownEvents                  int            `json:"downEvents"`
	UptimePercent               float64        `json:"uptimePercent"`
	Downtime                    string         `json:"downtime"`
	LastCheck                   time.Time      `json:"lastCheck"`
	NextCheck                   time.Time      `json:"nextCheck"`
	EffectiveIntervalSec        int            `json:"effectiveIntervalSec"`
	LastError                   string         `json:"lastError"`
	CurrentDuration             string         `json:"currentDuration"`
	StateSince                  time.Time      `json:"stateSince"`
	HealthScore                 int            `json:"healthScore"`
	HealthStatus                string         `json:"healthStatus"`
	HealthIssue                 string         `json:"healthIssue"`
	History                     []HistoryPoint `json:"history,omitempty"`
}

type LatencyHistoryStatus struct {
	Enabled         bool      `json:"enabled"`
	MonitorID       string    `json:"monitorId,omitempty"`
	RetentionDays   int       `json:"retentionDays"`
	LastSave        time.Time `json:"lastSave,omitempty"`
	AvailableFrom   time.Time `json:"availableFrom,omitempty"`
	AvailableTo     time.Time `json:"availableTo,omitempty"`
	AvailablePeriod string    `json:"availablePeriod"`
	PointCount      int       `json:"pointCount"`
	StoragePath     string    `json:"storagePath"`
	Message         string    `json:"message,omitempty"`
}

type HistoryBucket struct {
	Start                   time.Time `json:"start"`
	End                     time.Time `json:"end"`
	Sent                    uint64    `json:"sent"`
	Received                uint64    `json:"received"`
	LossPercent             float64   `json:"lossPercent"`
	MinLatencyMs            int64     `json:"minLatencyMs"`
	MinLatencyExactMs       float64   `json:"minLatencyExactMs,omitempty"`
	AvgLatencyMs            int64     `json:"avgLatencyMs"`
	AvgLatencyExactMs       float64   `json:"avgLatencyExactMs,omitempty"`
	MaxLatencyMs            int64     `json:"maxLatencyMs"`
	MaxLatencyExactMs       float64   `json:"maxLatencyExactMs,omitempty"`
	MaxLatencyAt            time.Time `json:"maxLatencyAt,omitzero"`
	FirstTimeoutAt          time.Time `json:"firstTimeoutAt,omitzero"`
	FirstDNSAt              time.Time `json:"firstDnsAt,omitzero"`
	FirstSampleAt           time.Time `json:"firstSampleAt,omitzero"`
	LastSampleAt            time.Time `json:"lastSampleAt,omitzero"`
	LastValidAt             time.Time `json:"lastValidAt,omitzero"`
	LastValidLatencyExactMs float64   `json:"lastValidLatencyExactMs"`
	SampleCount             uint64    `json:"sampleCount,omitempty"`
	MissingCount            uint64    `json:"missingCount,omitempty"`
	JitterSamples           uint64    `json:"jitterSamples"`
	AvgJitterMs             int64     `json:"avgJitterMs"`
	AvgJitterExactMs        float64   `json:"avgJitterExactMs,omitempty"`
	MaxJitterMs             int64     `json:"maxJitterMs"`
	MaxJitterExactMs        float64   `json:"maxJitterExactMs,omitempty"`
	Status                  string    `json:"status"`
	DowntimeSeconds         int64     `json:"downtimeSeconds"`
	TimeoutCount            int       `json:"timeoutCount"`
	TimeoutAfterSend        int       `json:"timeoutAfterSend"`
	DNSErrorCount           int       `json:"dnsErrorCount"`
	SchedulerSkipCount      int       `json:"schedulerSkipCount"`
	BackpressureSkip        int       `json:"backpressureSkipCount"`
	NoSampleCount           int       `json:"noSampleCount"`
	ExpiredBeforeSend       int       `json:"expiredBeforeSend"`
	LateSampleCount         int       `json:"lateSampleCount"`
	PacketLossAvailable     bool      `json:"packetLossAvailable"`
	ScheduledAt             time.Time `json:"scheduledAt,omitzero"`
	SentAt                  time.Time `json:"sentAt,omitzero"`
	ReceivedAt              time.Time `json:"receivedAt,omitzero"`
	CompletedAt             time.Time `json:"completedAt,omitzero"`
	SampleTimestamp         time.Time `json:"sampleTimestamp,omitzero"`
	SchedulerDelayMs        int64     `json:"schedulerDelayMs,omitempty"`
	MeasurementConfidence   string    `json:"measurementConfidence,omitempty"`
}

type HistorySummary struct {
	MinLatencyExactMs   float64 `json:"minLatencyExactMs"`
	AvgLatencyExactMs   float64 `json:"avgLatencyExactMs"`
	MaxLatencyExactMs   float64 `json:"maxLatencyExactMs"`
	AvgJitterExactMs    float64 `json:"avgJitterExactMs"`
	MaxJitterExactMs    float64 `json:"maxJitterExactMs"`
	Sent                uint64  `json:"sent"`
	Received            uint64  `json:"received"`
	LossPercent         float64 `json:"lossPercent"`
	MinLatencyMs        int64   `json:"minLatencyMs"`
	AvgLatencyMs        int64   `json:"avgLatencyMs"`
	MaxLatencyMs        int64   `json:"maxLatencyMs"`
	AvgJitterMs         int64   `json:"avgJitterMs"`
	MaxJitterMs         int64   `json:"maxJitterMs"`
	UptimePercent       float64 `json:"uptimePercent"`
	DowntimeSeconds     int64   `json:"downtimeSeconds"`
	TimeoutCount        int     `json:"timeoutCount"`
	TimeoutAfterSend    int     `json:"timeoutAfterSend"`
	DNSErrorCount       int     `json:"dnsErrorCount"`
	SchedulerSkipCount  int     `json:"schedulerSkipCount"`
	BackpressureSkip    int     `json:"backpressureSkipCount"`
	NoSampleCount       int     `json:"noSampleCount"`
	ExpiredBeforeSend   int     `json:"expiredBeforeSend"`
	LateSampleCount     int     `json:"lateSampleCount"`
	LatencySamples      int     `json:"latencySamples"`
	JitterSamples       uint64  `json:"jitterSamples"`
	PacketLossAvailable bool    `json:"packetLossAvailable"`
}

type MonitorAnalytics struct {
	Snapshot MonitorSnapshot           `json:"snapshot"`
	Windows  map[string]HistorySummary `json:"windows"`
}

type LatencyOverview struct {
	Total             int      `json:"total"`
	Online            int      `json:"online"`
	Offline           int      `json:"offline"`
	Warning           int      `json:"warning"`
	Paused            int      `json:"paused"`
	AvgLatencyMs      int64    `json:"avgLatencyMs"`
	AvgLatencyExactMs *float64 `json:"avgLatencyExactMs"`
	AvgLoss           float64  `json:"avgLoss"`
	GlobalUptime      float64  `json:"globalUptime"`
	HealthScore       int      `json:"healthScore"`
	HealthStatus      string   `json:"healthStatus"`
	HealthIssue       string   `json:"healthIssue"`
	LastCritical      string   `json:"lastCritical"`
	Running           bool     `json:"running"`
	UptimeApp         string   `json:"uptimeApp"`
	ICMPEngine        string   `json:"icmpEngine"`
}

type StatusMonitorCard struct {
	HistoryWindowScope  string     `json:"historyWindowScope"`
	Uptime24hAvailable  bool       `json:"uptime24hAvailable"`
	Uptime7dAvailable   bool       `json:"uptime7dAvailable"`
	Uptime30dAvailable  bool       `json:"uptime30dAvailable"`
	ResidentHistoryFrom *time.Time `json:"residentHistoryFrom,omitempty"`
	ResidentHistoryTo   *time.Time `json:"residentHistoryTo,omitempty"`
	ID                  string     `json:"id"`
	Name                string     `json:"name"`
	Host                string     `json:"host"`
	Group               string     `json:"group"`
	State               string     `json:"state"`
	Operational         string     `json:"operational"`
	LatencyMs           int64      `json:"latencyMs"`
	Uptime24h           float64    `json:"uptime24h"`
	Uptime7d            float64    `json:"uptime7d"`
	Uptime30d           float64    `json:"uptime30d"`
	Loss24h             float64    `json:"loss24h"`
	JitterMs            int64      `json:"jitterMs"`
	HealthScore         int        `json:"healthScore"`
	LastCheck           time.Time  `json:"lastCheck"`
	LastEvent           string     `json:"lastEvent"`
	Sparkline           []int64    `json:"sparkline,omitempty"`
}

type StatusGroup struct {
	HistoryWindowScope string              `json:"historyWindowScope"`
	Uptime24hSamples   int                 `json:"uptime24hSamples"`
	Name               string              `json:"name"`
	Color              string              `json:"color"`
	Description        string              `json:"description"`
	MonitorCount       int                 `json:"monitorCount"`
	Online             int                 `json:"online"`
	Down               int                 `json:"down"`
	Warning            int                 `json:"warning"`
	Paused             int                 `json:"paused"`
	Uptime24h          float64             `json:"uptime24h"`
	WorstMonitor       string              `json:"worstMonitor"`
	Monitors           []StatusMonitorCard `json:"monitors"`
}

type StatusSummary struct {
	HistoryWindowScope     string        `json:"historyWindowScope"`
	GlobalUptime24hSamples int           `json:"globalUptime24hSamples"`
	HealthScore            int           `json:"healthScore"`
	HealthStatus           string        `json:"healthStatus"`
	HealthIssue            string        `json:"healthIssue,omitempty"`
	HealthReasons          []string      `json:"healthReasons,omitempty"`
	Online                 int           `json:"online"`
	Down                   int           `json:"down"`
	Warning                int           `json:"warning"`
	WarningReal            int           `json:"warningReal,omitempty"`
	WarningGeographic      int           `json:"warningGeographic,omitempty"`
	Paused                 int           `json:"paused"`
	Total                  int           `json:"total"`
	AvgLatencyMs           int64         `json:"avgLatencyMs"`
	AvgLoss                float64       `json:"avgLoss"`
	AvgJitterMs            int64         `json:"avgJitterMs"`
	GlobalUptime24h        float64       `json:"globalUptime24h"`
	CoveragePercent60      float64       `json:"coveragePercent60,omitempty"`
	TargetsLate            int           `json:"targetsLate,omitempty"`
	TargetsNeverTested     int           `json:"targetsNeverTested,omitempty"`
	LastUpdated            time.Time     `json:"lastUpdated"`
	Groups                 []StatusGroup `json:"groups,omitempty"`
	RecentIncidents        []Incident    `json:"recentIncidents,omitempty"`
}

type Incident struct {
	ID               string    `json:"id"`
	MonitorID        string    `json:"monitorId"`
	Monitor          string    `json:"monitor"`
	Host             string    `json:"host"`
	Group            string    `json:"group"`
	Category         string    `json:"category,omitempty"`
	Type             string    `json:"type"`
	Status           string    `json:"status"`
	Severity         string    `json:"severity"`
	StartedAt        time.Time `json:"startedAt"`
	ResolvedAt       time.Time `json:"resolvedAt,omitempty"`
	Duration         string    `json:"duration"`
	Message          string    `json:"message"`
	Reason           string    `json:"reason,omitempty"`
	RawValue         string    `json:"rawValue,omitempty"`
	AppliedThreshold string    `json:"appliedThreshold,omitempty"`
	Metrics          string    `json:"metrics"`
	Acknowledge      bool      `json:"acknowledged"`
}

type UptimeInfo struct {
	MonitorID       string    `json:"monitorId"`
	Period          string    `json:"period"`
	UptimePercent   float64   `json:"uptimePercent"`
	DowntimeSeconds int64     `json:"downtimeSeconds"`
	IncidentCount   int       `json:"incidentCount"`
	LastDowntime    string    `json:"lastDowntime"`
	AverageIncident string    `json:"averageIncident"`
	Timeline        []string  `json:"timeline"`
	LastUpdated     time.Time `json:"lastUpdated"`
}

type GroupInfo struct {
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
}

type Event struct {
	Time      time.Time `json:"time"`
	Level     string    `json:"level"`
	Module    string    `json:"module"`
	MonitorID string    `json:"monitorId,omitempty"`
	Monitor   string    `json:"monitor,omitempty"`
	Status    string    `json:"status,omitempty"`
	Message   string    `json:"message"`
}

type ImportRequest struct {
	Content       string `json:"content"`
	Filename      string `json:"filename,omitempty"`
	MimeType      string `json:"mimeType,omitempty"`
	ContentBase64 string `json:"contentBase64,omitempty"`
}

type ImportResult struct {
	Imported       int            `json:"imported"`
	Skipped        int            `json:"skipped"`
	Errors         []string       `json:"errors"`
	RowsRead       int            `json:"rowsRead,omitempty"`
	ValidTargets   int            `json:"validTargets,omitempty"`
	Updated        int            `json:"updated,omitempty"`
	Duplicates     int            `json:"duplicates,omitempty"`
	IPv4Targets    int            `json:"ipv4Targets,omitempty"`
	FQDNTargets    int            `json:"fqdnTargets,omitempty"`
	SuspiciousIPs  int            `json:"suspiciousIps,omitempty"`
	IntervalSec    int            `json:"intervalSec,omitempty"`
	GroupsDetected int            `json:"groupsDetected,omitempty"`
	NamesPreserved int            `json:"namesPreserved,omitempty"`
	ProfileHint    string         `json:"profileHint,omitempty"`
	Audit          map[string]any `json:"audit,omitempty"`
}

type MTRConfig struct {
	Target     string `json:"target"`
	IntervalMs int    `json:"intervalMs"`
	TimeoutMs  int    `json:"timeoutMs"`
	MaxHops    int    `json:"maxHops"`
	ResolveDNS bool   `json:"resolveDNS"`
	Mode       string `json:"mode"`
	PacketSize int    `json:"packetSize"`
}

type HopSnapshot struct {
	SessionCumulative    bool         `json:"sessionCumulative,omitempty"`
	TraceHop             *HopSnapshot `json:"traceHop,omitempty"`
	Hop                  int          `json:"hop"`
	Hostname             string       `json:"hostname"`
	IP                   string       `json:"ip"`
	LossPercent          float64      `json:"lossPercent"`
	Sent                 uint64       `json:"sent"`
	Received             uint64       `json:"received"`
	BestMs               int64        `json:"bestMs"`
	AvgMs                int64        `json:"avgMs"`
	WorstMs              int64        `json:"worstMs"`
	LastMs               int64        `json:"lastMs"`
	JitterMs             int64        `json:"jitterMs"`
	BestMsExact          float64      `json:"bestMsExact,omitempty"`
	AvgMsExact           float64      `json:"avgMsExact,omitempty"`
	WorstMsExact         float64      `json:"worstMsExact,omitempty"`
	LastMsExact          float64      `json:"lastMsExact,omitempty"`
	JitterMsExact        float64      `json:"jitterMsExact,omitempty"`
	JitterAvailable      bool         `json:"jitterAvailable"`
	Status               string       `json:"status"`
	LastError            string       `json:"lastError"`
	RouteChanges         int          `json:"routeChanges"`
	IsFinalHop           bool         `json:"isFinalHop,omitempty"`
	IntermediateFiltered bool         `json:"intermediateFiltered,omitempty"`
	Interpretation       string       `json:"interpretation,omitempty"`
	// Responders is present only when more than one address answered at this TTL
	// (route change or load balancing): the row counters cover all of them.
	Responders []HopResponder `json:"responders,omitempty"`
}

// HopResponder keeps the replies of one address observed at a TTL. A missing
// reply has no sender, so it stays in the row and is never assigned to one.
type HopResponder struct {
	IP       string    `json:"ip"`
	Received uint64    `json:"received"`
	AvgMs    float64   `json:"avgMs"`
	BestMs   float64   `json:"bestMs"`
	WorstMs  float64   `json:"worstMs"`
	LastSeen time.Time `json:"lastSeen"`
}

type MTRStatus struct {
	HistoricalHops        []HopSnapshot `json:"historicalHops,omitempty"`
	LastRouteChange       time.Time     `json:"lastRouteChange,omitempty"`
	FinalTTLChanges       int           `json:"finalTtlChanges,omitempty"`
	EndToEndMeasured      bool          `json:"endToEndMeasured"`
	EndToEndUnknownCycles uint64        `json:"endToEndUnknownCycles,omitempty"`
	// Probes lost at the TTL of the target in cycles completed by a later TTL.
	EndToEndLostBeforeReply    uint64  `json:"endToEndLostBeforeReply,omitempty"`
	EndToEndPendingProbes      uint64  `json:"endToEndPendingProbes,omitempty"`
	EndToEndUnattributedProbes uint64  `json:"endToEndUnattributedProbes,omitempty"`
	EndToEndAvgJitterMs        float64 `json:"endToEndAvgJitterMs"`
	EndToEndJitterSamples      uint64  `json:"endToEndJitterSamples"`
	EndToEndLastRTTMs          float64 `json:"endToEndLastRttMs"`

	ConfirmedFinalHop         int           `json:"confirmedFinalHop,omitempty"`
	Running                   bool          `json:"running"`
	Target                    string        `json:"target"`
	TargetIP                  string        `json:"targetIp"`
	StartedAt                 time.Time     `json:"startedAt"`
	Duration                  string        `json:"duration"`
	Error                     string        `json:"error"`
	Cycle                     uint64        `json:"cycle"`
	Config                    MTRConfig     `json:"config"`
	Hops                      []HopSnapshot `json:"hops"`
	PacketLoss                float64       `json:"packetLoss"`
	AvgLatencyMs              int64         `json:"avgLatencyMs"`
	BestMs                    int64         `json:"bestMs"`
	WorstMs                   int64         `json:"worstMs"`
	AvgLatencyMsExact         float64       `json:"avgLatencyMsExact,omitempty"`
	BestMsExact               float64       `json:"bestMsExact,omitempty"`
	WorstMsExact              float64       `json:"worstMsExact,omitempty"`
	WorstHop                  int           `json:"worstHop"`
	RouteChanges              int           `json:"routeChanges"`
	FinalHop                  int           `json:"finalHop,omitempty"`
	FinalHopSent              uint64        `json:"finalHopSent,omitempty"`
	FinalHopReceived          uint64        `json:"finalHopReceived,omitempty"`
	FinalHopLoss              float64       `json:"finalHopLoss"`
	EndToEndStatus            string        `json:"endToEndStatus,omitempty"`
	IntermediateFilteredCount int           `json:"intermediateFilteredCount,omitempty"`
	IntermediateWarningCount  int           `json:"intermediateWarningCount,omitempty"`
	RouteDegraded             bool          `json:"routeDegraded,omitempty"`
	RouteOK                   bool          `json:"routeOk,omitempty"`
	WinMTRConfidence          string        `json:"winmtrConfidence,omitempty"`
	WinMTRLoadState           string        `json:"winmtrLoadState,omitempty"`
	WinMTRThrottled           bool          `json:"winmtrThrottled,omitempty"`
	Explanation               string        `json:"explanation,omitempty"`
}

type MTREvent struct {
	Time    time.Time `json:"time"`
	Level   string    `json:"level"`
	Message string    `json:"message"`
}

type MTRSessionInfo struct {
	Name string    `json:"name"`
	Path string    `json:"path"`
	Time time.Time `json:"time"`
	Size int64     `json:"size"`
}

type MTRTargetConfig struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Target     string `json:"target"`
	Group      string `json:"group"`
	IntervalMs int    `json:"intervalMs"`
	TimeoutMs  int    `json:"timeoutMs"`
	MaxHops    int    `json:"maxHops"`
	ResolveDNS bool   `json:"resolveDNS"`
	Mode       string `json:"mode"`
	PacketSize int    `json:"packetSize"`
	Enabled    bool   `json:"enabled"`
}

type MTRTargetSnapshot struct {
	MTRTargetConfig
	Status  MTRStatus  `json:"status"`
	History []MTRPoint `json:"history,omitempty"`
	Events  []MTREvent `json:"events,omitempty"`
}

type MTRPoint struct {
	Time              time.Time `json:"time"`
	AvgLatencyMs      int64     `json:"avgLatencyMs"`
	AvgLatencyMsExact float64   `json:"avgLatencyMsExact,omitempty"`
	PacketLoss        float64   `json:"packetLoss"`
	WorstMs           int64     `json:"worstMs"`
	WorstMsExact      float64   `json:"worstMsExact,omitempty"`
	JitterMs          int64     `json:"jitterMs"`
	JitterMsExact     float64   `json:"jitterMsExact,omitempty"`
	NoReply           bool      `json:"noReply,omitempty"` // the target never answered yet: the RTT fields are not measures
}

type MTRTargetOverview struct {
	Total    int                 `json:"total"`
	Running  int                 `json:"running"`
	Warning  int                 `json:"warning"`
	Loss     int                 `json:"loss"`
	Targets  []MTRTargetSnapshot `json:"targets"`
	ActiveID string              `json:"activeId"`
}
