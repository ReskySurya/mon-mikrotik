package alerts

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"mon-mikrotik/internal/auth"
	"mon-mikrotik/internal/database"

	"github.com/google/uuid"
)

// --- Router Store Operations ---

// CreateRouter adds a new router to the database
func CreateRouter(input *RouterInput) (*Router, error) {
	db := database.GetDB()

	// Set defaults
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	checkInterval := 30
	if input.CheckInterval != nil && *input.CheckInterval > 0 {
		checkInterval = *input.CheckInterval
	}

	// Convert monitored interfaces to JSON
	interfacesJSON := "[]"
	if len(input.MonitoredInterfaces) > 0 {
		bytes, _ := json.Marshal(input.MonitoredInterfaces)
		interfacesJSON = string(bytes)
	}

	now := time.Now()

	// Encrypt password before storing
	encryptedPassword, err := auth.EncryptPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt password: %w", err)
	}

	_, err = db.Exec(`
		INSERT INTO routers (host, name, username, password, enabled, wan_interface, monitored_interfaces, check_interval, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'unknown', ?, ?)
	`, input.Host, input.Name, input.Username, encryptedPassword, enabled, input.WANInterface, interfacesJSON, checkInterval, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to create router: %w", err)
	}

	// Create default alert config
	config := DefaultAlertConfig(input.Host)
	if err := SaveAlertConfig(config); err != nil {
		// Non-fatal, continue
		fmt.Printf("Warning: failed to create default alert config: %v\n", err)
	}

	return GetRouter(input.Host)
}

