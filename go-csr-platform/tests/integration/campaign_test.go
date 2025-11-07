//go:build integration
// +build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-csr-platform/internal/application/dto"
	"go-csr-platform/internal/application/handlers"
	"go-csr-platform/internal/application/middlewares"
	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/infrastructure/config"
	"go-csr-platform/internal/infrastructure/database"
	"go-csr-platform/pkg/jwt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type CampaignIntegrationTestSuite struct {
	suite.Suite
	db              *gorm.DB
	router          *gin.Engine
	userRepo        *database.PostgresUserRepository
	campaignHandler *handlers.CampaignHandler
	authHandler     *handlers.AuthHandler
	jwtService      *jwt.Service
	testUser        *models.User
	adminUser       *models.User
	authToken       string
	adminToken      string
}

func (suite *CampaignIntegrationTestSuite) SetupSuite() {
	// Setup test database
	cfg := &config.DatabaseConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "postgres",
		DBName:   "acme_csr_test",
		SSLMode:  "disable",
		TimeZone: "UTC",
	}

	var err error
	suite.db, err = gorm.Open(postgres.Open(cfg.GetDSN()), &gorm.Config{})
	suite.Require().NoError(err)

	// Migrate test schema
	err = suite.db.AutoMigrate(&models.User{}, &models.Campaign{}, &models.Donation{})
	suite.Require().NoError(err)

	// Setup services
	suite.jwtService = jwt.NewService("test-secret-key", 24*time.Hour)
	suite.userRepo = database.NewPostgresUserRepository(suite.db).(*database.PostgresUserRepository)

	// Setup handlers
	suite.authHandler = handlers.NewAuthHandler(suite.userRepo, suite.jwtService)
	// suite.campaignHandler = handlers.NewCampaignHandler(campaignService)

	// Setup router
	gin.SetMode(gin.TestMode)
	suite.router = gin.New()
	suite.setupRoutes()

	// Create test users
	suite.createTestUsers()
}

func (suite *CampaignIntegrationTestSuite) TearDownSuite() {
	// Clean up test data
	suite.db.Exec("DROP TABLE IF EXISTS donations, campaigns, users")
}

func (suite *CampaignIntegrationTestSuite) SetupTest() {
	// Clean test data before each test
	suite.db.Exec("DELETE FROM donations")
	suite.db.Exec("DELETE FROM campaigns")
	suite.db.Exec("DELETE FROM users WHERE email != ? AND email != ?", suite.testUser.Email, suite.adminUser.Email)
}

func (suite *CampaignIntegrationTestSuite) setupRoutes() {
	api := suite.router.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	auth.POST("/login", suite.authHandler.Login)
	auth.POST("/register", suite.authHandler.Register)

	// Protected routes
	protected := api.Group("/")
	protected.Use(middlewares.AuthMiddleware(suite.jwtService))

	// Campaign routes
	campaigns := protected.Group("/campaigns")
	// campaigns.POST("", suite.campaignHandler.CreateCampaign)
	// campaigns.GET("", suite.campaignHandler.GetCampaigns)
	// campaigns.GET("/:id", suite.campaignHandler.GetCampaign)
	// campaigns.PUT("/:id", suite.campaignHandler.UpdateCampaign)
	// campaigns.DELETE("/:id", suite.campaignHandler.DeleteCampaign)
}

func (suite *CampaignIntegrationTestSuite) createTestUsers() {
	// Create regular test user
	suite.testUser = &models.User{
		Name:       "Test User",
		Email:      "test@example.com",
		Password:   "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // "password"
		Role:       models.RoleUser,
		IsActive:   true,
		EmployeeID: stringPtr("EMP001"),
		Department: stringPtr("Engineering"),
	}
	suite.Require().NoError(suite.userRepo.Create(context.Background(), suite.testUser))

	// Create admin test user
	suite.adminUser = &models.User{
		Name:       "Admin User",
		Email:      "admin@example.com",
		Password:   "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // "password"
		Role:       models.RoleAdmin,
		IsActive:   true,
		EmployeeID: stringPtr("EMP002"),
		Department: stringPtr("Management"),
	}
	suite.Require().NoError(suite.userRepo.Create(context.Background(), suite.adminUser))

	// Generate auth tokens
	var err error
	suite.authToken, _, err = suite.jwtService.GenerateToken(suite.testUser.ID, suite.testUser.Email, string(suite.testUser.Role))
	suite.Require().NoError(err)

	suite.adminToken, _, err = suite.jwtService.GenerateToken(suite.adminUser.ID, suite.adminUser.Email, string(suite.adminUser.Role))
	suite.Require().NoError(err)
}

