package auth

import (
	"os"
	"strconv"
	"sync"
	"time"
)

// RateLimiter implements a simple in-memory rate limiter
type RateLimiter struct {
	requests map[string]*clientInfo
	mu       sync.RWMutex
	limit    int           // Max requests per window
	window   time.Duration // Time window
}

type clientInfo struct {
	count    int
	lastSeen time.Time
}

// Global rate limiter instance
var (
	rateLimiter     *RateLimiter
	rateLimiterOnce sync.Once
)

// initRateLimiter initializes the rate limiter (lazy)
func initRateLimiter() {
	// Get limit from environment or use default
	limit := 100
	if envLimit := os.Getenv("RATE_LIMIT"); envLimit != "" {
		if parsed, err := strconv.Atoi(envLimit); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	rateLimiter = NewRateLimiter(limit, time.Minute)

	// Start cleanup goroutine
	go rateLimiter.cleanup()
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string]*clientInfo),
		limit:    limit,
		window:   window,
	}
}

// Allow checks if a request from the given IP is allowed
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	info, exists := rl.requests[ip]

	if !exists {
		rl.requests[ip] = &clientInfo{count: 1, lastSeen: now}
		return true
	}

	// Reset if window has passed
	if now.Sub(info.lastSeen) > rl.window {
		info.count = 1
		info.lastSeen = now
		return true
	}

	// Check if limit exceeded
	if info.count >= rl.limit {
		return false
	}

	info.count++
	info.lastSeen = now
	return true
}

// GetRemaining returns remaining requests for an IP
func (rl *RateLimiter) GetRemaining(ip string) int {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	info, exists := rl.requests[ip]
	if !exists {
		return rl.limit
	}

	if time.Since(info.lastSeen) > rl.window {
		return rl.limit
	}

	remaining := rl.limit - info.count
	if remaining < 0 {
		return 0
	}
	return remaining
}

// cleanup removes old entries periodically
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, info := range rl.requests {
			if now.Sub(info.lastSeen) > rl.window*2 {
				delete(rl.requests, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// GetRateLimiter returns the global rate limiter (lazy initialized)
func GetRateLimiter() *RateLimiter {
	rateLimiterOnce.Do(initRateLimiter)
	return rateLimiter
}
