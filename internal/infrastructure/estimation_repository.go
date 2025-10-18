package infrastructure

import (
	"database/sql"
	"fmt"
	"time"

	"storypoint/internal/domain"
)

// estimationRepository implements the EstimationRepository interface
type estimationRepository struct {
	db *sql.DB
}

// NewEstimationRepository creates a new estimation repository
func NewEstimationRepository(db *sql.DB) domain.EstimationRepository {
	return &estimationRepository{db: db}
}

// Create creates a new estimation
func (r *estimationRepository) Create(estimation *domain.Estimation) error {
	query := `
		INSERT INTO estimations (name, card_title, category, owner_id, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	
	now := time.Now()
	estimation.CreatedAt = now
	estimation.UpdatedAt = now
	
	result, err := r.db.Exec(query, estimation.Name, estimation.CardTitle, estimation.Category, estimation.OwnerID, estimation.Status, estimation.CreatedAt, estimation.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create estimation: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	
	estimation.ID = int(id)
	return nil
}

// GetByID retrieves an estimation by ID
func (r *estimationRepository) GetByID(id int) (*domain.Estimation, error) {
	query := `
		SELECT e.id, e.name, e.card_title, e.category, e.owner_id, e.status, e.created_at, e.updated_at,
		       u.id, u.email, u.username, u.job_title, u.role, u.is_online, u.created_at, u.updated_at
		FROM estimations e
		LEFT JOIN users u ON e.owner_id = u.id
		WHERE e.id = ?
	`
	
	estimation := &domain.Estimation{}
	owner := &domain.User{}
	
	err := r.db.QueryRow(query, id).Scan(
		&estimation.ID, &estimation.Name, &estimation.CardTitle, &estimation.Category,
		&estimation.OwnerID, &estimation.Status, &estimation.CreatedAt, &estimation.UpdatedAt,
		&owner.ID, &owner.Email, &owner.Username, &owner.JobTitle, &owner.Role, &owner.IsOnline, &owner.CreatedAt, &owner.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("estimation not found")
		}
		return nil, fmt.Errorf("failed to get estimation: %w", err)
	}
	
	estimation.Owner = owner
	return estimation, nil
}

// GetAll retrieves all estimations
func (r *estimationRepository) GetAll() ([]*domain.Estimation, error) {
	query := `
		SELECT e.id, e.name, e.card_title, e.category, e.owner_id, e.status, e.created_at, e.updated_at,
		       u.id, u.email, u.username, u.job_title, u.role, u.is_online, u.created_at, u.updated_at
		FROM estimations e
		LEFT JOIN users u ON e.owner_id = u.id
		ORDER BY e.created_at DESC
	`
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query estimations: %w", err)
	}
	defer rows.Close()
	
	var estimations []*domain.Estimation
	for rows.Next() {
		estimation := &domain.Estimation{}
		owner := &domain.User{}
		
		err := rows.Scan(
			&estimation.ID, &estimation.Name, &estimation.CardTitle, &estimation.Category,
			&estimation.OwnerID, &estimation.Status, &estimation.CreatedAt, &estimation.UpdatedAt,
			&owner.ID, &owner.Email, &owner.Username, &owner.JobTitle, &owner.Role, &owner.IsOnline, &owner.CreatedAt, &owner.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan estimation: %w", err)
		}
		
		estimation.Owner = owner
		estimations = append(estimations, estimation)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate estimations: %w", err)
	}
	
	return estimations, nil
}

// GetByOwnerID retrieves estimations by owner ID
func (r *estimationRepository) GetByOwnerID(ownerID int) ([]*domain.Estimation, error) {
	query := `
		SELECT e.id, e.name, e.card_title, e.category, e.owner_id, e.status, e.created_at, e.updated_at,
		       u.id, u.email, u.username, u.job_title, u.role, u.is_online, u.created_at, u.updated_at
		FROM estimations e
		LEFT JOIN users u ON e.owner_id = u.id
		WHERE e.owner_id = ?
		ORDER BY e.created_at DESC
	`
	
	rows, err := r.db.Query(query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to query estimations: %w", err)
	}
	defer rows.Close()
	
	var estimations []*domain.Estimation
	for rows.Next() {
		estimation := &domain.Estimation{}
		owner := &domain.User{}
		
		err := rows.Scan(
			&estimation.ID, &estimation.Name, &estimation.CardTitle, &estimation.Category,
			&estimation.OwnerID, &estimation.Status, &estimation.CreatedAt, &estimation.UpdatedAt,
			&owner.ID, &owner.Email, &owner.Username, &owner.JobTitle, &owner.Role, &owner.IsOnline, &owner.CreatedAt, &owner.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan estimation: %w", err)
		}
		
		estimation.Owner = owner
		estimations = append(estimations, estimation)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate estimations: %w", err)
	}
	
	return estimations, nil
}

// Update updates an estimation
func (r *estimationRepository) Update(estimation *domain.Estimation) error {
	query := `
		UPDATE estimations 
		SET name = ?, card_title = ?, category = ?, owner_id = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	
	estimation.UpdatedAt = time.Now()
	
	_, err := r.db.Exec(query, estimation.Name, estimation.CardTitle, estimation.Category, estimation.OwnerID, estimation.Status, estimation.UpdatedAt, estimation.ID)
	if err != nil {
		return fmt.Errorf("failed to update estimation: %w", err)
	}
	
	return nil
}

// Delete deletes an estimation
func (r *estimationRepository) Delete(id int) error {
	query := `DELETE FROM estimations WHERE id = ?`
	
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete estimation: %w", err)
	}
	
	return nil
}

// GetWithVotes retrieves an estimation with all its votes
func (r *estimationRepository) GetWithVotes(id int) (*domain.Estimation, error) {
	estimation, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	// Get votes for this estimation
	voteRepo := NewVoteRepository(r.db)
	votes, err := voteRepo.GetByEstimation(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get votes: %w", err)
	}
	
	estimation.Votes = votes
	return estimation, nil
}
