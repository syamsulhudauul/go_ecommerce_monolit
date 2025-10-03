package integration

import (
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/syamsulhudauul/ecommerce_monolit/internal/config"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/handlers"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/repositories"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/router"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/services"
)

type IntegrationTestSuite struct {
	suite.Suite
	db     *gorm.DB
	server *httptest.Server
	router *gin.Engine
	cfg    *config.Config

	// Repositories
	userRepo     repositories.UserRepository
	sessionRepo  repositories.SessionRepository
	categoryRepo repositories.CategoryRepository
	productRepo  repositories.ProductRepository
	cartRepo     repositories.CartRepository
	orderRepo    repositories.OrderRepository
	paymentRepo  repositories.PaymentRepository

	// Services
	authService     services.AuthService
	categoryService services.CategoryService
	productService  services.ProductService
	cartService     services.CartService
	orderService    services.OrderService
	paymentService  services.PaymentService

	// Test data
	testUser     *models.User
	testAdmin    *models.User
	testCategory *models.Category
	testProduct  *models.Product
}

func (suite *IntegrationTestSuite) SetupSuite() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Load test configuration
	suite.cfg = suite.loadTestConfig()

	// Initialize test database
	suite.setupTestDatabase()

	// Initialize repositories
	suite.setupRepositories()

	// Initialize services
	suite.setupServices()

	// Initialize handlers and router
	suite.setupRouter()

	// Create test server
	suite.server = httptest.NewServer(suite.router)
}

func (suite *IntegrationTestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
	suite.cleanupTestDatabase()
}

func (suite *IntegrationTestSuite) SetupTest() {
	// Clean database before each test
	suite.cleanupTestData()
	// Setup fresh test data
	suite.setupTestData()
}

func (suite *IntegrationTestSuite) TearDownTest() {
	// Clean up after each test
	suite.cleanupTestData()
}

func (suite *IntegrationTestSuite) loadTestConfig() *config.Config {
	// Override with test database settings
	os.Setenv("DB_NAME", "ecommerce_test_db")
	os.Setenv("SERVER_PORT", "0") // Use random port for testing
	os.Setenv("JWT_SECRET", "test-jwt-secret-key")
	
	return config.Load()
}

func (suite *IntegrationTestSuite) setupTestDatabase() {
	// Create test database connection
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		suite.cfg.Database.Host,
		suite.cfg.Database.Port,
		suite.cfg.Database.User,
		suite.cfg.Database.Password,
		suite.cfg.Database.Name,
		suite.cfg.Database.SSLMode,
	)

	var err error
	suite.db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // Silent mode for tests
	})
	suite.Require().NoError(err, "Failed to connect to test database")

	// Auto-migrate all models
	err = suite.db.AutoMigrate(
		&models.User{},
		&models.Session{},
		&models.Category{},
		&models.Product{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
		&models.Payment{},
	)
	suite.Require().NoError(err, "Failed to migrate test database")
}

func (suite *IntegrationTestSuite) setupRepositories() {
	suite.userRepo = repositories.NewUserRepository(suite.db)
	suite.sessionRepo = repositories.NewSessionRepository(suite.db)
	suite.categoryRepo = repositories.NewCategoryRepository(suite.db)
	suite.productRepo = repositories.NewProductRepository(suite.db)
	suite.cartRepo = repositories.NewCartRepository(suite.db)
	suite.orderRepo = repositories.NewOrderRepository(suite.db)
	suite.paymentRepo = repositories.NewPaymentRepository(suite.db)
}

func (suite *IntegrationTestSuite) setupServices() {
	suite.authService = services.NewAuthService(suite.userRepo, suite.sessionRepo)
	suite.categoryService = services.NewCategoryService(suite.categoryRepo)
	suite.productService = services.NewProductService(suite.productRepo)
	suite.cartService = services.NewCartService(suite.cartRepo, suite.productRepo)
	suite.orderService = services.NewOrderService(suite.orderRepo, suite.cartRepo, suite.productRepo)
	suite.paymentService = services.NewPaymentService(suite.paymentRepo, suite.orderRepo)
}

