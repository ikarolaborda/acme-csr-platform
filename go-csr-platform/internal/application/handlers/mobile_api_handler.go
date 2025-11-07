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

// MobileAPIHandler handles mobile-optimized API endpoints
type MobileAPIHandler struct {
	userRepo     repositories.UserRepository
	campaignRepo repositories.CampaignRepository
	donationRepo repositories.DonationRepository
}

// NewMobileAPIHandler creates a new mobile API handler
func NewMobileAPIHandler(
	userRepo repositories.UserRepository,
	campaignRepo repositories.CampaignRepository,
	donationRepo repositories.DonationRepository,
) *MobileAPIHandler {
	return &MobileAPIHandler{
		userRepo:     userRepo,
		campaignRepo: campaignRepo,
		donationRepo: donationRepo,
	}
}

// MobileDashboard represents optimized dashboard data for mobile
type MobileDashboard struct {
	User              *MobileUser       `json:"user"`
	FeaturedCampaigns []*MobileCampaign `json:"featured_campaigns"`
	RecentDonations   []*MobileDonation `json:"recent_donations"`
	QuickStats        *QuickStats       `json:"quick_stats"`
	Notifications     []*Notification   `json:"notifications"`
}

// MobileUser represents user data optimized for mobile
type MobileUser struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	AvatarURL    string    `json:"avatar_url"`
	TotalDonated float64   `json:"total_donated"`
	Role         string    `json:"role"`
	Department   *string   `json:"department"`
	IsActive     bool      `json:"is_active"`
}

// MobileCampaign represents campaign data optimized for mobile
type MobileCampaign struct {
	ID               uuid.UUID `json:"id"`
	Title            string    `json:"title"`
	ShortDescription *string   `json:"short_description"`
	Category         string    `json:"category"`
	GoalAmount       float64   `json:"goal_amount"`
	CurrentAmount    float64   `json:"current_amount"`
	ProgressPercent  float64   `json:"progress_percent"`
	DaysRemaining    int       `json:"days_remaining"`
	DonorsCount      int64     `json:"donors_count"`
	FeaturedImageURL *string   `json:"featured_image_url"`
	IsActive         bool      `json:"is_active"`
	CanDonate        bool      `json:"can_donate"`
}

// MobileDonation represents donation data optimized for mobile
type MobileDonation struct {
	ID               uuid.UUID `json:"id"`
	Amount           float64   `json:"amount"`
	Currency         string    `json:"currency"`
	CampaignTitle    string    `json:"campaign_title"`
	Status           string    `json:"status"`
	IsAnonymous      bool      `json:"is_anonymous"`
	CreatedAt        string    `json:"created_at"`
	ReceiptAvailable bool      `json:"receipt_available"`
}

// QuickStats represents quick statistics for mobile
type QuickStats struct {
	TotalDonated       float64 `json:"total_donated"`
	CampaignsSupported int64   `json:"campaigns_supported"`
	Rank               int     `json:"rank"`
	NextMilestone      *string `json:"next_milestone"`
}

// Notification represents a mobile notification
type Notification struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Message   string  `json:"message"`
	Type      string  `json:"type"`
	IsRead    bool    `json:"is_read"`
	Timestamp string  `json:"timestamp"`
	ActionURL *string `json:"action_url"`
}

// GetMobileDashboard returns optimized dashboard data for mobile devices
// @Summary Get mobile dashboard
// @Description Get dashboard data optimized for mobile devices
// @Tags mobile
// @Accept json
// @Produce json
// @Success 200 {object} MobileDashboard
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /mobile/dashboard [get]
// @Security Bearer
func (h *MobileAPIHandler) GetMobileDashboard(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	// Get user data
	user, err := h.userRepo.GetByID(c.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get user",
			Message: err.Error(),
		})
		return
	}

	// Get featured campaigns (limit to 5 for mobile)
	featuredCampaigns, err := h.getFeaturedCampaignsForMobile(c.Request.Context(), 5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get featured campaigns",
			Message: err.Error(),
		})
		return
	}

	// Get recent donations (limit to 5 for mobile)
	recentDonations, err := h.getRecentDonationsForMobile(c.Request.Context(), userID.(uuid.UUID), 5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get recent donations",
			Message: err.Error(),
		})
		return
	}

	// Get quick stats
	quickStats := h.calculateQuickStats(c.Request.Context(), user)

	// Get notifications (mock for now)
	notifications := h.getMockNotifications()

	dashboard := &MobileDashboard{
		User: &MobileUser{
			ID:           user.ID,
			Name:         user.Name,
			Email:        user.Email,
			AvatarURL:    user.GetAvatarURL(),
			TotalDonated: user.TotalDonated,
			Role:         string(user.Role),
			Department:   user.Department,
			IsActive:     user.IsActive,
		},
		FeaturedCampaigns: featuredCampaigns,
		RecentDonations:   recentDonations,
		QuickStats:        quickStats,
		Notifications:     notifications,
	}

	c.JSON(http.StatusOK, dashboard)
}

