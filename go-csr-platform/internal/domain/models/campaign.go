package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CampaignCategory represents the category of a campaign
type CampaignCategory string

const (
	CategoryEnvironment    CampaignCategory = "environment"
	CategoryEducation      CampaignCategory = "education"
	CategoryHealth         CampaignCategory = "health"
	CategoryCommunity      CampaignCategory = "community"
	CategoryDisasterRelief CampaignCategory = "disaster_relief"
	CategoryPoverty        CampaignCategory = "poverty"
	CategoryOther          CampaignCategory = "other"
)

// CampaignStatus represents the status of a campaign
type CampaignStatus string

const (
	StatusDraft     CampaignStatus = "draft"
	StatusPending   CampaignStatus = "pending"
	StatusActive    CampaignStatus = "active"
	StatusCompleted CampaignStatus = "completed"
	StatusCancelled CampaignStatus = "cancelled"
)

// Campaign represents a CSR campaign
type Campaign struct {
	ID                uuid.UUID        `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Title             string           `json:"title" gorm:"not null;size:255"`
	Slug              string           `json:"slug" gorm:"unique;not null;size:300"`
	Description       string           `json:"description" gorm:"not null;type:text"`
	ShortDescription  *string          `json:"short_description" gorm:"type:text"`
	UserID            uuid.UUID        `json:"user_id" gorm:"type:uuid;not null"`
	Category          CampaignCategory `json:"category" gorm:"type:varchar(50);not null"`
	GoalAmount        float64          `json:"goal_amount" gorm:"type:decimal(12,2);not null"`
	CurrentAmount     float64          `json:"current_amount" gorm:"type:decimal(12,2);default:0"`
	DonorsCount       int64            `json:"donors_count" gorm:"default:0"`
	StartDate         time.Time        `json:"start_date" gorm:"not null"`
	EndDate           time.Time        `json:"end_date" gorm:"not null"`
	Status            CampaignStatus   `json:"status" gorm:"type:varchar(20);default:'draft'"`
	FeaturedImage     *string          `json:"featured_image" gorm:"size:500"`
	Images            []string         `json:"images" gorm:"type:jsonb"`
	Documents         []string         `json:"documents" gorm:"type:jsonb"`
	IsFeatured        bool             `json:"is_featured" gorm:"default:false"`
	ViewsCount        int64            `json:"views_count" gorm:"default:0"`
	ImpactDescription *string          `json:"impact_description" gorm:"type:text"`
	Milestones        []Milestone      `json:"milestones" gorm:"type:jsonb"`
	ApprovedAt        *time.Time       `json:"approved_at"`
	ApprovedBy        *uuid.UUID       `json:"approved_by" gorm:"type:uuid"`
	RejectionReason   *string          `json:"rejection_reason" gorm:"type:text"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
	DeletedAt         gorm.DeletedAt   `json:"-" gorm:"index"`

	// Relations
	User      User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Approver  *User      `json:"approver,omitempty" gorm:"foreignKey:ApprovedBy"`
	Donations []Donation `json:"donations,omitempty" gorm:"foreignKey:CampaignID"`
}

// Milestone represents a campaign milestone
type Milestone struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Amount      float64    `json:"amount"`
	Achieved    bool       `json:"achieved"`
	AchievedAt  *time.Time `json:"achieved_at,omitempty"`
}

// IsActive checks if the campaign is currently active
func (c *Campaign) IsActive() bool {
	now := time.Now()
	return c.Status == StatusActive &&
		c.StartDate.Before(now) &&
		c.EndDate.After(now)
}

// IsCompleted checks if the campaign is completed
func (c *Campaign) IsCompleted() bool {
	return c.Status == StatusCompleted || c.HasReachedGoal()
}

// HasReachedGoal checks if the campaign has reached its funding goal
func (c *Campaign) HasReachedGoal() bool {
	return c.CurrentAmount >= c.GoalAmount
}

// GetProgressPercentage returns the funding progress as a percentage
func (c *Campaign) GetProgressPercentage() float64 {
	if c.GoalAmount == 0 {
		return 0
	}
	progress := (c.CurrentAmount / c.GoalAmount) * 100
	if progress > 100 {
		return 100
	}
	return progress
}

// GetDaysRemaining returns the number of days remaining for the campaign
func (c *Campaign) GetDaysRemaining() int {
	if c.EndDate.Before(time.Now()) {
		return 0
	}
	duration := c.EndDate.Sub(time.Now())
	return int(duration.Hours() / 24)
}

// IncrementViews increments the view count
func (c *Campaign) IncrementViews() {
	c.ViewsCount++
}

// UpdateTotals updates the current amount and donors count based on donations
func (c *Campaign) UpdateTotals() {
	// This would typically be calculated from the donations
	// Implementation would be in the service layer
}

// Approve approves the campaign
func (c *Campaign) Approve(approverID uuid.UUID) {
	c.Status = StatusActive
	c.ApprovedBy = &approverID
	now := time.Now()
	c.ApprovedAt = &now
	c.RejectionReason = nil
}

// Reject rejects the campaign with a reason
func (c *Campaign) Reject(reason string) {
	c.Status = StatusDraft
	c.RejectionReason = &reason
	c.ApprovedBy = nil
	c.ApprovedAt = nil
}

// BeforeCreate is a GORM hook that runs before creating a campaign
func (c *Campaign) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
