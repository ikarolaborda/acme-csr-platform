package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-csr-platform/internal/application/handlers"
	"go-csr-platform/internal/application/middlewares"
	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/domain/services"
	"go-csr-platform/internal/infrastructure/config"
	"go-csr-platform/internal/infrastructure/database"
	"go-csr-platform/pkg/jwt"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	_ "go-csr-platform/docs" // Import generated docs
)

// @title           ACME CSR Platform API
// @version         1.0
// @description     A comprehensive Corporate Social Responsibility platform API for managing campaigns, donations, and user activities.
// @description     This API provides endpoints for authentication, campaign management, donation processing, and administrative functions.

// @contact.name   API Support
// @contact.email  support@acme.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @tag.name Authentication
// @tag.description Authentication and user management endpoints

// @tag.name Campaigns
// @tag.description Campaign management endpoints

// @tag.name Donations
// @tag.description Donation processing and tracking endpoints

// @tag.name Admin
// @tag.description Administrative endpoints (requires admin role)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := initDatabase(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize Redis
	_ = initRedis(cfg.Redis)

	// Initialize JWT service
	jwtService := jwt.NewService(cfg.JWT.Secret, cfg.JWT.ExpiryTime)

	// Initialize repositories
	userRepo := database.NewPostgresUserRepository(db)
	campaignRepo := database.NewPostgresCampaignRepository(db)
	donationRepo := database.NewPostgresDonationRepository(db)

	// Initialize services
	campaignService := services.NewCampaignService(campaignRepo, userRepo, donationRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userRepo, jwtService)
	campaignHandler := handlers.NewCampaignHandler(campaignService)
	// donationHandler := handlers.NewDonationHandler(donationService) // Disabled temporarily

	// Setup router
	router := setupRouter(cfg, authHandler, campaignHandler, nil, jwtService)

	// Create server
	server := &http.Server{
		Addr:         cfg.Server.Host + ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func initDatabase(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := cfg.GetDSN()

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto migrate models
	if err := db.AutoMigrate(&models.User{}, &models.Campaign{}, &models.Donation{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	// Seed database with sample data
	if err := database.SeedDatabase(db); err != nil {
		log.Printf("Warning: Failed to seed database: %v", err)
	}

	return db, nil
}

func initRedis(cfg config.RedisConfig) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.GetRedisAddr(),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v", err)
	}

	return client
}

// healthCheck godoc
// @Summary      Health check endpoint
// @Description  Check if the API server is running and healthy
// @Tags         Health
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Service is healthy"
// @Router       /health [get]
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"service":   "acme-csr-platform",
	})
}

func setupRouter(cfg *config.Config, authHandler *handlers.SimpleAuthHandler, campaignHandler *handlers.CampaignHandler, donationHandler *handlers.DonationHandler, jwtService *jwt.Service) *gin.Engine {
	// Set Gin mode
	if cfg.Server.Host == "0.0.0.0" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Add middlewares
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middlewares.CORSMiddleware())

	// Swagger documentation endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check endpoint
	router.GET("/health", healthCheck)

	// API routes
	api := router.Group("/api/v1")
	{
		// Public auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/register", authHandler.Register)
		}

		// Protected auth routes
		authProtected := api.Group("/auth")
		authProtected.Use(middlewares.AuthMiddleware(jwtService))
		{
			authProtected.GET("/profile", authHandler.GetProfile)
			authProtected.PUT("/profile", authHandler.UpdateProfile)
			authProtected.POST("/logout", authHandler.Logout)
		}

		// Campaign routes (public read, protected write)
		campaigns := api.Group("/campaigns")
		{
			campaigns.GET("", campaignHandler.GetCampaigns)
			campaigns.GET("/:id", campaignHandler.GetCampaign)
		}

		// Protected campaign routes
		campaignsProtected := api.Group("/campaigns")
		campaignsProtected.Use(middlewares.AuthMiddleware(jwtService))
		{
			campaignsProtected.POST("", campaignHandler.CreateCampaign)
			campaignsProtected.PUT("/:id", campaignHandler.UpdateCampaign)
			campaignsProtected.DELETE("/:id", campaignHandler.DeleteCampaign)
		}

		// Admin routes
		admin := api.Group("/admin")
		admin.Use(middlewares.AuthMiddleware(jwtService))
		admin.Use(middlewares.AdminMiddleware())
		{
			// admin.GET("/campaigns/pending", campaignHandler.GetPendingCampaigns)
			// admin.POST("/campaigns/:id/approve", campaignHandler.ApproveCampaign)
			// admin.GET("/dashboard", adminHandler.GetDashboard)
		}
	}

	return router
}
