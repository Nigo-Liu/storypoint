package usecase

import (
	"fmt"

	"storypoint/internal/domain"
)

// EstimationUsecase handles estimation business logic
type EstimationUsecase struct {
	estimationRepo domain.EstimationRepository
	voteRepo       domain.VoteRepository
	userRepo       domain.UserRepository
}

// NewEstimationUsecase creates a new estimation usecase
func NewEstimationUsecase(estimationRepo domain.EstimationRepository, voteRepo domain.VoteRepository, userRepo domain.UserRepository) *EstimationUsecase {
	return &EstimationUsecase{
		estimationRepo: estimationRepo,
		voteRepo:       voteRepo,
		userRepo:       userRepo,
	}
}

// CreateEstimationRequest represents a create estimation request
type CreateEstimationRequest struct {
	Name      string          `json:"name" binding:"required"`
	CardTitle string          `json:"card_title" binding:"required"`
	Category  domain.JobTitle `json:"category" binding:"required"`
}

// VoteRequest represents a vote request
type VoteRequest struct {
	StoryPoint domain.StoryPoint `json:"story_point" binding:"required"`
}

// CreateEstimation creates a new estimation
func (e *EstimationUsecase) CreateEstimation(ownerID int, req *CreateEstimationRequest) (*domain.Estimation, error) {
	estimation := &domain.Estimation{
		Name:      req.Name,
		CardTitle: req.CardTitle,
		Category:  req.Category,
		OwnerID:   ownerID,
		Status:    domain.StatusActive,
	}
	
	if err := e.estimationRepo.Create(estimation); err != nil {
		return nil, fmt.Errorf("failed to create estimation: %w", err)
	}
	
	// Get the created estimation with owner info
	createdEstimation, err := e.estimationRepo.GetByID(estimation.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created estimation: %w", err)
	}
	
	return createdEstimation, nil
}

// GetEstimation retrieves an estimation by ID
func (e *EstimationUsecase) GetEstimation(id int) (*domain.Estimation, error) {
	return e.estimationRepo.GetByID(id)
}

// GetEstimationWithVotes retrieves an estimation with all its votes
func (e *EstimationUsecase) GetEstimationWithVotes(id int) (*domain.Estimation, error) {
	return e.estimationRepo.GetWithVotes(id)
}

// GetAllEstimations retrieves all estimations
func (e *EstimationUsecase) GetAllEstimations() ([]*domain.Estimation, error) {
	return e.estimationRepo.GetAll()
}

// GetEstimationsByOwner retrieves estimations by owner ID
func (e *EstimationUsecase) GetEstimationsByOwner(ownerID int) ([]*domain.Estimation, error) {
	return e.estimationRepo.GetByOwnerID(ownerID)
}

// UpdateEstimation updates an estimation
func (e *EstimationUsecase) UpdateEstimation(id int, req *CreateEstimationRequest) (*domain.Estimation, error) {
	estimation, err := e.estimationRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	estimation.Name = req.Name
	estimation.CardTitle = req.CardTitle
	estimation.Category = req.Category
	
	if err := e.estimationRepo.Update(estimation); err != nil {
		return nil, fmt.Errorf("failed to update estimation: %w", err)
	}
	
	return estimation, nil
}

// DeleteEstimation deletes an estimation
func (e *EstimationUsecase) DeleteEstimation(id int) error {
	return e.estimationRepo.Delete(id)
}

// Vote votes on an estimation
func (e *EstimationUsecase) Vote(estimationID, userID int, req *VoteRequest) error {
	// Check if estimation exists and is active
	estimation, err := e.estimationRepo.GetByID(estimationID)
	if err != nil {
		return fmt.Errorf("estimation not found")
	}
	
	if estimation.Status != domain.StatusActive {
		return fmt.Errorf("estimation is not active")
	}
	
	// Check if user already voted
	existingVote, err := e.voteRepo.GetByEstimationAndUser(estimationID, userID)
	if err != nil {
		return fmt.Errorf("failed to check existing vote: %w", err)
	}
	
	if existingVote != nil {
		// Update existing vote
		existingVote.StoryPoint = req.StoryPoint
		return e.voteRepo.Update(existingVote)
	}
	
	// Create new vote
	vote := &domain.Vote{
		EstimationID: estimationID,
		UserID:       userID,
		StoryPoint:   req.StoryPoint,
	}
	
	return e.voteRepo.Create(vote)
}

// Unvote removes a vote from an estimation
func (e *EstimationUsecase) Unvote(estimationID, userID int) error {
	// Check if estimation exists and is active
	estimation, err := e.estimationRepo.GetByID(estimationID)
	if err != nil {
		return fmt.Errorf("estimation not found")
	}
	
	if estimation.Status != domain.StatusActive {
		return fmt.Errorf("estimation is not active")
	}
	
	// Check if user has voted
	existingVote, err := e.voteRepo.GetByEstimationAndUser(estimationID, userID)
	if err != nil {
		return fmt.Errorf("failed to check existing vote: %w", err)
	}
	
	if existingVote == nil {
		return fmt.Errorf("no vote found to remove")
	}
	
	return e.voteRepo.Delete(existingVote.ID)
}

// FinishEstimation finishes an estimation (only owner can do this)
func (e *EstimationUsecase) FinishEstimation(estimationID, userID int) error {
	estimation, err := e.estimationRepo.GetByID(estimationID)
	if err != nil {
		return fmt.Errorf("estimation not found")
	}
	
	// Check if user is the owner
	if estimation.OwnerID != userID {
		return fmt.Errorf("only the owner can finish the estimation")
	}
	
	// Update status to finished
	estimation.Status = domain.StatusFinished
	return e.estimationRepo.Update(estimation)
}

// GetEstimationResults returns the results of an estimation
func (e *EstimationUsecase) GetEstimationResults(estimationID int) (map[domain.StoryPoint]int, error) {
	votes, err := e.voteRepo.GetByEstimation(estimationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get votes: %w", err)
	}
	
	results := make(map[domain.StoryPoint]int)
	for _, vote := range votes {
		results[vote.StoryPoint]++
	}
	
	return results, nil
}
