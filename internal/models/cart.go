package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Cart struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;uniqueIndex;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	User  User       `json:"user" gorm:"foreignKey:UserID"`
	Items []CartItem `json:"items" gorm:"foreignKey:CartID"`
}

type CartItem struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	CartID      uuid.UUID `json:"cart_id" gorm:"type:uuid;not null"`
	ProductID   uuid.UUID `json:"product_id" gorm:"type:uuid;not null"`
	Quantity    int       `json:"quantity" gorm:"not null"`
	PriceAtAdd  float64   `json:"price_at_add" gorm:"column:price_at_add;type:decimal(10,2);not null"`
	Price       float64   `json:"price" gorm:"type:decimal(10,2);not null"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relationships
	Cart    Cart    `json:"-" gorm:"foreignKey:CartID"`
	Product Product `json:"product" gorm:"foreignKey:ProductID"`
}

func (c *Cart) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func (ci *CartItem) BeforeCreate(tx *gorm.DB) error {
	if ci.ID == uuid.Nil {
		ci.ID = uuid.New()
	}
	return nil
}

func (ci *CartItem) GetSubtotal() float64 {
	return ci.PriceAtAdd * float64(ci.Quantity)
}