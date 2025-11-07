package payment

import (
	"context"
	"fmt"
	"time"

	"go-csr-platform/internal/domain/services"

	"github.com/google/uuid"
)

type MockPaymentService struct{}

func NewMockPaymentService() services.PaymentService {
	return &MockPaymentService{}
}

func (s *MockPaymentService) ProcessPayment(ctx context.Context, req *services.PaymentRequest) (*services.PaymentResult, error) {
	// Simulate payment processing delay
	time.Sleep(100 * time.Millisecond)

	// Mock payment processing - always succeed for demo
	transactionID := fmt.Sprintf("TXN_%s_%d", uuid.New().String()[:8], time.Now().Unix())

	result := &services.PaymentResult{
		TransactionID: transactionID,
		Status:        "success",
		ProcessedAt:   time.Now(),
	}

	return result, nil
}

func (s *MockPaymentService) ProcessRefund(ctx context.Context, req *services.RefundRequest) error {
	// Simulate refund processing delay
	time.Sleep(100 * time.Millisecond)

	// Mock refund processing - always succeed for demo
	return nil
}
