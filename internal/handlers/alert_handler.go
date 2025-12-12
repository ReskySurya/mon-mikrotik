package handlers

import (
	"mon-mikrotik/internal/alerts"

	"github.com/gofiber/fiber/v2"
)

// --- Alert Endpoints ---

// GetAlerts returns alerts based on query parameters
func GetAlerts(c *fiber.Ctx) error {
	filter := &alerts.AlertFilter{
		RouterHost:       c.Query("router_host"),
		AlertType:        c.Query("alert_type"),
		Severity:         c.Query("severity"),
		ActiveOnly:       c.Query("active_only") != "false", // Default to active only
		ResolvedOnly:     c.Query("resolved_only") == "true",
		AcknowledgedOnly: c.Query("acknowledged") == "true",
		Limit:            c.QueryInt("limit", 100),
		Offset:           c.QueryInt("offset", 0),
	}

	// If resolved_only is true, set active_only to false
	if filter.ResolvedOnly {
		filter.ActiveOnly = false
	}

	alertList, err := alerts.GetAlerts(filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":   alertList,
		"count":  len(alertList),
		"filter": filter,
	})
}

// GetAlertByID returns a single alert by ID
func GetAlertByID(c *fiber.Ctx) error {
	id := c.Params("id")

	alert, err := alerts.GetAlert(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if alert == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Alert not found"})
	}

	return c.JSON(fiber.Map{"data": alert})
}

// GetAlertStats returns alert statistics
func GetAlertStats(c *fiber.Ctx) error {
	stats, err := alerts.GetAlertStats()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"data": stats})
}

// GetAlertHistory returns resolved alerts (history)
func GetAlertHistory(c *fiber.Ctx) error {
	filter := &alerts.AlertFilter{
		RouterHost:   c.Query("router_host"),
		AlertType:    c.Query("alert_type"),
		Severity:     c.Query("severity"),
		ResolvedOnly: true,
		Limit:        c.QueryInt("limit", 100),
		Offset:       c.QueryInt("offset", 0),
	}

	alertList, err := alerts.GetAlerts(filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  alertList,
		"count": len(alertList),
	})
}

// AcknowledgeAlert acknowledges an alert
func AcknowledgeAlertHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	// Get acked_by from body or default
	var body struct {
		AckedBy string `json:"acked_by"`
	}
	c.BodyParser(&body)
	if body.AckedBy == "" {
		body.AckedBy = "api"
	}

	// Check if alert exists
	alert, _ := alerts.GetAlert(id)
	if alert == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Alert not found"})
	}

	if err := alerts.AcknowledgeAlert(id, body.AckedBy); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Alert acknowledged"})
}

// ResolveAlertHandler manually resolves an alert
func ResolveAlertHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	alert, _ := alerts.GetAlert(id)
	if alert == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Alert not found"})
	}

	if err := alerts.ResolveAlert(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Alert resolved"})
}

// DeleteAlertHandler deletes an alert
func DeleteAlertHandler(c *fiber.Ctx) error {
	id := c.Params("id")

	alert, _ := alerts.GetAlert(id)
	if alert == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Alert not found"})
	}

	if err := alerts.DeleteAlert(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Alert deleted"})
}

// AcknowledgeAllAlerts acknowledges all active alerts
func AcknowledgeAllAlerts(c *fiber.Ctx) error {
	var body struct {
		AckedBy    string `json:"acked_by"`
		RouterHost string `json:"router_host"`
	}
	c.BodyParser(&body)
	if body.AckedBy == "" {
		body.AckedBy = "api"
	}

	filter := &alerts.AlertFilter{
		ActiveOnly: true,
		RouterHost: body.RouterHost,
	}

	alertList, err := alerts.GetAlerts(filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	count := 0
	for _, a := range alertList {
		if !a.Acknowledged {
			alerts.AcknowledgeAlert(a.ID, body.AckedBy)
			count++
		}
	}

	return c.JSON(fiber.Map{
		"message": "Alerts acknowledged",
		"count":   count,
	})
}
