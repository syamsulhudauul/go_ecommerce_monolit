# Integration Tests

This directory contains comprehensive integration tests for the e-commerce monolith application. These tests cover the complete end-to-end functionality of the application, including user authentication, product management, cart operations, order processing, and payment handling.

## Overview

The integration tests are designed to:
- Test the complete application flow from user registration to order completion
- Verify API endpoints work correctly with real database interactions
- Ensure proper authentication and authorization
- Test error handling and edge cases
- Validate data consistency across different operations
- Support repeatable test runs with proper cleanup

## Test Structure

### Test Files

- **`setup_test.go`** - Test suite setup, database configuration, and helper functions
- **`auth_test.go`** - Authentication and authorization tests
- **`product_test.go`** - Product management and catalog tests
- **`cart_test.go`** - Shopping cart operations tests
- **`order_test.go`** - Order creation and management tests
- **`full_chain_test.go`** - Complete end-to-end workflow tests

### Test Suite Architecture

The tests use the `testify/suite` package to provide:
- Consistent test environment setup and teardown
- Shared test data and utilities
- Database transaction isolation
- Proper cleanup between tests

## Prerequisites

Before running the integration tests, ensure you have:

1. **Go 1.23+** installed
2. **Docker** and **Docker Compose** for test database
3. **PostgreSQL** and **Redis** (via Docker)
4. All project dependencies installed (`go mod download`)

## Running Tests

### Quick Start

Use the provided test runner script for the easiest experience:

```bash
# Run all integration tests with automatic setup and cleanup
./scripts/run_integration_tests.sh

# Show help and available options
./scripts/run_integration_tests.sh --help
```

### Manual Test Execution

If you prefer to run tests manually:

1. **Setup Test Environment:**
   ```bash
   # Start test database and Redis
   docker-compose -f docker-compose.test.yml up -d
   
   # Wait for services to be ready
   docker-compose -f docker-compose.test.yml exec postgres-test pg_isready -U test_user -d ecommerce_test
   ```

2. **Run Tests:**
   ```bash
   # Set environment variables
   export ENV_FILE=.env.test
   export GO_ENV=test
   
   # Run all integration tests
   go test -v -race ./tests/integration/...
   
   # Run specific test file
   go test -v -race ./tests/integration/ -run TestAuth
   
   # Run with coverage
   go test -v -race -coverprofile=coverage.out ./tests/integration/...
   go tool cover -html=coverage.out -o coverage.html
   ```

3. **Cleanup:**
   ```bash
   # Stop and remove test containers
   docker-compose -f docker-compose.test.yml down -v
   ```

## Test Configuration

### Environment Variables

The tests use a separate `.env.test` file with the following configuration:

```env
# Server Configuration
SERVER_PORT=8081
SERVER_HOST=localhost

# Test Database
DB_HOST=localhost
DB_PORT=5433
DB_USER=test_user
DB_PASSWORD=test_password
DB_NAME=ecommerce_test
DB_SSLMODE=disable

# Test Redis
REDIS_HOST=localhost
REDIS_PORT=6380
REDIS_PASSWORD=
REDIS_DB=1

# Session Configuration
SESSION_SECRET=test_session_secret_key_for_integration_tests
SESSION_TIMEOUT=24h
```

### Test Database

The integration tests use a separate PostgreSQL database (`ecommerce_test`) running on port `5433` to avoid conflicts with the development database. The test database is automatically:
- Created and migrated before tests
- Cleaned between test runs
- Destroyed after tests complete

## Test Coverage

### Authentication Tests (`auth_test.go`)
- User registration with validation
- User login with correct/incorrect credentials
- JWT token generation and validation
- Protected endpoint access control
- User profile retrieval

### Product Tests (`product_test.go`)
- Product listing and pagination
- Individual product retrieval
- Product stock checking
- Admin product creation/updates
- Product deletion
- Non-admin access restrictions

