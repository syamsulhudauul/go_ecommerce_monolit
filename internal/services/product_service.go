package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/repositories"
	"gorm.io/gorm"
)

var (
	ErrProductNotFound      = errors.New("product not found")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrProductAlreadyExists = errors.New("product with this SKU already exists")
)

type ProductService interface {
	GetProducts(limit, offset int, categoryID *uuid.UUID, isActive *bool) ([]*models.Product, error)
	GetProductByID(id uuid.UUID) (*models.Product, error)
	GetProductBySKU(sku string) (*models.Product, error)
	SearchProducts(query string, limit, offset int) ([]*models.Product, error)
	GetProductsByCategory(categoryID uuid.UUID, limit, offset int) ([]*models.Product, error)
	CreateProduct(product *models.Product) error
	UpdateProduct(product *models.Product) error
	DeleteProduct(id uuid.UUID) error
	UpdateStock(id uuid.UUID, quantity int) error
	CheckStock(id uuid.UUID, quantity int) (bool, error)
}

type productService struct {
	productRepo repositories.ProductRepository
}

func NewProductService(productRepo repositories.ProductRepository) ProductService {
	return &productService{
		productRepo: productRepo,
	}
}

func (s *productService) GetProducts(limit, offset int, categoryID *uuid.UUID, isActive *bool) ([]*models.Product, error) {
	return s.productRepo.List(limit, offset, categoryID, isActive)
}

func (s *productService) GetProductByID(id uuid.UUID) (*models.Product, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return product, nil
}

func (s *productService) GetProductBySKU(sku string) (*models.Product, error) {
	product, err := s.productRepo.GetBySKU(sku)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return product, nil
}

func (s *productService) SearchProducts(query string, limit, offset int) ([]*models.Product, error) {
	return s.productRepo.Search(query, limit, offset)
}

func (s *productService) GetProductsByCategory(categoryID uuid.UUID, limit, offset int) ([]*models.Product, error) {
	return s.productRepo.GetByCategory(categoryID, limit, offset)
}

func (s *productService) CreateProduct(product *models.Product) error {
	// Check if product with SKU already exists
	existingProduct, err := s.productRepo.GetBySKU(product.SKU)
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if existingProduct != nil {
		return ErrProductAlreadyExists
	}

	return s.productRepo.Create(product)
}

func (s *productService) UpdateProduct(product *models.Product) error {
	// Check if product exists
	_, err := s.productRepo.GetByID(product.ID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrProductNotFound
		}
		return err
	}

	return s.productRepo.Update(product)
}

func (s *productService) DeleteProduct(id uuid.UUID) error {
	// Check if product exists
	_, err := s.productRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrProductNotFound
		}
		return err
	}

	return s.productRepo.Delete(id)
}

func (s *productService) UpdateStock(id uuid.UUID, quantity int) error {
	// Check if product exists
	_, err := s.productRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrProductNotFound
		}
		return err
	}

	return s.productRepo.UpdateStock(id, quantity)
}

func (s *productService) CheckStock(id uuid.UUID, quantity int) (bool, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, ErrProductNotFound
		}
		return false, err
	}

	return product.Stock >= quantity, nil
}