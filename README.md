# E-commerce Monolith API

A comprehensive e-commerce backend API built with Go, Gin, PostgreSQL, and Redis. This monolithic application provides all the essential features for an e-commerce platform including user authentication, product management, shopping cart, orders, and payments.

## Features

- **User Authentication**: JWT-based authentication with session management
- **Product Management**: CRUD operations for products and categories
- **Shopping Cart**: Add, update, and remove items from cart
- **Order Management**: Create and track orders
- **Payment Processing**: Handle payment transactions
- **Admin Panel**: Administrative functions for managing the platform
- **Middleware**: CORS, logging, rate limiting, and authentication middleware
- **Database Migrations**: Automated database schema management
- **Containerization**: Docker and Docker Compose support

## Tech Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: PostgreSQL
- **Cache**: Redis
- **ORM**: GORM
- **Authentication**: JWT
- **Containerization**: Docker & Docker Compose
- **Reverse Proxy**: Nginx

## Project Structure

```
├── cmd/api/                 # Application entry point
├── internal/
│   ├── config/             # Configuration management
│   ├── database/           # Database connections
│   ├── handlers/           # HTTP handlers
│   ├── middleware/         # Custom middleware
│   ├── models/             # Data models
│   ├── repositories/       # Data access layer
│   ├── router/             # Route definitions
│   └── services/           # Business logic
├── migrations/             # Database migrations
├── seeds/                  # Database seed data
├── docker-compose.yml      # Docker Compose configuration
├── Dockerfile             # Docker image definition
└── nginx.conf             # Nginx configuration
```

## Quick Start

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12+
- Redis 6+
- Docker & Docker Compose (optional)

### Local Development

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd ecommerce_monolit
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. **Start PostgreSQL and Redis**
   ```bash
   # Using Docker
   docker run -d --name postgres -e POSTGRES_DB=ecommerce -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:15-alpine
   docker run -d --name redis -p 6379:6379 redis:7-alpine
   ```

5. **Run database migrations**
   ```bash
   # Install migrate tool
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   
   # Run migrations
   migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" up
   ```

6. **Build and run the application**
   ```bash
   go build -o main ./cmd/api
   ./main
   ```

The API will be available at `http://localhost:8080`

### Docker Development

1. **Start all services**
   ```bash
   docker-compose up -d
   ```

2. **View logs**
   ```bash
   docker-compose logs -f app
   ```

3. **Stop services**
   ```bash
   docker-compose down
   ```

## API Endpoints

### Health Check
- `GET /health` - Health check endpoint

### Authentication
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/logout` - User logout
- `GET /api/v1/auth/me` - Get current user profile

### Categories
- `GET /api/v1/categories` - List all categories
- `POST /api/v1/categories` - Create category (Admin only)
- `GET /api/v1/categories/:id` - Get category by ID
- `PUT /api/v1/categories/:id` - Update category (Admin only)
- `DELETE /api/v1/categories/:id` - Delete category (Admin only)

### Products
- `GET /api/v1/products` - List all products
- `POST /api/v1/products` - Create product (Admin only)
- `GET /api/v1/products/:id` - Get product by ID
- `PUT /api/v1/products/:id` - Update product (Admin only)
- `DELETE /api/v1/products/:id` - Delete product (Admin only)

### Cart
- `GET /api/v1/cart` - Get user's cart
- `POST /api/v1/cart/items` - Add item to cart
- `PUT /api/v1/cart/items/:id` - Update cart item
- `DELETE /api/v1/cart/items/:id` - Remove item from cart
- `DELETE /api/v1/cart` - Clear cart

### Orders
- `GET /api/v1/orders` - List user's orders
- `POST /api/v1/orders` - Create order
- `GET /api/v1/orders/:id` - Get order by ID
- `PUT /api/v1/orders/:id` - Update order status (Admin only)
- `GET /api/v1/admin/orders` - List all orders (Admin only)

### Payments
- `POST /api/v1/payments` - Process payment
- `GET /api/v1/payments/:id` - Get payment by ID
- `GET /api/v1/admin/payments` - List all payments (Admin only)

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | PostgreSQL username | `postgres` |
| `DB_PASSWORD` | PostgreSQL password | `postgres` |
| `DB_NAME` | PostgreSQL database name | `ecommerce` |
| `DB_SSLMODE` | PostgreSQL SSL mode | `disable` |
| `REDIS_HOST` | Redis host | `localhost` |
| `REDIS_PORT` | Redis port | `6379` |
| `REDIS_PASSWORD` | Redis password | `` |
| `REDIS_DB` | Redis database number | `0` |
| `APP_ENV` | Application environment | `development` |
| `APP_PORT` | Application port | `8080` |
| `APP_SECRET` | Application secret key | Required |
| `JWT_SECRET` | JWT secret key | Required |
| `JWT_EXPIRY` | JWT token expiry | `24h` |
| `SESSION_SECRET` | Session secret key | Required |
| `SESSION_EXPIRY` | Session expiry | `24h` |

## Database Migrations

The application uses database migrations to manage schema changes:

```bash
# Create a new migration
migrate create -ext sql -dir migrations -seq migration_name

# Run migrations
migrate -path migrations -database "postgres://user:password@host:port/dbname?sslmode=disable" up

# Rollback migrations
migrate -path migrations -database "postgres://user:password@host:port/dbname?sslmode=disable" down
```

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific package
go test ./internal/services/...
```

## Production Deployment

### Using Docker Compose

1. **Update environment variables**
   ```bash
   # Update docker-compose.yml with production values
   # Set strong passwords and secrets
   ```

2. **Enable Nginx (optional)**
   ```bash
   docker-compose --profile production up -d
   ```

3. **Set up SSL certificates**
   ```bash
   # Place SSL certificates in ./ssl/ directory
   # Update nginx.conf to enable HTTPS
   ```

### Manual Deployment

1. **Build the application**
   ```bash
   CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api
   ```

2. **Set up production database**
   ```bash
   # Set up PostgreSQL and Redis instances
   # Run database migrations
   ```

3. **Configure reverse proxy**
   ```bash
   # Set up Nginx or similar reverse proxy
   # Configure SSL termination
   ```

## Security Considerations

- Change all default passwords and secrets in production
- Use HTTPS in production
- Implement proper rate limiting
- Validate all user inputs
- Use environment variables for sensitive configuration
- Regularly update dependencies
- Monitor application logs

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For support and questions, please open an issue in the GitHub repository.