### Cart Tests (`cart_test.go`)
- Adding items to cart
- Updating item quantities
- Removing items from cart
- Clearing entire cart
- Cart persistence across sessions
- Invalid product handling

### Order Tests (`order_test.go`)
- Order creation from cart
- Order retrieval and listing
- Order status management
- Empty cart order prevention
- Admin order status updates
- Order history tracking

### Payment Tests (`order_test.go`)
- Payment processing
- Payment status tracking
- Payment method validation
- Order-payment relationship
- Admin payment management

### Full Chain Tests (`full_chain_test.go`)
- **Complete E-commerce Flow:**
  1. User registration
  2. User authentication
  3. Product browsing
  4. Cart management
  5. Order creation
  6. Payment processing
  7. Admin order management
  8. Order status tracking

- **Multi-user Scenarios:**
  - Concurrent user operations
  - User data isolation
  - Order separation between users

## Test Data Management

### Test Data Setup

Each test creates its own test data including:
- Test users (regular user and admin)
- Test categories
- Test products
- Authentication tokens

### Data Isolation

- Each test runs in a database transaction
- Test data is automatically cleaned up after each test
- No test data persists between test runs
- Tests can run in parallel without interference

### Helper Functions

The test suite provides helper functions for:
- Creating test users with different roles
- Setting up product catalogs
- Generating authentication tokens
- Making authenticated HTTP requests
- Asserting database states

## Continuous Integration

The integration tests are designed to run in CI/CD environments:

```yaml
# Example GitHub Actions workflow
- name: Run Integration Tests
  run: |
    ./scripts/run_integration_tests.sh
  env:
    GO_ENV: test
```

## Troubleshooting

### Common Issues

1. **Port Conflicts:**
   - Ensure ports 5433 (PostgreSQL) and 6380 (Redis) are available
   - Stop any existing test containers: `docker-compose -f docker-compose.test.yml down`

2. **Database Connection Issues:**
   - Verify Docker is running
   - Check if test database containers are healthy
   - Ensure `.env.test` file exists with correct configuration

3. **Test Failures:**
   - Check application logs for detailed error messages
   - Verify all dependencies are installed
   - Ensure test database is properly migrated

4. **Permission Issues:**
   - Make sure the test runner script is executable: `chmod +x scripts/run_integration_tests.sh`
   - Verify Docker permissions for your user

### Debug Mode

Run tests with additional debugging:

```bash
# Enable verbose logging
export LOG_LEVEL=debug
go test -v -race ./tests/integration/...

# Run specific test with debugging
go test -v -race ./tests/integration/ -run TestFullEcommerceFlow
```

## Best Practices

### Writing New Tests

1. **Follow the existing pattern:**
   - Use the `IntegrationTestSuite` struct
   - Call `SetupBasicTestData()` for standard test data
   - Use proper assertions with `suite.Assert()` and `suite.Require()`

2. **Test isolation:**
   - Don't rely on data from other tests
   - Clean up any additional test data you create
   - Use unique identifiers for test data

3. **Error handling:**
   - Test both success and failure scenarios
   - Verify proper HTTP status codes
   - Check error messages and response formats

4. **Authentication:**
   - Use the provided helper functions for login
   - Test both authenticated and unauthenticated scenarios
   - Verify proper authorization for admin-only endpoints

### Performance Considerations

- Tests run with database transactions for speed
- Use `suite.SetupBasicTestData()` instead of creating data in each test
- Minimize external API calls
- Use parallel test execution where possible

## Contributing

When adding new integration tests:

1. Follow the existing naming conventions
2. Add comprehensive test coverage for new features
3. Update this documentation if adding new test files
4. Ensure tests pass in isolation and as part of the full suite
5. Add appropriate error case testing

## Support

For issues with integration tests:
1. Check the troubleshooting section above
2. Review test logs for specific error messages
3. Verify your environment matches the prerequisites
4. Ensure all dependencies are up to date