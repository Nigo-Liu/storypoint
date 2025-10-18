package interfaces

import (
	"net/http"

	"storypoint/pkg/auth"

	"github.com/gin-gonic/gin"
)

// WebHandler handles web page requests
type WebHandler struct {
	authService *auth.AuthService
}

// NewWebHandler creates a new web handler
func NewWebHandler(authService *auth.AuthService) *WebHandler {
	return &WebHandler{
		authService: authService,
	}
}

// LoginPage renders the login page
func (h *WebHandler) LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{})
}

// DashboardPage renders the dashboard page
func (h *WebHandler) DashboardPage(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", gin.H{})
}

// EstimationsPage renders the estimations page
func (h *WebHandler) EstimationsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "estimations.html", gin.H{})
}

// EstimationDetailPage renders the estimation detail page
func (h *WebHandler) EstimationDetailPage(c *gin.Context) {
	c.HTML(http.StatusOK, "estimation_detail.html", gin.H{})
}

// UsersPage renders the users page
func (h *WebHandler) UsersPage(c *gin.Context) {
	c.HTML(http.StatusOK, "users.html", gin.H{})
}
