package payment

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"go-csr-platform/internal/domain/services"
)

// MockProvider implements PaymentProvider for testing/development
type MockProvider struct {
	successRate float64 // Percentage of successful payments (0.0 to 1.0)
}

// NewMockProvider creates a new mock payment provider
func NewMockProvider(successRate float64) services.PaymentProvider {
	if successRate < 0 {
		successRate = 0
	}
	if successRate > 1 {
		successRate = 1
	}

	return &MockProvider{
		successRate: successRate,
	}
}

// GetName returns the provider name
func (p *MockProvider) GetName() string {
	return "mock"
}

// ValidateRequest validates a payment request for mock provider
func (p *MockProvider) ValidateRequest(request *services.PaymentRequest) error {
	if request.Amount <= 0 {
		return errors.New("amount must be positive")
	}

	if request.Currency == "" {
		return errors.New("currency is required")
	}

	if request.DonationID == "" {
		return errors.New("donation ID is required")
	}

	return nil
}

// ProcessPayment processes a payment using the mock provider
func (p *MockProvider) ProcessPayment(ctx context.Context, request *services.PaymentRequest) (*services.PaymentResult, error) {
	// Validate the request
	if err := p.ValidateRequest(request); err != nil {
		return &services.PaymentResult{
			Success: false,
			Status:  "failed",
			Message: "Validation failed: " + err.Error(),
			Error:   err,
		}, nil
	}

	// Simulate processing delay
	processingTime := time.Duration(rand.Intn(3)+1) * time.Second
	time.Sleep(processingTime)

	// Generate a mock transaction ID
	timestamp := time.Now().Unix()
	transactionID := fmt.Sprintf("mock_%s_%d", request.DonationID, timestamp)

	// Determine if payment should succeed based on success rate
	random := rand.Float64()

	if random <= p.successRate {
		// Successful payment
		return &services.PaymentResult{
			Success:       true,
			TransactionID: transactionID,
			Status:        "completed",
			Message:       "Payment processed successfully via Mock Provider",
			Details: map[string]interface{}{
				"provider":        "mock",
				"payment_method":  request.PaymentMethod,
				"amount":          request.Amount,
				"currency":        request.Currency,
				"processing_time": processingTime.String(),
				"success_rate":    p.successRate,
				"random_value":    random,
			},
		}, nil
	}

	// Failed payment - determine failure reason
	failureReasons := []string{
		"Insufficient funds",
		"Card declined",
		"Payment method expired",
		"Network error",
		"Invalid payment details",
		"Payment limit exceeded",
		"Fraud detection triggered",
	}

	failureReason := failureReasons[rand.Intn(len(failureReasons))]

	return &services.PaymentResult{
		Success: false,
		Status:  "failed",
		Message: fmt.Sprintf("Payment failed: %s", failureReason),
		Details: map[string]interface{}{
			"provider":        "mock",
			"payment_method":  request.PaymentMethod,
			"amount":          request.Amount,
			"currency":        request.Currency,
			"processing_time": processingTime.String(),
			"failure_reason":  failureReason,
			"success_rate":    p.successRate,
			"random_value":    random,
		},
		Error: errors.New(failureReason),
	}, nil
}

// SimulateRefund simulates a payment refund
func (p *MockProvider) SimulateRefund(transactionID string, amount float64, reason string) (*services.PaymentResult, error) {
	// Simulate refund processing
	time.Sleep(1 * time.Second)

	refundID := fmt.Sprintf("refund_%s_%d", transactionID, time.Now().Unix())

	return &services.PaymentResult{
		Success:       true,
		TransactionID: refundID,
		Status:        "refunded",
		Message:       fmt.Sprintf("Refund processed successfully: %s", reason),
		Details: map[string]interface{}{
			"provider":             "mock",
			"original_transaction": transactionID,
			"refund_amount":        amount,
			"refund_reason":        reason,
			"refund_id":            refundID,
		},
	}, nil
}

// SetSuccessRate allows changing the success rate for testing
func (p *MockProvider) SetSuccessRate(rate float64) {
	if rate < 0 {
		rate = 0
	}
	if rate > 1 {
		rate = 1
	}
	p.successRate = rate
}
