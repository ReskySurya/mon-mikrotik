package services

import (
	"mon-mikrotik/internal/utils"
	"strconv"
)

type CpuMemoryUsage struct {
	CpuUsage        float64 `json:"cpu_usage"`            // CPU load %
	FreeMemoryMB    float64 `json:"free_memory_mb"`       // Free memory in MB
	MemoryUsedMB    float64 `json:"memory_used_mb"`       // Used memory in MB
	MemoryTotalMB   float64 `json:"memory_total_mb"`      // Total memory in MB
	MemoryUsagePerc float64 `json:"memory_usage_percent"` // Memory usage percentage
	Uptime          string  `json:"uptime"`               // System uptime
	Architecture    string  `json:"architecture"`         // Architecture
	Version         string  `json:"version"`              // RouterOS version
	BoardName       string  `json:"board_name"`           // Board/model name
}

// GetCpuMemoryUsage returns CPU and memory usage from MikroTik
func GetCpuMemoryUsage(host, username, password string) (*CpuMemoryUsage, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Run /system/resource/print
	reply, err := client.Run("/system/resource/print")
	if err != nil {
		return nil, err
	}

	data := &CpuMemoryUsage{}

	for _, re := range reply.Re {
		// CPU Load
		if cpuLoad, ok := re.Map["cpu-load"]; ok {
			data.CpuUsage, _ = strconv.ParseFloat(cpuLoad, 64)
		}

		// Total Memory (in bytes)
		if totalMem, ok := re.Map["total-memory"]; ok {
			totalBytes, _ := strconv.ParseUint(totalMem, 10, 64)
			data.MemoryTotalMB = float64(totalBytes) / (1024 * 1024)
		}

		// Free Memory (in bytes)
		if freeMem, ok := re.Map["free-memory"]; ok {
			freeBytes, _ := strconv.ParseUint(freeMem, 10, 64)
			data.FreeMemoryMB = float64(freeBytes) / (1024 * 1024)
		}

		// Extra info
		if uptime, ok := re.Map["uptime"]; ok {
			data.Uptime = uptime
		}
		if architecture, ok := re.Map["architecture-name"]; ok {
			data.Architecture = architecture
		}
		if version, ok := re.Map["version"]; ok {
			data.Version = version
		}
		if boardName, ok := re.Map["board-name"]; ok {
			data.BoardName = boardName
		}
	}

	// Calculate used memory and percentage
	data.MemoryUsedMB = data.MemoryTotalMB - data.FreeMemoryMB
	if data.MemoryTotalMB > 0 {
		data.MemoryUsagePerc = (data.MemoryUsedMB / data.MemoryTotalMB) * 100
	}

	return data, nil
}
