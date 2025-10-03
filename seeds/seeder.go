package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"

	"github.com/joho/godotenv"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/config"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/database"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"gorm.io/gorm"
)

type ProductSeed struct {
	Categories []models.Category `json:"categories"`
	Products   []models.Product  `json:"products"`
}

type UserSeed struct {
	Users []models.User `json:"users"`
}

type SessionSeed struct {
	Sessions []models.Session `json:"sessions"`
}

type CartSeed struct {
	Carts     []models.Cart     `json:"carts"`
	CartItems []models.CartItem `json:"cart_items"`
}

type OrderSeed struct {
	Orders     []models.Order     `json:"orders"`
	OrderItems []models.OrderItem `json:"order_items"`
}

type PaymentSeed struct {
	Payments []models.Payment `json:"payments"`
}

func main() {
	// Load .env file from parent directory
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}
	
	// Load configuration
	cfg := config.Load()

	// Initialize database connection
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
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

	fmt.Println("Starting database seeding...")

	// Seed in order of dependencies
	if err := seedCategories(db); err != nil {
		log.Fatal("Failed to seed categories:", err)
	}

	if err := seedProducts(db); err != nil {
		log.Fatal("Failed to seed products:", err)
	}

	if err := seedUsers(db); err != nil {
		log.Fatal("Failed to seed users:", err)
	}

	if err := seedSessions(db); err != nil {
		log.Fatal("Failed to seed sessions:", err)
	}

	if err := seedCarts(db); err != nil {
		log.Fatal("Failed to seed carts:", err)
	}

	if err := seedOrders(db); err != nil {
		log.Fatal("Failed to seed orders:", err)
	}

	if err := seedPayments(db); err != nil {
		log.Fatal("Failed to seed payments:", err)
	}

	fmt.Println("Database seeding completed successfully!")
}

func seedCategories(db *gorm.DB) error {
	fmt.Println("Seeding categories...")

	// Read product_seed.json for categories
	data, err := ioutil.ReadFile("../product_seed.json")
	if err != nil {
		return fmt.Errorf("failed to read product_seed.json: %v", err)
	}

	var productSeed ProductSeed
	if err := json.Unmarshal(data, &productSeed); err != nil {
		return fmt.Errorf("failed to unmarshal product_seed.json: %v", err)
	}

	// Clear existing categories
	if err := db.Exec("DELETE FROM categories").Error; err != nil {
		return fmt.Errorf("failed to clear categories: %v", err)
	}

	// Insert categories
	for _, category := range productSeed.Categories {
		if err := db.Create(&category).Error; err != nil {
			return fmt.Errorf("failed to create category %s: %v", category.Name, err)
		}
	}

	fmt.Printf("Successfully seeded %d categories\n", len(productSeed.Categories))
	return nil
}

func seedProducts(db *gorm.DB) error {
	fmt.Println("Seeding products...")

	// Read product_seed.json for products
	data, err := ioutil.ReadFile("../product_seed.json")
	if err != nil {
		return fmt.Errorf("failed to read product_seed.json: %v", err)
	}

	var productSeed ProductSeed
	if err := json.Unmarshal(data, &productSeed); err != nil {
		return fmt.Errorf("failed to unmarshal product_seed.json: %v", err)
	}

	// Clear existing products
	if err := db.Exec("DELETE FROM products").Error; err != nil {
		return fmt.Errorf("failed to clear products: %v", err)
	}

	// Insert products
	for _, product := range productSeed.Products {
		if err := db.Create(&product).Error; err != nil {
			return fmt.Errorf("failed to create product %s: %v", product.Name, err)
		}
	}

	fmt.Printf("Successfully seeded %d products\n", len(productSeed.Products))
	return nil
}

func seedUsers(db *gorm.DB) error {
	fmt.Println("Seeding users...")

	data, err := ioutil.ReadFile("data/users.json")
	if err != nil {
		return fmt.Errorf("failed to read users.json: %v", err)
	}

	var userSeed UserSeed
	if err := json.Unmarshal(data, &userSeed); err != nil {
		return fmt.Errorf("failed to unmarshal users.json: %v", err)
	}

	// Clear existing users (this will cascade to sessions, carts, orders)
	if err := db.Exec("DELETE FROM users").Error; err != nil {
		return fmt.Errorf("failed to clear users: %v", err)
	}

	// Insert users
	for _, user := range userSeed.Users {
		if err := db.Create(&user).Error; err != nil {
			return fmt.Errorf("failed to create user %s: %v", user.Email, err)
		}
	}

	fmt.Printf("Successfully seeded %d users\n", len(userSeed.Users))
	return nil
}

