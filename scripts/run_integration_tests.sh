#!/bin/bash

# Integration Test Runner Script for E-commerce Monolith
# This script sets up the test environment and runs integration tests

set -e  # Exit on any error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to check prerequisites
check_prerequisites() {
    print_status "Checking prerequisites..."
    
    if ! command_exists go; then
        print_error "Go is not installed or not in PATH"
        exit 1
    fi
    
    if ! command_exists docker; then
        print_error "Docker is not installed or not in PATH"
        exit 1
    fi
    
    if ! command_exists docker-compose; then
        print_error "Docker Compose is not installed or not in PATH"
        exit 1
    fi
    
    print_success "All prerequisites are met"
}

# Function to setup test environment
setup_test_environment() {
    print_status "Setting up test environment..."
    
    # Create test environment file if it doesn't exist
    if [ ! -f ".env.test" ]; then
        print_status "Creating .env.test file..."
        cat > .env.test << EOF
# Test Environment Configuration
SERVER_PORT=8081
SERVER_HOST=localhost

# Test Database Configuration
DB_HOST=localhost
DB_PORT=5433
DB_USER=test_user
DB_PASSWORD=test_password
DB_NAME=ecommerce_test
DB_SSLMODE=disable

# Test Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6380
REDIS_PASSWORD=
REDIS_DB=1

# Session Configuration
SESSION_SECRET=test_session_secret_key_for_integration_tests
SESSION_TIMEOUT=24h

# API Configuration
API_TIMEOUT=30s
API_MAX_REQUEST_SIZE=10MB
EOF
        print_success "Created .env.test file"
    fi
    
    # Start test database and Redis using Docker Compose
    print_status "Starting test database and Redis..."
    
    # Create docker-compose.test.yml if it doesn't exist
    if [ ! -f "docker-compose.test.yml" ]; then
        print_status "Creating docker-compose.test.yml..."
        cat > docker-compose.test.yml << EOF
version: '3.8'

services:
  postgres-test:
    image: postgres:15-alpine
    container_name: ecommerce_postgres_test
    environment:
      POSTGRES_USER: test_user
      POSTGRES_PASSWORD: test_password
      POSTGRES_DB: ecommerce_test
    ports:
      - "5433:5432"
    volumes:
      - postgres_test_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U test_user -d ecommerce_test"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis-test:
    image: redis:7-alpine
    container_name: ecommerce_redis_test
    ports:
      - "6380:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 5

volumes:
  postgres_test_data:
EOF
        print_success "Created docker-compose.test.yml"
    fi
    
    # Start services
    docker-compose -f docker-compose.test.yml up -d
    
    # Wait for services to be healthy
    print_status "Waiting for services to be ready..."
    
    # Wait for PostgreSQL
    for i in {1..30}; do
        if docker-compose -f docker-compose.test.yml exec -T postgres-test pg_isready -U test_user -d ecommerce_test >/dev/null 2>&1; then
            break
        fi
        if [ $i -eq 30 ]; then
            print_error "PostgreSQL failed to start within 30 seconds"
            exit 1
        fi
        sleep 1
    done
    
    # Wait for Redis
    for i in {1..30}; do
        if docker-compose -f docker-compose.test.yml exec -T redis-test redis-cli ping >/dev/null 2>&1; then
            break
        fi
        if [ $i -eq 30 ]; then
            print_error "Redis failed to start within 30 seconds"
            exit 1
        fi
        sleep 1
    done
    
    print_success "Test environment is ready"
}

# Function to run integration tests
run_tests() {
    print_status "Running integration tests..."
    
    # Set test environment
    export ENV_FILE=.env.test
    export GO_ENV=test
    
    # Run tests with verbose output and coverage
    if go test -v -race -coverprofile=coverage.out -covermode=atomic ./tests/integration/...; then
        print_success "All integration tests passed!"
        
        # Generate coverage report
        if command_exists go; then
            print_status "Generating coverage report..."
            go tool cover -html=coverage.out -o coverage.html
            print_success "Coverage report generated: coverage.html"
            
            # Show coverage summary
            go tool cover -func=coverage.out | tail -1
        fi
    else
        print_error "Some integration tests failed!"
        return 1
    fi
}

# Function to cleanup test environment
cleanup() {
    print_status "Cleaning up test environment..."
    
    # Stop and remove test containers
    docker-compose -f docker-compose.test.yml down -v
    
    # Remove coverage files if they exist
    [ -f coverage.out ] && rm coverage.out
    [ -f coverage.html ] && rm coverage.html
    
    print_success "Cleanup completed"
}

# Function to show usage
show_usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -h, --help     Show this help message"
    echo "  -c, --cleanup  Only cleanup test environment"
    echo "  -s, --setup    Only setup test environment"
    echo "  -t, --test     Only run tests (assumes environment is already set up)"
    echo "  --no-cleanup   Don't cleanup after tests"
    echo ""
    echo "Examples:"
    echo "  $0                    # Run full test suite with setup and cleanup"
    echo "  $0 --setup            # Only setup test environment"
    echo "  $0 --test             # Only run tests"
    echo "  $0 --cleanup          # Only cleanup test environment"
    echo "  $0 --no-cleanup       # Run tests but don't cleanup afterwards"
}

# Main execution
main() {
    local setup_only=false
    local test_only=false
    local cleanup_only=false
    local no_cleanup=false
    
    # Parse command line arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_usage
                exit 0
                ;;
            -c|--cleanup)
                cleanup_only=true
                shift
                ;;
            -s|--setup)
                setup_only=true
                shift
                ;;
            -t|--test)
                test_only=true
                shift
                ;;
            --no-cleanup)
                no_cleanup=true
                shift
                ;;
            *)
                print_error "Unknown option: $1"
                show_usage
                exit 1
                ;;
        esac
    done
    
    # Handle cleanup only
    if [ "$cleanup_only" = true ]; then
        cleanup
        exit 0
    fi
    
    # Check prerequisites
    check_prerequisites
    
    # Handle setup only
    if [ "$setup_only" = true ]; then
        setup_test_environment
        exit 0
    fi
    
    # Handle test only
    if [ "$test_only" = true ]; then
        run_tests
        exit $?
    fi
    
    # Full test run
    print_status "Starting full integration test run..."
    
    # Setup trap for cleanup on exit
    if [ "$no_cleanup" != true ]; then
        trap cleanup EXIT
    fi
    
    # Setup environment
    setup_test_environment
    
    # Run tests
    if run_tests; then
        print_success "Integration test run completed successfully!"
        exit 0
    else
        print_error "Integration test run failed!"
        exit 1
    fi
}

# Run main function with all arguments
main "$@"