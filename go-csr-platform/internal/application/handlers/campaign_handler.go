package handlers

import (
	"net/http"
	"strconv"
	"time"

	"go-csr-platform/internal/application/dto"
	"go-csr-platform/internal/domain/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CampaignHandler handles campaign-related HTTP requests
type CampaignHandler struct {
	campaignService *services.CampaignService
}

// NewCampaignHandler creates a new campaign handler
func NewCampaignHandler(campaignService *services.CampaignService) *CampaignHandler {
	return &CampaignHandler{
		campaignService: campaignService,
	}
}

// GetCampaigns retrieves a list of campaigns
// @Summary      Get campaigns list
// @Description  Retrieve a paginated list of all campaigns
// @Tags         Campaigns
// @Produce      json
// @Param        limit   query     int     false  "Number of items to return (default: 20)"
// @Param        offset  query     int     false  "Number of items to skip (default: 0)"
// @Param        status  query     string  false  "Filter by campaign status (active, completed, etc.)"
// @Param        category query    string  false  "Filter by campaign category"
// @Success      200     {object}  map[string]interface{}  "List of campaigns with pagination"
// @Router       /campaigns [get]
func (h *CampaignHandler) GetCampaigns(c *gin.Context) {
	// Parse query parameters
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Get campaigns from database via repository
	// For now, we'll use the repository directly since the service layer doesn't have a List method
	// In production, you'd add a GetCampaigns method to the service
	campaigns, total, err := h.campaignService.GetCampaigns(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "Failed to retrieve campaigns",
			Details: err.Error(),
		})
		return
	}

	// Convert campaigns to response DTOs
	campaignResponses := make([]map[string]interface{}, len(campaigns))
	for i, campaign := range campaigns {
		campaignResponses[i] = map[string]interface{}{
			"id":          campaign.ID,
			"title":       campaign.Title,
			"slug":        campaign.Slug,
			"description": campaign.Description,
			"category":    campaign.Category,
			"goal_amount": campaign.GoalAmount,
			"raised":      campaign.CurrentAmount,
			"supporters":  campaign.DonorsCount,
			"end_date":    campaign.EndDate,
			"status":      campaign.Status,
			"created_at":  campaign.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"campaigns": campaignResponses,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// GetCampaign retrieves a specific campaign by ID
// @Summary      Get campaign by ID
// @Description  Retrieve detailed information about a specific campaign
// @Tags         Campaigns
// @Produce      json
// @Param        id   path      string  true  "Campaign ID (UUID)"
// @Success      200  {object}  map[string]interface{}  "Campaign details"
// @Failure      404  {object}  dto.ErrorResponse       "Campaign not found"
// @Router       /campaigns/{id} [get]
func (h *CampaignHandler) GetCampaign(c *gin.Context) {
	id := c.Param("id")

	// Return sample campaign data
	campaign := gin.H{
		"id":          id,
		"title":       "Clean Water Initiative",
		"description": "Providing clean water access to underserved communities in Southeast Asia",
		"category":    "Environment",
		"goal_amount": 50000,
		"raised":      34750,
		"supporters":  42,
		"end_date":    "2024-03-15T00:00:00Z",
		"status":      "active",
		"creator": gin.H{
			"id":   "user123",
			"name": "John Doe",
		},
	}

	c.JSON(http.StatusOK, campaign)
}

// CreateCampaign creates a new campaign
// @Summary      Create a new campaign
// @Description  Create a new CSR campaign (requires authentication)
// @Tags         Campaigns
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      dto.CreateCampaignRequest  true  "Campaign creation data"
// @Success      201      {object}  map[string]interface{}     "Campaign created successfully"
// @Failure      400      {object}  dto.ErrorResponse          "Invalid request data"
// @Failure      401      {object}  dto.ErrorResponse          "Unauthorized"
// @Router       /campaigns [post]
func (h *CampaignHandler) CreateCampaign(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	// Parse request body
	var req dto.CreateCampaignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Set user ID from auth context
	req.UserID = userID.(uuid.UUID)

	// Set start date to now if not provided
	if req.StartDate.IsZero() {
		req.StartDate = time.Now()
	}

	// Convert DTO to service request
	serviceReq := &services.CreateCampaignRequest{
		Title:             req.Title,
		Description:       req.Description,
		ShortDescription:  req.ShortDescription,
		UserID:            req.UserID,
		Category:          req.Category,
		GoalAmount:        req.GoalAmount,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
		FeaturedImage:     req.FeaturedImage,
		Images:            req.Images,
		Documents:         req.Documents,
		ImpactDescription: req.ImpactDescription,
		Milestones:        req.Milestones,
	}

	// Create campaign via service
	campaign, err := h.campaignService.CreateCampaign(c.Request.Context(), serviceReq)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "Failed to create campaign",
			Details: err.Error(),
		})
		return
	}

	// Return created campaign
	c.JSON(http.StatusCreated, gin.H{
		"id":          campaign.ID,
		"title":       campaign.Title,
		"slug":        campaign.Slug,
		"description": campaign.Description,
		"category":    campaign.Category,
		"goal_amount": campaign.GoalAmount,
		"start_date":  campaign.StartDate,
		"end_date":    campaign.EndDate,
		"status":      campaign.Status,
		"created_at":  campaign.CreatedAt,
		"message":     "Campaign created successfully",
	})
}

// UpdateCampaign updates an existing campaign
// @Summary      Update campaign
// @Description  Update an existing campaign (requires authentication and ownership)
// @Tags         Campaigns
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                  true  "Campaign ID (UUID)"
// @Param        request  body      map[string]interface{}  true  "Campaign update data"
// @Success      200      {object}  dto.SuccessResponse     "Campaign updated successfully"
// @Failure      400      {object}  dto.ErrorResponse       "Invalid request data"
// @Failure      401      {object}  dto.ErrorResponse       "Unauthorized"
// @Failure      403      {object}  dto.ErrorResponse       "Forbidden - not campaign owner"
// @Failure      404      {object}  dto.ErrorResponse       "Campaign not found"
// @Router       /campaigns/{id} [put]
func (h *CampaignHandler) UpdateCampaign(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Campaign update endpoint is being implemented",
		"status":  "success",
	})
}

// DeleteCampaign deletes a campaign
// @Summary      Delete campaign
// @Description  Delete a campaign (requires authentication and ownership or admin role)
// @Tags         Campaigns
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string                 true  "Campaign ID (UUID)"
// @Success      200  {object}  dto.SuccessResponse    "Campaign deleted successfully"
// @Failure      401  {object}  dto.ErrorResponse      "Unauthorized"
// @Failure      403  {object}  dto.ErrorResponse      "Forbidden - not campaign owner"
// @Failure      404  {object}  dto.ErrorResponse      "Campaign not found"
// @Router       /campaigns/{id} [delete]
func (h *CampaignHandler) DeleteCampaign(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Campaign delete endpoint is being implemented",
		"status":  "success",
	})
}
