package domain

import (
	"time"
)

// UserRole represents the role of a user
type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

// JobTitle represents the job title of a user
type JobTitle string

const (
	JobTitleUIUX     JobTitle = "UI/UX"
	JobTitleFrontend JobTitle = "前端"
	JobTitleBackend  JobTitle = "後端"
	JobTitleDevOps   JobTitle = "DevOps / Infra"
)

// User represents a user in the system
type User struct {
	ID        int       `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Username  string    `json:"username" db:"username"`
	Password  string    `json:"-" db:"password"` // Hidden from JSON
	JobTitle  JobTitle  `json:"job_title" db:"job_title"`
	Role      UserRole  `json:"role" db:"role"`
	IsOnline  bool      `json:"is_online" db:"is_online"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(user *User) error
	GetByID(id int) (*User, error)
	GetByEmail(email string) (*User, error)
	GetAll() ([]*User, error)
	Update(user *User) error
	Delete(id int) error
	SetOnlineStatus(id int, isOnline bool) error
}
