package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go-csr-platform/internal/domain/models"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *models.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*models.User, error)

	// GetByEmployeeID retrieves a user by employee ID
	GetByEmployeeID(ctx context.Context, employeeID string) (*models.User, error)

	// Update updates an existing user
	Update(ctx context.Context, user *models.User) error

	// Delete soft deletes a user
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves users with optional filtering and pagination
	List(ctx context.Context, filters UserFilters, limit, offset int) ([]*models.User, int64, error)

	// UpdateLastLogin updates the last login timestamp
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error

	// IncrementTotalDonated increments the total donated amount
	IncrementTotalDonated(ctx context.Context, id uuid.UUID, amount float64) error

	// GetAdmins retrieves all admin users
	GetAdmins(ctx context.Context) ([]*models.User, error)

	// GetTopDonors retrieves top donors by total donated amount
	GetTopDonors(ctx context.Context, limit int) ([]*models.User, error)
}

// UserFilters represents filtering options for user queries
type UserFilters struct {
	Search     string
	Role       models.UserRole
	Department string
	IsActive   *bool
	CreatedAt  *TimeRange
}

// TimeRange represents a time range filter
type TimeRange struct {
	From *time.Time
	To   *time.Time
}
