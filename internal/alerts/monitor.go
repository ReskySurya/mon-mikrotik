package alerts

import (
	"log"
	"sync"
	"time"

	"mon-mikrotik/internal/database"
	"mon-mikrotik/internal/services"
)

var (
	monitorRunning bool
	monitorMu      sync.Mutex
	stopChan       chan struct{}

	// Cache for previous error counts
	previousErrors   = make(map[string]map[string]uint64)
	previousErrorsMu sync.RWMutex
)

// AlertCallback is called when a new alert is created
type AlertCallback func(alert *Alert)

var alertCallbacks []AlertCallback
var callbackMu sync.RWMutex

// RegisterAlertCallback adds a callback for new alerts
func RegisterAlertCallback(cb AlertCallback) {
	callbackMu.Lock()
	defer callbackMu.Unlock()
	alertCallbacks = append(alertCallbacks, cb)
}

// notifyCallbacks calls all registered callbacks
func notifyCallbacks(alert *Alert) {
	callbackMu.RLock()
	defer callbackMu.RUnlock()
	for _, cb := range alertCallbacks {
		go cb(alert)
	}
}

// StartMonitor starts the background monitoring goroutine
func StartMonitor() {
	monitorMu.Lock()
	if monitorRunning {
		monitorMu.Unlock()
		return
	}
	monitorRunning = true
	stopChan = make(chan struct{})
	monitorMu.Unlock()

	// Ensure database is initialized
	database.GetDB()

	log.Println("Alert monitor started")

	go func() {
		// Run immediately on start
		checkAllRouters()

		// Then run periodically
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		// Cleanup ticker (every hour)
		cleanupTicker := time.NewTicker(1 * time.Hour)
		defer cleanupTicker.Stop()

		for {
			select {
			case <-ticker.C:
				checkAllRouters()
			case <-cleanupTicker.C:
				// Cleanup old alerts (48 hours retention)
				count, err := database.CleanupOldAlerts(48)
				if err != nil {
					log.Printf("Error cleaning up old alerts: %v", err)
				} else if count > 0 {
					log.Printf("Cleaned up %d old alerts", count)
				}
			case <-stopChan:
				log.Println("Alert monitor stopped")
				return
			}
		}
	}()
}

// StopMonitor stops the background monitoring
func StopMonitor() {
	monitorMu.Lock()
	defer monitorMu.Unlock()

	if monitorRunning {
		close(stopChan)
		monitorRunning = false
	}
}

// checkAllRouters checks all enabled routers
func checkAllRouters() {
	routers, err := GetAllRouters(true) // Enabled only
	if err != nil {
		log.Printf("Error getting routers: %v", err)
		return
	}

	for _, router := range routers {
		go checkRouter(router)
	}
}

