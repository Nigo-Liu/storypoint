package interfaces

import (
	"net/http"
	"strconv"

	"storypoint/internal/usecase"

	"github.com/gin-gonic/gin"
)

// EstimationHandler handles estimation-related HTTP requests
type EstimationHandler struct {
	estimationUsecase *usecase.EstimationUsecase
}

// NewEstimationHandler creates a new estimation handler
func NewEstimationHandler(estimationUsecase *usecase.EstimationUsecase) *EstimationHandler {
	return &EstimationHandler{
		estimationUsecase: estimationUsecase,
	}
}

// CreateEstimation handles estimation creation
func (h *EstimationHandler) CreateEstimation(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req usecase.CreateEstimationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	estimation, err := h.estimationUsecase.CreateEstimation(userID.(int), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, estimation)
}

// GetEstimation handles getting an estimation by ID
func (h *EstimationHandler) GetEstimation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid estimation ID"})
		return
	}

	estimation, err := h.estimationUsecase.GetEstimation(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, estimation)
}

// GetEstimationWithVotes handles getting an estimation with votes
func (h *EstimationHandler) GetEstimationWithVotes(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid estimation ID"})
		return
	}

	estimation, err := h.estimationUsecase.GetEstimationWithVotes(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, estimation)
}

// GetAllEstimations handles getting all estimations
func (h *EstimationHandler) GetAllEstimations(c *gin.Context) {
	estimations, err := h.estimationUsecase.GetAllEstimations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, estimations)
}

// GetEstimationsByOwner handles getting estimations by owner
func (h *EstimationHandler) GetEstimationsByOwner(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	estimations, err := h.estimationUsecase.GetEstimationsByOwner(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, estimations)
}

// UpdateEstimation handles updating an estimation
func (h *EstimationHandler) UpdateEstimation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid estimation ID"})
		return
	}

	var req usecase.CreateEstimationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	estimation, err := h.estimationUsecase.UpdateEstimation(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, estimation)
}

// DeleteEstimation handles deleting an estimation
func (h *EstimationHandler) DeleteEstimation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid estimation ID"})
		return
	}

	if err := h.estimationUsecase.DeleteEstimation(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Estimation deleted successfully"})
}

// Vote handles voting on an estimation
func (h *EstimationHandler) Vote(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid estimation ID"})
		return
	}

	var req usecase.VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.estimationUsecase.Vote(id, userID.(int), &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Vote recorded successfully"})
}

// Unvote handles removing a vote from an estimation
func (h *EstimationHandler) Unvote(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid estimation ID"})
		return
	}

	if err := h.estimationUsecase.Unvote(id, userID.(int)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Vote removed successfully"})
}

// FinishEstimation handles finishing an estimation
func (h *EstimationHandler) FinishEstimation(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid estimation ID"})
		return
	}

	if err := h.estimationUsecase.FinishEstimation(id, userID.(int)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Estimation finished successfully"})
}

// GetEstimationResults handles getting estimation results
func (h *EstimationHandler) GetEstimationResults(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid estimation ID"})
		return
	}

	results, err := h.estimationUsecase.GetEstimationResults(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}
