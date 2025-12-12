package handlers

import (
	"mon-mikrotik/internal/services"

	"github.com/gofiber/fiber/v2"
)

// TrafficRequest extends MikrotikRequest with interface name
type TrafficRequest struct {
	MikrotikRequest
	Interface string `json:"interface"`
}

func GetTraffic(c *fiber.Ctx) error {
	var req TrafficRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if req.Host == "" || req.Username == "" || req.Interface == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing parameters (host, username, interface required)"})
	}

	data, err := services.GetInterfaceTraffic(req.Host, req.Username, req.Password, req.Interface)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(data)
}