// GetRouter retrieves a router by host
func GetRouter(host string) (*Router, error) {
	db := database.GetDB()

	var r Router
	var interfacesJSON string
	var lastCheck sql.NullTime

	err := db.QueryRow(`
		SELECT host, name, username, password, enabled, wan_interface, monitored_interfaces, 
		       check_interval, last_check, status, created_at, updated_at
		FROM routers WHERE host = ?
	`, host).Scan(&r.Host, &r.Name, &r.Username, &r.Password, &r.Enabled, &r.WANInterface,
		&interfacesJSON, &r.CheckInterval, &lastCheck, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if lastCheck.Valid {
		r.LastCheck = &lastCheck.Time
	}

	// Parse monitored interfaces
	if interfacesJSON != "" {
		json.Unmarshal([]byte(interfacesJSON), &r.MonitoredInterfaces)
	}

	// Decrypt password
	if r.Password != "" && auth.IsEncrypted(r.Password) {
		decrypted, err := auth.DecryptPassword(r.Password)
		if err == nil {
			r.Password = decrypted
		}
	}

	return &r, nil
}

// GetAllRouters retrieves all routers
func GetAllRouters(enabledOnly bool) ([]Router, error) {
	db := database.GetDB()

	query := `
		SELECT host, name, username, enabled, wan_interface, monitored_interfaces, 
		       check_interval, last_check, status, created_at, updated_at
		FROM routers
	`
	if enabledOnly {
		query += " WHERE enabled = 1"
	}
	query += " ORDER BY name ASC"

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	routers := []Router{}
	for rows.Next() {
		var r Router
		var interfacesJSON string
		var lastCheck sql.NullTime

		err := rows.Scan(&r.Host, &r.Name, &r.Username, &r.Enabled, &r.WANInterface,
			&interfacesJSON, &r.CheckInterval, &lastCheck, &r.Status, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, err
		}

		if lastCheck.Valid {
			r.LastCheck = &lastCheck.Time
		}
		if interfacesJSON != "" {
			json.Unmarshal([]byte(interfacesJSON), &r.MonitoredInterfaces)
		}

		routers = append(routers, r)
	}

	return routers, nil
}

// UpdateRouter updates a router configuration
func UpdateRouter(host string, input *RouterInput) (*Router, error) {
	db := database.GetDB()

	// Build dynamic update
	updates := "updated_at = ?"
	args := []interface{}{time.Now()}

	if input.Name != "" {
		updates += ", name = ?"
		args = append(args, input.Name)
	}
	if input.Username != "" {
		updates += ", username = ?"
		args = append(args, input.Username)
	}
	if input.Password != "" {
		// Encrypt new password
		encryptedPassword, err := auth.EncryptPassword(input.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt password: %w", err)
		}
		updates += ", password = ?"
		args = append(args, encryptedPassword)
	}
	if input.Enabled != nil {
		updates += ", enabled = ?"
		args = append(args, *input.Enabled)
	}
	if input.WANInterface != "" {
		updates += ", wan_interface = ?"
		args = append(args, input.WANInterface)
	}
	if input.MonitoredInterfaces != nil {
		bytes, _ := json.Marshal(input.MonitoredInterfaces)
		updates += ", monitored_interfaces = ?"
		args = append(args, string(bytes))
	}
	if input.CheckInterval != nil {
		updates += ", check_interval = ?"
		args = append(args, *input.CheckInterval)
	}

	args = append(args, host)

	_, err := db.Exec(fmt.Sprintf("UPDATE routers SET %s WHERE host = ?", updates), args...)
	if err != nil {
		return nil, err
	}

	return GetRouter(host)
}

// DeleteRouter removes a router
func DeleteRouter(host string) error {
	db := database.GetDB()
	_, err := db.Exec("DELETE FROM routers WHERE host = ?", host)
	return err
}

// UpdateRouterStatus updates the router's online status
func UpdateRouterStatus(host, status string) error {
	db := database.GetDB()
	_, err := db.Exec("UPDATE routers SET status = ?, last_check = ? WHERE host = ?",
		status, time.Now(), host)
	return err
}

// --- Alert Config Store Operations ---

// SaveAlertConfig saves or updates alert configuration
func SaveAlertConfig(config *AlertConfig) error {
	db := database.GetDB()

	_, err := db.Exec(`
		INSERT OR REPLACE INTO alert_config 
		(router_host, cpu_warning_threshold, cpu_critical_threshold, memory_warning_threshold, memory_critical_threshold, alerts_enabled)
		VALUES (?, ?, ?, ?, ?, ?)
	`, config.RouterHost, config.CPUWarningThreshold, config.CPUCriticalThreshold,
		config.MemoryWarningThreshold, config.MemoryCriticalThreshold, config.AlertsEnabled)
	return err
}

// GetAlertConfig retrieves alert configuration for a router
func GetAlertConfig(routerHost string) (*AlertConfig, error) {
	db := database.GetDB()

	var config AlertConfig
	err := db.QueryRow(`
		SELECT router_host, cpu_warning_threshold, cpu_critical_threshold, 
		       memory_warning_threshold, memory_critical_threshold, alerts_enabled
		FROM alert_config WHERE router_host = ?
	`, routerHost).Scan(&config.RouterHost, &config.CPUWarningThreshold, &config.CPUCriticalThreshold,
		&config.MemoryWarningThreshold, &config.MemoryCriticalThreshold, &config.AlertsEnabled)
	if err != nil {
		if err == sql.ErrNoRows {
			return DefaultAlertConfig(routerHost), nil
		}
		return nil, err
	}

	return &config, nil
}

// --- Alert Store Operations ---

// CreateAlert creates a new alert
func CreateAlert(alert *Alert) error {
	db := database.GetDB()

	if alert.ID == "" {
		alert.ID = uuid.New().String()
	}
	if alert.FirstSeen.IsZero() {
		alert.FirstSeen = time.Now()
	}
	if alert.LastSeen.IsZero() {
		alert.LastSeen = time.Now()
	}
	if alert.OccurrenceCount == 0 {
		alert.OccurrenceCount = 1
	}

	_, err := db.Exec(`
		INSERT INTO alerts (id, router_host, alert_type, severity, title, message, source, 
		                    current_value, threshold, first_seen, last_seen, occurrence_count, acknowledged)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, alert.ID, alert.RouterHost, alert.AlertType, alert.Severity, alert.Title, alert.Message,
		alert.Source, alert.CurrentValue, alert.Threshold, alert.FirstSeen, alert.LastSeen,
		alert.OccurrenceCount, alert.Acknowledged)
	return err
}

// GetAlert retrieves an alert by ID
func GetAlert(id string) (*Alert, error) {
	db := database.GetDB()

	var a Alert
	var resolvedAt, ackedAt sql.NullTime

	err := db.QueryRow(`
		SELECT id, router_host, alert_type, severity, title, message, source, current_value, threshold,
		       first_seen, last_seen, resolved_at, occurrence_count, acknowledged, acked_at, acked_by, created_at
		FROM alerts WHERE id = ?
	`, id).Scan(&a.ID, &a.RouterHost, &a.AlertType, &a.Severity, &a.Title, &a.Message, &a.Source,
		&a.CurrentValue, &a.Threshold, &a.FirstSeen, &a.LastSeen, &resolvedAt, &a.OccurrenceCount,
		&a.Acknowledged, &ackedAt, &a.AckedBy, &a.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if resolvedAt.Valid {
		a.ResolvedAt = &resolvedAt.Time
	}
	if ackedAt.Valid {
		a.AckedAt = &ackedAt.Time
	}

	return &a, nil
}

// GetAlerts retrieves alerts based on filter
func GetAlerts(filter *AlertFilter) ([]Alert, error) {
	db := database.GetDB()

	query := `
		SELECT id, router_host, alert_type, severity, title, message, source, current_value, threshold,
		       first_seen, last_seen, resolved_at, occurrence_count, acknowledged, acked_at, acked_by, created_at
		FROM alerts WHERE 1=1
	`
	args := []interface{}{}

	if filter != nil {
		if filter.RouterHost != "" {
			query += " AND router_host = ?"
			args = append(args, filter.RouterHost)
		}
		if filter.AlertType != "" {
			query += " AND alert_type = ?"
			args = append(args, filter.AlertType)
		}
		if filter.Severity != "" {
			query += " AND severity = ?"
			args = append(args, filter.Severity)
		}
		if filter.ActiveOnly {
			query += " AND resolved_at IS NULL"
		}
		if filter.ResolvedOnly {
			query += " AND resolved_at IS NOT NULL"
		}
		if filter.AcknowledgedOnly {
			query += " AND acknowledged = 1"
		}
	}

	query += " ORDER BY last_seen DESC"

	if filter != nil && filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", filter.Limit)
		if filter.Offset > 0 {
			query += fmt.Sprintf(" OFFSET %d", filter.Offset)
		}
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	alerts := []Alert{}
	for rows.Next() {
		var a Alert
		var resolvedAt, ackedAt sql.NullTime
		var source, ackedBy sql.NullString

		err := rows.Scan(&a.ID, &a.RouterHost, &a.AlertType, &a.Severity, &a.Title, &a.Message, &source,
			&a.CurrentValue, &a.Threshold, &a.FirstSeen, &a.LastSeen, &resolvedAt, &a.OccurrenceCount,
			&a.Acknowledged, &ackedAt, &ackedBy, &a.CreatedAt)
		if err != nil {
			return nil, err
		}

		if resolvedAt.Valid {
			a.ResolvedAt = &resolvedAt.Time
		}
		if ackedAt.Valid {
			a.AckedAt = &ackedAt.Time
		}
		if source.Valid {
			a.Source = source.String
		}
		if ackedBy.Valid {
			a.AckedBy = ackedBy.String
		}

		alerts = append(alerts, a)
	}

	return alerts, nil
}

// FindActiveAlert finds an existing active alert of the same type and source
func FindActiveAlert(routerHost, alertType, source string) (*Alert, error) {
	db := database.GetDB()

	var a Alert
	var resolvedAt, ackedAt sql.NullTime
	var sourceNull sql.NullString

	query := `
		SELECT id, router_host, alert_type, severity, title, message, source, current_value, threshold,
		       first_seen, last_seen, resolved_at, occurrence_count, acknowledged, acked_at, acked_by, created_at
		FROM alerts 
		WHERE router_host = ? AND alert_type = ? AND resolved_at IS NULL
	`
	args := []interface{}{routerHost, alertType}

	if source != "" {
		query += " AND source = ?"
		args = append(args, source)
	}

	err := db.QueryRow(query, args...).Scan(&a.ID, &a.RouterHost, &a.AlertType, &a.Severity, &a.Title, &a.Message, &sourceNull,
		&a.CurrentValue, &a.Threshold, &a.FirstSeen, &a.LastSeen, &resolvedAt, &a.OccurrenceCount,
		&a.Acknowledged, &ackedAt, &a.AckedBy, &a.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if sourceNull.Valid {
		a.Source = sourceNull.String
	}

	return &a, nil
}

// UpdateAlertOccurrence updates an existing alert's occurrence
func UpdateAlertOccurrence(id string, currentValue float64) error {
	db := database.GetDB()
	_, err := db.Exec(`
		UPDATE alerts SET last_seen = ?, occurrence_count = occurrence_count + 1, current_value = ?
		WHERE id = ?
	`, time.Now(), currentValue, id)
	return err
}

// ResolveAlert marks an alert as resolved
func ResolveAlert(id string) error {
	db := database.GetDB()
	_, err := db.Exec("UPDATE alerts SET resolved_at = ? WHERE id = ?", time.Now(), id)
	return err
}

// ResolveAlertsByType resolves all active alerts of a specific type for a router
func ResolveAlertsByType(routerHost, alertType, source string) error {
	db := database.GetDB()
	query := "UPDATE alerts SET resolved_at = ? WHERE router_host = ? AND alert_type = ? AND resolved_at IS NULL"
	args := []interface{}{time.Now(), routerHost, alertType}

	if source != "" {
		query += " AND source = ?"
		args = append(args, source)
	}

	_, err := db.Exec(query, args...)
	return err
}

// AcknowledgeAlert marks an alert as acknowledged
func AcknowledgeAlert(id, ackedBy string) error {
	db := database.GetDB()
	_, err := db.Exec("UPDATE alerts SET acknowledged = 1, acked_at = ?, acked_by = ? WHERE id = ?",
		time.Now(), ackedBy, id)
	return err
}

// DeleteAlert removes an alert
func DeleteAlert(id string) error {
	db := database.GetDB()
	_, err := db.Exec("DELETE FROM alerts WHERE id = ?", id)
	return err
}

// GetAlertStats returns alert statistics
func GetAlertStats() (*AlertStats, error) {
	db := database.GetDB()

	stats := &AlertStats{
		BySeverity: make(map[string]int),
		ByType:     make(map[string]int),
		ByRouter:   make(map[string]int),
	}

	// Count active/resolved
	db.QueryRow("SELECT COUNT(*) FROM alerts WHERE resolved_at IS NULL").Scan(&stats.TotalActive)
	db.QueryRow("SELECT COUNT(*) FROM alerts WHERE resolved_at IS NOT NULL").Scan(&stats.TotalResolved)
	db.QueryRow("SELECT COUNT(*) FROM alerts WHERE acknowledged = 1 AND resolved_at IS NULL").Scan(&stats.Acknowledged)
	stats.Unacknowledged = stats.TotalActive - stats.Acknowledged

	// Count by severity (active only)
	rows, _ := db.Query("SELECT severity, COUNT(*) FROM alerts WHERE resolved_at IS NULL GROUP BY severity")
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var severity string
			var count int
			rows.Scan(&severity, &count)
			stats.BySeverity[severity] = count
		}
	}

	// Count by type (active only)
	rows2, _ := db.Query("SELECT alert_type, COUNT(*) FROM alerts WHERE resolved_at IS NULL GROUP BY alert_type")
	if rows2 != nil {
		defer rows2.Close()
		for rows2.Next() {
			var alertType string
			var count int
			rows2.Scan(&alertType, &count)
			stats.ByType[alertType] = count
		}
	}

	// Count by router (active only)
	rows3, _ := db.Query("SELECT router_host, COUNT(*) FROM alerts WHERE resolved_at IS NULL GROUP BY router_host")
	if rows3 != nil {
		defer rows3.Close()
		for rows3.Next() {
			var router string
			var count int
			rows3.Scan(&router, &count)
			stats.ByRouter[router] = count
		}
	}

	return stats, nil
}
