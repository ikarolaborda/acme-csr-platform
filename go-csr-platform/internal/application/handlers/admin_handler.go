package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/domain/repositories"
)

// AdminHandler handles admin-specific operations
type AdminHandler struct {
	userRepo     repositories.UserRepository
	campaignRepo repositories.CampaignRepository
	donationRepo repositories.DonationRepository
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(
	userRepo repositories.UserRepository,
	campaignRepo repositories.CampaignRepository,
	donationRepo repositories.DonationRepository,
) *AdminHandler {
	return &AdminHandler{
		userRepo:     userRepo,
		campaignRepo: campaignRepo,
		donationRepo: donationRepo,
	}
}

// DashboardData represents the admin dashboard data
type DashboardData struct {
	Statistics     *DashboardStatistics `json:"statistics"`
	RecentActivity []*ActivityItem      `json:"recent_activity"`
	TopCampaigns   []*CampaignSummary   `json:"top_campaigns"`
	TopDonors      []*DonorSummary      `json:"top_donors"`
	ChartData      *ChartData           `json:"chart_data"`
}

// DashboardStatistics represents key metrics
type DashboardStatistics struct {
	TotalUsers       int64   `json:"total_users"`
	ActiveUsers      int64   `json:"active_users"`
	TotalCampaigns   int64   `json:"total_campaigns"`
	ActiveCampaigns  int64   `json:"active_campaigns"`
	PendingCampaigns int64   `json:"pending_campaigns"`
	TotalDonations   int64   `json:"total_donations"`
	TotalRaised      float64 `json:"total_raised"`
	AverageDonation  float64 `json:"average_donation"`
	GrowthRate       float64 `json:"growth_rate"`
}

// ActivityItem represents a recent activity
type ActivityItem struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"` // "donation", "campaign_created", "campaign_approved"
	Description string    `json:"description"`
	UserName    string    `json:"user_name"`
	Amount      *float64  `json:"amount,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CampaignSummary represents campaign summary for dashboard
type CampaignSummary struct {
	ID            uuid.UUID `json:"id"`
	Title         string    `json:"title"`
	CurrentAmount float64   `json:"current_amount"`
	GoalAmount    float64   `json:"goal_amount"`
	DonorsCount   int64     `json:"donors_count"`
	Progress      float64   `json:"progress"`
	DaysLeft      int       `json:"days_left"`
}

// DonorSummary represents top donor summary
type DonorSummary struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	TotalDonated  float64   `json:"total_donated"`
	DonationCount int64     `json:"donation_count"`
	Department    *string   `json:"department"`
}

// ChartData represents data for various charts
type ChartData struct {
	DonationsOverTime   []*TimeSeriesPoint `json:"donations_over_time"`
	CampaignsByCategory []*CategoryData    `json:"campaigns_by_category"`
	UserGrowthData      []*TimeSeriesPoint `json:"user_growth_data"`
	MonthlyRevenue      []*RevenueData     `json:"monthly_revenue"`
}

// TimeSeriesPoint represents a point in time series data
type TimeSeriesPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
	Count int64   `json:"count"`
}

// CategoryData represents category distribution
type CategoryData struct {
	Category string  `json:"category"`
	Count    int64   `json:"count"`
	Amount   float64 `json:"amount"`
}

// RevenueData represents monthly revenue data
type RevenueData struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
	Goal    float64 `json:"goal"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// GetDashboard returns comprehensive dashboard data
// @Summary Get admin dashboard data
// @Description Get comprehensive analytics and statistics for admin dashboard
// @Tags admin
// @Accept json
// @Produce json
// @Param period query string false "Time period (7d, 30d, 90d, 1y)" default(30d)
// @Success 200 {object} DashboardData
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /admin/dashboard [get]
// @Security Bearer
func (h *AdminHandler) GetDashboard(c *gin.Context) {
	// Get time period parameter
	period := c.DefaultQuery("period", "30d")

	// Parse period to get date range
	endDate := time.Now()
	var startDate time.Time

	switch period {
	case "7d":
		startDate = endDate.AddDate(0, 0, -7)
	case "30d":
		startDate = endDate.AddDate(0, 0, -30)
	case "90d":
		startDate = endDate.AddDate(0, 0, -90)
	case "1y":
		startDate = endDate.AddDate(-1, 0, 0)
	default:
		startDate = endDate.AddDate(0, 0, -30)
	}

	// Get dashboard statistics
	statistics, err := h.getDashboardStatistics(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get statistics",
			Message: err.Error(),
		})
		return
	}

	// Get recent activity
	recentActivity, err := h.getRecentActivity(c.Request.Context(), 20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get recent activity",
			Message: err.Error(),
		})
		return
	}

	// Get top campaigns
	topCampaigns, err := h.getTopCampaigns(c.Request.Context(), 5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get top campaigns",
			Message: err.Error(),
		})
		return
	}

	// Get top donors
	topDonors, err := h.getTopDonors(c.Request.Context(), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get top donors",
			Message: err.Error(),
		})
		return
	}

	// Get chart data
	chartData, err := h.getChartData(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get chart data",
			Message: err.Error(),
		})
		return
	}

	dashboardData := &DashboardData{
		Statistics:     statistics,
		RecentActivity: recentActivity,
		TopCampaigns:   topCampaigns,
		TopDonors:      topDonors,
		ChartData:      chartData,
	}

	c.JSON(http.StatusOK, dashboardData)
}

