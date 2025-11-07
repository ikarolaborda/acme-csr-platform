package database

import (
	"context"
	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresDonationRepository struct {
	db *gorm.DB
}

func NewPostgresDonationRepository(db *gorm.DB) repositories.DonationRepository {
	return &postgresDonationRepository{db: db}
}

func (r *postgresDonationRepository) Create(ctx context.Context, donation *models.Donation) error {
	return r.db.WithContext(ctx).Create(donation).Error
}

func (r *postgresDonationRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Donation, error) {
	var donation models.Donation
	err := r.db.WithContext(ctx).Preload("User").Preload("Campaign").First(&donation, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &donation, nil
}

func (r *postgresDonationRepository) GetByDonationNumber(ctx context.Context, donationNumber string) (*models.Donation, error) {
	var donation models.Donation
	err := r.db.WithContext(ctx).Preload("User").Preload("Campaign").First(&donation, "donation_number = ?", donationNumber).Error
	if err != nil {
		return nil, err
	}
	return &donation, nil
}

func (r *postgresDonationRepository) Update(ctx context.Context, donation *models.Donation) error {
	return r.db.WithContext(ctx).Save(donation).Error
}

func (r *postgresDonationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Donation{}, "id = ?", id).Error
}

func (r *postgresDonationRepository) GetByCampaign(ctx context.Context, campaignID uuid.UUID, limit, offset int) ([]*models.Donation, int64, error) {
	var donations []*models.Donation
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Donation{}).Where("campaign_id = ?", campaignID)

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("Donor").Order("created_at DESC").Limit(limit).Offset(offset).Find(&donations).Error
	return donations, count, err
}

func (r *postgresDonationRepository) GetByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Donation, int64, error) {
	var donations []*models.Donation
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Donation{}).Where("user_id = ?", userID)

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("Campaign").Order("created_at DESC").Limit(limit).Offset(offset).Find(&donations).Error
	return donations, count, err
}

func (r *postgresDonationRepository) GetTotal(ctx context.Context, campaignID uuid.UUID) (float64, error) {
	var total float64
	err := r.db.WithContext(ctx).Model(&models.Donation{}).
		Where("campaign_id = ? AND status = ?", campaignID, "completed").
		Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return total, err
}

func (r *postgresDonationRepository) GetTotalByUser(ctx context.Context, userID uuid.UUID) (float64, error) {
	var total float64
	err := r.db.WithContext(ctx).Model(&models.Donation{}).
		Where("donor_id = ? AND status = ?", userID, "completed").
		Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return total, err
}

func (r *postgresDonationRepository) GetByStatus(ctx context.Context, status string, limit, offset int) ([]*models.Donation, int64, error) {
	var donations []*models.Donation
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Donation{}).Where("status = ?", status)

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("Donor").Preload("Campaign").Order("created_at DESC").Limit(limit).Offset(offset).Find(&donations).Error
	return donations, count, err
}

// Implement remaining repository interface methods
func (r *postgresDonationRepository) List(ctx context.Context, filters repositories.DonationFilters, limit, offset int) ([]*models.Donation, int64, error) {
	var donations []*models.Donation
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Donation{}).Preload("User").Preload("Campaign")

	// Apply filters
	if filters.UserID != nil {
		query = query.Where("user_id = ?", *filters.UserID)
	}
	if filters.CampaignID != nil {
		query = query.Where("campaign_id = ?", *filters.CampaignID)
	}
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}
	if filters.IsAnonymous != nil {
		query = query.Where("is_anonymous = ?", *filters.IsAnonymous)
	}

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&donations).Error
	return donations, count, err
}

func (r *postgresDonationRepository) GetRecent(ctx context.Context, limit int) ([]*models.Donation, error) {
	var donations []*models.Donation
	err := r.db.WithContext(ctx).Preload("User").Preload("Campaign").
		Where("status = ?", models.DonationStatusCompleted).
		Order("created_at DESC").
		Limit(limit).
		Find(&donations).Error
	return donations, err
}

func (r *postgresDonationRepository) GetUserDonationHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Donation, int64, error) {
	return r.GetByUser(ctx, userID, limit, offset)
}

func (r *postgresDonationRepository) GetStatistics(ctx context.Context, filters repositories.DonationFilters) (*repositories.DonationStatistics, error) {
	stats := &repositories.DonationStatistics{}

	query := r.db.WithContext(ctx).Model(&models.Donation{})

	// Apply filters
	if filters.UserID != nil {
		query = query.Where("user_id = ?", *filters.UserID)
	}
	if filters.CampaignID != nil {
		query = query.Where("campaign_id = ?", *filters.CampaignID)
	}

	// Get total count and amount
	err := query.Select("COUNT(*) as total_donations, COALESCE(SUM(amount), 0) as total_amount, COALESCE(AVG(amount), 0) as average_donation").
		Scan(stats).Error
	if err != nil {
		return nil, err
	}

	// Get status counts
	query.Where("status = ?", models.DonationStatusCompleted).Count(&stats.CompletedDonations)
	query.Where("status = ?", models.DonationStatusPending).Count(&stats.PendingDonations)
	query.Where("status = ?", models.DonationStatusFailed).Count(&stats.FailedDonations)
	query.Where("is_anonymous = ?", true).Count(&stats.AnonymousDonations)

	// Get unique donors count
	query.Select("COUNT(DISTINCT user_id)").Scan(&stats.TotalDonors)

	return stats, nil
}

func (r *postgresDonationRepository) GetCampaignSummary(ctx context.Context, campaignID uuid.UUID) (*repositories.CampaignDonationSummary, error) {
	summary := &repositories.CampaignDonationSummary{CampaignID: campaignID}

	query := r.db.WithContext(ctx).Model(&models.Donation{}).Where("campaign_id = ? AND status = ?", campaignID, models.DonationStatusCompleted)

	err := query.Select(`
		COUNT(*) as total_donations,
		COALESCE(SUM(amount), 0) as total_amount,
		COALESCE(AVG(amount), 0) as average_donation,
		COUNT(DISTINCT user_id) as unique_donors,
		COALESCE(MAX(amount), 0) as largest_donation,
		COALESCE(MIN(amount), 0) as smallest_donation
	`).Scan(summary).Error

	if err != nil {
		return nil, err
	}

	// Get anonymous donations count
	r.db.WithContext(ctx).Model(&models.Donation{}).
		Where("campaign_id = ? AND is_anonymous = ? AND status = ?", campaignID, true, models.DonationStatusCompleted).
		Count(&summary.AnonymousDonations)

	// Get recent donations
	r.db.WithContext(ctx).Preload("User").
		Where("campaign_id = ? AND status = ?", campaignID, models.DonationStatusCompleted).
		Order("created_at DESC").
		Limit(5).
		Find(&summary.RecentDonations)

	return summary, nil
}

func (r *postgresDonationRepository) GetTopDonations(ctx context.Context, limit int) ([]*models.Donation, error) {
	var donations []*models.Donation
	err := r.db.WithContext(ctx).Preload("User").Preload("Campaign").
		Where("status = ?", models.DonationStatusCompleted).
		Order("amount DESC").
		Limit(limit).
		Find(&donations).Error
	return donations, err
}

func (r *postgresDonationRepository) GetPendingDonations(ctx context.Context, limit, offset int) ([]*models.Donation, int64, error) {
	var donations []*models.Donation
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Donation{}).Where("status = ?", models.DonationStatusPending)

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("User").Preload("Campaign").Order("created_at ASC").Limit(limit).Offset(offset).Find(&donations).Error
	return donations, count, err
}
