package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

var (
	db   *sql.DB
	once sync.Once
)

// GetDB returns the database connection (singleton)
func GetDB() *sql.DB {
	once.Do(func() {
		initDB()
	})
	return db
}

// initDB initializes the SQLite database
func initDB() {
	// Get database path from environment or use default
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/mikrotik_monitor.db"
	}

	// Create directory if not exists
	dataDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	var err error
	db, err = sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Create tables
	if err := createTables(); err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	log.Println("Database initialized successfully:", dbPath)
}

// createTables creates all required tables
func createTables() error {
	schema := `
	-- Routers table: stores router configurations
	CREATE TABLE IF NOT EXISTS routers (
		host TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		username TEXT NOT NULL,
		password TEXT NOT NULL,
		enabled INTEGER DEFAULT 1,
		wan_interface TEXT,
		monitored_interfaces TEXT,
		check_interval INTEGER DEFAULT 30,
		last_check DATETIME,
		status TEXT DEFAULT 'unknown',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- Alert thresholds per router
	CREATE TABLE IF NOT EXISTS alert_config (
		router_host TEXT PRIMARY KEY,
		cpu_warning_threshold REAL DEFAULT 80,
		cpu_critical_threshold REAL DEFAULT 95,
		memory_warning_threshold REAL DEFAULT 85,
		memory_critical_threshold REAL DEFAULT 95,
		alerts_enabled INTEGER DEFAULT 1,
		FOREIGN KEY (router_host) REFERENCES routers(host) ON DELETE CASCADE
	);

	-- Alerts table: stores all alerts
	CREATE TABLE IF NOT EXISTS alerts (
		id TEXT PRIMARY KEY,
		router_host TEXT NOT NULL,
		alert_type TEXT NOT NULL,
		severity TEXT NOT NULL,
		title TEXT NOT NULL,
		message TEXT NOT NULL,
		source TEXT,
		current_value REAL,
		threshold REAL,
		first_seen DATETIME NOT NULL,
		last_seen DATETIME NOT NULL,
		resolved_at DATETIME,
		occurrence_count INTEGER DEFAULT 1,
		acknowledged INTEGER DEFAULT 0,
		acked_at DATETIME,
		acked_by TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (router_host) REFERENCES routers(host) ON DELETE CASCADE
	);

	-- Indexes for better query performance
	CREATE INDEX IF NOT EXISTS idx_alerts_router ON alerts(router_host);
	CREATE INDEX IF NOT EXISTS idx_alerts_type ON alerts(alert_type);
	CREATE INDEX IF NOT EXISTS idx_alerts_severity ON alerts(severity);
	CREATE INDEX IF NOT EXISTS idx_alerts_resolved ON alerts(resolved_at);
	CREATE INDEX IF NOT EXISTS idx_alerts_ack ON alerts(acknowledged);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	return nil
}

// Close closes the database connection
func Close() {
	if db != nil {
		db.Close()
	}
}

// CleanupOldAlerts removes alerts older than specified hours
func CleanupOldAlerts(retentionHours int) (int64, error) {
	result, err := db.Exec(`
		DELETE FROM alerts 
		WHERE resolved_at IS NOT NULL 
		AND resolved_at < datetime('now', '-' || ? || ' hours')
	`, retentionHours)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
