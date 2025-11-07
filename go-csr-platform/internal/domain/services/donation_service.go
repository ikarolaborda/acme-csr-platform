package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-csr-platform/internal/domain/models"
	"go-csr-platform/internal/domain/repositories"

	"github.com/google/uuid"
)

type DonationService struct {
	donationRepo   repositories.DonationRepository
	campaignRepo   repositories.CampaignRepository
	userRepo       repositories.UserRepository
	paymentService PaymentService
}

func NewDonationService(
	donationRepo repositories.DonationRepository,
	campaignRepo repositories.CampaignRepository,
	userRepo repositories.UserRepository,
	paymentService PaymentService,
) *DonationService {
	return &DonationService{
		donationRepo:   donationRepo,
		campaignRepo:   campaignRepo,
		userRepo:       userRepo,
		paymentService: paymentService,
	}
}

func (s *DonationService) CreateDonation(ctx context.Context, req *CreateDonationRequest) (*models.Donation, error) {
	// Validate request
	if err := s.validateCreateRequest(req); err != nil {
		return nil, err
	}

	// Check if campaign exists and is active
	campaign, err := s.campaignRepo.GetByID(ctx, req.CampaignID)
	if err != nil {
		return nil, errors.New("campaign not found")
	}

	if campaign.Status != "active" {
		return nil, errors.New("campaign is not active")
	}

	if campaign.EndDate.Before(time.Now()) {
		return nil, errors.New("campaign has ended")
	}

	// Check if user exists
	_, err = s.userRepo.GetByID(ctx, req.DonorID)
	if err != nil {
		return nil, errors.New("donor not found")
	}

	// Create donation record
	paymentMethod := models.PaymentMethod(req.PaymentMethod)
	message := req.Message
	donation := &models.Donation{
		ID:            uuid.New(),
		CampaignID:    req.CampaignID,
		UserID:        req.DonorID,
		Amount:        req.Amount,
		Currency:      req.Currency,
		Message:       &message,
		IsAnonymous:   req.IsAnonymous,
		Status:        "pending",
		PaymentMethod: &paymentMethod,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Process payment
	paymentResult, err := s.paymentService.ProcessPayment(ctx, &PaymentRequest{
		Amount:        req.Amount,
		Currency:      req.Currency,
		PaymentMethod: req.PaymentMethod,
		DonorID:       req.DonorID,
		CampaignID:    req.CampaignID,
		Metadata: map[string]interface{}{
			"donation_id": donation.ID.String(),
			"campaign_id": req.CampaignID.String(),
		},
	})

	if err != nil {
		donation.Status = models.DonationStatusFailed
		failureReason := err.Error()
		donation.FailureReason = &failureReason
		s.donationRepo.Create(ctx, donation)
		return nil, fmt.Errorf("payment failed: %w", err)
	}

	// Update donation with payment info
	donation.TransactionID = &paymentResult.TransactionID
	donation.PaidAt = &paymentResult.ProcessedAt

	if paymentResult.Status == "success" {
		donation.Status = models.DonationStatusCompleted
	} else {
		donation.Status = models.DonationStatusFailed
		failureReason := "Payment processing failed"
		donation.FailureReason = &failureReason
	}

	err = s.donationRepo.Create(ctx, donation)
	if err != nil {
		return nil, fmt.Errorf("failed to save donation: %w", err)
	}

	return donation, nil
}

func (s *DonationService) GetDonation(ctx context.Context, id uuid.UUID) (*models.Donation, error) {
	return s.donationRepo.GetByID(ctx, id)
}

func (s *DonationService) GetDonationsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Donation, int64, error) {
	return s.donationRepo.GetByUser(ctx, userID, limit, offset)
}

func (s *DonationService) GetDonationsByCampaign(ctx context.Context, campaignID uuid.UUID, limit, offset int) ([]*models.Donation, int64, error) {
	return s.donationRepo.GetByCampaign(ctx, campaignID, limit, offset)
}

func (s *DonationService) GetUserDonationStats(ctx context.Context, userID uuid.UUID) (*DonationStats, error) {
	donations, _, err := s.donationRepo.GetByUser(ctx, userID, 1000, 0) // Get all for counting
	if err != nil {
		return nil, err
	}

	var total float64
	campaignCount := make(map[uuid.UUID]bool)
	for _, donation := range donations {
		if donation.Status == models.DonationStatusCompleted {
			total += donation.Amount
			campaignCount[donation.CampaignID] = true
		}
	}

	return &DonationStats{
		TotalDonated:       total,
		DonationCount:      int64(len(donations)),
		CampaignsSupported: int64(len(campaignCount)),
	}, nil
}

func (s *DonationService) GetCampaignDonationStats(ctx context.Context, campaignID uuid.UUID) (*CampaignDonationStats, error) {
	donations, count, err := s.donationRepo.GetByCampaign(ctx, campaignID, 1000, 0)
	if err != nil {
		return nil, err
	}

	var total float64
	uniqueDonors := make(map[uuid.UUID]bool)
	for _, donation := range donations {
		if donation.Status == models.DonationStatusCompleted {
			total += donation.Amount
			uniqueDonors[donation.UserID] = true
		}
	}

	return &CampaignDonationStats{
		TotalRaised:   total,
		DonationCount: count,
		DonorCount:    int64(len(uniqueDonors)),
	}, nil
}

func (s *DonationService) validateCreateRequest(req *CreateDonationRequest) error {
	if req.CampaignID == uuid.Nil {
		return errors.New("campaign ID is required")
	}
	if req.DonorID == uuid.Nil {
		return errors.New("donor ID is required")
	}
	if req.Amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if req.Currency == "" {
		return errors.New("currency is required")
	}
	if req.PaymentMethod == "" {
		return errors.New("payment method is required")
	}

	return nil
}

// Request/Response types
type CreateDonationRequest struct {
	CampaignID    uuid.UUID `json:"campaign_id" binding:"required"`
	DonorID       uuid.UUID `json:"-"` // Set from JWT token
	Amount        float64   `json:"amount" binding:"required,gt=0"`
	Currency      string    `json:"currency" binding:"required"`
	Message       string    `json:"message"`
	IsAnonymous   bool      `json:"is_anonymous"`
	PaymentMethod string    `json:"payment_method" binding:"required"`
}

type DonationStats struct {
	TotalDonated       float64 `json:"total_donated"`
	DonationCount      int64   `json:"donation_count"`
	CampaignsSupported int64   `json:"campaigns_supported"`
}

type CampaignDonationStats struct {
	TotalRaised   float64 `json:"total_raised"`
	DonationCount int64   `json:"donation_count"`
	DonorCount    int64   `json:"donor_count"`
}

// Payment service interfaces
type PaymentService interface {
	ProcessPayment(ctx context.Context, req *PaymentRequest) (*PaymentResult, error)
	ProcessRefund(ctx context.Context, req *RefundRequest) error
}

type PaymentRequest struct {
	Amount        float64                `json:"amount"`
	Currency      string                 `json:"currency"`
	PaymentMethod string                 `json:"payment_method"`
	DonorID       uuid.UUID              `json:"donor_id"`
	CampaignID    uuid.UUID              `json:"campaign_id"`
	Metadata      map[string]interface{} `json:"metadata"`
}

type PaymentResult struct {
	TransactionID string    `json:"transaction_id"`
	Status        string    `json:"status"`
	ProcessedAt   time.Time `json:"processed_at"`
}

type RefundRequest struct {
	TransactionID string  `json:"transaction_id"`
	Amount        float64 `json:"amount"`
	Reason        string  `json:"reason"`
}
