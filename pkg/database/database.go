package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

// DB represents the database connection
type DB struct {
	Connection *sql.DB
}

// NewDB creates a new database connection
func NewDB(dbPath string) (*DB, error) {
	// Ensure the directory exists
	dir := filepath.Dir(dbPath)
	if err := ensureDir(dir); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{Connection: conn}
	
	// Initialize tables
	if err := db.InitTables(); err != nil {
		return nil, fmt.Errorf("failed to initialize tables: %w", err)
	}

	return db, nil
}

// InitTables creates the necessary tables
func (db *DB) InitTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			username TEXT NOT NULL,
			password TEXT NOT NULL,
			job_title TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'user',
			is_online BOOLEAN NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS estimations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			card_title TEXT NOT NULL,
			category TEXT NOT NULL,
			owner_id INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (owner_id) REFERENCES users (id)
		)`,
		`CREATE TABLE IF NOT EXISTS votes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			estimation_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			story_point INTEGER NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (estimation_id) REFERENCES estimations (id),
			FOREIGN KEY (user_id) REFERENCES users (id),
			UNIQUE(estimation_id, user_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users (email)`,
		`CREATE INDEX IF NOT EXISTS idx_estimations_owner ON estimations (owner_id)`,
		`CREATE INDEX IF NOT EXISTS idx_votes_estimation ON votes (estimation_id)`,
		`CREATE INDEX IF NOT EXISTS idx_votes_user ON votes (user_id)`,
	}

	for _, query := range queries {
		if _, err := db.Connection.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query: %w", err)
		}
	}

	// Create default admin user
	return db.createDefaultAdmin()
}

// createDefaultAdmin creates the default admin user
func (db *DB) createDefaultAdmin() error {
	// Check if admin user already exists
	var count int
	err := db.Connection.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", "admin").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check admin user: %w", err)
	}

	if count > 0 {
		return nil // Admin user already exists
	}

	// Create admin user with hashed password
	// Generate proper hash for "admin" password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash admin password: %w", err)
	}
	
	_, err = db.Connection.Exec(`
		INSERT INTO users (email, username, password, job_title, role, is_online)
		VALUES (?, ?, ?, ?, ?, ?)
	`, "admin", "admin", hashedPassword, "後端", "admin", false)

	if err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	log.Println("Default admin user created: admin/admin")
	return nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.Connection.Close()
}

// ensureDir creates a directory if it doesn't exist
func ensureDir(dir string) error {
	if dir == "" {
		return nil
	}
	
	// Create directory if it doesn't exist
	return os.MkdirAll(dir, 0755)
}
