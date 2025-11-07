package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRole represents the role of a user in the system
type UserRole string

const (
	RoleUser       UserRole = "user"
	RoleAdmin      UserRole = "admin"
	RoleSuperAdmin UserRole = "super_admin"
)

// User represents a user in the CSR platform
type User struct {
	ID             uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name           string         `json:"name" gorm:"not null;size:255"`
	Email          string         `json:"email" gorm:"unique;not null;size:255"`
	Password       string         `json:"-" gorm:"not null"`
	EmployeeID     *string        `json:"employee_id" gorm:"unique;size:100"`
	Department     *string        `json:"department" gorm:"size:100"`
	Position       *string        `json:"position" gorm:"size:100"`
	Role           UserRole       `json:"role" gorm:"type:varchar(20);default:'user'"`
	IsActive       bool           `json:"is_active" gorm:"default:true"`
	Phone          *string        `json:"phone" gorm:"size:50"`
	Bio            *string        `json:"bio" gorm:"type:text"`
	Avatar         *string        `json:"avatar" gorm:"size:500"`
	TotalDonated   float64        `json:"total_donated" gorm:"type:decimal(12,2);default:0"`
	CampaignsCount int64          `json:"campaigns_count" gorm:"default:0"`
	LastLoginAt    *time.Time     `json:"last_login_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Campaigns         []Campaign `json:"campaigns,omitempty" gorm:"foreignKey:UserID"`
	Donations         []Donation `json:"donations,omitempty" gorm:"foreignKey:UserID"`
	ApprovedCampaigns []Campaign `json:"approved_campaigns,omitempty" gorm:"foreignKey:ApprovedBy"`
}

// IsAdmin checks if the user has admin privileges
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin || u.Role == RoleSuperAdmin
}

// IsSuperAdmin checks if the user is a super admin
func (u *User) IsSuperAdmin() bool {
	return u.Role == RoleSuperAdmin
}

// GetAvatarURL returns the avatar URL or generates a default one
func (u *User) GetAvatarURL() string {
	if u.Avatar != nil && *u.Avatar != "" {
		return *u.Avatar
	}
	// Generate default avatar URL
	return "https://ui-avatars.com/api/?name=" + u.Name + "&color=7F9CF5&background=EBF4FF"
}

// UpdateLastLogin updates the last login timestamp
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
}

// BeforeCreate is a GORM hook that runs before creating a user
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}
