package handlers

import (
	"mon-mikrotik/internal/services"

	"github.com/gofiber/fiber/v2"
)

func GetInterfaces(c *fiber.Ctx) error {
	var req MikrotikRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid Request"})
	}

	if req.Host == "" || req.Username == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Missing host or username"})
	}

	interfaces, err := services.GetInterfaceList(req.Host, req.Username, req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"interfaces": interfaces,
	})
}
