package main

import (
	"log"
	"os"

	"storypoint/internal/infrastructure"
	"storypoint/internal/interfaces"
	"storypoint/internal/usecase"
	"storypoint/pkg/auth"
	"storypoint/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	db, err := database.NewDB("./data/storypoint.db")
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Initialize repositories
	userRepo := infrastructure.NewUserRepository(db.Connection)
	estimationRepo := infrastructure.NewEstimationRepository(db.Connection)
	voteRepo := infrastructure.NewVoteRepository(db.Connection)

	// Initialize auth service
	authService := auth.NewAuthService("your-secret-key-change-this-in-production")

	// Initialize use cases
	userUsecase := usecase.NewUserUsecase(userRepo, authService)
	estimationUsecase := usecase.NewEstimationUsecase(estimationRepo, voteRepo, userRepo)

	// Initialize handlers
	userHandler := interfaces.NewUserHandler(userUsecase)
	estimationHandler := interfaces.NewEstimationHandler(estimationUsecase)
	webHandler := interfaces.NewWebHandler(authService)

	// Initialize Gin router
	router := gin.Default()

	// Load HTML templates
	router.LoadHTMLGlob("web/templates/*")

	// Serve static files
	router.Static("/static", "./web/static")

	// Web routes (pages)
	router.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/dashboard")
	})
	router.GET("/login", webHandler.LoginPage)
	router.GET("/dashboard", interfaces.OptionalAuthMiddleware(authService), webHandler.DashboardPage)
	router.GET("/estimations", interfaces.OptionalAuthMiddleware(authService), webHandler.EstimationsPage)
	router.GET("/estimations/:id", interfaces.OptionalAuthMiddleware(authService), webHandler.EstimationDetailPage)
	router.GET("/users", interfaces.OptionalAuthMiddleware(authService), webHandler.UsersPage)

	// API routes
	api := router.Group("/api")
	{
		// Auth routes
		api.POST("/login", userHandler.Login)
		api.POST("/logout", interfaces.AuthMiddleware(authService), userHandler.Logout)
		api.GET("/me", interfaces.AuthMiddleware(authService), userHandler.GetCurrentUser)

		// User routes
		users := api.Group("/users")
		users.Use(interfaces.AuthMiddleware(authService))
		{
			users.GET("", userHandler.GetAllUsers)
			users.POST("", userHandler.CreateUser)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}

		// Estimation routes
		estimations := api.Group("/estimations")
		estimations.Use(interfaces.AuthMiddleware(authService))
		{
			estimations.GET("", estimationHandler.GetAllEstimations)
			estimations.POST("", estimationHandler.CreateEstimation)
			estimations.GET("/:id", estimationHandler.GetEstimation)
			estimations.GET("/:id/votes", estimationHandler.GetEstimationWithVotes)
			estimations.PUT("/:id", estimationHandler.UpdateEstimation)
			estimations.DELETE("/:id", estimationHandler.DeleteEstimation)
			estimations.POST("/:id/vote", estimationHandler.Vote)
			estimations.POST("/:id/unvote", estimationHandler.Unvote)
			estimations.POST("/:id/finish", estimationHandler.FinishEstimation)
			estimations.GET("/:id/results", estimationHandler.GetEstimationResults)
		}
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(router.Run(":" + port))
}
