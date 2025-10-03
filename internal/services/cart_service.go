package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/repositories"
	"gorm.io/gorm"
)

var (
	ErrCartNotFound = errors.New("cart not found")
	ErrCartItemNotFound = errors.New("cart item not found")
)

type CartService interface {
	GetCart(userID uuid.UUID) (*models.Cart, error)
	AddToCart(userID, productID uuid.UUID, quantity int) error
	UpdateCartItem(userID, productID uuid.UUID, quantity int) error
	RemoveFromCart(userID, productID uuid.UUID) error
	ClearCart(userID uuid.UUID) error
	GetCartTotal(userID uuid.UUID) (float64, error)
}

type cartService struct {
	cartRepo    repositories.CartRepository
	productRepo repositories.ProductRepository
}

func NewCartService(cartRepo repositories.CartRepository, productRepo repositories.ProductRepository) CartService {
	return &cartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *cartService) GetCart(userID uuid.UUID) (*models.Cart, error) {
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrCartNotFound
		}
		return nil, err
	}
	return cart, nil
}

func (s *cartService) AddToCart(userID, productID uuid.UUID, quantity int) error {
	// Get or create cart
	cart, err := s.cartRepo.GetOrCreateCart(userID)
	if err != nil {
		return err
	}

	// Get product to check availability and get price
	product, err := s.productRepo.GetByID(productID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrProductNotFound
		}
		return err
	}

	// Check if product is active
	if !product.IsActive {
		return errors.New("product is not available")
	}

	// Check stock
	if product.Stock < quantity {
		return ErrInsufficientStock
	}

	// Check if item already exists in cart
	existingItem, err := s.cartRepo.GetCartItemByProductID(cart.ID, productID)
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	if existingItem != nil {
		// Update existing item
		newQuantity := existingItem.Quantity + quantity
		if product.Stock < newQuantity {
			return ErrInsufficientStock
		}
		existingItem.Quantity = newQuantity
		existingItem.PriceAtAdd = product.Price
		return s.cartRepo.UpdateItem(existingItem)
	}

	// Create new cart item
	cartItem := &models.CartItem{
		CartID:     cart.ID,
		ProductID:  productID,
		Quantity:   quantity,
		PriceAtAdd: product.Price,
	}

	return s.cartRepo.AddItem(cartItem)
}

func (s *cartService) UpdateCartItem(userID, productID uuid.UUID, quantity int) error {
	// Get cart
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrCartNotFound
		}
		return err
	}

	// Get cart item
	cartItem, err := s.cartRepo.GetCartItemByProductID(cart.ID, productID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrCartItemNotFound
		}
		return err
	}

	// Get product to check stock
	product, err := s.productRepo.GetByID(productID)
	if err != nil {
		return err
	}

	// Check stock
	if product.Stock < quantity {
		return ErrInsufficientStock
	}

	// Update quantity
	cartItem.Quantity = quantity
	cartItem.PriceAtAdd = product.Price
	return s.cartRepo.UpdateItem(cartItem)
}

func (s *cartService) RemoveFromCart(userID, productID uuid.UUID) error {
	// Get cart
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrCartNotFound
		}
		return err
	}

	return s.cartRepo.RemoveItem(cart.ID, productID)
}

func (s *cartService) ClearCart(userID uuid.UUID) error {
	// Get cart
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrCartNotFound
		}
		return err
	}

	return s.cartRepo.ClearCart(cart.ID)
}

func (s *cartService) GetCartTotal(userID uuid.UUID) (float64, error) {
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, ErrCartNotFound
		}
		return 0, err
	}

	var total float64
	for _, item := range cart.Items {
		total += item.PriceAtAdd * float64(item.Quantity)
	}

	return total, nil
}