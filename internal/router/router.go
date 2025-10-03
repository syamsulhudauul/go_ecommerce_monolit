package router

import (
	"github.com/gin-gonic/gin"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/handlers"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/middleware"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/services"
)

type Router struct {
	authHandler     *handlers.AuthHandler
	productHandler  *handlers.ProductHandler
	cartHandler     *handlers.CartHandler
	orderHandler    *handlers.OrderHandler
	paymentHandler  *handlers.PaymentHandler
	categoryHandler *handlers.CategoryHandler
	authService     services.AuthService
}

func NewRouter(
	authHandler *handlers.AuthHandler,
	productHandler *handlers.ProductHandler,
	cartHandler *handlers.CartHandler,
	orderHandler *handlers.OrderHandler,
	paymentHandler *handlers.PaymentHandler,
	categoryHandler *handlers.CategoryHandler,
	authService services.AuthService,
) *Router {
	return &Router{
		authHandler:     authHandler,
		productHandler:  productHandler,
		cartHandler:     cartHandler,
		orderHandler:    orderHandler,
		paymentHandler:  paymentHandler,
		categoryHandler: categoryHandler,
		authService:     authService,
	}
}

func (r *Router) SetupRoutes() *gin.Engine {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Create Gin router
	router := gin.New()

	// Global middleware
	router.Use(middleware.LoggingMiddleware())
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RateLimitMiddleware(100)) // 100 requests per minute

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Authentication routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", r.authHandler.Register)
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/logout", r.authHandler.Logout)
			auth.POST("/refresh", r.authHandler.RefreshToken)
			auth.GET("/profile", r.authHandler.GetProfile)
		}

		// Category routes (public read, admin write)
		categories := v1.Group("/categories")
		{
			categories.GET("", r.categoryHandler.ListCategories)
			categories.GET("/:id", r.categoryHandler.GetCategory)
			categories.GET("/slug/:slug", r.categoryHandler.GetCategoryBySlug)
			
			// Admin only routes
			categories.POST("", middleware.AuthMiddleware(r.authService), middleware.AdminMiddleware(), r.categoryHandler.CreateCategory)
			categories.PUT("/:id", middleware.AuthMiddleware(r.authService), middleware.AdminMiddleware(), r.categoryHandler.UpdateCategory)
			categories.DELETE("/:id", middleware.AuthMiddleware(r.authService), middleware.AdminMiddleware(), r.categoryHandler.DeleteCategory)
		}

		// Product routes (public read, admin write)
		products := v1.Group("/products")
		{
			products.GET("", r.productHandler.GetProducts)
			products.GET("/:id", r.productHandler.GetProduct)
			products.GET("/:id/stock", r.productHandler.CheckStock)
			
			// Admin only routes
			products.POST("", middleware.AuthMiddleware(r.authService), middleware.AdminMiddleware(), r.productHandler.CreateProduct)
			products.PUT("/:id", middleware.AuthMiddleware(r.authService), middleware.AdminMiddleware(), r.productHandler.UpdateProduct)
			products.DELETE("/:id", middleware.AuthMiddleware(r.authService), middleware.AdminMiddleware(), r.productHandler.DeleteProduct)
			products.PUT("/:id/stock", middleware.AuthMiddleware(r.authService), middleware.AdminMiddleware(), r.productHandler.UpdateStock)
		}

		// Cart routes (authenticated users only)
		cart := v1.Group("/cart")
		cart.Use(middleware.AuthMiddleware(r.authService))
		{
			cart.GET("", r.cartHandler.GetCart)
			cart.POST("/items", r.cartHandler.AddToCart)
			cart.PUT("/items/:id", r.cartHandler.UpdateCartItem)
			cart.DELETE("/items/:id", r.cartHandler.RemoveFromCart)
			cart.DELETE("", r.cartHandler.ClearCart)
		}

		// Order routes (authenticated users only)
		orders := v1.Group("/orders")
		orders.Use(middleware.AuthMiddleware(r.authService))
		{
			orders.POST("", r.orderHandler.CreateOrder)
			orders.GET("", r.orderHandler.GetUserOrders)
			orders.GET("/:id", r.orderHandler.GetOrder)
			
			// Admin only routes
			orders.GET("/admin/all", middleware.AdminMiddleware(), r.orderHandler.GetAllOrders)
			orders.PUT("/:id/status", middleware.AdminMiddleware(), r.orderHandler.UpdateOrderStatus)
		}

		// Payment routes (authenticated users only)
		payments := v1.Group("/payments")
		payments.Use(middleware.AuthMiddleware(r.authService))
		{
			payments.POST("", r.paymentHandler.CreatePayment)
			payments.POST("/:id/process", r.paymentHandler.ProcessPayment)
			payments.GET("/:id", r.paymentHandler.GetPayment)
			payments.GET("/order/:order_id", r.paymentHandler.GetPaymentByOrder)
			
			// Admin only routes
			payments.POST("/:id/refund", middleware.AdminMiddleware(), r.paymentHandler.RefundPayment)
		}
	}

	return router
}