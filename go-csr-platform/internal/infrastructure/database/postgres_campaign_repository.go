// This is a simplified campaign repository implementation
package database

import (
	"context"
	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresCampaignRepository struct {
	db *gorm.DB
}

func NewPostgresCampaignRepository(db *gorm.DB) repositories.CampaignRepository {
	return &postgresCampaignRepository{db: db}
}

func (r *postgresCampaignRepository) Create(ctx context.Context, campaign *models.Campaign) error {
	return r.db.WithContext(ctx).Create(campaign).Error
}

func (r *postgresCampaignRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Campaign, error) {
	var campaign models.Campaign
	err := r.db.WithContext(ctx).Preload("Creator").First(&campaign, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *postgresCampaignRepository) GetBySlug(ctx context.Context, slug string) (*models.Campaign, error) {
	var campaign models.Campaign
	err := r.db.WithContext(ctx).Preload("Creator").First(&campaign, "slug = ?", slug).Error
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *postgresCampaignRepository) Update(ctx context.Context, campaign *models.Campaign) error {
	return r.db.WithContext(ctx).Save(campaign).Error
}

func (r *postgresCampaignRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Campaign{}, "id = ?", id).Error
}

// Simplified implementations for now
func (r *postgresCampaignRepository) List(ctx context.Context, filters repositories.CampaignFilters, limit, offset int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Campaign{}).Preload("Creator")

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&campaigns).Error
	return campaigns, count, err
}

func (r *postgresCampaignRepository) GetByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Campaign{}).Where("creator_id = ?", userID)

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("Creator").Order("created_at DESC").Limit(limit).Offset(offset).Find(&campaigns).Error
	return campaigns, count, err
}

func (r *postgresCampaignRepository) GetFeatured(ctx context.Context, limit int) ([]*models.Campaign, error) {
	var campaigns []*models.Campaign
	err := r.db.WithContext(ctx).Preload("Creator").Where("is_featured = ?", true).Limit(limit).Find(&campaigns).Error
	return campaigns, err
}

func (r *postgresCampaignRepository) GetTrending(ctx context.Context, limit int) ([]*models.Campaign, error) {
	var campaigns []*models.Campaign
	err := r.db.WithContext(ctx).Preload("Creator").Order("current_amount DESC").Limit(limit).Find(&campaigns).Error
	return campaigns, err
}

func (r *postgresCampaignRepository) GetEndingSoon(ctx context.Context, days, limit int) ([]*models.Campaign, error) {
	var campaigns []*models.Campaign
	err := r.db.WithContext(ctx).Preload("Creator").Where("end_date <= NOW() + INTERVAL '? days'", days).Limit(limit).Find(&campaigns).Error
	return campaigns, err
}

func (r *postgresCampaignRepository) GetPendingApproval(ctx context.Context, limit, offset int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var count int64

	query := r.db.WithContext(ctx).Model(&models.Campaign{}).Where("status = ?", "pending")

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Preload("Creator").Order("created_at ASC").Limit(limit).Offset(offset).Find(&campaigns).Error
	return campaigns, count, err
}

// UpdateTotals recalculates and updates campaign totals from donations
// This method aggregates donation data and updates the campaign's current_amount and donors_count
func (r *postgresCampaignRepository) UpdateTotals(ctx context.Context, campaignID uuid.UUID) error {
	// Use a single transaction to ensure consistency
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Calculate aggregated donation data
		var result struct {
			TotalAmount float64
			DonorCount  int64
		}

		// Aggregate successful donations for this campaign
		err := tx.Model(&models.Donation{}).
			Select("COALESCE(SUM(amount), 0) as total_amount, COUNT(DISTINCT user_id) as donor_count").
			Where("campaign_id = ? AND status = ?", campaignID, "completed").
			Scan(&result).Error

		if err != nil {
			return err
		}

		// Update the campaign with the calculated totals
		return tx.Model(&models.Campaign{}).
			Where("id = ?", campaignID).
			Updates(map[string]interface{}{
				"current_amount": result.TotalAmount,
				"donors_count":   result.DonorCount,
			}).Error
	})
}

func (r *postgresCampaignRepository) IncrementViews(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.Campaign{}).Where("id = ?", id).UpdateColumn("views_count", gorm.Expr("views_count + 1")).Error
}

