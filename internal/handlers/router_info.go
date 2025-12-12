package handlers

import (
	"mon-mikrotik/internal/services"

	"github.com/gofiber/fiber/v2"
)

// MikrotikRequest is the common request structure for all MikroTik API calls
type MikrotikRequest struct {
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func GetRouterInfo(c *fiber.Ctx) error {
	var req MikrotikRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.Host == "" || req.Username == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing host or username"})
	}

	name, err := services.GetSysName(req.Host, req.Username, req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"hostname": name,
	})
}
