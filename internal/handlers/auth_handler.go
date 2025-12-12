package handlers

import (
	"mon-mikrotik/internal/auth"

	"github.com/gofiber/fiber/v2"
)

// LoginRequest represents login credentials
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse represents login response
type LoginResponse struct {
	Token     string     `json:"token"`
	User      *auth.User `json:"user"`
	ExpiresIn int        `json:"expires_in"` // seconds
}

// Login handles user authentication
func Login(c *fiber.Ctx) error {
	var req LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Username and password are required"})
	}

	// Rate limiting check
	ip := c.IP()
	if !auth.GetRateLimiter().Allow(ip) {
		return c.Status(429).JSON(fiber.Map{
			"error": "Too many login attempts. Please try again later.",
		})
	}

	// Get user
	user, passwordHash, err := auth.GetUserByUsername(req.Username)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	// Check if user is enabled
	if !user.Enabled {
		return c.Status(401).JSON(fiber.Map{"error": "Account disabled"})
	}

	// Verify password
	if !auth.CheckPassword(req.Password, passwordHash) {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	// Generate token
	token, err := auth.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	// Update last login
	auth.UpdateLastLogin(user.ID)

	return c.JSON(LoginResponse{
		Token:     token,
		User:      user,
		ExpiresIn: 86400, // 24 hours in seconds
	})
}

// Register handles user registration (admin only)
func Register(c *fiber.Ctx) error {
	// Check if caller is admin
	role := c.Locals("role")
	if role != "admin" {
		return c.Status(403).JSON(fiber.Map{"error": "Admin access required"})
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Username and password are required"})
	}

	// Validate password strength
	if len(req.Password) < 8 {
		return c.Status(400).JSON(fiber.Map{"error": "Password must be at least 8 characters"})
	}

	// Default role
	if req.Role == "" {
		req.Role = "user"
	}

	// Validate role
	validRoles := map[string]bool{"admin": true, "user": true, "readonly": true}
	if !validRoles[req.Role] {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid role. Use: admin, user, or readonly"})
	}

	user, err := auth.CreateUser(req.Username, req.Password, req.Role)
	if err != nil {
		return c.Status(409).JSON(fiber.Map{"error": "Username already exists"})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "User created successfully",
		"user":    user,
	})
}

// GetCurrentUser returns the current authenticated user
func GetCurrentUser(c *fiber.Ctx) error {
	userID, _, _ := auth.GetUserFromContext(c)
	if userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Not authenticated"})
	}

	user, err := auth.GetUserByID(userID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	return c.JSON(fiber.Map{"user": user})
}

// ChangePassword handles password change
func ChangePassword(c *fiber.Ctx) error {
	userID, _, _ := auth.GetUserFromContext(c)
	if userID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Not authenticated"})
	}

	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if len(req.NewPassword) < 8 {
		return c.Status(400).JSON(fiber.Map{"error": "New password must be at least 8 characters"})
	}

	// Verify current password
	user, passwordHash, err := auth.GetUserByUsername(c.Locals("username").(string))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	if !auth.CheckPassword(req.CurrentPassword, passwordHash) {
		return c.Status(401).JSON(fiber.Map{"error": "Current password is incorrect"})
	}

	// Change password
	if err := auth.ChangePassword(user.ID, req.NewPassword); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to change password"})
	}

	return c.JSON(fiber.Map{"message": "Password changed successfully"})
}

// GetUsers returns all users (admin only)
func GetUsers(c *fiber.Ctx) error {
	users, err := auth.GetAllUsers()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  users,
		"count": len(users),
	})
}

// UpdateUserHandler updates user settings (admin only)
func UpdateUserHandler(c *fiber.Ctx) error {
	userID := c.Params("id")

	var req struct {
		Role    *string `json:"role"`
		Enabled *bool   `json:"enabled"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := auth.UpdateUser(userID, req.Role, req.Enabled); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "User updated"})
}

// DeleteUserHandler deletes a user (admin only)
func DeleteUserHandler(c *fiber.Ctx) error {
	userID := c.Params("id")

	// Prevent self-deletion
	currentUserID, _, _ := auth.GetUserFromContext(c)
	if userID == currentUserID {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot delete your own account"})
	}

	if err := auth.DeleteUser(userID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "User deleted"})
}