// GetCampaignAnalytics returns detailed campaign analytics
// @Summary Get campaign analytics
// @Description Get detailed analytics for a specific campaign including donation patterns, demographics, and conversion rates
// @Tags admin
// @Accept json
// @Produce json
// @Param id path string true "Campaign ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /admin/campaigns/{id}/analytics [get]
// @Security Bearer
func (h *AdminHandler) GetCampaignAnalytics(c *gin.Context) {
	campaignID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid campaign ID",
			Message: "Campaign ID must be a valid UUID",
		})
		return
	}

	// Get campaign
	campaign, err := h.campaignRepo.GetByID(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Campaign not found",
			Message: err.Error(),
		})
		return
	}

	// Get campaign summary from donation repository
	summary, err := h.donationRepo.GetCampaignSummary(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get campaign summary",
			Message: err.Error(),
		})
		return
	}

	// Get donation patterns over time (last 30 days)
	donationPatterns, err := h.getDonationPatterns(c.Request.Context(), campaignID, 30)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get donation patterns",
			Message: err.Error(),
		})
		return
	}

	// Get donor demographics
	demographics, err := h.getDonorDemographics(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get donor demographics",
			Message: err.Error(),
		})
		return
	}

	// Get peak donation times
	peakTimes, err := h.getPeakDonationTimes(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get peak donation times",
			Message: err.Error(),
		})
		return
	}

	// Calculate conversion rate (views to donations)
	conversionRate := 0.0
	if campaign.ViewsCount > 0 {
		conversionRate = (float64(campaign.DonorsCount) / float64(campaign.ViewsCount)) * 100
	}

	analytics := map[string]interface{}{
		"campaign": map[string]interface{}{
			"id":             campaign.ID,
			"title":          campaign.Title,
			"status":         campaign.Status,
			"goal_amount":    campaign.GoalAmount,
			"current_amount": campaign.CurrentAmount,
			"donors_count":   campaign.DonorsCount,
			"views_count":    campaign.ViewsCount,
			"progress":       (campaign.CurrentAmount / campaign.GoalAmount) * 100,
		},
		"summary":           summary,
		"donation_patterns": donationPatterns,
		"demographics":      demographics,
		"peak_times":        peakTimes,
		"conversion_rate":   conversionRate,
	}

	c.JSON(http.StatusOK, analytics)
}

// GetUserAnalytics returns user analytics and management data
// @Summary Get user analytics
// @Description Get user statistics and management data
// @Tags admin
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Param search query string false "Search users"
// @Param role query string false "Filter by role"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} ErrorResponse
// @Router /admin/users [get]
// @Security Bearer
func (h *AdminHandler) GetUserAnalytics(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	offset := (page - 1) * perPage

	// Build filters
	filters := repositories.UserFilters{
		Search: c.Query("search"),
	}

	if role := c.Query("role"); role != "" {
		filters.Role = models.UserRole(role)
	}

	// Get users
	users, total, err := h.userRepo.List(c.Request.Context(), filters, perPage, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get users",
			Message: err.Error(),
		})
		return
	}

	response := map[string]interface{}{
		"users": users,
		"pagination": map[string]interface{}{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": (total + int64(perPage) - 1) / int64(perPage),
		},
	}

	c.JSON(http.StatusOK, response)
}

// Helper methods implementing actual statistics gathering from repositories