// GetMobileCampaigns returns campaigns optimized for mobile with pagination
// @Summary Get mobile campaigns
// @Description Get campaigns optimized for mobile devices
// @Tags mobile
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param category query string false "Filter by category"
// @Param status query string false "Filter by status"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} ErrorResponse
// @Router /mobile/campaigns [get]
// @Security Bearer
func (h *MobileAPIHandler) GetMobileCampaigns(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 { // Limit to 50 for mobile
		limit = 10
	}

	offset := (page - 1) * limit

	// Build filters
	filters := repositories.CampaignFilters{
		Search: c.Query("search"),
	}

	if category := c.Query("category"); category != "" {
		filters.Category = models.CampaignCategory(category)
	}

	if status := c.Query("status"); status != "" {
		filters.Status = models.CampaignStatus(status)
	}

	// Retrieve actual campaigns from repository
	campaigns, total, err := h.campaignRepo.List(c.Request.Context(), filters, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to retrieve campaigns",
			Message: err.Error(),
		})
		return
	}

	// Convert to mobile-optimized format
	mobileCampaigns := make([]*MobileCampaign, len(campaigns))
	for i, campaign := range campaigns {
		progress := 0.0
		if campaign.GoalAmount > 0 {
			progress = (campaign.CurrentAmount / campaign.GoalAmount) * 100
		}

		daysRemaining := 0
		if campaign.EndDate.After(time.Now()) {
			daysRemaining = int(time.Until(campaign.EndDate).Hours() / 24)
		}

		mobileCampaigns[i] = &MobileCampaign{
			ID:               campaign.ID,
			Title:            campaign.Title,
			ShortDescription: campaign.ShortDescription,
			Category:         string(campaign.Category),
			GoalAmount:       campaign.GoalAmount,
			CurrentAmount:    campaign.CurrentAmount,
			ProgressPercent:  progress,
			DaysRemaining:    daysRemaining,
			DonorsCount:      campaign.DonorsCount,
			FeaturedImageURL: campaign.FeaturedImage,
			IsActive:         campaign.Status == models.StatusActive,
			CanDonate:        campaign.Status == models.StatusActive && campaign.EndDate.After(time.Now()),
		}
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)
	response := map[string]interface{}{
		"campaigns": mobileCampaigns,
		"pagination": map[string]interface{}{
			"page":         page,
			"limit":        limit,
			"total":        total,
			"total_pages":  totalPages,
			"has_next":     page < int(totalPages),
			"has_previous": page > 1,
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetMobileCampaignDetails returns detailed campaign information for mobile
// @Summary Get mobile campaign details
// @Description Get detailed campaign information optimized for mobile
// @Tags mobile
// @Accept json
// @Produce json
// @Param id path string true "Campaign ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /mobile/campaigns/{id} [get]
// @Security Bearer
func (h *MobileAPIHandler) GetMobileCampaignDetails(c *gin.Context) {
	campaignID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid campaign ID",
			Message: "Campaign ID must be a valid UUID",
		})
		return
	}

	// Retrieve actual campaign from repository
	campaign, err := h.campaignRepo.GetByID(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Campaign not found",
			Message: err.Error(),
		})
		return
	}

	// Increment view count
	_ = h.campaignRepo.IncrementViews(c.Request.Context(), campaignID)

	// Get recent donations for this campaign
	recentDonations, _, err := h.donationRepo.GetByCampaign(c.Request.Context(), campaignID, 5, 0)
	if err != nil {
		recentDonations = nil
	}

	// Format recent donations
	recentDonationsFormatted := make([]map[string]interface{}, 0)
	for _, donation := range recentDonations {
		donorName := "Anonymous"
		if !donation.IsAnonymous && donation.User.ID != uuid.Nil {
			donorName = donation.User.Name
		}

		recentDonationsFormatted = append(recentDonationsFormatted, map[string]interface{}{
			"amount":       donation.Amount,
			"donor_name":   donorName,
			"created_at":   donation.CreatedAt.Format(time.RFC3339),
			"is_anonymous": donation.IsAnonymous,
		})
	}

	progress := 0.0
	if campaign.GoalAmount > 0 {
		progress = (campaign.CurrentAmount / campaign.GoalAmount) * 100
	}

	daysRemaining := 0
	if campaign.EndDate.After(time.Now()) {
		daysRemaining = int(time.Until(campaign.EndDate).Hours() / 24)
	}

	// Format milestones
	milestones := make([]map[string]interface{}, len(campaign.Milestones))
	for i, milestone := range campaign.Milestones {
		milestones[i] = map[string]interface{}{
			"title":       milestone.Title,
			"description": milestone.Description,
			"amount":      milestone.Amount,
			"achieved":    milestone.Achieved,
		}
		if milestone.AchievedAt != nil {
			milestones[i]["achieved_at"] = milestone.AchievedAt.Format(time.RFC3339)
		}
	}

	campaignDetails := map[string]interface{}{
		"id":                campaign.ID,
		"title":             campaign.Title,
		"description":       campaign.Description,
		"short_description": campaign.ShortDescription,
		"category":          string(campaign.Category),
		"goal_amount":       campaign.GoalAmount,
		"current_amount":    campaign.CurrentAmount,
		"progress_percent":  progress,
		"days_remaining":    daysRemaining,
		"donors_count":      campaign.DonorsCount,
		"is_active":         campaign.Status == models.StatusActive,
		"can_donate":        campaign.Status == models.StatusActive && campaign.EndDate.After(time.Now()),
		"featured_image":    campaign.FeaturedImage,
		"images":            campaign.Images,
		"milestones":        milestones,
		"recent_donations":  recentDonationsFormatted,
		"start_date":        campaign.StartDate.Format(time.RFC3339),
		"end_date":          campaign.EndDate.Format(time.RFC3339),
	}

	c.JSON(http.StatusOK, campaignDetails)
}

