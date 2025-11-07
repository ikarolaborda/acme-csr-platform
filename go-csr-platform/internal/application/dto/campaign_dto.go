package dto

import (
	"time"

	"github.com/google/uuid"
	"go-csr-platform/internal/domain/models"
)

// CreateCampaignRequest represents a request to create a campaign
type CreateCampaignRequest struct {
	Title             string                  `json:"title" binding:"required,min=3,max=255"`
	Description       string                  `json:"description" binding:"required,min=50"`
	ShortDescription  *string                 `json:"short_description,omitempty"`
	UserID            uuid.UUID               `json:"user_id"` // Set from auth context
	Category          models.CampaignCategory `json:"category" binding:"required"`
	GoalAmount        float64                 `json:"goal_amount" binding:"required,gt=0"`
	Currency          string                  `json:"currency,omitempty"`
	StartDate         time.Time               `json:"start_date,omitempty"`
	EndDate           time.Time               `json:"end_date" binding:"required"`
	FeaturedImage     *string                 `json:"featured_image,omitempty"`
	Images            []string                `json:"images,omitempty"`
	Documents         []string                `json:"documents,omitempty"`
	Tags              []string                `json:"tags,omitempty"`
	ImpactDescription *string                 `json:"impact_description,omitempty"`
	Milestones        []models.Milestone      `json:"milestones,omitempty"`
}

// UpdateCampaignRequest represents a request to update a campaign
type UpdateCampaignRequest struct {
	Title             *string                  `json:"title,omitempty" binding:"omitempty,min=3,max=255"`
	Description       *string                  `json:"description,omitempty" binding:"omitempty,min=50"`
	ShortDescription  *string                  `json:"short_description,omitempty"`
	Category          *models.CampaignCategory `json:"category,omitempty"`
	GoalAmount        *float64                 `json:"goal_amount,omitempty" binding:"omitempty,gt=0"`
	StartDate         *time.Time               `json:"start_date,omitempty"`
	EndDate           *time.Time               `json:"end_date,omitempty"`
	FeaturedImage     *string                  `json:"featured_image,omitempty"`
	Images            []string                 `json:"images,omitempty"`
	Documents         []string                 `json:"documents,omitempty"`
	Tags              []string                 `json:"tags,omitempty"`
	ImpactDescription *string                  `json:"impact_description,omitempty"`
	Milestones        []models.Milestone       `json:"milestones,omitempty"`
}

// CampaignResponse represents a campaign response
type CampaignResponse struct {
	ID                uuid.UUID               `json:"id"`
	Title             string                  `json:"title"`
	Slug              string                  `json:"slug"`
	Description       string                  `json:"description"`
	ShortDescription  *string                 `json:"short_description,omitempty"`
	Category          models.CampaignCategory `json:"category"`
	GoalAmount        float64                 `json:"goal_amount"`
	CurrentAmount     float64                 `json:"current_amount"`
	DonorsCount       int64                   `json:"donors_count"`
	StartDate         time.Time               `json:"start_date"`
	EndDate           time.Time               `json:"end_date"`
	Status            models.CampaignStatus   `json:"status"`
	FeaturedImage     *string                 `json:"featured_image,omitempty"`
	Images            []string                `json:"images,omitempty"`
	IsFeatured        bool                    `json:"is_featured"`
	ViewsCount        int64                   `json:"views_count"`
	ImpactDescription *string                 `json:"impact_description,omitempty"`
	CreatedAt         time.Time               `json:"created_at"`
	UpdatedAt         time.Time               `json:"updated_at"`
	Creator           *UserResponse           `json:"creator,omitempty"`
}
