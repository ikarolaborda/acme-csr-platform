package handlers

import (
	"net/http"
	"strconv"

	"go-csr-platform/internal/application/dto"
	"go-csr-platform/internal/domain/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DonationHandler struct {
	donationService *services.DonationService
}

func NewDonationHandler(donationService *services.DonationService) *DonationHandler {
	return &DonationHandler{
		donationService: donationService,
	}
}

// CreateDonation creates a new donation
// @Summary      Create a new donation
// @Description  Create a donation to a campaign (requires authentication)
// @Tags         Donations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      map[string]interface{}  true  "Donation data (campaign_id, amount, currency, message, is_anonymous)"
// @Success      201      {object}  map[string]interface{}  "Donation created successfully"
// @Failure      400      {object}  dto.ErrorResponse       "Invalid request data"
// @Failure      401      {object}  dto.ErrorResponse       "Unauthorized"
// @Router       /donations [post]
func (h *DonationHandler) CreateDonation(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	var req services.CreateDonationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Set donor ID from JWT token
	req.DonorID = userID.(uuid.UUID)

	donation, err := h.donationService.CreateDonation(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	response := gin.H{
		"id":              donation.ID,
		"donation_number": donation.DonationNumber,
		"campaign_id":     donation.CampaignID,
		"amount":          donation.Amount,
		"currency":        donation.Currency,
		"status":          donation.Status,
		"transaction_id":  donation.TransactionID,
		"message":         donation.Message,
		"is_anonymous":    donation.IsAnonymous,
		"created_at":      donation.CreatedAt,
	}

	c.JSON(http.StatusCreated, response)
}

// GetDonation gets a specific donation
// @Summary      Get donation by ID
// @Description  Retrieve detailed information about a specific donation
// @Tags         Donations
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string                  true  "Donation ID (UUID)"
// @Success      200  {object}  map[string]interface{}  "Donation details"
// @Failure      400  {object}  dto.ErrorResponse       "Invalid donation ID"
// @Failure      401  {object}  dto.ErrorResponse       "Unauthorized"
// @Failure      404  {object}  dto.ErrorResponse       "Donation not found"
// @Router       /donations/{id} [get]
func (h *DonationHandler) GetDonation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid donation ID",
		})
		return
	}

	donation, err := h.donationService.GetDonation(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error: "Donation not found",
		})
		return
	}

	response := gin.H{
		"id":              donation.ID,
		"donation_number": donation.DonationNumber,
		"campaign_id":     donation.CampaignID,
		"user_id":         donation.UserID,
		"amount":          donation.Amount,
		"currency":        donation.Currency,
		"status":          donation.Status,
		"transaction_id":  donation.TransactionID,
		"message":         donation.Message,
		"is_anonymous":    donation.IsAnonymous,
		"created_at":      donation.CreatedAt,
		"paid_at":         donation.PaidAt,
	}

	c.JSON(http.StatusOK, response)
}

// GetUserDonations gets all donations by the current user
// @Summary      Get user donations
// @Description  Retrieve all donations made by the authenticated user
// @Tags         Donations
// @Produce      json
// @Security     BearerAuth
// @Param        limit   query     int     false  "Number of items to return (default: 20)"
// @Param        offset  query     int     false  "Number of items to skip (default: 0)"
// @Success      200     {object}  map[string]interface{}  "List of user donations with pagination"
// @Failure      400     {object}  dto.ErrorResponse       "Invalid query parameters"
// @Failure      401     {object}  dto.ErrorResponse       "Unauthorized"
// @Router       /donations/user [get]
func (h *DonationHandler) GetUserDonations(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	// Parse pagination
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid limit parameter",
		})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid offset parameter",
		})
		return
	}

	donations, total, err := h.donationService.GetDonationsByUser(c.Request.Context(), userID.(uuid.UUID), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	// Convert to response format
	donationResponses := make([]gin.H, len(donations))
	for i, donation := range donations {
		donationResponses[i] = gin.H{
			"id":              donation.ID,
			"donation_number": donation.DonationNumber,
			"campaign_id":     donation.CampaignID,
			"amount":          donation.Amount,
			"currency":        donation.Currency,
			"status":          donation.Status,
			"message":         donation.Message,
			"is_anonymous":    donation.IsAnonymous,
			"created_at":      donation.CreatedAt,
		}

		// Include campaign info if loaded
		if donation.Campaign.ID != uuid.Nil {
			donationResponses[i]["campaign"] = gin.H{
				"id":    donation.Campaign.ID,
				"title": donation.Campaign.Title,
				"slug":  donation.Campaign.Slug,
			}
		}
	}

	response := gin.H{
		"donations": donationResponses,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	}

	c.JSON(http.StatusOK, response)
}