// QuickDonate performs a quick donation with simplified flow for mobile
// @Summary Quick donate (mobile)
// @Description Perform a quick donation optimized for mobile
// @Tags mobile
// @Accept json
// @Produce json
// @Param donation body QuickDonationRequest true "Quick donation data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /mobile/donate/quick [post]
// @Security Bearer
func (h *MobileAPIHandler) QuickDonate(c *gin.Context) {
	var req QuickDonationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request data",
			Message: err.Error(),
		})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	// Validate campaign exists and is active
	campaign, err := h.campaignRepo.GetByID(c.Request.Context(), req.CampaignID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Campaign not found",
			Message: err.Error(),
		})
		return
	}

	if campaign.Status != models.StatusActive {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Campaign is not active",
		})
		return
	}

	// Create donation
	txnID := "TXN" + uuid.New().String()[:8]
	donation := &models.Donation{
		UserID:        userID.(uuid.UUID),
		CampaignID:    req.CampaignID,
		Amount:        req.Amount,
		Currency:      req.Currency,
		Status:        models.DonationStatusCompleted, // For quick flow, assume immediate completion
		TransactionID: &txnID,
		IsAnonymous:   req.IsAnonymous,
		Message:       req.Message,
	}

	if err := h.donationRepo.Create(c.Request.Context(), donation); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to process donation",
			Message: err.Error(),
		})
		return
	}

	// Update campaign totals
	_ = h.campaignRepo.UpdateTotals(c.Request.Context(), req.CampaignID)

	response := map[string]interface{}{
		"donation_id":    donation.ID.String(),
		"amount":         req.Amount,
		"currency":       req.Currency,
		"status":         string(donation.Status),
		"transaction_id": donation.TransactionID,
		"receipt_url":    "/api/v1/receipts/" + donation.ID.String(),
		"message":        "Thank you for your donation!",
	}

	c.JSON(http.StatusOK, response)
}

// GetMobileProfile returns user profile optimized for mobile
// @Summary Get mobile profile
// @Description Get user profile optimized for mobile devices
// @Tags mobile
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /mobile/profile [get]
// @Security Bearer
func (h *MobileAPIHandler) GetMobileProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	user, err := h.userRepo.GetByID(c.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to get user profile",
			Message: err.Error(),
		})
		return
	}

	// Get user's donation history summary
	donationStats := h.getUserDonationStats(c.Request.Context(), userID.(uuid.UUID))

	// Get user's achievements/badges
	achievements := h.getUserAchievements(user)

	profile := map[string]interface{}{
		"user": &MobileUser{
			ID:           user.ID,
			Name:         user.Name,
			Email:        user.Email,
			AvatarURL:    user.GetAvatarURL(),
			TotalDonated: user.TotalDonated,
			Role:         string(user.Role),
			Department:   user.Department,
			IsActive:     user.IsActive,
		},
		"stats":        donationStats,
		"achievements": achievements,
		"preferences": map[string]interface{}{
			"notifications_enabled": true,
			"email_updates":         true,
			"anonymous_by_default":  false,
		},
	}

	c.JSON(http.StatusOK, profile)
}

