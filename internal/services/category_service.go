package services

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/repositories"
	"gorm.io/gorm"
)

var (
	ErrCategoryNotFound    = errors.New("category not found")
	ErrCategorySlugExists  = errors.New("category slug already exists")
	ErrCategoryNameExists  = errors.New("category name already exists")
)

type CategoryService interface {
	CreateCategory(name, description string) (*models.Category, error)
	GetCategory(id uuid.UUID) (*models.Category, error)
	GetCategoryBySlug(slug string) (*models.Category, error)
	UpdateCategory(id uuid.UUID, name, description string) (*models.Category, error)
	DeleteCategory(id uuid.UUID) error
	ListCategories() ([]*models.Category, error)
}

type categoryService struct {
	categoryRepo repositories.CategoryRepository
}

func NewCategoryService(categoryRepo repositories.CategoryRepository) CategoryService {
	return &categoryService{
		categoryRepo: categoryRepo,
	}
}

func (s *categoryService) CreateCategory(name, description string) (*models.Category, error) {
	// Generate slug from name
	slug := generateSlug(name)

	// Check if slug already exists
	_, err := s.categoryRepo.GetBySlug(slug)
	if err == nil {
		return nil, ErrCategorySlugExists
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// Create category
	category := &models.Category{
		Name:        name,
		Slug:        slug,
		Description: &description,
	}

	err = s.categoryRepo.Create(category)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (s *categoryService) GetCategory(id uuid.UUID) (*models.Category, error) {
	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return category, nil
}

func (s *categoryService) GetCategoryBySlug(slug string) (*models.Category, error) {
	category, err := s.categoryRepo.GetBySlug(slug)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return category, nil
}

func (s *categoryService) UpdateCategory(id uuid.UUID, name, description string) (*models.Category, error) {
	// Get existing category
	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	// Update fields
	category.Name = name
	category.Description = &description

	// Generate new slug if name changed
	newSlug := generateSlug(name)
	if newSlug != category.Slug {
		// Check if new slug already exists
		_, err := s.categoryRepo.GetBySlug(newSlug)
		if err == nil {
			return nil, ErrCategorySlugExists
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
		category.Slug = newSlug
	}

	err = s.categoryRepo.Update(category)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (s *categoryService) DeleteCategory(id uuid.UUID) error {
	// Check if category exists
	_, err := s.categoryRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrCategoryNotFound
		}
		return err
	}

	return s.categoryRepo.Delete(id)
}

func (s *categoryService) ListCategories() ([]*models.Category, error) {
	return s.categoryRepo.List()
}

// generateSlug creates a URL-friendly slug from a string
func generateSlug(text string) string {
	// Convert to lowercase
	slug := strings.ToLower(text)
	
	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	
	// Remove special characters (keep only alphanumeric and hyphens)
	var result strings.Builder
	for _, char := range slug {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
			result.WriteRune(char)
		}
	}
	
	// Remove multiple consecutive hyphens
	slug = result.String()
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	
	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")
	
	return slug
}