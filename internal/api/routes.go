package api

import (
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
	
	"github.com/lawfirm-discovery/wikicode-backend/internal/sandbox"
)

func SetupRoutes(r *gin.Engine, db *sqlx.DB, rdb *redis.Client, sm *sandbox.Manager, jwtSecret string) {
	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "wikicode-backend"})
	})

	// API routes
	api := r.Group("/api")
	
	// Auth routes
	authHandler := NewAuthHandler(db, rdb, jwtSecret)
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.GET("/me", AuthMiddleware(jwtSecret), authHandler.GetMe)
	}

	// Project routes
	projectHandler := NewProjectHandler(db, rdb)
	projects := api.Group("/projects")
	{
		projects.GET("/", projectHandler.ListProjects)
		projects.POST("/", AuthMiddleware(jwtSecret), projectHandler.CreateProject)
		projects.GET("/:id", projectHandler.GetProject)
		projects.PUT("/:id", AuthMiddleware(jwtSecret), projectHandler.UpdateProject)
		projects.GET("/:id/branches", projectHandler.ListBranches)
		projects.POST("/:id/branches", AuthMiddleware(jwtSecret), projectHandler.CreateBranch)
		projects.GET("/:id/members", projectHandler.ListMembers)
		projects.POST("/:id/members", AuthMiddleware(jwtSecret), projectHandler.AddMember)
	}

	// AI routes
	aiHandler := NewAIHandler(db, rdb)
	ai := api.Group("/ai")
	ai.Use(AuthMiddleware(jwtSecret))
	{
		ai.POST("/generate", aiHandler.GenerateCode)
		ai.POST("/modify", aiHandler.ModifyCode)
		ai.POST("/chat", aiHandler.Chat)
	}

	// Sandbox routes
	sandboxHandler := NewSandboxHandler(db, sm)
	sandbox := api.Group("/sandbox")
	sandbox.Use(AuthMiddleware(jwtSecret))
	{
		sandbox.POST("/create", sandboxHandler.CreateSandbox)
		sandbox.GET("/:id/status", sandboxHandler.GetStatus)
		sandbox.GET("/:id/preview", sandboxHandler.GetPreview)
	}
}