func seedSessions(db *gorm.DB) error {
	fmt.Println("Seeding sessions...")

	data, err := ioutil.ReadFile("data/sessions.json")
	if err != nil {
		return fmt.Errorf("failed to read sessions.json: %v", err)
	}

	var sessionSeed SessionSeed
	if err := json.Unmarshal(data, &sessionSeed); err != nil {
		return fmt.Errorf("failed to unmarshal sessions.json: %v", err)
	}

	// Clear existing sessions
	if err := db.Exec("DELETE FROM sessions").Error; err != nil {
		return fmt.Errorf("failed to clear sessions: %v", err)
	}

	// Insert sessions
	for _, session := range sessionSeed.Sessions {
		if err := db.Create(&session).Error; err != nil {
			return fmt.Errorf("failed to create session %s: %v", session.Token, err)
		}
	}

	fmt.Printf("Successfully seeded %d sessions\n", len(sessionSeed.Sessions))
	return nil
}

func seedCarts(db *gorm.DB) error {
	fmt.Println("Seeding carts...")

	data, err := ioutil.ReadFile("data/carts.json")
	if err != nil {
		return fmt.Errorf("failed to read carts.json: %v", err)
	}

	var cartSeed CartSeed
	if err := json.Unmarshal(data, &cartSeed); err != nil {
		return fmt.Errorf("failed to unmarshal carts.json: %v", err)
	}

	// Clear existing carts
	if err := db.Exec("DELETE FROM cart_items").Error; err != nil {
		return fmt.Errorf("failed to clear cart items: %v", err)
	}
	if err := db.Exec("DELETE FROM carts").Error; err != nil {
		return fmt.Errorf("failed to clear carts: %v", err)
	}

	// Insert carts
	for _, cart := range cartSeed.Carts {
		if err := db.Create(&cart).Error; err != nil {
			return fmt.Errorf("failed to create cart %s: %v", cart.ID, err)
		}
	}

	// Insert cart items
	for _, cartItem := range cartSeed.CartItems {
		if err := db.Create(&cartItem).Error; err != nil {
			return fmt.Errorf("failed to create cart item %s: %v", cartItem.ID, err)
		}
	}

	fmt.Printf("Successfully seeded %d carts and %d cart items\n", len(cartSeed.Carts), len(cartSeed.CartItems))
	return nil
}

func seedOrders(db *gorm.DB) error {
	fmt.Println("Seeding orders...")

	data, err := ioutil.ReadFile("data/orders.json")
	if err != nil {
		return fmt.Errorf("failed to read orders.json: %v", err)
	}

	var orderSeed OrderSeed
	if err := json.Unmarshal(data, &orderSeed); err != nil {
		return fmt.Errorf("failed to unmarshal orders.json: %v", err)
	}

	// Clear existing order items and orders
	if err := db.Exec("DELETE FROM order_items").Error; err != nil {
		return fmt.Errorf("failed to clear order items: %v", err)
	}
	if err := db.Exec("DELETE FROM orders").Error; err != nil {
		return fmt.Errorf("failed to clear orders: %v", err)
	}

	// Insert orders
	for _, order := range orderSeed.Orders {
		if err := db.Create(&order).Error; err != nil {
			return fmt.Errorf("failed to create order %s: %v", order.OrderNumber, err)
		}
	}

	// Insert order items
	for _, orderItem := range orderSeed.OrderItems {
		if err := db.Create(&orderItem).Error; err != nil {
			return fmt.Errorf("failed to create order item: %v", err)
		}
	}

	fmt.Printf("Successfully seeded %d orders and %d order items\n", len(orderSeed.Orders), len(orderSeed.OrderItems))
	return nil
}

func seedPayments(db *gorm.DB) error {
	fmt.Println("Seeding payments...")

	data, err := ioutil.ReadFile("data/payments.json")
	if err != nil {
		return fmt.Errorf("failed to read payments.json: %v", err)
	}

	var paymentSeed PaymentSeed
	if err := json.Unmarshal(data, &paymentSeed); err != nil {
		return fmt.Errorf("failed to unmarshal payments.json: %v", err)
	}

	// Clear existing payments
	if err := db.Exec("DELETE FROM payments").Error; err != nil {
		return fmt.Errorf("failed to clear payments: %v", err)
	}

	// Insert payments
	for _, payment := range paymentSeed.Payments {
		if err := db.Create(&payment).Error; err != nil {
			return fmt.Errorf("failed to create payment %s: %v", payment.ID, err)
		}
	}

	fmt.Printf("Successfully seeded %d payments\n", len(paymentSeed.Payments))
	return nil
}