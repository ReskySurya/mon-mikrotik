package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"mon-mikrotik/internal/alerts"
	"mon-mikrotik/internal/auth"
	"mon-mikrotik/internal/database"
	"mon-mikrotik/internal/handlers"
	"mon-mikrotik/internal/utils"
	websocket_handler "mon-mikrotik/internal/websocket"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	app := fiber.New(fiber.Config{
		AppName: "MikroTik Monitor API",
	})

	// Initialize database
	database.GetDB()
	defer database.Close()

	// Initialize user table
	if err := auth.InitUserTable(); err != nil {
		log.Fatalf("Failed to initialize user table: %v", err)
	}

	// Start connection pool cleanup goroutine
	utils.StartConnectionCleanup()

	// Start alert monitor
	alerts.StartMonitor()
	defer alerts.StopMonitor()

	// Middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Mikrotik-Host, X-Mikrotik-Username, X-Mikrotik-Password, X-Mikrotik-Interface",
	}))

	// Rate limiting middleware
	app.Use(func(c *fiber.Ctx) error {
		ip := c.IP()
		if !auth.GetRateLimiter().Allow(ip) {
			return c.Status(429).JSON(fiber.Map{
				"error":     "Too many requests",
				"remaining": 0,
			})
		}
		return c.Next()
	})

	api := app.Group("/api")

	// === Public endpoints (no auth required) ===
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":     "ok",
			"pool":       utils.GetPoolStats(),
			"ws_clients": websocket_handler.GetConnectedClients(),
		})
	})

	// Auth endpoints
	api.Post("/auth/login", handlers.Login)

	// === Protected endpoints (require JWT) ===
	protected := api.Group("")
	protected.Use(auth.JWTMiddleware())

	// Current user
	protected.Get("/auth/me", handlers.GetCurrentUser)
	protected.Post("/auth/change-password", handlers.ChangePassword)

	// === Admin only endpoints ===
	admin := protected.Group("")
	admin.Use(auth.RequireRole("admin"))
	admin.Post("/auth/register", handlers.Register)
	admin.Get("/users", handlers.GetUsers)
	admin.Put("/users/:id", handlers.UpdateUserHandler)
	admin.Delete("/users/:id", handlers.DeleteUserHandler)

	// === Router Management (stored in DB) ===
	protected.Get("/routers", handlers.GetRouters)
	protected.Get("/routers/:host", handlers.GetRouterByHost)
	protected.Post("/routers", handlers.AddRouter)
	protected.Put("/routers/:host", handlers.UpdateRouter)
	protected.Delete("/routers/:host", handlers.DeleteRouter)
	protected.Get("/routers/:host/config", handlers.GetRouterAlertConfig)
	protected.Put("/routers/:host/config", handlers.UpdateRouterAlertConfig)

	// === Alerts ===
	protected.Get("/alerts", handlers.GetAlerts)
	protected.Get("/alerts/stats", handlers.GetAlertStats)
	protected.Get("/alerts/history", handlers.GetAlertHistory)
	protected.Get("/alerts/:id", handlers.GetAlertByID)
	protected.Post("/alerts/:id/ack", handlers.AcknowledgeAlertHandler)
	protected.Post("/alerts/:id/resolve", handlers.ResolveAlertHandler)
	protected.Delete("/alerts/:id", handlers.DeleteAlertHandler)
	protected.Post("/alerts/ack-all", handlers.AcknowledgeAllAlerts)

	// === Direct Router Queries (no DB, direct API call) ===
	protected.Post("/router/info", handlers.GetRouterInfo)
	protected.Post("/router/interfaces", handlers.GetInterfaces)
	protected.Post("/router/traffic", handlers.GetTraffic)
	protected.Post("/router/netwatch", handlers.NetwatchDataHandler)
	protected.Post("/router/resources", handlers.GetCpuMemoryUsage)
	protected.Post("/router/logs", handlers.GetLogs)
	protected.Post("/router/logs/stats", handlers.GetLogStats)
	protected.Post("/router/dhcp/leases", handlers.GetDHCPLeases)
	protected.Post("/router/dhcp/leases/active", handlers.GetActiveLeases)
	protected.Post("/router/dhcp/leases/stats", handlers.GetDHCPLeaseStats)
	protected.Post("/router/dhcp/servers", handlers.GetDHCPServers)

	// === WebSocket endpoints ===
	api.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	api.Get("/ws/traffic", websocket.New(websocket_handler.TrafficWS))
	api.Get("/ws/cpu_memoryusage", websocket.New(websocket_handler.CpuMemoryUsageWS))
	api.Get("/ws/alerts", websocket.New(websocket_handler.AlertWS))

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		app.Shutdown()
	}()

	log.Println("=== MikroTik Monitor API ===")
	log.Println("Default admin credentials: admin / admin123")
	log.Println("IMPORTANT: Change the admin password immediately!")

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server is running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
