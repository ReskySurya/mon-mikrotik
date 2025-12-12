package handlers

import (
	"mon-mikrotik/internal/alerts"

	"github.com/gofiber/fiber/v2"
)

// --- Router CRUD Endpoints ---

// GetRouters returns all monitored routers
func GetRouters(c *fiber.Ctx) error {
	enabledOnly := c.Query("enabled_only") == "true"

	routers, err := alerts.GetAllRouters(enabledOnly)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Remove passwords from response
	for i := range routers {
		routers[i].Password = ""
	}

	return c.JSON(fiber.Map{
		"data":  routers,
		"count": len(routers),
	})
}

// GetRouterByHost returns a single router by host
func GetRouterByHost(c *fiber.Ctx) error {
	host := c.Params("host")

	router, err := alerts.GetRouter(host)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if router == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Router not found"})
	}

	router.Password = "" // Don't expose password

	return c.JSON(fiber.Map{"data": router})
}

// AddRouter adds a new router to monitor
func AddRouter(c *fiber.Ctx) error {
	var input alerts.RouterInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Validation
	if input.Host == "" || input.Name == "" || input.Username == "" || input.Password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "host, name, username, and password are required"})
	}

	// Check if router already exists
	existing, _ := alerts.GetRouter(input.Host)
	if existing != nil {
		return c.Status(409).JSON(fiber.Map{"error": "Router with this host already exists"})
	}

	router, err := alerts.CreateRouter(&input)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	router.Password = ""

	return c.Status(201).JSON(fiber.Map{
		"data":    router,
		"message": "Router added successfully",
	})
}

// UpdateRouter updates router configuration
func UpdateRouter(c *fiber.Ctx) error {
	host := c.Params("host")

	var input alerts.RouterInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Check if router exists
	existing, _ := alerts.GetRouter(host)
	if existing == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Router not found"})
	}

	router, err := alerts.UpdateRouter(host, &input)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	router.Password = ""

	return c.JSON(fiber.Map{
		"data":    router,
		"message": "Router updated successfully",
	})
}

// DeleteRouter removes a router from monitoring
func DeleteRouter(c *fiber.Ctx) error {
	host := c.Params("host")

	existing, _ := alerts.GetRouter(host)
	if existing == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Router not found"})
	}

	if err := alerts.DeleteRouter(host); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Router deleted successfully"})
}

// --- Alert Config Endpoints ---

// GetRouterAlertConfig returns alert configuration for a router
func GetRouterAlertConfig(c *fiber.Ctx) error {
	host := c.Params("host")

	config, err := alerts.GetAlertConfig(host)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"data": config})
}

// UpdateRouterAlertConfig updates alert configuration for a router
func UpdateRouterAlertConfig(c *fiber.Ctx) error {
	host := c.Params("host")

	var config alerts.AlertConfig
	if err := c.BodyParser(&config); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	config.RouterHost = host

	// Validation
	if config.CPUWarningThreshold <= 0 || config.CPUWarningThreshold > 100 {
		config.CPUWarningThreshold = 80
	}
	if config.CPUCriticalThreshold <= 0 || config.CPUCriticalThreshold > 100 {
		config.CPUCriticalThreshold = 95
	}
	if config.MemoryWarningThreshold <= 0 || config.MemoryWarningThreshold > 100 {
		config.MemoryWarningThreshold = 85
	}
	if config.MemoryCriticalThreshold <= 0 || config.MemoryCriticalThreshold > 100 {
		config.MemoryCriticalThreshold = 95
	}

	if err := alerts.SaveAlertConfig(&config); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":    config,
		"message": "Alert configuration updated",
	})
}
