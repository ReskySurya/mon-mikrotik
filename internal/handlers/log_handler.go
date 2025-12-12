package handlers

import (
	"mon-mikrotik/internal/services"

	"github.com/gofiber/fiber/v2"
)

// LogRequest extends MikrotikRequest with log filter options
type LogRequest struct {
	MikrotikRequest
	Topics string `json:"topics"` // Filter by topic (e.g., "system", "firewall", "error")
	Limit  int    `json:"limit"`  // Max number of entries (default: 100)
}

// GetLogs returns system logs from MikroTik
func GetLogs(c *fiber.Ctx) error {
	var req LogRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.Host == "" || req.Username == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing host or username"})
	}

	// Default limit to 100 if not specified
	if req.Limit <= 0 {
		req.Limit = 100
	}

	filter := &services.LogFilter{
		Topics: req.Topics,
		Limit:  req.Limit,
	}

	logs, err := services.GetLogs(req.Host, req.Username, req.Password, filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  logs,
		"count": len(logs),
	})
}

// GetLogStats returns statistics about system logs
func GetLogStats(c *fiber.Ctx) error {
	var req MikrotikRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.Host == "" || req.Username == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing host or username"})
	}

	stats, err := services.GetLogStats(req.Host, req.Username, req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": stats,
	})
}
