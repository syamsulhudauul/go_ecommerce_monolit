package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentMethod string
type PaymentStatus string

const (
	PaymentMethodCreditCard   PaymentMethod = "credit_card"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodEWallet      PaymentMethod = "e_wallet"
)

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type PaymentDetails map[string]interface{}

type Payment struct {
	ID             uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	OrderID        uuid.UUID      `json:"order_id" gorm:"type:uuid;uniqueIndex;not null"`
	PaymentMethod  PaymentMethod  `json:"payment_method" gorm:"type:varchar(20);not null"`
	Status         PaymentStatus  `json:"status" gorm:"type:varchar(20);not null"`
	Amount         float64        `json:"amount" gorm:"type:decimal(10,2);not null"`
	TransactionID  *string        `json:"transaction_id"`
	PaymentDetails PaymentDetails `json:"payment_details" gorm:"type:jsonb"`
	PaidAt         *time.Time     `json:"paid_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`

	// Relationships
	Order Order `json:"order" gorm:"foreignKey:OrderID"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

// Custom GORM methods for JSONB handling
func (pd *PaymentDetails) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	
	return json.Unmarshal(bytes, pd)
}

func (pd PaymentDetails) Value() (interface{}, error) {
	return json.Marshal(pd)
}