// GetCampaignDonations gets all donations for a specific campaign
// @Summary      Get campaign donations
// @Description  Retrieve all donations for a specific campaign
// @Tags         Donations
// @Produce      json
// @Param        campaign_id  path      string  true   "Campaign ID (UUID)"
// @Param        limit        query     int     false  "Number of items to return (default: 20)"
// @Param        offset       query     int     false  "Number of items to skip (default: 0)"
// @Success      200          {object}  map[string]interface{}  "List of campaign donations with pagination"
// @Failure      400          {object}  dto.ErrorResponse       "Invalid campaign ID or query parameters"
// @Router       /campaigns/{campaign_id}/donations [get]
func (h *DonationHandler) GetCampaignDonations(c *gin.Context) {
	campaignIDStr := c.Param("campaign_id")
	campaignID, err := uuid.Parse(campaignIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid campaign ID",
		})
		return
	}

	// Parse pagination
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid limit parameter",
		})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid offset parameter",
		})
		return
	}

	donations, total, err := h.donationService.GetDonationsByCampaign(c.Request.Context(), campaignID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	// Convert to response format (hide donor info for anonymous donations)
	donationResponses := make([]gin.H, len(donations))
	for i, donation := range donations {
		donationResponses[i] = gin.H{
			"id":         donation.ID,
			"amount":     donation.Amount,
			"currency":   donation.Currency,
			"message":    donation.Message,
			"created_at": donation.CreatedAt,
		}

		// Include donor info only if not anonymous
		if !donation.IsAnonymous && donation.User.ID != uuid.Nil {
			donationResponses[i]["donor"] = gin.H{
				"id":   donation.User.ID,
				"name": donation.User.Name,
			}
		} else {
			donationResponses[i]["donor"] = gin.H{
				"name": "Anonymous",
			}
		}
	}

	response := gin.H{
		"donations": donationResponses,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	}

	c.JSON(http.StatusOK, response)
}

// GetUserDonationStats gets donation statistics for the current user
// @Summary      Get user donation statistics
// @Description  Retrieve donation statistics for the authenticated user
// @Tags         Donations
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]interface{}  "User donation statistics"
// @Failure      401  {object}  dto.ErrorResponse       "Unauthorized"
// @Router       /donations/user/stats [get]
func (h *DonationHandler) GetUserDonationStats(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	stats, err := h.donationService.GetUserDonationStats(c.Request.Context(), userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetCampaignDonationStats gets donation statistics for a specific campaign
// @Summary      Get campaign donation statistics
// @Description  Retrieve donation statistics for a specific campaign
// @Tags         Donations
// @Produce      json
// @Param        campaign_id  path      string                  true  "Campaign ID (UUID)"
// @Success      200          {object}  map[string]interface{}  "Campaign donation statistics"
// @Failure      400          {object}  dto.ErrorResponse       "Invalid campaign ID"
// @Router       /campaigns/{campaign_id}/donations/stats [get]
func (h *DonationHandler) GetCampaignDonationStats(c *gin.Context) {
	campaignIDStr := c.Param("campaign_id")
	campaignID, err := uuid.Parse(campaignIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid campaign ID",
		})
		return
	}

	stats, err := h.donationService.GetCampaignDonationStats(c.Request.Context(), campaignID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}
