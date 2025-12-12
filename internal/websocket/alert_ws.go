package websocket_handler

import (
	"log"
	"sync"

	"mon-mikrotik/internal/alerts"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

var (
	// alertClients stores all connected WebSocket clients
	alertClients   = make(map[*websocket.Conn]bool)
	alertClientsMu sync.RWMutex
)

func init() {
	// Register callback to broadcast new alerts
	alerts.RegisterAlertCallback(broadcastAlert)
}

// broadcastAlert sends an alert to all connected clients
func broadcastAlert(alert *alerts.Alert) {
	alertClientsMu.RLock()
	defer alertClientsMu.RUnlock()

	for client := range alertClients {
		err := client.WriteJSON(fiber.Map{
			"type":  "new_alert",
			"alert": alert,
		})
		if err != nil {
			log.Printf("Error broadcasting to client: %v", err)
		}
	}
}

// BroadcastAlertUpdate broadcasts an alert update to all clients
func BroadcastAlertUpdate(alertType string, data interface{}) {
	alertClientsMu.RLock()
	defer alertClientsMu.RUnlock()

	for client := range alertClients {
		client.WriteJSON(fiber.Map{
			"type": alertType,
			"data": data,
		})
	}
}

// AlertWS handles WebSocket connections for real-time alerts
func AlertWS(c *websocket.Conn) {
	// Get optional router filter from query
	routerHost := c.Query("router_host")

	// Register client
	alertClientsMu.Lock()
	alertClients[c] = true
	alertClientsMu.Unlock()

	log.Printf("Alert WebSocket client connected (filter: %s)", routerHost)

	// Send current active alerts on connect
	filter := &alerts.AlertFilter{
		ActiveOnly: true,
		RouterHost: routerHost,
	}
	currentAlerts, _ := alerts.GetAlerts(filter)
	c.WriteJSON(fiber.Map{
		"type":   "initial",
		"alerts": currentAlerts,
		"count":  len(currentAlerts),
	})

	// Also send stats
	stats, _ := alerts.GetAlertStats()
	c.WriteJSON(fiber.Map{
		"type":  "stats",
		"stats": stats,
	})

	// Keep connection alive and handle incoming messages
	for {
		messageType, msg, err := c.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Alert WebSocket error: %v", err)
			}
			break
		}

		// Handle ping/pong or commands
		if messageType == websocket.TextMessage {
			// Could handle commands like "refresh", "ack:id", etc.
			log.Printf("Received message: %s", string(msg))
		}
	}

	// Unregister client on disconnect
	alertClientsMu.Lock()
	delete(alertClients, c)
	alertClientsMu.Unlock()

	log.Println("Alert WebSocket client disconnected")
}

// GetConnectedClients returns the number of connected WebSocket clients
func GetConnectedClients() int {
	alertClientsMu.RLock()
	defer alertClientsMu.RUnlock()
	return len(alertClients)
}
