package domain

import (
	"time"
)

// EstimationStatus represents the status of an estimation
type EstimationStatus string

const (
	StatusActive   EstimationStatus = "active"
	StatusFinished EstimationStatus = "finished"
)

// StoryPoint represents the story point values
type StoryPoint int

const (
	StoryPoint1  StoryPoint = 1
	StoryPoint2  StoryPoint = 2
	StoryPoint3  StoryPoint = 3
	StoryPoint5  StoryPoint = 5
	StoryPoint8  StoryPoint = 8
	StoryPoint13 StoryPoint = 13
)

// Estimation represents an estimation session
type Estimation struct {
	ID          int              `json:"id" db:"id"`
	Name        string           `json:"name" db:"name"`
	CardTitle   string           `json:"card_title" db:"card_title"`
	Category    JobTitle         `json:"category" db:"category"`
	OwnerID     int              `json:"owner_id" db:"owner_id"`
	Status      EstimationStatus `json:"status" db:"status"`
	CreatedAt   time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at" db:"updated_at"`
	Owner       *User            `json:"owner,omitempty"`
	Votes       []*Vote          `json:"votes,omitempty"`
}

// Vote represents a user's vote in an estimation
type Vote struct {
	ID           int        `json:"id" db:"id"`
	EstimationID int        `json:"estimation_id" db:"estimation_id"`
	UserID       int        `json:"user_id" db:"user_id"`
	StoryPoint   StoryPoint `json:"story_point" db:"story_point"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
	User         *User      `json:"user,omitempty"`
}

// EstimationRepository defines the interface for estimation data operations
type EstimationRepository interface {
	Create(estimation *Estimation) error
	GetByID(id int) (*Estimation, error)
	GetAll() ([]*Estimation, error)
	GetByOwnerID(ownerID int) ([]*Estimation, error)
	Update(estimation *Estimation) error
	Delete(id int) error
	GetWithVotes(id int) (*Estimation, error)
}

// VoteRepository defines the interface for vote data operations
type VoteRepository interface {
	Create(vote *Vote) error
	GetByEstimationAndUser(estimationID, userID int) (*Vote, error)
	GetByEstimation(estimationID int) ([]*Vote, error)
	Update(vote *Vote) error
	Delete(id int) error
	DeleteByEstimationAndUser(estimationID, userID int) error
}
