package websocket_handler

import (
	"fmt"
	"log"
	"time"

	"mon-mikrotik/internal/services"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

const (
	maxRetries     = 5
	baseRetryDelay = time.Second
	maxRetryDelay  = 30 * time.Second
	pollInterval   = time.Second
)

func TrafficWS(c *websocket.Conn) {
	// Get credentials from headers for security (not exposed in URL/logs)
	host := c.Headers("X-Mikrotik-Host")
	username := c.Headers("X-Mikrotik-Username")
	password := c.Headers("X-Mikrotik-Password")
	iface := c.Headers("X-Mikrotik-Interface")

	// Fallback to query params for backward compatibility (will be deprecated)
	if host == "" {
		host = c.Query("host")
	}
	if username == "" {
		username = c.Query("username")
	}
	if password == "" {
		password = c.Query("password")
	}
	if iface == "" {
		iface = c.Query("iface")
	}

	if host == "" || username == "" || iface == "" {
		c.WriteJSON(fiber.Map{"error": "Missing parameters. Use headers: X-Mikrotik-Host, X-Mikrotik-Username, X-Mikrotik-Password, X-Mikrotik-Interface"})
		return
	}

	consecutiveErrors := 0
	retryDelay := baseRetryDelay

	for {
		data, err := services.GetInterfaceTraffic(host, username, password, iface)
		if err != nil {
			consecutiveErrors++
			log.Printf("MikroTik API error (attempt %d/%d): %v", consecutiveErrors, maxRetries, err)

			// Send error to client
			c.WriteJSON(fiber.Map{
				"error":    err.Error(),
				"retry":    consecutiveErrors,
				"maxRetry": maxRetries,
			})

			if consecutiveErrors >= maxRetries {
				c.WriteJSON(fiber.Map{"error": fmt.Sprintf("Max retries (%d) exceeded. Connection closed.", maxRetries)})
				log.Printf("Max retries exceeded for traffic WS to %s", host)
				return
			}

			// Exponential backoff
			time.Sleep(retryDelay)
			retryDelay = retryDelay * 2
			if retryDelay > maxRetryDelay {
				retryDelay = maxRetryDelay
			}
			continue
		}

		// Reset error counter and delay on success
		consecutiveErrors = 0
		retryDelay = baseRetryDelay

		if err := c.WriteJSON(data); err != nil {
			log.Println("WebSocket write error:", err)
			break
		}

		time.Sleep(pollInterval)
	}
}
