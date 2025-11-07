package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DonationStatus represents the status of a donation
type DonationStatus string

const (
	DonationStatusPending    DonationStatus = "pending"
	DonationStatusProcessing DonationStatus = "processing"
	DonationStatusCompleted  DonationStatus = "completed"
	DonationStatusFailed     DonationStatus = "failed"
	DonationStatusRefunded   DonationStatus = "refunded"
)

// PaymentMethod represents different payment methods
type PaymentMethod string

const (
	PaymentMethodCreditCard   PaymentMethod = "credit_card"
	PaymentMethodDebitCard    PaymentMethod = "debit_card"
	PaymentMethodPayPal       PaymentMethod = "paypal"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodMock         PaymentMethod = "mock"
)

// Donation represents a donation in the system
type Donation struct {
	ID             uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DonationNumber string         `json:"donation_number" gorm:"unique;not null;size:50"`
	UserID         uuid.UUID      `json:"user_id" gorm:"type:uuid;not null"`
	CampaignID     uuid.UUID      `json:"campaign_id" gorm:"type:uuid;not null"`
	Amount         float64        `json:"amount" gorm:"type:decimal(12,2);not null"`
	Currency       string         `json:"currency" gorm:"type:char(3);default:'USD'"`
	Status         DonationStatus `json:"status" gorm:"type:varchar(20);default:'pending'"`
	PaymentMethod  *PaymentMethod `json:"payment_method" gorm:"type:varchar(50)"`
	TransactionID  *string        `json:"transaction_id" gorm:"size:255"`
	PaymentDetails map[string]any `json:"payment_details" gorm:"type:jsonb"`
	IsAnonymous    bool           `json:"is_anonymous" gorm:"default:false"`
	Message        *string        `json:"message" gorm:"type:text"`
	PaidAt         *time.Time     `json:"paid_at"`
	FailedAt       *time.Time     `json:"failed_at"`
	FailureReason  *string        `json:"failure_reason" gorm:"type:text"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	User     User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Campaign Campaign `json:"campaign,omitempty" gorm:"foreignKey:CampaignID"`
}

// GenerateDonationNumber generates a unique donation number
func GenerateDonationNumber() string {
	year := time.Now().Year()
	randomStr := strings.ToUpper(uuid.New().String()[:6])
	return fmt.Sprintf("DON-%d-%s", year, randomStr)
}

// IsCompleted checks if the donation is completed
func (d *Donation) IsCompleted() bool {
	return d.Status == DonationStatusCompleted
}

// IsPending checks if the donation is pending
func (d *Donation) IsPending() bool {
	return d.Status == DonationStatusPending
}

// IsFailed checks if the donation failed
func (d *Donation) IsFailed() bool {
	return d.Status == DonationStatusFailed
}

// MarkAsCompleted marks the donation as completed
func (d *Donation) MarkAsCompleted(transactionID string, paymentDetails map[string]any) {
	d.Status = DonationStatusCompleted
	d.TransactionID = &transactionID
	d.PaymentDetails = paymentDetails
	now := time.Now()
	d.PaidAt = &now
	d.FailedAt = nil
	d.FailureReason = nil
}

// MarkAsFailed marks the donation as failed
func (d *Donation) MarkAsFailed(reason string) {
	d.Status = DonationStatusFailed
	d.FailureReason = &reason
	now := time.Now()
	d.FailedAt = &now
}

// MarkAsProcessing marks the donation as processing
func (d *Donation) MarkAsProcessing() {
	d.Status = DonationStatusProcessing
}

// GetDonorName returns the donor name (anonymous if needed)
func (d *Donation) GetDonorName() string {
	if d.IsAnonymous {
		return "Anonymous Donor"
	}
	if d.User.Name != "" {
		return d.User.Name
	}
	return "Unknown Donor"
}

// BeforeCreate is a GORM hook that runs before creating a donation
func (d *Donation) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	if d.DonationNumber == "" {
		d.DonationNumber = GenerateDonationNumber()
		// Ensure uniqueness
		for {
			var count int64
			tx.Model(&Donation{}).Where("donation_number = ?", d.DonationNumber).Count(&count)
			if count == 0 {
				break
			}
			d.DonationNumber = GenerateDonationNumber()
		}
	}
	return nil
}
