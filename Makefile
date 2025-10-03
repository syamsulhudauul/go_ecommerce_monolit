.PHONY: build run seed migrate-up migrate-down clean test

# Build the application
build:
	go build -o bin/api cmd/api/main.go

# Run the application
run:
	go run cmd/api/main.go

# Seed the database with test data
seed:
	cd seeds && go run seeder.go

# Run database migrations up
migrate-up:
	migrate -path migrations -database "postgres://ecommerce:ecommerce123@localhost:5432/ecommerce?sslmode=disable" up

# Run database migrations down
migrate-down:
	migrate -path migrations -database "postgres://ecommerce:ecommerce123@localhost:5432/ecommerce?sslmode=disable" down

# Clean build artifacts
clean:
	rm -rf bin/

# Run tests
test:
	go test ./...

# Install dependencies
deps:
	go mod download
	go mod tidy

# Run the application with live reload (requires air)
dev:
	air

# Setup development environment
setup: deps migrate-up seed
	@echo "Development environment setup complete!"

# Reset database (down and up migrations, then seed)
reset: migrate-down migrate-up seed
	@echo "Database reset complete!"