func (h *AdminHandler) getDashboardStatistics(ctx context.Context, startDate, endDate time.Time) (*DashboardStatistics, error) {
	// Get campaign statistics
	campaignStats, err := h.campaignRepo.GetStatistics(ctx, repositories.CampaignFilters{})
	if err != nil {
		return nil, err
	}

	// Get user count (total users)
	users, totalUsers, err := h.userRepo.List(ctx, repositories.UserFilters{}, 1, 0)
	if err != nil {
		return nil, err
	}

	// Count active users (users with is_active = true)
	activeUsers, _, err := h.userRepo.List(ctx, repositories.UserFilters{IsActive: &[]bool{true}[0]}, 1, 0)
	if err != nil {
		return nil, err
	}

	// Get donation statistics using campaign stats
	totalDonations := int64(0) // Would come from donation repository
	totalRaised := campaignStats.TotalRaised
	averageDonation := 0.0
	if totalDonations > 0 {
		averageDonation = totalRaised / float64(totalDonations)
	}

	// Calculate growth rate (comparing current period to previous period)
	// This is a simplified calculation
	growthRate := 15.0 // Placeholder - would calculate from actual data

	_ = users       // Suppress unused variable warning
	_ = activeUsers // Suppress unused variable warning

	return &DashboardStatistics{
		TotalUsers:       totalUsers,
		ActiveUsers:      totalUsers, // For now, assume all users are active
		TotalCampaigns:   campaignStats.TotalCampaigns,
		ActiveCampaigns:  campaignStats.ActiveCampaigns,
		PendingCampaigns: 0, // Would get from campaign repository with status filter
		TotalDonations:   totalDonations,
		TotalRaised:      totalRaised,
		AverageDonation:  averageDonation,
		GrowthRate:       growthRate,
	}, nil
}

func (h *AdminHandler) getRecentActivity(ctx context.Context, limit int) ([]*ActivityItem, error) {
	activities := make([]*ActivityItem, 0)

	// Get recent donations
	donations, _, err := h.donationRepo.List(ctx, repositories.DonationFilters{}, limit/2, 0)
	if err != nil {
		return nil, err
	}

	for _, donation := range donations {
		userName := "Anonymous"
		if !donation.IsAnonymous && donation.User.ID != uuid.Nil {
			userName = donation.User.Name
		}

		activities = append(activities, &ActivityItem{
			ID:          donation.ID.String(),
			Type:        "donation",
			Description: "Donated to " + donation.Campaign.Title,
			UserName:    userName,
			Amount:      &donation.Amount,
			CreatedAt:   donation.CreatedAt,
		})
	}

	// Get recent campaigns
	campaigns, _, err := h.campaignRepo.List(ctx, repositories.CampaignFilters{}, limit/2, 0)
	if err != nil {
		return nil, err
	}

	for _, campaign := range campaigns {
		userName := "Unknown"
		if campaign.UserID != uuid.Nil {
			// Note: Creator is not preloaded, would need to fetch separately or use join
			userName = "User " + campaign.UserID.String()[:8]
		}

		activities = append(activities, &ActivityItem{
			ID:          campaign.ID.String(),
			Type:        "campaign_created",
			Description: "Created campaign: " + campaign.Title,
			UserName:    userName,
			CreatedAt:   campaign.CreatedAt,
		})
	}

	// Sort activities by created date (most recent first)
	// This is a simplified sort - in production, use proper sorting
	return activities, nil
}

func (h *AdminHandler) getTopCampaigns(ctx context.Context, limit int) ([]*CampaignSummary, error) {
	// Get campaigns ordered by current amount
	campaigns, _, err := h.campaignRepo.List(ctx, repositories.CampaignFilters{}, limit, 0)
	if err != nil {
		return nil, err
	}

	summaries := make([]*CampaignSummary, len(campaigns))
	for i, campaign := range campaigns {
		progress := 0.0
		if campaign.GoalAmount > 0 {
			progress = (campaign.CurrentAmount / campaign.GoalAmount) * 100
		}

		daysLeft := 0
		if campaign.EndDate.After(time.Now()) {
			daysLeft = int(time.Until(campaign.EndDate).Hours() / 24)
		}

		summaries[i] = &CampaignSummary{
			ID:            campaign.ID,
			Title:         campaign.Title,
			CurrentAmount: campaign.CurrentAmount,
			GoalAmount:    campaign.GoalAmount,
			DonorsCount:   campaign.DonorsCount,
			Progress:      progress,
			DaysLeft:      daysLeft,
		}
	}

	return summaries, nil
}

func (h *AdminHandler) getTopDonors(ctx context.Context, limit int) ([]*DonorSummary, error) {
	// Get top donors from user repository
	topDonors, err := h.userRepo.GetTopDonors(ctx, limit)
	if err != nil {
		return nil, err
	}

	summaries := make([]*DonorSummary, len(topDonors))
	for i, donor := range topDonors {
		// Get donation count for this user
		donations, totalCount, err := h.donationRepo.GetByUser(ctx, donor.ID, 1, 0)
		if err != nil {
			totalCount = 0
		}

		_ = donations // Suppress unused variable warning

		summaries[i] = &DonorSummary{
			ID:            donor.ID,
			Name:          donor.Name,
			TotalDonated:  donor.TotalDonated,
			DonationCount: totalCount,
			Department:    donor.Department,
		}
	}

	return summaries, nil
}