// checkRouter performs health check on a single router
func checkRouter(router Router) {
	host := router.Host

	// Get alert config
	config, err := GetAlertConfig(host)
	if err != nil || !config.AlertsEnabled {
		return
	}

	// Get router credentials (need to fetch with password)
	fullRouter, err := GetRouter(host)
	if err != nil || fullRouter == nil {
		UpdateRouterStatus(host, "unknown")
		return
	}

	// Test connection and get resources
	resources, err := services.GetCpuMemoryUsage(host, fullRouter.Username, fullRouter.Password)
	if err != nil {
		log.Printf("Router %s offline: %v", host, err)
		UpdateRouterStatus(host, "offline")

		// Create offline alert
		processAlert(host, &DetectionResult{
			ShouldAlert: true,
			AlertType:   AlertTypeRouterOffline,
			Severity:    SeverityCritical,
			Title:       "Router Offline",
			Message:     "Unable to connect to router: " + err.Error(),
			Source:      host,
		})
		return
	}

	// Router is online
	UpdateRouterStatus(host, "online")

	// Resolve any offline alerts
	ResolveAlertsByType(host, AlertTypeRouterOffline, "")

	// Check CPU
	cpuResult := CheckCPUUsage(resources.CpuUsage, config)
	if cpuResult != nil {
		processAlert(host, cpuResult)
	} else {
		// CPU is normal, resolve any CPU alerts
		ResolveAlertsByType(host, AlertTypeHighCPU, "")
	}

	// Check Memory
	memResult := CheckMemoryUsage(resources.MemoryUsagePerc, config)
	if memResult != nil {
		processAlert(host, memResult)
	} else {
		ResolveAlertsByType(host, AlertTypeHighMemory, "")
	}

	// Get interfaces
	interfaces, err := services.GetInterfaceList(host, fullRouter.Username, fullRouter.Password)
	if err == nil {
		// Check monitored interfaces
		for _, iface := range interfaces {
			result := CheckInterfaceDown(iface, router.MonitoredInterfaces)
			if result != nil {
				processAlert(host, result)
			} else if isMonitored(iface.Name, router.MonitoredInterfaces) && iface.Running {
				// Interface is up, resolve any down alerts
				ResolveAlertsByType(host, AlertTypeInterfaceDown, iface.Name)
			}

			// Check errors
			errResult := CheckHighErrors(iface, getPreviousErrors(host))
			if errResult != nil {
				processAlert(host, errResult)
			}
		}

		// Update error cache
		updatePreviousErrors(host, interfaces)
	}

	// Get netwatch
	netwatchList, err := services.GetNetwatchData(host, fullRouter.Username, fullRouter.Password)
	if err == nil {
		for _, nw := range netwatchList {
			result := CheckNetwatchDown(nw)
			if result != nil {
				processAlert(host, result)
			} else if nw.Status == "up" || nw.Status == "unknown" {
				ResolveAlertsByType(host, AlertTypeNetwatchDown, nw.Host)
			}
		}

		// Check ISP down
		ispResult := CheckISPDown(router.WANInterface, interfaces, netwatchList)
		if ispResult != nil {
			processAlert(host, ispResult)
		} else {
			ResolveAlertsByType(host, AlertTypeISPDown, "")
		}
	}
}

// processAlert handles an alert detection result
func processAlert(routerHost string, result *DetectionResult) {
	if result == nil || !result.ShouldAlert {
		return
	}

	// Check if there's an existing active alert
	existing, _ := FindActiveAlert(routerHost, result.AlertType, result.Source)

	if existing != nil {
		// Update existing alert
		UpdateAlertOccurrence(existing.ID, result.CurrentValue)
	} else {
		// Create new alert
		alert := &Alert{
			RouterHost:      routerHost,
			AlertType:       result.AlertType,
			Severity:        result.Severity,
			Title:           result.Title,
			Message:         result.Message,
			Source:          result.Source,
			CurrentValue:    result.CurrentValue,
			Threshold:       result.Threshold,
			FirstSeen:       time.Now(),
			LastSeen:        time.Now(),
			OccurrenceCount: 1,
		}

		if err := CreateAlert(alert); err != nil {
			log.Printf("Error creating alert: %v", err)
			return
		}

		log.Printf("New alert: [%s] %s - %s", result.Severity, result.Title, routerHost)

		// Notify callbacks (for WebSocket broadcast)
		notifyCallbacks(alert)
	}
}

// getPreviousErrors returns the previous error counts for a router
func getPreviousErrors(host string) map[string]uint64 {
	previousErrorsMu.RLock()
	defer previousErrorsMu.RUnlock()

	if errors, exists := previousErrors[host]; exists {
		return errors
	}
	return make(map[string]uint64)
}

// updatePreviousErrors updates the error cache
func updatePreviousErrors(host string, interfaces []services.InterfaceInfo) {
	previousErrorsMu.Lock()
	defer previousErrorsMu.Unlock()

	errors := make(map[string]uint64)
	for _, iface := range interfaces {
		key := iface.Name + "_errors"
		errors[key] = iface.RxError + iface.TxError
	}
	previousErrors[host] = errors
}
