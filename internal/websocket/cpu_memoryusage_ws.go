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
	cpuMaxRetries     = 5
	cpuBaseRetryDelay = time.Second
	cpuMaxRetryDelay  = 30 * time.Second
	cpuPollInterval   = time.Second
)

func CpuMemoryUsageWS(c *websocket.Conn) {
	// Get credentials from headers for security (not exposed in URL/logs)
	host := c.Headers("X-Mikrotik-Host")
	username := c.Headers("X-Mikrotik-Username")
	password := c.Headers("X-Mikrotik-Password")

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

	if host == "" || username == "" {
		c.WriteJSON(fiber.Map{"error": "Missing parameters. Use headers: X-Mikrotik-Host, X-Mikrotik-Username, X-Mikrotik-Password"})
		return
	}

	consecutiveErrors := 0
	retryDelay := cpuBaseRetryDelay

	for {
		data, err := services.GetCpuMemoryUsage(host, username, password)
		if err != nil {
			consecutiveErrors++
			log.Printf("MikroTik API error (attempt %d/%d): %v", consecutiveErrors, cpuMaxRetries, err)

			// Send error to client
			c.WriteJSON(fiber.Map{
				"error":    err.Error(),
				"retry":    consecutiveErrors,
				"maxRetry": cpuMaxRetries,
			})

			if consecutiveErrors >= cpuMaxRetries {
				c.WriteJSON(fiber.Map{"error": fmt.Sprintf("Max retries (%d) exceeded. Connection closed.", cpuMaxRetries)})
				log.Printf("Max retries exceeded for CPU/Memory WS to %s", host)
				return
			}

			// Exponential backoff
			time.Sleep(retryDelay)
			retryDelay = retryDelay * 2
			if retryDelay > cpuMaxRetryDelay {
				retryDelay = cpuMaxRetryDelay
			}
			continue
		}

		// Reset error counter and delay on success
		consecutiveErrors = 0
		retryDelay = cpuBaseRetryDelay

		if err := c.WriteJSON(data); err != nil {
			log.Println("WebSocket write error:", err)
			break
		}

		time.Sleep(cpuPollInterval)
	}
}
