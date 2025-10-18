package infrastructure

import (
	"database/sql"
	"fmt"
	"time"

	"storypoint/internal/domain"
)

// userRepository implements the UserRepository interface
type userRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

// Create creates a new user
func (r *userRepository) Create(user *domain.User) error {
	query := `
		INSERT INTO users (email, username, password, job_title, role, is_online, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	
	result, err := r.db.Exec(query, user.Email, user.Username, user.Password, user.JobTitle, user.Role, user.IsOnline, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	
	user.ID = int(id)
	return nil
}

// GetByID retrieves a user by ID
func (r *userRepository) GetByID(id int) (*domain.User, error) {
	query := `
		SELECT id, email, username, password, job_title, role, is_online, created_at, updated_at
		FROM users WHERE id = ?
	`
	
	user := &domain.User{}
	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Username, &user.Password,
		&user.JobTitle, &user.Role, &user.IsOnline, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return user, nil
}

// GetByEmail retrieves a user by email
func (r *userRepository) GetByEmail(email string) (*domain.User, error) {
	query := `
		SELECT id, email, username, password, job_title, role, is_online, created_at, updated_at
		FROM users WHERE email = ?
	`
	
	user := &domain.User{}
	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Username, &user.Password,
		&user.JobTitle, &user.Role, &user.IsOnline, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return user, nil
}

// GetAll retrieves all users
func (r *userRepository) GetAll() ([]*domain.User, error) {
	query := `
		SELECT id, email, username, password, job_title, role, is_online, created_at, updated_at
		FROM users ORDER BY created_at DESC
	`
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()
	
	var users []*domain.User
	for rows.Next() {
		user := &domain.User{}
		err := rows.Scan(
			&user.ID, &user.Email, &user.Username, &user.Password,
			&user.JobTitle, &user.Role, &user.IsOnline, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate users: %w", err)
	}
	
	return users, nil
}

// Update updates a user
func (r *userRepository) Update(user *domain.User) error {
	query := `
		UPDATE users 
		SET email = ?, username = ?, password = ?, job_title = ?, role = ?, is_online = ?, updated_at = ?
		WHERE id = ?
	`
	
	user.UpdatedAt = time.Now()
	
	_, err := r.db.Exec(query, user.Email, user.Username, user.Password, user.JobTitle, user.Role, user.IsOnline, user.UpdatedAt, user.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	return nil
}

// Delete deletes a user
func (r *userRepository) Delete(id int) error {
	query := `DELETE FROM users WHERE id = ?`
	
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	
	return nil
}

// SetOnlineStatus sets the online status of a user
func (r *userRepository) SetOnlineStatus(id int, isOnline bool) error {
	query := `UPDATE users SET is_online = ?, updated_at = ? WHERE id = ?`
	
	_, err := r.db.Exec(query, isOnline, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to set online status: %w", err)
	}
	
	return nil
}
