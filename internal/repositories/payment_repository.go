package repositories

import (
	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"gorm.io/gorm"
)

type PaymentRepository interface {
	Create(payment *models.Payment) error
	GetByID(id uuid.UUID) (*models.Payment, error)
	GetByOrderID(orderID uuid.UUID) (*models.Payment, error)
	Update(payment *models.Payment) error
	Delete(id uuid.UUID) error
	List(limit, offset int, status *models.PaymentStatus) ([]*models.Payment, error)
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) Create(payment *models.Payment) error {
	return r.db.Create(payment).Error
}

func (r *paymentRepository) GetByID(id uuid.UUID) (*models.Payment, error) {
	var payment models.Payment
	err := r.db.Preload("Order").First(&payment, "id = ?", id).Error
	return &payment, err
}

func (r *paymentRepository) GetByOrderID(orderID uuid.UUID) (*models.Payment, error) {
	var payment models.Payment
	err := r.db.Preload("Order").First(&payment, "order_id = ?", orderID).Error
	return &payment, err
}

func (r *paymentRepository) Update(payment *models.Payment) error {
	return r.db.Save(payment).Error
}

func (r *paymentRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Payment{}, "id = ?", id).Error
}

func (r *paymentRepository) List(limit, offset int, status *models.PaymentStatus) ([]*models.Payment, error) {
	var payments []*models.Payment
	query := r.db.Preload("Order")

	if status != nil {
		query = query.Where("status = ?", *status)
	}

	err := query.Limit(limit).Offset(offset).Order("created_at DESC").Find(&payments).Error
	return payments, err
}