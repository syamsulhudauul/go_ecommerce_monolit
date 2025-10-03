package repositories

import (
	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"gorm.io/gorm"
)

type CartRepository interface {
	GetOrCreateCart(userID uuid.UUID) (*models.Cart, error)
	GetCartByUserID(userID uuid.UUID) (*models.Cart, error)
	AddItem(cartItem *models.CartItem) error
	UpdateItem(cartItem *models.CartItem) error
	RemoveItem(cartID, productID uuid.UUID) error
	ClearCart(cartID uuid.UUID) error
	GetCartItems(cartID uuid.UUID) ([]*models.CartItem, error)
	GetCartItemByProductID(cartID, productID uuid.UUID) (*models.CartItem, error)
}

type cartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepository{db: db}
}

func (r *cartRepository) GetOrCreateCart(userID uuid.UUID) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.Where("user_id = ?", userID).First(&cart).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create new cart
			cart = models.Cart{UserID: userID}
			err = r.db.Create(&cart).Error
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	return &cart, nil
}

func (r *cartRepository) GetCartByUserID(userID uuid.UUID) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.Preload("Items").Preload("Items.Product").Where("user_id = ?", userID).First(&cart).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *cartRepository) AddItem(cartItem *models.CartItem) error {
	return r.db.Create(cartItem).Error
}

func (r *cartRepository) UpdateItem(cartItem *models.CartItem) error {
	return r.db.Save(cartItem).Error
}

func (r *cartRepository) RemoveItem(cartID, productID uuid.UUID) error {
	return r.db.Where("cart_id = ? AND product_id = ?", cartID, productID).Delete(&models.CartItem{}).Error
}

func (r *cartRepository) ClearCart(cartID uuid.UUID) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error
}

func (r *cartRepository) GetCartItems(cartID uuid.UUID) ([]*models.CartItem, error) {
	var items []*models.CartItem
	err := r.db.Preload("Product").Where("cart_id = ?", cartID).Find(&items).Error
	return items, err
}

func (r *cartRepository) GetCartItemByProductID(cartID, productID uuid.UUID) (*models.CartItem, error) {
	var item models.CartItem
	err := r.db.Where("cart_id = ? AND product_id = ?", cartID, productID).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}