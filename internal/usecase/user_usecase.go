package usecase

import (
	"fmt"

	"storypoint/internal/domain"
	"storypoint/pkg/auth"
)

// UserUsecase handles user business logic
type UserUsecase struct {
	userRepo    domain.UserRepository
	authService *auth.AuthService
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(userRepo domain.UserRepository, authService *auth.AuthService) *UserUsecase {
	return &UserUsecase{
		userRepo:    userRepo,
		authService: authService,
	}
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	Token    string      `json:"token"`
	User     *domain.User `json:"user"`
}

// CreateUserRequest represents a create user request
type CreateUserRequest struct {
	Email    string           `json:"email" binding:"required,email"`
	Username string           `json:"username" binding:"required"`
	Password string           `json:"password" binding:"required,min=6"`
	JobTitle domain.JobTitle  `json:"job_title" binding:"required"`
}

// Login authenticates a user and returns a token
func (u *UserUsecase) Login(req *LoginRequest) (*LoginResponse, error) {
	// Get user by email
	user, err := u.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	
	// Check password
	if !u.authService.CheckPassword(req.Password, user.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}
	
	// Set user online
	user.IsOnline = true
	if err := u.userRepo.SetOnlineStatus(user.ID, true); err != nil {
		return nil, fmt.Errorf("failed to set online status: %w", err)
	}
	
	// Generate token
	token, err := u.authService.GenerateToken(user.ID, user.Email, user.Username, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}
	
	return &LoginResponse{
		Token: token,
		User:  user,
	}, nil
}

// CreateUser creates a new user
func (u *UserUsecase) CreateUser(req *CreateUserRequest) (*domain.User, error) {
	// Check if user already exists
	existingUser, err := u.userRepo.GetByEmail(req.Email)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}
	
	// Hash password
	hashedPassword, err := u.authService.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}
	
	// Create user
	user := &domain.User{
		Email:    req.Email,
		Username: req.Username,
		Password: hashedPassword,
		JobTitle: req.JobTitle,
		Role:     domain.RoleUser,
		IsOnline: false,
	}
	
	if err := u.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	
	// Clear password from response
	user.Password = ""
	return user, nil
}

// GetUser retrieves a user by ID
func (u *UserUsecase) GetUser(id int) (*domain.User, error) {
	user, err := u.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	// Clear password from response
	user.Password = ""
	return user, nil
}

// GetAllUsers retrieves all users
func (u *UserUsecase) GetAllUsers() ([]*domain.User, error) {
	users, err := u.userRepo.GetAll()
	if err != nil {
		return nil, err
	}
	
	// Clear passwords from response
	for _, user := range users {
		user.Password = ""
	}
	
	return users, nil
}

// UpdateUser updates a user
func (u *UserUsecase) UpdateUser(id int, req *CreateUserRequest) (*domain.User, error) {
	// Get existing user
	user, err := u.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	// Check if email is being changed and if it already exists
	if user.Email != req.Email {
		existingUser, err := u.userRepo.GetByEmail(req.Email)
		if err == nil && existingUser != nil {
			return nil, fmt.Errorf("user with email %s already exists", req.Email)
		}
	}
	
	// Hash password if provided
	hashedPassword := user.Password
	if req.Password != "" {
		hashedPassword, err = u.authService.HashPassword(req.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
	}
	
	// Update user
	user.Email = req.Email
	user.Username = req.Username
	user.Password = hashedPassword
	user.JobTitle = req.JobTitle
	
	if err := u.userRepo.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}
	
	// Clear password from response
	user.Password = ""
	return user, nil
}

// DeleteUser deletes a user
func (u *UserUsecase) DeleteUser(id int) error {
	return u.userRepo.Delete(id)
}

// Logout logs out a user
func (u *UserUsecase) Logout(id int) error {
	return u.userRepo.SetOnlineStatus(id, false)
}
