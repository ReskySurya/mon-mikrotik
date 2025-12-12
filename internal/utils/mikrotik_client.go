package utils

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/go-routeros/routeros/v3"
)

// Default API port for MikroTik RouterOS
// Standard ports: 8728 (API), 8729 (API-SSL)
var (
	apiPort     string
	apiPortOnce sync.Once
)

// getAPIPort returns the API port (lazy loaded)
func getAPIPort() string {
	apiPortOnce.Do(func() {
		apiPort = os.Getenv("MIKROTIK_API_PORT")
		if apiPort == "" {
			apiPort = "8728" // Standard MikroTik API port
		}
	})
	return apiPort
}

// MikrotikClient wraps the routeros client with connection info
type MikrotikClient struct {
	*routeros.Client
	host      string
	username  string
	password  string
	lastUsed  time.Time
	connected bool
}

// ConnectionPool manages connections to multiple MikroTik routers
type ConnectionPool struct {
	connections map[string]*MikrotikClient
	mu          sync.RWMutex
	maxIdle     time.Duration
}

// Global connection pool
var pool = &ConnectionPool{
	connections: make(map[string]*MikrotikClient),
	maxIdle:     5 * time.Minute,
}

// connectionKey generates a unique key for each connection
func connectionKey(host, username string) string {
	return fmt.Sprintf("%s@%s", username, host)
}

// GetConnection returns a connection from the pool or creates a new one
func GetConnection(host, username, password string) (*MikrotikClient, error) {
	key := connectionKey(host, username)

	pool.mu.Lock()
	defer pool.mu.Unlock()

	// Check if we have an existing connection
	if client, exists := pool.connections[key]; exists && client.connected {
		// Test if connection is still alive
		_, err := client.Client.RunArgs([]string{"/system/identity/print"})
		if err == nil {
			client.lastUsed = time.Now()
			return client, nil
		}
		// Connection is dead, remove it
		client.Client.Close()
		delete(pool.connections, key)
	}

	// Create new connection
	client, err := connectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}

	pool.connections[key] = client
	return client, nil
}

// connectMikrotik creates a new connection to MikroTik RouterOS API
func connectMikrotik(host, username, password string) (*MikrotikClient, error) {
	address := fmt.Sprintf("%s:%s", host, getAPIPort())

	client, err := routeros.Dial(address, username, password)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MikroTik API: %w", err)
	}

	return &MikrotikClient{
		Client:    client,
		host:      host,
		username:  username,
		password:  password,
		lastUsed:  time.Now(),
		connected: true,
	}, nil
}

// ConnectMikrotik creates a connection to MikroTik RouterOS API
// This uses the connection pool for efficiency
func ConnectMikrotik(host, username, password string) (*MikrotikClient, error) {
	return GetConnection(host, username, password)
}

// Close marks the connection as available (doesn't actually close)
// The pool will manage actual closure based on idle time
func (c *MikrotikClient) Close() {
	// Don't actually close - let the pool manage it
	c.lastUsed = time.Now()
}

// ForceClose actually closes the connection and removes from pool
func (c *MikrotikClient) ForceClose() {
	if c.Client != nil {
		c.connected = false
		c.Client.Close()

		key := connectionKey(c.host, c.username)
		pool.mu.Lock()
		delete(pool.connections, key)
		pool.mu.Unlock()
	}
}

// Run executes a command and returns the reply
func (c *MikrotikClient) Run(command string, args ...string) (*routeros.Reply, error) {
	// Combine command and args into single slice
	allArgs := append([]string{command}, args...)
	reply, err := c.Client.RunArgs(allArgs)
	if err != nil {
		// Mark connection as potentially dead
		c.connected = false
	}
	return reply, err
}

// CleanupIdleConnections removes connections that have been idle too long
// Should be called periodically (e.g., via goroutine)
func CleanupIdleConnections() {
	pool.mu.Lock()
	defer pool.mu.Unlock()

	now := time.Now()
	for key, client := range pool.connections {
		if now.Sub(client.lastUsed) > pool.maxIdle {
			client.Client.Close()
			delete(pool.connections, key)
		}
	}
}

// StartConnectionCleanup starts a background goroutine to clean up idle connections
func StartConnectionCleanup() {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			CleanupIdleConnections()
		}
	}()
}

// GetPoolStats returns current pool statistics
func GetPoolStats() map[string]interface{} {
	pool.mu.RLock()
	defer pool.mu.RUnlock()

	stats := make(map[string]interface{})
	stats["active_connections"] = len(pool.connections)

	connections := make([]map[string]interface{}, 0)
	for key, client := range pool.connections {
		connections = append(connections, map[string]interface{}{
			"key":       key,
			"connected": client.connected,
			"last_used": client.lastUsed,
			"idle_time": time.Since(client.lastUsed).String(),
		})
	}
	stats["connections"] = connections

	return stats
}
