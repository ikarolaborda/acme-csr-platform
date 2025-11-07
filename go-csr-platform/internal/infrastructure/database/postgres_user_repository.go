package database

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/domain/repositories"
	"gorm.io/gorm"
)

// PostgresUserRepository implements UserRepository using PostgreSQL
type PostgresUserRepository struct {
	db *gorm.DB
}

// NewPostgresUserRepository creates a new PostgreSQL user repository
func NewPostgresUserRepository(db *gorm.DB) repositories.UserRepository {
	return &PostgresUserRepository{db: db}
}

// Create creates a new user
func (r *PostgresUserRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// GetByID retrieves a user by ID
func (r *PostgresUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetByEmail retrieves a user by email
func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "email = ?", email).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetByEmployeeID retrieves a user by employee ID
func (r *PostgresUserRepository) GetByEmployeeID(ctx context.Context, employeeID string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "employee_id = ?", employeeID).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Update updates an existing user
func (r *PostgresUserRepository) Update(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// Delete soft deletes a user
func (r *PostgresUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.User{}, "id = ?", id).Error
}

// List retrieves users with optional filtering and pagination
func (r *PostgresUserRepository) List(ctx context.Context, filters repositories.UserFilters, limit, offset int) ([]*models.User, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.User{})

	// Apply filters
	if filters.Search != "" {
		query = query.Where("name ILIKE ? OR email ILIKE ?", "%"+filters.Search+"%", "%"+filters.Search+"%")
	}
	if filters.Role != "" {
		query = query.Where("role = ?", filters.Role)
	}
	if filters.Department != "" {
		query = query.Where("department = ?", filters.Department)
	}
	if filters.IsActive != nil {
		query = query.Where("is_active = ?", *filters.IsActive)
	}
	if filters.CreatedAt != nil {
		if filters.CreatedAt.From != nil {
			query = query.Where("created_at >= ?", *filters.CreatedAt.From)
		}
		if filters.CreatedAt.To != nil {
			query = query.Where("created_at <= ?", *filters.CreatedAt.To)
		}
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get users with pagination
	var users []*models.User
	err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// UpdateLastLogin updates the last login timestamp
func (r *PostgresUserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.User{}).
		Where("id = ?", id).
		Update("last_login_at", time.Now()).Error
}

// IncrementTotalDonated increments the total donated amount
func (r *PostgresUserRepository) IncrementTotalDonated(ctx context.Context, id uuid.UUID, amount float64) error {
	return r.db.WithContext(ctx).Model(&models.User{}).
		Where("id = ?", id).
		Update("total_donated", gorm.Expr("total_donated + ?", amount)).Error
}

// GetAdmins retrieves all admin users
func (r *PostgresUserRepository) GetAdmins(ctx context.Context) ([]*models.User, error) {
	var users []*models.User
	err := r.db.WithContext(ctx).
		Where("role IN ?", []models.UserRole{models.RoleAdmin, models.RoleSuperAdmin}).
		Find(&users).Error
	return users, err
}

// GetTopDonors retrieves top donors by total donated amount
func (r *PostgresUserRepository) GetTopDonors(ctx context.Context, limit int) ([]*models.User, error) {
	var users []*models.User
	err := r.db.WithContext(ctx).
		Where("total_donated > 0").
		Order("total_donated DESC").
		Limit(limit).
		Find(&users).Error
	return users, err
}
