package repositories

import (
	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(product *models.Product) error
	GetByID(id uuid.UUID) (*models.Product, error)
	GetBySKU(sku string) (*models.Product, error)
	Update(product *models.Product) error
	Delete(id uuid.UUID) error
	List(limit, offset int, categoryID *uuid.UUID, isActive *bool) ([]*models.Product, error)
	Search(query string, limit, offset int) ([]*models.Product, error)
	GetByCategory(categoryID uuid.UUID, limit, offset int) ([]*models.Product, error)
	UpdateStock(id uuid.UUID, quantity int) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) GetByID(id uuid.UUID) (*models.Product, error) {
	var product models.Product
	err := r.db.Preload("Category").Where("id = ?", id).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) GetBySKU(sku string) (*models.Product, error) {
	var product models.Product
	err := r.db.Preload("Category").Where("sku = ?", sku).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Product{}, id).Error
}

func (r *productRepository) List(limit, offset int, categoryID *uuid.UUID, isActive *bool) ([]*models.Product, error) {
	var products []*models.Product
	query := r.db.Preload("Category")

	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	err := query.Limit(limit).Offset(offset).Find(&products).Error
	return products, err
}

func (r *productRepository) Search(query string, limit, offset int) ([]*models.Product, error) {
	var products []*models.Product
	searchQuery := "%" + query + "%"
	err := r.db.Preload("Category").
		Where("name ILIKE ? OR description ILIKE ?", searchQuery, searchQuery).
		Where("is_active = ?", true).
		Limit(limit).Offset(offset).Find(&products).Error
	return products, err
}

func (r *productRepository) GetByCategory(categoryID uuid.UUID, limit, offset int) ([]*models.Product, error) {
	var products []*models.Product
	err := r.db.Preload("Category").
		Where("category_id = ? AND is_active = ?", categoryID, true).
		Limit(limit).Offset(offset).Find(&products).Error
	return products, err
}

func (r *productRepository) UpdateStock(id uuid.UUID, quantity int) error {
	return r.db.Model(&models.Product{}).Where("id = ?", id).Update("stock", quantity).Error
}