package auth

import (
	"database/sql"
	"time"

	"mon-mikrotik/internal/database"

	"github.com/google/uuid"
)

// User represents an API user
type User struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`    // Never expose password hash
	Role         string     `json:"role"` // admin, user, readonly
	Enabled      bool       `json:"enabled"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastLogin    *time.Time `json:"last_login,omitempty"`
}

// InitUserTable creates the users table if it doesn't exist
func InitUserTable() error {
	db := database.GetDB()

	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		role TEXT DEFAULT 'user',
		enabled INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_login DATETIME
	);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return err
	}

	// Create default admin if no users exist
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		// Default admin password: admin123 (should be changed immediately)
		hash, _ := HashPassword("admin123")
		_, err = db.Exec(`
			INSERT INTO users (id, username, password_hash, role, enabled)
			VALUES (?, 'admin', ?, 'admin', 1)
		`, uuid.New().String(), hash)
		if err != nil {
			return err
		}
	}

	return nil
}

// CreateUser creates a new user
func CreateUser(username, password, role string) (*User, error) {
	db := database.GetDB()

	// Check if username exists
	var exists int
	db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&exists)
	if exists > 0 {
		return nil, sql.ErrNoRows // Username already exists
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &User{
		ID:       uuid.New().String(),
		Username: username,
		Role:     role,
		Enabled:  true,
	}

	_, err = db.Exec(`
		INSERT INTO users (id, username, password_hash, role, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, 1, ?, ?)
	`, user.ID, user.Username, hash, user.Role, time.Now(), time.Now())
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByUsername finds a user by username
func GetUserByUsername(username string) (*User, string, error) {
	db := database.GetDB()

	var user User
	var passwordHash string
	var lastLogin sql.NullTime

	err := db.QueryRow(`
		SELECT id, username, password_hash, role, enabled, created_at, updated_at, last_login
		FROM users WHERE username = ?
	`, username).Scan(&user.ID, &user.Username, &passwordHash, &user.Role, &user.Enabled, &user.CreatedAt, &user.UpdatedAt, &lastLogin)
	if err != nil {
		return nil, "", err
	}

	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}

	return &user, passwordHash, nil
}

// GetUserByID finds a user by ID
func GetUserByID(id string) (*User, error) {
	db := database.GetDB()

	var user User
	var lastLogin sql.NullTime

	err := db.QueryRow(`
		SELECT id, username, role, enabled, created_at, updated_at, last_login
		FROM users WHERE id = ?
	`, id).Scan(&user.ID, &user.Username, &user.Role, &user.Enabled, &user.CreatedAt, &user.UpdatedAt, &lastLogin)
	if err != nil {
		return nil, err
	}

	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}

	return &user, nil
}

// UpdateLastLogin updates the user's last login time
func UpdateLastLogin(userID string) error {
	db := database.GetDB()
	_, err := db.Exec("UPDATE users SET last_login = ? WHERE id = ?", time.Now(), userID)
	return err
}

// GetAllUsers returns all users
func GetAllUsers() ([]User, error) {
	db := database.GetDB()

	rows, err := db.Query(`
		SELECT id, username, role, enabled, created_at, updated_at, last_login
		FROM users ORDER BY username
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var user User
		var lastLogin sql.NullTime
		err := rows.Scan(&user.ID, &user.Username, &user.Role, &user.Enabled, &user.CreatedAt, &user.UpdatedAt, &lastLogin)
		if err != nil {
			return nil, err
		}
		if lastLogin.Valid {
			user.LastLogin = &lastLogin.Time
		}
		users = append(users, user)
	}

	return users, nil
}

// UpdateUser updates user details
func UpdateUser(id string, role *string, enabled *bool) error {
	db := database.GetDB()

	if role != nil {
		db.Exec("UPDATE users SET role = ?, updated_at = ? WHERE id = ?", *role, time.Now(), id)
	}
	if enabled != nil {
		db.Exec("UPDATE users SET enabled = ?, updated_at = ? WHERE id = ?", *enabled, time.Now(), id)
	}

	return nil
}

// ChangePassword changes user password
func ChangePassword(id, newPassword string) error {
	db := database.GetDB()

	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	_, err = db.Exec("UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?", hash, time.Now(), id)
	return err
}

// DeleteUser removes a user
func DeleteUser(id string) error {
	db := database.GetDB()
	_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}
