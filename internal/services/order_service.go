package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/repositories"
	"gorm.io/gorm"
)

var (
	ErrOrderNotFound = errors.New("order not found")
	ErrEmptyCart     = errors.New("cart is empty")
)

type OrderService interface {
	CreateOrder(userID uuid.UUID, shippingAddress models.ShippingAddress) (*models.Order, error)
	GetOrder(id uuid.UUID) (*models.Order, error)
	GetUserOrders(userID uuid.UUID, limit, offset int) ([]*models.Order, error)
	UpdateOrderStatus(id uuid.UUID, status models.OrderStatus) error
	GetAllOrders(limit, offset int, status *models.OrderStatus) ([]*models.Order, error)
}

type orderService struct {
	orderRepo   repositories.OrderRepository
	cartRepo    repositories.CartRepository
	productRepo repositories.ProductRepository
}

func NewOrderService(orderRepo repositories.OrderRepository, cartRepo repositories.CartRepository, productRepo repositories.ProductRepository) OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *orderService) CreateOrder(userID uuid.UUID, shippingAddress models.ShippingAddress) (*models.Order, error) {
	// Get user's cart
	cart, err := s.cartRepo.GetCartByUserID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrEmptyCart
		}
		return nil, err
	}

	if len(cart.Items) == 0 {
		return nil, ErrEmptyCart
	}

	// Calculate total and validate stock
	var subtotal float64
	for _, item := range cart.Items {
		// Check product availability and stock
		product, err := s.productRepo.GetByID(item.ProductID)
		if err != nil {
			return nil, err
		}

		if !product.IsActive {
			return nil, errors.New("product " + product.Name + " is no longer available")
		}

		if product.Stock < item.Quantity {
			return nil, errors.New("insufficient stock for product " + product.Name)
		}

		subtotal += item.PriceAtAdd * float64(item.Quantity)
	}

	// Calculate tax and shipping (simplified calculation)
	tax := subtotal * 0.1      // 10% tax
	shipping := 10.0           // Fixed shipping cost
	total := subtotal + tax + shipping

	// Create order
	order := &models.Order{
		UserID:          userID,
		Status:          models.OrderStatusPending,
		Subtotal:        subtotal,
		Tax:             tax,
		Shipping:        shipping,
		Total:           total,
		ShippingAddress: shippingAddress,
	}

	err = s.orderRepo.Create(order)
	if err != nil {
		return nil, err
	}

	// Create order items and update stock
	for _, item := range cart.Items {
		orderItem := &models.OrderItem{
			OrderID:   order.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.PriceAtAdd,
		}

		err = s.orderRepo.CreateOrderItem(orderItem)
		if err != nil {
			return nil, err
		}

		// Update product stock
		product, _ := s.productRepo.GetByID(item.ProductID)
		newStock := product.Stock - item.Quantity
		err = s.productRepo.UpdateStock(item.ProductID, newStock)
		if err != nil {
			return nil, err
		}
	}

	// Clear cart
	err = s.cartRepo.ClearCart(cart.ID)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *orderService) GetOrder(id uuid.UUID) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return order, nil
}

func (s *orderService) GetUserOrders(userID uuid.UUID, limit, offset int) ([]*models.Order, error) {
	return s.orderRepo.GetByUserID(userID, limit, offset)
}

func (s *orderService) UpdateOrderStatus(id uuid.UUID, status models.OrderStatus) error {
	// Check if order exists
	_, err := s.orderRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrOrderNotFound
		}
		return err
	}

	return s.orderRepo.UpdateStatus(id, status)
}

func (s *orderService) GetAllOrders(limit, offset int, status *models.OrderStatus) ([]*models.Order, error) {
	return s.orderRepo.List(limit, offset, status)
}