func (suite *CampaignIntegrationTestSuite) TestUserAuthentication() {
	// Test successful login
	loginReq := dto.LoginRequest{
		Email:    "test@example.com",
		Password: "password",
	}

	body, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response dto.LoginResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), response.Token)
	assert.Equal(suite.T(), "test@example.com", response.User.Email)
}

func (suite *CampaignIntegrationTestSuite) TestUserRegistration() {
	registerReq := dto.CreateUserRequest{
		Name:       "New User",
		Email:      "newuser@example.com",
		Password:   "password123",
		EmployeeID: stringPtr("EMP003"),
		Department: stringPtr("Marketing"),
	}

	body, _ := json.Marshal(registerReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response dto.LoginResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), response.Token)
	assert.Equal(suite.T(), "newuser@example.com", response.User.Email)
}

func (suite *CampaignIntegrationTestSuite) TestInvalidLogin() {
	loginReq := dto.LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	body, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

func (suite *CampaignIntegrationTestSuite) TestDuplicateUserRegistration() {
	// Try to register with existing email
	registerReq := dto.CreateUserRequest{
		Name:     "Duplicate User",
		Email:    "test@example.com", // Existing email
		Password: "password123",
	}

	body, _ := json.Marshal(registerReq)
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusConflict, w.Code)
}

func (suite *CampaignIntegrationTestSuite) TestProtectedEndpointWithoutAuth() {
	req := httptest.NewRequest("GET", "/api/v1/campaigns", nil)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

func (suite *CampaignIntegrationTestSuite) TestProtectedEndpointWithValidAuth() {
	req := httptest.NewRequest("GET", "/api/v1/campaigns", nil)
	req.Header.Set("Authorization", "Bearer "+suite.authToken)

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	// Should not be unauthorized (might be 404 or 200 depending on implementation)
	assert.NotEqual(suite.T(), http.StatusUnauthorized, w.Code)
}

func (suite *CampaignIntegrationTestSuite) TestProtectedEndpointWithInvalidAuth() {
	req := httptest.NewRequest("GET", "/api/v1/campaigns", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

// Benchmark tests
func (suite *CampaignIntegrationTestSuite) TestConcurrentUserLogins() {
	// Test concurrent login requests
	const numConcurrent = 10

	loginReq := dto.LoginRequest{
		Email:    "test@example.com",
		Password: "password",
	}

	body, _ := json.Marshal(loginReq)

	// Channel to collect results
	results := make(chan int, numConcurrent)

	// Launch concurrent requests
	for i := 0; i < numConcurrent; i++ {
		go func() {
			req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			suite.router.ServeHTTP(w, req)
			results <- w.Code
		}()
	}

	// Collect results
	for i := 0; i < numConcurrent; i++ {
		statusCode := <-results
		assert.Equal(suite.T(), http.StatusOK, statusCode)
	}
}

// Database transaction tests
func (suite *CampaignIntegrationTestSuite) TestDatabaseTransaction() {
	// Test that failed operations don't leave partial data
	ctx := context.Background()

	// Start counting users
	var initialCount int64
	suite.db.Model(&models.User{}).Count(&initialCount)

	// Attempt to create user with invalid data (this should fail)
	invalidUser := &models.User{
		Name:     "",              // Invalid: empty name
		Email:    "invalid-email", // Invalid: bad email format
		Password: "short",         // Invalid: too short
		Role:     models.RoleUser,
		IsActive: true,
	}

	err := suite.userRepo.Create(ctx, invalidUser)
	assert.Error(suite.T(), err)

	// Verify count hasn't changed
	var finalCount int64
	suite.db.Model(&models.User{}).Count(&finalCount)
	assert.Equal(suite.T(), initialCount, finalCount)
}

// Performance tests
func BenchmarkUserLogin(b *testing.B) {
	// Setup would go here
	// This is a placeholder for performance benchmarking
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Benchmark login operation
	}
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

// Run the test suite
func TestCampaignIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(CampaignIntegrationTestSuite))
}
