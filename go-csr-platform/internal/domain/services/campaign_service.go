package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/domain/repositories"
)

// CampaignService provides business logic for campaigns
type CampaignService struct {
	campaignRepo repositories.CampaignRepository
	userRepo     repositories.UserRepository
	donationRepo repositories.DonationRepository
}

// NewCampaignService creates a new campaign service
func NewCampaignService(
	campaignRepo repositories.CampaignRepository,
	userRepo repositories.UserRepository,
	donationRepo repositories.DonationRepository,
) *CampaignService {
	return &CampaignService{
		campaignRepo: campaignRepo,
		userRepo:     userRepo,
		donationRepo: donationRepo,
	}
}

// CreateCampaign creates a new campaign
func (s *CampaignService) CreateCampaign(ctx context.Context, req *CreateCampaignRequest) (*models.Campaign, error) {
	// Validate the request
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Check if user exists
	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Generate unique slug
	slug, err := s.generateUniqueSlug(ctx, req.Title)
	if err != nil {
		return nil, fmt.Errorf("failed to generate slug: %w", err)
	}

	// Create campaign
	campaign := &models.Campaign{
		Title:             req.Title,
		Slug:              slug,
		Description:       req.Description,
		ShortDescription:  req.ShortDescription,
		UserID:            req.UserID,
		Category:          req.Category,
		GoalAmount:        req.GoalAmount,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
		Status:            models.StatusDraft,
		FeaturedImage:     req.FeaturedImage,
		Images:            req.Images,
		Documents:         req.Documents,
		ImpactDescription: req.ImpactDescription,
		Milestones:        req.Milestones,
	}

	if err := s.campaignRepo.Create(ctx, campaign); err != nil {
		return nil, fmt.Errorf("failed to create campaign: %w", err)
	}

	return campaign, nil
}

// GetCampaigns retrieves a list of campaigns with pagination
func (s *CampaignService) GetCampaigns(ctx context.Context, limit, offset int) ([]*models.Campaign, int64, error) {
	filters := repositories.CampaignFilters{}
	return s.campaignRepo.List(ctx, filters, limit, offset)
}

// UpdateCampaign updates an existing campaign
func (s *CampaignService) UpdateCampaign(ctx context.Context, id uuid.UUID, req *UpdateCampaignRequest) (*models.Campaign, error) {
	// Get existing campaign
	campaign, err := s.campaignRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get campaign: %w", err)
	}
	if campaign == nil {
		return nil, errors.New("campaign not found")
	}

	// Check ownership
	if campaign.UserID != req.UserID {
		return nil, errors.New("unauthorized: user can only update their own campaigns")
	}

	// Update fields
	if req.Title != nil {
		campaign.Title = *req.Title
		// Regenerate slug if title changed
		slug, err := s.generateUniqueSlug(ctx, campaign.Title)
		if err != nil {
			return nil, fmt.Errorf("failed to generate slug: %w", err)
		}
		campaign.Slug = slug
	}

	if req.Description != nil {
		campaign.Description = *req.Description
	}

	if req.ShortDescription != nil {
		campaign.ShortDescription = req.ShortDescription
	}

	if req.Category != nil {
		campaign.Category = *req.Category
	}

	if req.GoalAmount != nil {
		campaign.GoalAmount = *req.GoalAmount
	}

	if req.StartDate != nil {
		campaign.StartDate = *req.StartDate
	}

	if req.EndDate != nil {
		campaign.EndDate = *req.EndDate
	}

	if req.FeaturedImage != nil {
		campaign.FeaturedImage = req.FeaturedImage
	}

	if req.Images != nil {
		campaign.Images = req.Images
	}

	if req.Documents != nil {
		campaign.Documents = req.Documents
	}

	if req.ImpactDescription != nil {
		campaign.ImpactDescription = req.ImpactDescription
	}

	if req.Milestones != nil {
		campaign.Milestones = req.Milestones
	}

	if err := s.campaignRepo.Update(ctx, campaign); err != nil {
		return nil, fmt.Errorf("failed to update campaign: %w", err)
	}

	return campaign, nil
}

