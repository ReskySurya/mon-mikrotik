package alerts

import (
	"time"
)

// Alert severity levels
const (
	SeverityInfo     = "info"
	SeverityWarning  = "warning"
	SeverityCritical = "critical"
)

// Alert types
const (
	AlertTypeHighCPU       = "high_cpu"
	AlertTypeHighMemory    = "high_memory"
	AlertTypeInterfaceDown = "interface_down"
	AlertTypeNetwatchDown  = "netwatch_down"
	AlertTypeLinkDown      = "link_down"
	AlertTypeHighError     = "high_error"
	AlertTypeISPDown       = "isp_down"
	AlertTypeRouterOffline = "router_offline"
)

// Alert represents an alert instance
type Alert struct {
	ID              string     `json:"id"`
	RouterHost      string     `json:"router_host"`
	AlertType       string     `json:"alert_type"`
	Severity        string     `json:"severity"`
	Title           string     `json:"title"`
	Message         string     `json:"message"`
	Source          string     `json:"source,omitempty"`        // Interface name, netwatch target, etc.
	CurrentValue    float64    `json:"current_value,omitempty"` // Current CPU %, etc.
	Threshold       float64    `json:"threshold,omitempty"`     // Threshold that was exceeded
	FirstSeen       time.Time  `json:"first_seen"`
	LastSeen        time.Time  `json:"last_seen"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
	OccurrenceCount int        `json:"occurrence_count"`
	Acknowledged    bool       `json:"acknowledged"`
	AckedAt         *time.Time `json:"acked_at,omitempty"`
	AckedBy         string     `json:"acked_by,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// IsActive returns true if alert is not resolved
func (a *Alert) IsActive() bool {
	return a.ResolvedAt == nil
}

// Router represents a monitored router
type Router struct {
	Host                string     `json:"host"`
	Name                string     `json:"name"`
	Username            string     `json:"username"`
	Password            string     `json:"password,omitempty"` // Omit in JSON responses
	Enabled             bool       `json:"enabled"`
	WANInterface        string     `json:"wan_interface,omitempty"`
	MonitoredInterfaces []string   `json:"monitored_interfaces,omitempty"`
	CheckInterval       int        `json:"check_interval"` // seconds
	LastCheck           *time.Time `json:"last_check,omitempty"`
	Status              string     `json:"status"` // online, offline, unknown
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// RouterInput is used for adding/updating routers (includes password)
type RouterInput struct {
	Host                string   `json:"host"`
	Name                string   `json:"name"`
	Username            string   `json:"username"`
	Password            string   `json:"password"`
	Enabled             *bool    `json:"enabled,omitempty"`
	WANInterface        string   `json:"wan_interface,omitempty"`
	MonitoredInterfaces []string `json:"monitored_interfaces,omitempty"`
	CheckInterval       *int     `json:"check_interval,omitempty"`
}

// AlertConfig contains alert thresholds for a router
type AlertConfig struct {
	RouterHost              string  `json:"router_host"`
	CPUWarningThreshold     float64 `json:"cpu_warning_threshold"`
	CPUCriticalThreshold    float64 `json:"cpu_critical_threshold"`
	MemoryWarningThreshold  float64 `json:"memory_warning_threshold"`
	MemoryCriticalThreshold float64 `json:"memory_critical_threshold"`
	AlertsEnabled           bool    `json:"alerts_enabled"`
}

// DefaultAlertConfig returns default alert configuration
func DefaultAlertConfig(routerHost string) *AlertConfig {
	return &AlertConfig{
		RouterHost:              routerHost,
		CPUWarningThreshold:     80,
		CPUCriticalThreshold:    95,
		MemoryWarningThreshold:  85,
		MemoryCriticalThreshold: 95,
		AlertsEnabled:           true,
	}
}

// AlertStats contains alert statistics
type AlertStats struct {
	TotalActive    int            `json:"total_active"`
	TotalResolved  int            `json:"total_resolved"`
	BySeverity     map[string]int `json:"by_severity"`
	ByType         map[string]int `json:"by_type"`
	ByRouter       map[string]int `json:"by_router"`
	Acknowledged   int            `json:"acknowledged"`
	Unacknowledged int            `json:"unacknowledged"`
}

// AlertFilter is used for querying alerts
type AlertFilter struct {
	RouterHost       string `json:"router_host,omitempty"`
	AlertType        string `json:"alert_type,omitempty"`
	Severity         string `json:"severity,omitempty"`
	ActiveOnly       bool   `json:"active_only"`
	ResolvedOnly     bool   `json:"resolved_only"`
	AcknowledgedOnly bool   `json:"acknowledged_only"`
	Limit            int    `json:"limit,omitempty"`
	Offset           int    `json:"offset,omitempty"`
}