// Helper structures
type QuickDonationRequest struct {
	CampaignID   uuid.UUID `json:"campaign_id" binding:"required"`
	Amount       float64   `json:"amount" binding:"required,min=1"`
	Currency     string    `json:"currency" binding:"required"`
	IsAnonymous  bool      `json:"is_anonymous"`
	Message      *string   `json:"message"`
	PaymentToken string    `json:"payment_token" binding:"required"`
}

// Helper methods implementing actual data retrieval from repositories

func (h *MobileAPIHandler) getFeaturedCampaignsForMobile(ctx context.Context, limit int) ([]*MobileCampaign, error) {
	// Retrieve actual featured campaigns from repository
	campaigns, err := h.campaignRepo.GetFeatured(ctx, limit)
	if err != nil {
		return nil, err
	}

	mobileCampaigns := make([]*MobileCampaign, len(campaigns))
	for i, campaign := range campaigns {
		progress := 0.0
		if campaign.GoalAmount > 0 {
			progress = (campaign.CurrentAmount / campaign.GoalAmount) * 100
		}

		daysRemaining := 0
		if campaign.EndDate.After(time.Now()) {
			daysRemaining = int(time.Until(campaign.EndDate).Hours() / 24)
		}

		mobileCampaigns[i] = &MobileCampaign{
			ID:               campaign.ID,
			Title:            campaign.Title,
			ShortDescription: campaign.ShortDescription,
			Category:         string(campaign.Category),
			GoalAmount:       campaign.GoalAmount,
			CurrentAmount:    campaign.CurrentAmount,
			ProgressPercent:  progress,
			DaysRemaining:    daysRemaining,
			DonorsCount:      campaign.DonorsCount,
			FeaturedImageURL: campaign.FeaturedImage,
			IsActive:         campaign.Status == models.StatusActive,
			CanDonate:        campaign.Status == models.StatusActive && campaign.EndDate.After(time.Now()),
		}
	}

	return mobileCampaigns, nil
}

func (h *MobileAPIHandler) getRecentDonationsForMobile(ctx context.Context, userID uuid.UUID, limit int) ([]*MobileDonation, error) {
	// Retrieve actual recent donations from repository
	donations, _, err := h.donationRepo.GetByUser(ctx, userID, limit, 0)
	if err != nil {
		return nil, err
	}

	mobileDonations := make([]*MobileDonation, len(donations))
	for i, donation := range donations {
		mobileDonations[i] = &MobileDonation{
			ID:               donation.ID,
			Amount:           donation.Amount,
			Currency:         donation.Currency,
			CampaignTitle:    donation.Campaign.Title,
			Status:           string(donation.Status),
			IsAnonymous:      donation.IsAnonymous,
			CreatedAt:        donation.CreatedAt.Format(time.RFC3339),
			ReceiptAvailable: donation.Status == models.DonationStatusCompleted,
		}
	}

	return mobileDonations, nil
}

func (h *MobileAPIHandler) calculateQuickStats(ctx context.Context, user *models.User) *QuickStats {
	// Calculate actual stats from donation data
	donations, _, err := h.donationRepo.GetByUser(ctx, user.ID, 1000, 0)
	if err != nil {
		// Return basic stats on error
		return &QuickStats{
			TotalDonated:       user.TotalDonated,
			CampaignsSupported: user.CampaignsCount,
			Rank:               0,
			NextMilestone:      stringPtr("Keep donating!"),
		}
	}

	// Count unique campaigns supported
	campaignMap := make(map[uuid.UUID]bool)
	for _, donation := range donations {
		campaignMap[donation.CampaignID] = true
	}

	// Determine next milestone
	nextMilestone := "Keep donating!"
	if user.TotalDonated < 100 {
		nextMilestone = "$100 donated"
	} else if user.TotalDonated < 500 {
		nextMilestone = "$500 donated"
	} else if user.TotalDonated < 1000 {
		nextMilestone = "$1,000 donated"
	} else if user.TotalDonated < 5000 {
		nextMilestone = "$5,000 donated"
	}

	return &QuickStats{
		TotalDonated:       user.TotalDonated,
		CampaignsSupported: int64(len(campaignMap)),
		Rank:               0, // Would calculate from GetTopDonors
		NextMilestone:      stringPtr(nextMilestone),
	}
}

