package repositories

import (
	"context"

	"github.com/google/uuid"
	"go-csr-platform/internal/domain/models"
)

// CampaignRepository defines the interface for campaign data access
type CampaignRepository interface {
	// Create creates a new campaign
	Create(ctx context.Context, campaign *models.Campaign) error

	// GetByID retrieves a campaign by ID
	GetByID(ctx context.Context, id uuid.UUID) (*models.Campaign, error)

	// GetBySlug retrieves a campaign by slug
	GetBySlug(ctx context.Context, slug string) (*models.Campaign, error)

	// Update updates an existing campaign
	Update(ctx context.Context, campaign *models.Campaign) error

	// Delete soft deletes a campaign
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves campaigns with optional filtering and pagination
	List(ctx context.Context, filters CampaignFilters, limit, offset int) ([]*models.Campaign, int64, error)

	// GetByUser retrieves campaigns created by a specific user
	GetByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Campaign, int64, error)

	// GetFeatured retrieves featured campaigns
	GetFeatured(ctx context.Context, limit int) ([]*models.Campaign, error)

	// GetTrending retrieves trending campaigns (most donations/views recently)
	GetTrending(ctx context.Context, limit int) ([]*models.Campaign, error)

	// GetEndingSoon retrieves campaigns ending within specified days
	GetEndingSoon(ctx context.Context, days, limit int) ([]*models.Campaign, error)

	// GetPendingApproval retrieves campaigns pending approval
	GetPendingApproval(ctx context.Context, limit, offset int) ([]*models.Campaign, int64, error)

	// UpdateTotals updates campaign totals (current amount, donors count)
	UpdateTotals(ctx context.Context, campaignID uuid.UUID) error

	// IncrementViews increments the view count
	IncrementViews(ctx context.Context, id uuid.UUID) error

	// GetStatistics returns campaign statistics
	GetStatistics(ctx context.Context, filters CampaignFilters) (*CampaignStatistics, error)

	// Search performs full-text search on campaigns
	Search(ctx context.Context, query string, limit, offset int) ([]*models.Campaign, int64, error)
}

// CampaignFilters represents filtering options for campaign queries
type CampaignFilters struct {
	Search      string
	Category    models.CampaignCategory
	Status      models.CampaignStatus
	UserID      *uuid.UUID
	IsFeatured  *bool
	DateRange   *TimeRange
	AmountRange *AmountRange
}

// AmountRange represents an amount range filter
type AmountRange struct {
	Min *float64
	Max *float64
}

// CampaignStatistics represents campaign statistics
type CampaignStatistics struct {
	TotalCampaigns     int64   `json:"total_campaigns"`
	ActiveCampaigns    int64   `json:"active_campaigns"`
	CompletedCampaigns int64   `json:"completed_campaigns"`
	TotalRaised        float64 `json:"total_raised"`
	AverageGoal        float64 `json:"average_goal"`
	AverageRaised      float64 `json:"average_raised"`
	TopCategory        string  `json:"top_category"`
}
