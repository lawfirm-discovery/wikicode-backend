package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/lawfirm-discovery/wikicode-backend/internal/api"
	"github.com/lawfirm-discovery/wikicode-backend/internal/sandbox"
)

func main() {
	// Environment variables
	databaseURL := getEnv("DATABASE_URL", "postgres://wikicode:wikicode@localhost:5434/wikicode?sslmode=disable")
	redisURL := getEnv("REDIS_URL", "redis://localhost:6380")
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-this")
	port := getEnv("PORT", "4000")

	// Database connection
	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("✅ Database connected successfully")

	// Redis connection
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("Failed to parse Redis URL: %v", err)
	}
	rdb := redis.NewClient(opt)

	// Test Redis connection
	ctx := rdb.Context()
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("✅ Redis connected successfully")

	// Sandbox manager
	sandboxManager := sandbox.NewManager()

	// Gin setup
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	
	r := gin.Default()

	// CORS middleware
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"*"}
	r.Use(cors.New(config))

	// Routes setup
	api.SetupRoutes(r, db, rdb, sandboxManager, jwtSecret)

	// Start server
	log.Printf("🚀 Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}