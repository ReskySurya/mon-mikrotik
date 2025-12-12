package auth

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// JWTMiddleware validates JWT tokens in requests
func JWTMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip auth for certain paths
		path := c.Path()
		if isPublicPath(path) {
			return c.Next()
		}

		// Get token from Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(fiber.Map{
				"error": "Missing authorization header",
			})
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Status(401).JSON(fiber.Map{
				"error": "Invalid authorization header format. Use: Bearer <token>",
			})
		}

		tokenString := parts[1]

		// Validate token
		claims, err := ValidateToken(tokenString)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{
				"error": "Invalid or expired token",
			})
		}

		// Store claims in context for use in handlers
		c.Locals("user_id", claims.UserID)
		c.Locals("username", claims.Username)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// isPublicPath returns true for paths that don't require authentication
func isPublicPath(path string) bool {
	publicPaths := []string{
		"/api/auth/login",
		"/api/auth/register",
		"/api/health",
	}

	for _, p := range publicPaths {
		if path == p {
			return true
		}
	}

	// WebSocket paths need separate handling (token in query param)
	if strings.HasPrefix(path, "/api/ws/") {
		return true // Will validate in WebSocket handler
	}

	return false
}

// GetUserFromContext gets user info from fiber context
func GetUserFromContext(c *fiber.Ctx) (userID, username, role string) {
	if id := c.Locals("user_id"); id != nil {
		userID = id.(string)
	}
	if name := c.Locals("username"); name != nil {
		username = name.(string)
	}
	if r := c.Locals("role"); r != nil {
		role = r.(string)
	}
	return
}

// RequireRole middleware checks if user has required role
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole := c.Locals("role")
		if userRole == nil {
			return c.Status(403).JSON(fiber.Map{"error": "Access denied"})
		}

		for _, role := range roles {
			if userRole.(string) == role {
				return c.Next()
			}
		}

		return c.Status(403).JSON(fiber.Map{"error": "Insufficient permissions"})
	}
}
