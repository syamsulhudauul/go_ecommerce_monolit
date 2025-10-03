package main

import (
	"log"

	"github.com/syamsulhudauul/ecommerce_monolit/internal/config"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/database"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/handlers"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/repositories"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/router"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize PostgreSQL database
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize Redis client (for future use)
	_, err = database.NewRedisClient(cfg)
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	// Auto-migrate database tables
	err = db.AutoMigrate(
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
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	productRepo := repositories.NewProductRepository(db)
	cartRepo := repositories.NewCartRepository(db)
	orderRepo := repositories.NewOrderRepository(db)
	paymentRepo := repositories.NewPaymentRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, sessionRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	productService := services.NewProductService(productRepo)
	cartService := services.NewCartService(cartRepo, productRepo)
	orderService := services.NewOrderService(orderRepo, cartRepo, productRepo)
	paymentService := services.NewPaymentService(paymentRepo, orderRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	categoryHandler := handlers.NewCategoryHandler(categoryService, authService)
	productHandler := handlers.NewProductHandler(productService)
	cartHandler := handlers.NewCartHandler(cartService, authService)
	orderHandler := handlers.NewOrderHandler(orderService, authService)
	paymentHandler := handlers.NewPaymentHandler(paymentService, authService)

	// Initialize router
	appRouter := router.NewRouter(
		authHandler,
		productHandler,
		cartHandler,
		orderHandler,
		paymentHandler,
		categoryHandler,
		authService,
	)

	// Setup routes
	r := appRouter.SetupRoutes()

	// Start server
	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}