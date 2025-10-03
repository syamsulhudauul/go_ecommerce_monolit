package repositories

import (
	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"gorm.io/gorm"
)

type OrderRepository interface {
	Create(order *models.Order) error
	GetByID(id uuid.UUID) (*models.Order, error)
	GetByUserID(userID uuid.UUID, limit, offset int) ([]*models.Order, error)
	Update(order *models.Order) error
	UpdateStatus(id uuid.UUID, status models.OrderStatus) error
	List(limit, offset int, status *models.OrderStatus) ([]*models.Order, error)
	CreateOrderItem(orderItem *models.OrderItem) error
	GetOrderItems(orderID uuid.UUID) ([]*models.OrderItem, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) GetByID(id uuid.UUID) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("Items").Preload("Items.Product").Preload("Payment").Where("id = ?", id).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetByUserID(userID uuid.UUID, limit, offset int) ([]*models.Order, error) {
	var orders []*models.Order
	err := r.db.Preload("Items").Preload("Payment").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).Offset(offset).Find(&orders).Error
	return orders, err
}

func (r *orderRepository) Update(order *models.Order) error {
	return r.db.Save(order).Error
}

func (r *orderRepository) UpdateStatus(id uuid.UUID, status models.OrderStatus) error {
	return r.db.Model(&models.Order{}).Where("id = ?", id).Update("status", status).Error
}

func (r *orderRepository) List(limit, offset int, status *models.OrderStatus) ([]*models.Order, error) {
	var orders []*models.Order
	query := r.db.Preload("Items").Preload("Payment").Preload("User")

	if status != nil {
		query = query.Where("status = ?", *status)
	}

	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&orders).Error
	return orders, err
}

func (r *orderRepository) CreateOrderItem(orderItem *models.OrderItem) error {
	return r.db.Create(orderItem).Error
}

func (r *orderRepository) GetOrderItems(orderID uuid.UUID) ([]*models.OrderItem, error) {
	var items []*models.OrderItem
	err := r.db.Preload("Product").Where("order_id = ?", orderID).Find(&items).Error
	return items, err
}