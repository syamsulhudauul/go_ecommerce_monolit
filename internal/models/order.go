package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

type ShippingAddress struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	State   string `json:"state"`
	Zip     string `json:"zip"`
	Country string `json:"country"`
}

type Order struct {
	ID              uuid.UUID       `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID          uuid.UUID       `json:"user_id" gorm:"type:uuid;not null"`
	OrderNumber     string          `json:"order_number" gorm:"uniqueIndex;not null"`
	Status          OrderStatus     `json:"status" gorm:"type:varchar(20);not null"`
	Subtotal        float64         `json:"subtotal" gorm:"type:decimal(10,2);not null"`
	Tax             float64         `json:"tax" gorm:"type:decimal(10,2);not null"`
	Shipping        float64         `json:"shipping" gorm:"type:decimal(10,2);not null"`
	Total           float64         `json:"total" gorm:"type:decimal(10,2);not null"`
	ShippingAddress ShippingAddress `json:"shipping_address" gorm:"type:jsonb;not null"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	// Relationships
	User    User        `json:"user" gorm:"foreignKey:UserID"`
	Items   []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
	Payment *Payment    `json:"payment,omitempty" gorm:"foreignKey:OrderID"`
}

type OrderItem struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	OrderID   uuid.UUID `json:"order_id" gorm:"type:uuid;not null"`
	ProductID uuid.UUID `json:"product_id" gorm:"type:uuid;not null"`
	Quantity  int       `json:"quantity" gorm:"not null"`
	Price     float64   `json:"price" gorm:"type:decimal(10,2);not null"`
	Subtotal  float64   `json:"subtotal" gorm:"type:decimal(10,2);not null"`
	CreatedAt time.Time `json:"created_at"`

	// Relationships
	Order   Order   `json:"-" gorm:"foreignKey:OrderID"`
	Product Product `json:"product" gorm:"foreignKey:ProductID"`
}

func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}

func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
	if oi.ID == uuid.Nil {
		oi.ID = uuid.New()
	}
	return nil
}

// Custom GORM methods for JSONB handling
func (sa *ShippingAddress) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	
	return json.Unmarshal(bytes, sa)
}

func (sa ShippingAddress) Value() (interface{}, error) {
	return json.Marshal(sa)
}