// ApproveCampaign approves a campaign (admin only)
func (s *CampaignService) ApproveCampaign(ctx context.Context, campaignID, approverID uuid.UUID) error {
	// Get campaign
	campaign, err := s.campaignRepo.GetByID(ctx, campaignID)
	if err != nil {
		return fmt.Errorf("failed to get campaign: %w", err)
	}
	if campaign == nil {
		return errors.New("campaign not found")
	}

	// Check if approver is admin
	approver, err := s.userRepo.GetByID(ctx, approverID)
	if err != nil {
		return fmt.Errorf("failed to get approver: %w", err)
	}
	if !approver.IsAdmin() {
		return errors.New("unauthorized: only admins can approve campaigns")
	}

	// Approve campaign
	campaign.Approve(approverID)

	if err := s.campaignRepo.Update(ctx, campaign); err != nil {
		return fmt.Errorf("failed to update campaign: %w", err)
	}

	return nil
}

// RejectCampaign rejects a campaign (admin only)
func (s *CampaignService) RejectCampaign(ctx context.Context, campaignID, approverID uuid.UUID, reason string) error {
	// Get campaign
	campaign, err := s.campaignRepo.GetByID(ctx, campaignID)
	if err != nil {
		return fmt.Errorf("failed to get campaign: %w", err)
	}
	if campaign == nil {
		return errors.New("campaign not found")
	}

	// Check if approver is admin
	approver, err := s.userRepo.GetByID(ctx, approverID)
	if err != nil {
		return fmt.Errorf("failed to get approver: %w", err)
	}
	if !approver.IsAdmin() {
		return errors.New("unauthorized: only admins can reject campaigns")
	}

	// Reject campaign
	campaign.Reject(reason)

	if err := s.campaignRepo.Update(ctx, campaign); err != nil {
		return fmt.Errorf("failed to update campaign: %w", err)
	}

	return nil
}

// generateUniqueSlug generates a unique slug for a campaign
func (s *CampaignService) generateUniqueSlug(ctx context.Context, title string) (string, error) {
	baseSlug := strings.ToLower(strings.ReplaceAll(title, " ", "-"))
	slug := baseSlug
	counter := 0

	for {
		existing, err := s.campaignRepo.GetBySlug(ctx, slug)
		if err != nil {
			return "", err
		}
		if existing == nil {
			break
		}
		counter++
		slug = fmt.Sprintf("%s-%d", baseSlug, counter)
	}

	return slug, nil
}

// validateCreateRequest validates a create campaign request
func (s *CampaignService) validateCreateRequest(req *CreateCampaignRequest) error {
	if req.Title == "" {
		return errors.New("title is required")
	}
	if req.Description == "" {
		return errors.New("description is required")
	}
	if req.GoalAmount <= 0 {
		return errors.New("goal amount must be positive")
	}
	if req.StartDate.After(req.EndDate) {
		return errors.New("start date must be before end date")
	}
	if req.EndDate.Before(time.Now()) {
		return errors.New("end date must be in the future")
	}
	return nil
}

// CreateCampaignRequest represents a request to create a campaign
type CreateCampaignRequest struct {
	Title             string                  `json:"title"`
	Description       string                  `json:"description"`
	ShortDescription  *string                 `json:"short_description"`
	UserID            uuid.UUID               `json:"user_id"`
	Category          models.CampaignCategory `json:"category"`
	GoalAmount        float64                 `json:"goal_amount"`
	StartDate         time.Time               `json:"start_date"`
	EndDate           time.Time               `json:"end_date"`
	FeaturedImage     *string                 `json:"featured_image"`
	Images            []string                `json:"images"`
	Documents         []string                `json:"documents"`
	ImpactDescription *string                 `json:"impact_description"`
	Milestones        []models.Milestone      `json:"milestones"`
}

// UpdateCampaignRequest represents a request to update a campaign
type UpdateCampaignRequest struct {
	Title             *string                  `json:"title"`
	Description       *string                  `json:"description"`
	ShortDescription  *string                  `json:"short_description"`
	UserID            uuid.UUID                `json:"user_id"` // For authorization
	Category          *models.CampaignCategory `json:"category"`
	GoalAmount        *float64                 `json:"goal_amount"`
	StartDate         *time.Time               `json:"start_date"`
	EndDate           *time.Time               `json:"end_date"`
	FeaturedImage     *string                  `json:"featured_image"`
	Images            []string                 `json:"images"`
	Documents         []string                 `json:"documents"`
	ImpactDescription *string                  `json:"impact_description"`
	Milestones        []models.Milestone       `json:"milestones"`
}
