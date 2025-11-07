package repositories

import (
	"context"

	"github.com/google/uuid"
	"go-csr-platform/internal/domain/models"
)

// DonationRepository defines the interface for donation data access
type DonationRepository interface {
	// Create creates a new donation
	Create(ctx context.Context, donation *models.Donation) error

	// GetByID retrieves a donation by ID
	GetByID(ctx context.Context, id uuid.UUID) (*models.Donation, error)

	// GetByDonationNumber retrieves a donation by donation number
	GetByDonationNumber(ctx context.Context, donationNumber string) (*models.Donation, error)

	// Update updates an existing donation
	Update(ctx context.Context, donation *models.Donation) error

	// List retrieves donations with optional filtering and pagination
	List(ctx context.Context, filters DonationFilters, limit, offset int) ([]*models.Donation, int64, error)

	// GetByUser retrieves donations made by a specific user
	GetByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Donation, int64, error)

	// GetByCampaign retrieves donations for a specific campaign
	GetByCampaign(ctx context.Context, campaignID uuid.UUID, limit, offset int) ([]*models.Donation, int64, error)

	// GetRecent retrieves recent donations
	GetRecent(ctx context.Context, limit int) ([]*models.Donation, error)

	// GetUserDonationHistory retrieves donation history for a user
	GetUserDonationHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Donation, int64, error)

	// GetStatistics returns donation statistics
	GetStatistics(ctx context.Context, filters DonationFilters) (*DonationStatistics, error)

	// GetCampaignSummary returns donation summary for a campaign
	GetCampaignSummary(ctx context.Context, campaignID uuid.UUID) (*CampaignDonationSummary, error)

	// GetTopDonations retrieves top donations by amount
	GetTopDonations(ctx context.Context, limit int) ([]*models.Donation, error)

	// GetPendingDonations retrieves pending donations
	GetPendingDonations(ctx context.Context, limit, offset int) ([]*models.Donation, int64, error)
}

// DonationFilters represents filtering options for donation queries
type DonationFilters struct {
	UserID      *uuid.UUID
	CampaignID  *uuid.UUID
	Status      models.DonationStatus
	DateRange   *TimeRange
	AmountRange *AmountRange
	IsAnonymous *bool
}

// DonationStatistics represents donation statistics
type DonationStatistics struct {
	TotalDonations     int64   `json:"total_donations"`
	TotalAmount        float64 `json:"total_amount"`
	AverageDonation    float64 `json:"average_donation"`
	CompletedDonations int64   `json:"completed_donations"`
	PendingDonations   int64   `json:"pending_donations"`
	FailedDonations    int64   `json:"failed_donations"`
	TotalDonors        int64   `json:"total_donors"`
	AnonymousDonations int64   `json:"anonymous_donations"`
}

// CampaignDonationSummary represents donation summary for a campaign
type CampaignDonationSummary struct {
	CampaignID         uuid.UUID          `json:"campaign_id"`
	TotalDonations     int64              `json:"total_donations"`
	TotalAmount        float64            `json:"total_amount"`
	AverageDonation    float64            `json:"average_donation"`
	UniqueDonors       int64              `json:"unique_donors"`
	LargestDonation    float64            `json:"largest_donation"`
	SmallestDonation   float64            `json:"smallest_donation"`
	AnonymousDonations int64              `json:"anonymous_donations"`
	RecentDonations    []*models.Donation `json:"recent_donations"`
}