func (suite *IntegrationTestSuite) setupRouter() {
	// Initialize handlers
	authHandler := handlers.NewAuthHandler(suite.authService)
	categoryHandler := handlers.NewCategoryHandler(suite.categoryService, suite.authService)
	productHandler := handlers.NewProductHandler(suite.productService)
	cartHandler := handlers.NewCartHandler(suite.cartService, suite.authService)
	orderHandler := handlers.NewOrderHandler(suite.orderService, suite.authService)
	paymentHandler := handlers.NewPaymentHandler(suite.paymentService, suite.authService)

	// Initialize router
	appRouter := router.NewRouter(
		authHandler,
		productHandler,
		cartHandler,
		orderHandler,
		paymentHandler,
		categoryHandler,
		suite.authService,
	)

	suite.router = appRouter.SetupRoutes()
}

func (suite *IntegrationTestSuite) cleanupTestDatabase() {
	if suite.db != nil {
		// Drop all tables
		suite.db.Migrator().DropTable(
			&models.Payment{},
			&models.OrderItem{},
			&models.Order{},
			&models.CartItem{},
			&models.Cart{},
			&models.Product{},
			&models.Category{},
			&models.Session{},
			&models.User{},
		)
	}
}

func (suite *IntegrationTestSuite) cleanupTestData() {
	// Clean up test data in correct order (respecting foreign key constraints)
	suite.db.Exec("DELETE FROM payments")
	suite.db.Exec("DELETE FROM order_items")
	suite.db.Exec("DELETE FROM orders")
	suite.db.Exec("DELETE FROM cart_items")
	suite.db.Exec("DELETE FROM carts")
	suite.db.Exec("DELETE FROM products")
	suite.db.Exec("DELETE FROM categories")
	suite.db.Exec("DELETE FROM sessions")
	suite.db.Exec("DELETE FROM users")
}

func (suite *IntegrationTestSuite) setupTestData() {
	// This will be called before each test to setup fresh data
	// Individual tests can override this by calling specific setup methods
}

// Helper method to get the test server URL
func (suite *IntegrationTestSuite) GetServerURL() string {
	return suite.server.URL
}

// Helper method to get the database instance
func (suite *IntegrationTestSuite) GetDB() *gorm.DB {
	return suite.db
}

// Test data creation helpers

func (suite *IntegrationTestSuite) CreateTestUser(email, password, fullName string, role models.UserRole) *models.User {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	suite.Require().NoError(err)

	user := &models.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: string(hashedPassword),
		FullName:     fullName,
		Role:         role,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err = suite.db.Create(user).Error
	suite.Require().NoError(err)

	return user
}

func (suite *IntegrationTestSuite) CreateTestCategory(name, slug, description string) *models.Category {
	category := &models.Category{
		ID:          uuid.New(),
		Name:        name,
		Slug:        slug,
		Description: &description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := suite.db.Create(category).Error
	suite.Require().NoError(err)

	return category
}

func (suite *IntegrationTestSuite) CreateTestProduct(name, description string, price float64, stock int, categoryID uuid.UUID) *models.Product {
	product := &models.Product{
		ID:          uuid.New(),
		CategoryID:  categoryID,
		SKU:         "SKU-" + uuid.New().String()[:8],
		Name:        name,
		Description: &description,
		Price:       price,
		Stock:       stock,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := suite.db.Create(product).Error
	suite.Require().NoError(err)

	return product
}

func (suite *IntegrationTestSuite) SetupBasicTestData() {
	// Create test users
	suite.testUser = suite.CreateTestUser("user@test.com", "password123", "Test User", models.RoleCustomer)
	suite.testAdmin = suite.CreateTestUser("admin@test.com", "admin123", "Test Admin", models.RoleAdmin)

	// Create test category
	suite.testCategory = suite.CreateTestCategory("Electronics", "electronics", "Electronic products")

	// Create test product
	suite.testProduct = suite.CreateTestProduct(
		"Test Laptop",
		"A test laptop for integration testing",
		999.99,
		10,
		suite.testCategory.ID,
	)
}

func TestIntegrationSuite(t *testing.T) {
	// Skip integration tests if not explicitly enabled
	if os.Getenv("RUN_INTEGRATION_TESTS") != "true" {
		t.Skip("Integration tests skipped. Set RUN_INTEGRATION_TESTS=true to run them.")
	}

	suite.Run(t, new(IntegrationTestSuite))
}