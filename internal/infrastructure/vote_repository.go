package infrastructure

import (
	"database/sql"
	"fmt"
	"time"

	"storypoint/internal/domain"
)

// voteRepository implements the VoteRepository interface
type voteRepository struct {
	db *sql.DB
}

// NewVoteRepository creates a new vote repository
func NewVoteRepository(db *sql.DB) domain.VoteRepository {
	return &voteRepository{db: db}
}

// Create creates a new vote
func (r *voteRepository) Create(vote *domain.Vote) error {
	query := `
		INSERT INTO votes (estimation_id, user_id, story_point, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	
	now := time.Now()
	vote.CreatedAt = now
	vote.UpdatedAt = now
	
	result, err := r.db.Exec(query, vote.EstimationID, vote.UserID, vote.StoryPoint, vote.CreatedAt, vote.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create vote: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	
	vote.ID = int(id)
	return nil
}

// GetByEstimationAndUser retrieves a vote by estimation ID and user ID
func (r *voteRepository) GetByEstimationAndUser(estimationID, userID int) (*domain.Vote, error) {
	query := `
		SELECT v.id, v.estimation_id, v.user_id, v.story_point, v.created_at, v.updated_at,
		       u.id, u.email, u.username, u.job_title, u.role, u.is_online, u.created_at, u.updated_at
		FROM votes v
		LEFT JOIN users u ON v.user_id = u.id
		WHERE v.estimation_id = ? AND v.user_id = ?
	`
	
	vote := &domain.Vote{}
	user := &domain.User{}
	
	err := r.db.QueryRow(query, estimationID, userID).Scan(
		&vote.ID, &vote.EstimationID, &vote.UserID, &vote.StoryPoint, &vote.CreatedAt, &vote.UpdatedAt,
		&user.ID, &user.Email, &user.Username, &user.JobTitle, &user.Role, &user.IsOnline, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No vote found, not an error
		}
		return nil, fmt.Errorf("failed to get vote: %w", err)
	}
	
	vote.User = user
	return vote, nil
}

// GetByEstimation retrieves all votes for an estimation
func (r *voteRepository) GetByEstimation(estimationID int) ([]*domain.Vote, error) {
	query := `
		SELECT v.id, v.estimation_id, v.user_id, v.story_point, v.created_at, v.updated_at,
		       u.id, u.email, u.username, u.job_title, u.role, u.is_online, u.created_at, u.updated_at
		FROM votes v
		LEFT JOIN users u ON v.user_id = u.id
		WHERE v.estimation_id = ?
		ORDER BY v.created_at ASC
	`
	
	rows, err := r.db.Query(query, estimationID)
	if err != nil {
		return nil, fmt.Errorf("failed to query votes: %w", err)
	}
	defer rows.Close()
	
	var votes []*domain.Vote
	for rows.Next() {
		vote := &domain.Vote{}
		user := &domain.User{}
		
		err := rows.Scan(
			&vote.ID, &vote.EstimationID, &vote.UserID, &vote.StoryPoint, &vote.CreatedAt, &vote.UpdatedAt,
			&user.ID, &user.Email, &user.Username, &user.JobTitle, &user.Role, &user.IsOnline, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan vote: %w", err)
		}
		
		vote.User = user
		votes = append(votes, vote)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate votes: %w", err)
	}
	
	return votes, nil
}

// Update updates a vote
func (r *voteRepository) Update(vote *domain.Vote) error {
	query := `
		UPDATE votes 
		SET story_point = ?, updated_at = ?
		WHERE id = ?
	`
	
	vote.UpdatedAt = time.Now()
	
	_, err := r.db.Exec(query, vote.StoryPoint, vote.UpdatedAt, vote.ID)
	if err != nil {
		return fmt.Errorf("failed to update vote: %w", err)
	}
	
	return nil
}

// Delete deletes a vote
func (r *voteRepository) Delete(id int) error {
	query := `DELETE FROM votes WHERE id = ?`
	
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete vote: %w", err)
	}
	
	return nil
}

// DeleteByEstimationAndUser deletes a vote by estimation ID and user ID
func (r *voteRepository) DeleteByEstimationAndUser(estimationID, userID int) error {
	query := `DELETE FROM votes WHERE estimation_id = ? AND user_id = ?`
	
	_, err := r.db.Exec(query, estimationID, userID)
	if err != nil {
		return fmt.Errorf("failed to delete vote: %w", err)
	}
	
	return nil
}