// GetStatistics calculates comprehensive campaign statistics based on filters
// Returns aggregated metrics including totals, averages, and category breakdowns
func (r *postgresCampaignRepository) GetStatistics(ctx context.Context, filters repositories.CampaignFilters) (*repositories.CampaignStatistics, error) {
	stats := &repositories.CampaignStatistics{}

	// Build base query with filters
	query := r.db.WithContext(ctx).Model(&models.Campaign{})
	query = r.applyFilters(query, filters)

	// Calculate total campaigns
	if err := query.Count(&stats.TotalCampaigns).Error; err != nil {
		return nil, err
	}

	// Calculate active campaigns
	activeQuery := r.db.WithContext(ctx).Model(&models.Campaign{})
	activeQuery = r.applyFilters(activeQuery, filters)
	if err := activeQuery.Where("status = ?", models.StatusActive).Count(&stats.ActiveCampaigns).Error; err != nil {
		return nil, err
	}

	// Calculate completed campaigns
	completedQuery := r.db.WithContext(ctx).Model(&models.Campaign{})
	completedQuery = r.applyFilters(completedQuery, filters)
	if err := completedQuery.Where("status = ?", models.StatusCompleted).Count(&stats.CompletedCampaigns).Error; err != nil {
		return nil, err
	}

	// Calculate total raised, average goal, and average raised
	var aggregates struct {
		TotalRaised   float64
		AverageGoal   float64
		AverageRaised float64
	}

	aggQuery := r.db.WithContext(ctx).Model(&models.Campaign{})
	aggQuery = r.applyFilters(aggQuery, filters)
	if err := aggQuery.Select(
		"COALESCE(SUM(current_amount), 0) as total_raised, " +
			"COALESCE(AVG(goal_amount), 0) as average_goal, " +
			"COALESCE(AVG(current_amount), 0) as average_raised",
	).Scan(&aggregates).Error; err != nil {
		return nil, err
	}

	stats.TotalRaised = aggregates.TotalRaised
	stats.AverageGoal = aggregates.AverageGoal
	stats.AverageRaised = aggregates.AverageRaised

	// Find top category by campaign count
	var topCategoryResult struct {
		Category string
		Count    int64
	}

	categoryQuery := r.db.WithContext(ctx).Model(&models.Campaign{})
	categoryQuery = r.applyFilters(categoryQuery, filters)
	if err := categoryQuery.
		Select("category, COUNT(*) as count").
		Group("category").
		Order("count DESC").
		Limit(1).
		Scan(&topCategoryResult).Error; err != nil {
		// If no campaigns exist, this is not an error
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
		stats.TopCategory = ""
	} else {
		stats.TopCategory = topCategoryResult.Category
	}

	return stats, nil
}

// applyFilters is a helper method to apply common filters to a query
// This follows DRY principles and ensures consistent filter application
func (r *postgresCampaignRepository) applyFilters(query *gorm.DB, filters repositories.CampaignFilters) *gorm.DB {
	// Apply search filter
	if filters.Search != "" {
		searchPattern := "%" + filters.Search + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	// Apply category filter
	if filters.Category != "" {
		query = query.Where("category = ?", filters.Category)
	}

	// Apply status filter
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}

	// Apply user filter
	if filters.UserID != nil {
		query = query.Where("user_id = ?", *filters.UserID)
	}

	// Apply featured filter
	if filters.IsFeatured != nil {
		query = query.Where("is_featured = ?", *filters.IsFeatured)
	}

	// Apply date range filter
	if filters.DateRange != nil {
		if filters.DateRange.From != nil && !filters.DateRange.From.IsZero() {
			query = query.Where("created_at >= ?", *filters.DateRange.From)
		}
		if filters.DateRange.To != nil && !filters.DateRange.To.IsZero() {
			query = query.Where("created_at <= ?", *filters.DateRange.To)
		}
	}

	// Apply amount range filter
	if filters.AmountRange != nil {
		if filters.AmountRange.Min != nil && *filters.AmountRange.Min > 0 {
			query = query.Where("goal_amount >= ?", *filters.AmountRange.Min)
		}
		if filters.AmountRange.Max != nil && *filters.AmountRange.Max > 0 {
			query = query.Where("goal_amount <= ?", *filters.AmountRange.Max)
		}
	}

	return query
}

func (r *postgresCampaignRepository) Search(ctx context.Context, query string, limit, offset int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var count int64

	searchQuery := "%" + query + "%"
	dbQuery := r.db.WithContext(ctx).Model(&models.Campaign{}).Where("title ILIKE ? OR description ILIKE ?", searchQuery, searchQuery)

	err := dbQuery.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = dbQuery.Preload("Creator").Order("created_at DESC").Limit(limit).Offset(offset).Find(&campaigns).Error
	return campaigns, count, err
}
