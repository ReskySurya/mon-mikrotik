package handlers

import (
	"mon-mikrotik/internal/services"

	"github.com/gofiber/fiber/v2"
)

// GetDHCPLeases returns all DHCP leases from MikroTik
func GetDHCPLeases(c *fiber.Ctx) error {
	var req MikrotikRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.Host == "" || req.Username == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing host or username"})
	}

	leases, err := services.GetDHCPLeases(req.Host, req.Username, req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  leases,
		"count": len(leases),
	})
}

// GetDHCPLeaseStats returns statistics about DHCP leases
func GetDHCPLeaseStats(c *fiber.Ctx) error {
	var req MikrotikRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.Host == "" || req.Username == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing host or username"})
	}

	stats, err := services.GetDHCPLeaseStats(req.Host, req.Username, req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": stats,
	})
}

// GetActiveLeases returns only active (bound) DHCP leases
func GetActiveLeases(c *fiber.Ctx) error {
	var req MikrotikRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.Host == "" || req.Username == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing host or username"})
	}

	leases, err := services.GetActiveLeases(req.Host, req.Username, req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  leases,
		"count": len(leases),
	})
}

// GetDHCPServers returns all DHCP server configurations
func GetDHCPServers(c *fiber.Ctx) error {
	var req MikrotikRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.Host == "" || req.Username == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing host or username"})
	}

	servers, err := services.GetDHCPServers(req.Host, req.Username, req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  servers,
		"count": len(servers),
	})
}