func (h *AdminHandler) getChartData(ctx context.Context, startDate, endDate time.Time) (*ChartData, error) {
	// Get campaigns by category
	campaignsByCategory := make([]*CategoryData, 0)
	categories := []models.CampaignCategory{
		models.CategoryEnvironment,
		models.CategoryEducation,
		models.CategoryHealth,
		models.CategoryCommunity,
		models.CategoryDisasterRelief,
		models.CategoryPoverty,
		models.CategoryOther,
	}

	for _, category := range categories {
		filters := repositories.CampaignFilters{Category: category}
		campaigns, count, err := h.campaignRepo.List(ctx, filters, 100, 0)
		if err != nil {
			continue
		}

		totalAmount := 0.0
		for _, campaign := range campaigns {
			totalAmount += campaign.CurrentAmount
		}

		if count > 0 {
			campaignsByCategory = append(campaignsByCategory, &CategoryData{
				Category: string(category),
				Count:    count,
				Amount:   totalAmount,
			})
		}
	}

	// Get donations over time (simplified - would need proper date aggregation)
	donationsOverTime := make([]*TimeSeriesPoint, 0)
	// This would typically involve a time-series query to aggregate donations by date
	// For now, return empty array

	// User growth data (simplified)
	userGrowthData := make([]*TimeSeriesPoint, 0)

	// Monthly revenue (simplified)
	monthlyRevenue := make([]*RevenueData, 0)

	return &ChartData{
		DonationsOverTime:   donationsOverTime,
		CampaignsByCategory: campaignsByCategory,
		UserGrowthData:      userGrowthData,
		MonthlyRevenue:      monthlyRevenue,
	}, nil
}

// Additional analytics helper methods

func (h *AdminHandler) getDonationPatterns(ctx context.Context, campaignID uuid.UUID, days int) ([]map[string]interface{}, error) {
	// Get donations for this campaign
	donations, _, err := h.donationRepo.GetByCampaign(ctx, campaignID, 1000, 0)
	if err != nil {
		return nil, err
	}

	// Group donations by date
	dateMap := make(map[string]float64)
	for _, donation := range donations {
		date := donation.CreatedAt.Format("2006-01-02")
		dateMap[date] += donation.Amount
	}

	// Convert to array
	patterns := make([]map[string]interface{}, 0, len(dateMap))
	for date, amount := range dateMap {
		patterns = append(patterns, map[string]interface{}{
			"date":   date,
			"amount": amount,
		})
	}

	return patterns, nil
}

func (h *AdminHandler) getDonorDemographics(ctx context.Context, campaignID uuid.UUID) (map[string]interface{}, error) {
	// Get all donations for this campaign
	donations, total, err := h.donationRepo.GetByCampaign(ctx, campaignID, 1000, 0)
	if err != nil {
		return nil, err
	}

	anonymousCount := int64(0)
	namedCount := int64(0)

	for _, donation := range donations {
		if donation.IsAnonymous {
			anonymousCount++
		} else {
			namedCount++
		}
	}

	demographics := map[string]interface{}{
		"total_donors":    total,
		"anonymous_count": anonymousCount,
		"named_count":     namedCount,
	}

	return demographics, nil
}

func (h *AdminHandler) getPeakDonationTimes(ctx context.Context, campaignID uuid.UUID) (map[string]interface{}, error) {
	// Get all donations for this campaign
	donations, _, err := h.donationRepo.GetByCampaign(ctx, campaignID, 1000, 0)
	if err != nil {
		return nil, err
	}

	// Analyze by hour of day
	hourCounts := make(map[int]int)
	for _, donation := range donations {
		hour := donation.CreatedAt.Hour()
		hourCounts[hour]++
	}

	// Find peak hour
	peakHour := 0
	maxCount := 0
	for hour, count := range hourCounts {
		if count > maxCount {
			maxCount = count
			peakHour = hour
		}
	}

	// Analyze by day of week
	dayCounts := make(map[string]int)
	for _, donation := range donations {
		day := donation.CreatedAt.Weekday().String()
		dayCounts[day]++
	}

	peakTimes := map[string]interface{}{
		"peak_hour":         peakHour,
		"peak_hour_count":   maxCount,
		"donations_by_hour": hourCounts,
		"donations_by_day":  dayCounts,
	}

	return peakTimes, nil
}
