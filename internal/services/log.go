package services

import (
	"fmt"
	"mon-mikrotik/internal/utils"
	"strconv"
	"strings"
)

// LogEntry represents a single log entry from MikroTik
type LogEntry struct {
	ID      string `json:"id"`
	Time    string `json:"time"`
	Topics  string `json:"topics"`
	Message string `json:"message"`
}

// LogFilter options for filtering logs
type LogFilter struct {
	Topics string // Filter by topic (e.g., "system", "firewall", "info", "warning", "error")
	Limit  int    // Maximum number of entries to return (default: 100, max: 500)
}

// Default and max limits to prevent overloading router
const (
	defaultLogLimit = 100
	maxLogLimit     = 500
)

// GetLogs returns system logs from MikroTik with optimized query
func GetLogs(host, username, password string, filter *LogFilter) ([]LogEntry, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Apply default/max limits
	limit := defaultLogLimit
	if filter != nil && filter.Limit > 0 {
		limit = filter.Limit
		if limit > maxLogLimit {
			limit = maxLogLimit
		}
	}

	// Build command arguments with proplist for efficiency
	// Only fetch the fields we need
	args := []string{
		"=.proplist=.id,time,topics,message",
	}

	// Add topic filter if specified - done at router level for efficiency
	if filter != nil && filter.Topics != "" {
		args = append(args, "?topics~"+filter.Topics)
	}

	// Run /log/print
	reply, err := client.Run("/log/print", args...)
	if err != nil {
		return nil, err
	}

	// Get total count from reply
	totalCount := len(reply.Re)

	// Calculate start index to get the most recent logs
	startIndex := 0
	if totalCount > limit {
		startIndex = totalCount - limit
	}

	logs := make([]LogEntry, 0, limit)

	// Only process the last N entries (most recent)
	for i := startIndex; i < totalCount; i++ {
		re := reply.Re[i]
		entry := LogEntry{
			ID:      re.Map[".id"],
			Time:    re.Map["time"],
			Topics:  re.Map["topics"],
			Message: re.Map["message"],
		}
		logs = append(logs, entry)
	}

	return logs, nil
}

// GetLogsByTopic is a convenience function to get logs filtered by topic
func GetLogsByTopic(host, username, password, topic string, limit int) ([]LogEntry, error) {
	filter := &LogFilter{
		Topics: topic,
		Limit:  limit,
	}
	return GetLogs(host, username, password, filter)
}

// GetRecentLogs returns the most recent N logs
func GetRecentLogs(host, username, password string, limit int) ([]LogEntry, error) {
	filter := &LogFilter{
		Limit: limit,
	}
	return GetLogs(host, username, password, filter)
}

// LogStats represents statistics about log entries
// Now uses sampled data for efficiency
type LogStats struct {
	TotalCount   int            `json:"total_count"`
	SampledCount int            `json:"sampled_count"` // How many logs were sampled for stats
	TopicCounts  map[string]int `json:"topic_counts"`
	ErrorCount   int            `json:"error_count"`
	WarningCount int            `json:"warning_count"`
	InfoCount    int            `json:"info_count"`
}

// GetLogStats returns statistics about the logs
// Uses sampling to reduce CPU load on router
func GetLogStats(host, username, password string) (*LogStats, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// First, get total count efficiently
	totalCount, err := getLogCountInternal(client)
	if err != nil {
		return nil, err
	}

	// Sample only recent logs for topic analysis (max 200)
	sampleSize := 200
	if totalCount < sampleSize {
		sampleSize = totalCount
	}

	// Get sampled logs with only topics field for efficiency
	args := []string{
		"=.proplist=topics",
	}

	reply, err := client.Run("/log/print", args...)
	if err != nil {
		return nil, err
	}

	stats := &LogStats{
		TotalCount:   totalCount,
		SampledCount: sampleSize,
		TopicCounts:  make(map[string]int),
	}

	// Calculate start index for sampling recent logs
	startIndex := 0
	if len(reply.Re) > sampleSize {
		startIndex = len(reply.Re) - sampleSize
	}

	// Process only the sampled recent entries
	for i := startIndex; i < len(reply.Re); i++ {
		topics := reply.Re[i].Map["topics"]

		// Count by topic
		stats.TopicCounts[topics]++

		// Count by severity
		topicsLower := strings.ToLower(topics)
		if strings.Contains(topicsLower, "error") || strings.Contains(topicsLower, "critical") {
			stats.ErrorCount++
		}
		if strings.Contains(topicsLower, "warning") {
			stats.WarningCount++
		}
		if strings.Contains(topicsLower, "info") {
			stats.InfoCount++
		}
	}

	return stats, nil
}

// getLogCountInternal gets log count using an existing connection
func getLogCountInternal(client *utils.MikrotikClient) (int, error) {
	// Run /log/print count-only - very lightweight
	reply, err := client.Run("/log/print", "=count-only=")
	if err != nil {
		// Fallback: count manually (less efficient but works)
		reply2, err2 := client.Run("/log/print", "=.proplist=.id")
		if err2 != nil {
			return 0, fmt.Errorf("failed to get log count: %w", err)
		}
		return len(reply2.Re), nil
	}

	// Parse count from reply
	for _, re := range reply.Re {
		if count, ok := re.Map["ret"]; ok {
			countInt, _ := strconv.Atoi(count)
			return countInt, nil
		}
	}

	return 0, nil
}

// GetLogCount returns the total number of log entries
func GetLogCount(host, username, password string) (int, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return 0, err
	}
	defer client.Close()

	return getLogCountInternal(client)
}