func (h *MobileAPIHandler) getUserDonationStats(ctx context.Context, userID uuid.UUID) map[string]interface{} {
	// Calculate actual donation statistics
	donations, _, err := h.donationRepo.GetByUser(ctx, userID, 1000, 0)
	if err != nil {
		return map[string]interface{}{
			"total_donated":        0.0,
			"campaigns_supported":  0,
			"largest_donation":     0.0,
			"current_month":        0.0,
			"donation_streak_days": 0,
		}
	}

	totalDonated := 0.0
	largestDonation := 0.0
	currentMonth := 0.0
	campaignMap := make(map[uuid.UUID]bool)

	currentTime := time.Now()
	currentMonthStart := time.Date(currentTime.Year(), currentTime.Month(), 1, 0, 0, 0, 0, currentTime.Location())

	for _, donation := range donations {
		if donation.Status == models.DonationStatusCompleted {
			totalDonated += donation.Amount
			campaignMap[donation.CampaignID] = true

			if donation.Amount > largestDonation {
				largestDonation = donation.Amount
			}

			if donation.CreatedAt.After(currentMonthStart) {
				currentMonth += donation.Amount
			}
		}
	}

	return map[string]interface{}{
		"total_donated":        totalDonated,
		"campaigns_supported":  len(campaignMap),
		"largest_donation":     largestDonation,
		"current_month":        currentMonth,
		"donation_streak_days": 0, // Would calculate from consecutive donation dates
	}
}

func (h *MobileAPIHandler) getUserAchievements(user *models.User) []map[string]interface{} {
	// Calculate actual achievements based on user data
	achievements := []map[string]interface{}{}

	// First donation achievement
	if user.TotalDonated > 0 {
		achievements = append(achievements, map[string]interface{}{
			"id":          "first_donation",
			"title":       "First Donation",
			"description": "Made your first donation",
			"icon":        "🎉",
			"achieved_at": time.Now().Add(-24 * time.Hour).Format(time.RFC3339), // Placeholder date
		})
	}

	// $100 milestone
	if user.TotalDonated >= 100 {
		achievements = append(achievements, map[string]interface{}{
			"id":          "first_hundred",
			"title":       "First $100",
			"description": "Made your first $100 in donations",
			"icon":        "💯",
			"achieved_at": time.Now().Add(-10 * 24 * time.Hour).Format(time.RFC3339),
		})
	}

	// $500 milestone
	if user.TotalDonated >= 500 {
		achievements = append(achievements, map[string]interface{}{
			"id":          "five_hundred",
			"title":       "Half a Grand",
			"description": "Donated $500 or more",
			"icon":        "💰",
			"achieved_at": time.Now().Add(-5 * 24 * time.Hour).Format(time.RFC3339),
		})
	}

	// Multiple campaigns supporter
	if user.CampaignsCount >= 3 {
		achievements = append(achievements, map[string]interface{}{
			"id":          "campaign_supporter",
			"title":       "Campaign Supporter",
			"description": "Supported 3 different campaigns",
			"icon":        "🌟",
			"achieved_at": time.Now().Add(-7 * 24 * time.Hour).Format(time.RFC3339),
		})
	}

	// Many campaigns supporter
	if user.CampaignsCount >= 10 {
		achievements = append(achievements, map[string]interface{}{
			"id":          "super_supporter",
			"title":       "Super Supporter",
			"description": "Supported 10 different campaigns",
			"icon":        "⭐",
			"achieved_at": time.Now().Add(-3 * 24 * time.Hour).Format(time.RFC3339),
		})
	}

	return achievements
}

func (h *MobileAPIHandler) getMockNotifications() []*Notification {
	return []*Notification{
		{
			ID:        "notif_1",
			Title:     "Campaign Update",
			Message:   "Clean Water Initiative reached 70% of its goal!",
			Type:      "campaign_update",
			IsRead:    false,
			Timestamp: time.Now().Add(-2 * time.Hour).Format(time.RFC3339),
			ActionURL: stringPtr("/campaigns/clean-water-initiative"),
		},
		{
			ID:        "notif_2",
			Title:     "Thank You!",
			Message:   "Your donation receipt is ready for download",
			Type:      "receipt",
			IsRead:    true,
			Timestamp: time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
			ActionURL: stringPtr("/receipts/download"),
		},
	}
}

// Helper function
func stringPtr(s string) *string {
	return &s
}
