package alerts

import (
	"fmt"
	"strings"

	"mon-mikrotik/internal/services"
)

// DetectionResult holds the result of a detection check
type DetectionResult struct {
	ShouldAlert  bool
	AlertType    string
	Severity     string
	Title        string
	Message      string
	Source       string
	CurrentValue float64
	Threshold    float64
}

// CheckCPUUsage checks if CPU usage exceeds thresholds
func CheckCPUUsage(cpuUsage float64, config *AlertConfig) *DetectionResult {
	if cpuUsage >= config.CPUCriticalThreshold {
		return &DetectionResult{
			ShouldAlert:  true,
			AlertType:    AlertTypeHighCPU,
			Severity:     SeverityCritical,
			Title:        "Critical CPU Usage",
			Message:      fmt.Sprintf("CPU usage is at %.1f%% (threshold: %.1f%%)", cpuUsage, config.CPUCriticalThreshold),
			CurrentValue: cpuUsage,
			Threshold:    config.CPUCriticalThreshold,
		}
	}
	if cpuUsage >= config.CPUWarningThreshold {
		return &DetectionResult{
			ShouldAlert:  true,
			AlertType:    AlertTypeHighCPU,
			Severity:     SeverityWarning,
			Title:        "High CPU Usage",
			Message:      fmt.Sprintf("CPU usage is at %.1f%% (threshold: %.1f%%)", cpuUsage, config.CPUWarningThreshold),
			CurrentValue: cpuUsage,
			Threshold:    config.CPUWarningThreshold,
		}
	}
	return nil
}

// CheckMemoryUsage checks if memory usage exceeds thresholds
func CheckMemoryUsage(memoryUsagePercent float64, config *AlertConfig) *DetectionResult {
	if memoryUsagePercent >= config.MemoryCriticalThreshold {
		return &DetectionResult{
			ShouldAlert:  true,
			AlertType:    AlertTypeHighMemory,
			Severity:     SeverityCritical,
			Title:        "Critical Memory Usage",
			Message:      fmt.Sprintf("Memory usage is at %.1f%% (threshold: %.1f%%)", memoryUsagePercent, config.MemoryCriticalThreshold),
			CurrentValue: memoryUsagePercent,
			Threshold:    config.MemoryCriticalThreshold,
		}
	}
	if memoryUsagePercent >= config.MemoryWarningThreshold {
		return &DetectionResult{
			ShouldAlert:  true,
			AlertType:    AlertTypeHighMemory,
			Severity:     SeverityWarning,
			Title:        "High Memory Usage",
			Message:      fmt.Sprintf("Memory usage is at %.1f%% (threshold: %.1f%%)", memoryUsagePercent, config.MemoryWarningThreshold),
			CurrentValue: memoryUsagePercent,
			Threshold:    config.MemoryWarningThreshold,
		}
	}
	return nil
}

// CheckInterfaceDown checks if a monitored interface is down
func CheckInterfaceDown(iface services.InterfaceInfo, monitoredInterfaces []string) *DetectionResult {
	// Only check monitored interfaces
	if !isMonitored(iface.Name, monitoredInterfaces) {
		return nil
	}

	// Skip disabled interfaces
	if iface.Disabled {
		return nil
	}

	if !iface.Running {
		return &DetectionResult{
			ShouldAlert: true,
			AlertType:   AlertTypeInterfaceDown,
			Severity:    SeverityCritical,
			Title:       fmt.Sprintf("Interface Down: %s", iface.Name),
			Message:     fmt.Sprintf("Interface '%s' is not running", iface.Name),
			Source:      iface.Name,
		}
	}
	return nil
}

// CheckNetwatchDown checks if a netwatch target is down
func CheckNetwatchDown(nw services.NetwatchData) *DetectionResult {
	if strings.ToLower(nw.Status) == "down" {
		name := nw.Name
		if name == "" {
			name = nw.Host
		}
		return &DetectionResult{
			ShouldAlert: true,
			AlertType:   AlertTypeNetwatchDown,
			Severity:    SeverityCritical,
			Title:       fmt.Sprintf("Netwatch Down: %s", name),
			Message:     fmt.Sprintf("Netwatch target '%s' (%s) is unreachable since %s", name, nw.Host, nw.Since),
			Source:      nw.Host,
		}
	}
	return nil
}

// CheckISPDown checks if ISP is down (WAN interface down OR all netwatch targets down)
func CheckISPDown(wanInterface string, interfaces []services.InterfaceInfo, netwatchList []services.NetwatchData) *DetectionResult {
	if wanInterface == "" {
		return nil // No WAN configured
	}

	// Check WAN interface status
	wanDown := false
	for _, iface := range interfaces {
		if iface.Name == wanInterface {
			if !iface.Running && !iface.Disabled {
				wanDown = true
			}
			break
		}
	}

	// Check netwatch - if all external targets are down
	allNetwatchDown := true
	netwatchCount := 0
	for _, nw := range netwatchList {
		if !nw.Disabled {
			netwatchCount++
			if strings.ToLower(nw.Status) != "down" {
				allNetwatchDown = false
			}
		}
	}

	// ISP down if WAN is down OR all netwatch targets are down (if any configured)
	if wanDown {
		return &DetectionResult{
			ShouldAlert: true,
			AlertType:   AlertTypeISPDown,
			Severity:    SeverityCritical,
			Title:       "ISP Connection Down",
			Message:     fmt.Sprintf("WAN interface '%s' is down", wanInterface),
			Source:      wanInterface,
		}
	}

	if netwatchCount > 0 && allNetwatchDown {
		return &DetectionResult{
			ShouldAlert: true,
			AlertType:   AlertTypeISPDown,
			Severity:    SeverityCritical,
			Title:       "ISP Connection Down",
			Message:     fmt.Sprintf("All %d netwatch targets are unreachable", netwatchCount),
			Source:      "netwatch",
		}
	}

	return nil
}

// CheckHighErrors checks for high TX/RX error rates on interfaces
func CheckHighErrors(iface services.InterfaceInfo, previousErrors map[string]uint64) *DetectionResult {
	// Check if error count has increased significantly
	prevKey := fmt.Sprintf("%s_errors", iface.Name)
	currentErrors := iface.RxError + iface.TxError

	if prev, exists := previousErrors[prevKey]; exists {
		increase := currentErrors - prev
		if increase > 100 { // More than 100 errors since last check
			return &DetectionResult{
				ShouldAlert:  true,
				AlertType:    AlertTypeHighError,
				Severity:     SeverityWarning,
				Title:        fmt.Sprintf("High Error Rate: %s", iface.Name),
				Message:      fmt.Sprintf("Interface '%s' has %d new errors (RX: %d, TX: %d)", iface.Name, increase, iface.RxError, iface.TxError),
				Source:       iface.Name,
				CurrentValue: float64(increase),
			}
		}
	}

	return nil
}

// isMonitored checks if an interface is in the monitored list
func isMonitored(name string, monitoredInterfaces []string) bool {
	if len(monitoredInterfaces) == 0 {
		return false // If no interfaces specified, don't monitor any
	}
	for _, m := range monitoredInterfaces {
		if strings.EqualFold(m, name) {
			return true
		}
	}
	return false
}
