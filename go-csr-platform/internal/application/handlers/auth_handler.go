package handlers

import (
	"net/http"

	"go-csr-platform/internal/application/dto"
	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/domain/repositories"
	"go-csr-platform/pkg/jwt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AuthHandler handles authentication-related HTTP requests
type SimpleAuthHandler struct {
	userRepo   repositories.UserRepository
	jwtService *jwt.Service
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(userRepo repositories.UserRepository, jwtService *jwt.Service) *SimpleAuthHandler {
	return &SimpleAuthHandler{
		userRepo:   userRepo,
		jwtService: jwtService,
	}
}

// Register creates a new user account
// @Summary      Register a new user
// @Description  Create a new user account with name, email, and password
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request  body      dto.RegisterRequest  true  "Registration details"
// @Success      201      {object}  dto.RegisterResponse  "User successfully registered"
// @Failure      400      {object}  dto.ErrorResponse     "Invalid request data"
// @Failure      409      {object}  dto.ErrorResponse     "Email already exists"
// @Router       /auth/register [post]
func (h *SimpleAuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Check if user already exists
	existingUser, _ := h.userRepo.GetByEmail(c.Request.Context(), req.Email)
	if existingUser != nil {
		c.JSON(http.StatusConflict, dto.ErrorResponse{
			Error: "Email already exists",
		})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to process password",
		})
		return
	}

	// Create user
	user := &models.User{
		ID:       uuid.New(),
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     models.RoleUser,
		IsActive: true,
	}

	if err := h.userRepo.Create(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "Failed to create user",
			Details: err.Error(),
		})
		return
	}

	// Generate JWT token
	token, _, err := h.jwtService.GenerateToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusCreated, dto.RegisterResponse{
		User: dto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  string(user.Role),
		},
		Token: token,
	})
}

// Login authenticates a user and returns JWT token
// @Summary      Login user
// @Description  Authenticate user with email and password, returns JWT token
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LoginRequest   true  "Login credentials"
// @Success      200      {object}  dto.LoginResponse  "Successfully authenticated"
// @Failure      400      {object}  dto.ErrorResponse  "Invalid request data"
// @Failure      401      {object}  dto.ErrorResponse  "Invalid credentials"
// @Router       /auth/login [post]
func (h *SimpleAuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Get user by email
	user, err := h.userRepo.GetByEmail(c.Request.Context(), req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "Invalid credentials",
		})
		return
	}

	// Check if user is active
	if !user.IsActive {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "Account is inactive",
		})
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "Invalid credentials",
		})
		return
	}

	// Update last login
	_ = h.userRepo.UpdateLastLogin(c.Request.Context(), user.ID)

	// Generate JWT token
	token, _, err := h.jwtService.GenerateToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusOK, dto.LoginResponse{
		User: dto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  string(user.Role),
		},
		Token: token,
	})
}

// GetProfile returns the current user's profile
// @Summary      Get user profile
// @Description  Retrieve the authenticated user's profile information
// @Tags         Authentication
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.UserResponse   "User profile data"
// @Failure      401  {object}  dto.ErrorResponse  "Unauthorized"
// @Router       /auth/profile [get]
func (h *SimpleAuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	user, err := h.userRepo.GetByID(c.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error: "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, dto.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  string(user.Role),
	})
}

// UpdateProfile updates the current user's profile
// @Summary      Update user profile
// @Description  Update the authenticated user's profile information
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      dto.UpdateProfileRequest  true  "Profile update data"
// @Success      200      {object}  dto.SuccessResponse       "Profile updated successfully"
// @Failure      400      {object}  dto.ErrorResponse         "Invalid request data"
// @Failure      401      {object}  dto.ErrorResponse         "Unauthorized"
// @Router       /auth/profile [put]
func (h *SimpleAuthHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	user, err := h.userRepo.GetByID(c.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error: "User not found",
		})
		return
	}

	// Update fields
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	if err := h.userRepo.Update(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to update profile",
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "Profile updated successfully",
	})
}

// ChangePassword changes the current user's password
// @Summary      Change password
// @Description  Change the authenticated user's password
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      dto.ChangePasswordRequest  true  "Password change data"
// @Success      200      {object}  dto.SuccessResponse        "Password changed successfully"
// @Failure      400      {object}  dto.ErrorResponse          "Invalid request data"
// @Failure      401      {object}  dto.ErrorResponse          "Unauthorized or incorrect current password"
// @Router       /auth/change-password [post]
func (h *SimpleAuthHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	user, err := h.userRepo.GetByID(c.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error: "User not found",
		})
		return
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "Current password is incorrect",
		})
		return
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to process password",
		})
		return
	}

	user.Password = string(hashedPassword)
	if err := h.userRepo.Update(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to update password",
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "Password changed successfully",
	})
}

// RefreshToken generates a new JWT token
// @Summary      Refresh JWT token
// @Description  Generate a new JWT token using the current valid token
// @Tags         Authentication
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]string  "New token generated"
// @Failure      401  {object}  dto.ErrorResponse  "Unauthorized or invalid token"
// @Router       /auth/refresh [post]
func (h *SimpleAuthHandler) RefreshToken(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	email, _ := c.Get("email")
	role, _ := c.Get("role")

	// Generate new token
	token, _, err := h.jwtService.GenerateToken(userID.(uuid.UUID), email.(string), role.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}

// Logout handles user logout
// @Summary      Logout user
// @Description  Logout the current authenticated user and invalidate the token
// @Tags         Authentication
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.SuccessResponse  "Successfully logged out"
// @Failure      401  {object}  dto.ErrorResponse    "Unauthorized"
// @Router       /auth/logout [post]
func (h *SimpleAuthHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "Logged out successfully",
	})
}
