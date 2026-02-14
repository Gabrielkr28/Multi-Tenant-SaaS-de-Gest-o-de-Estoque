# Multi-Tenant SaaS Inventory Management System

A comprehensive multi-tenant inventory management system built with Go, providing REST API endpoints and dashboard interface for product management, stock tracking, movement history, and automated alerts.

## Features

- **Multi-Tenant Architecture**: Complete data isolation between tenants
- **Role-Based Access Control**: Admin, Manager, and Employee roles with distinct permissions
- **Product Management**: CRUD operations with SKU uniqueness validation
- **Stock Movement Tracking**: Entry/exit recording with comprehensive audit trail
- **Low Stock Alerts**: Automated notifications with configurable thresholds
- **REST API**: Comprehensive endpoints with Swagger documentation
- **Caching**: Redis-based caching for performance optimization
- **Containerized Deployment**: Docker and Docker Compose support

## Technology Stack

- **Backend**: Go 1.21+ with Gin framework
- **Database**: PostgreSQL with GORM ORM
- **Cache**: Redis for session management and performance
- **Authentication**: JWT tokens with role-based authorization
- **Containerization**: Docker and Docker Compose
- **Logging**: Structured logging with Logrus

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- Make (optional, for convenience commands)

### Development Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd inventory-management-system
   ```

2. **Start development dependencies**
   ```bash
   make dev-up
   # or
   docker-compose -f docker-compose.dev.yml up -d
   ```

3. **Install Go dependencies**
   ```bash
   go mod download
   ```

4. **Run the application**
   ```bash
   make dev-run
   # or
   go run ./cmd/server
   ```

The application will be available at `http://localhost:8080`

### Production Deployment

1. **Build and start all services**
   ```bash
   make docker-up
   # or
   docker-compose up -d
   ```

## Configuration

The application uses environment variables for configuration. Copy `.env.example` to `.env` and adjust values as needed:

```bash
cp .env.example .env
```

### Key Configuration Options

- `SERVER_PORT`: HTTP server port (default: 8080)
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`: PostgreSQL connection
- `REDIS_HOST`, `REDIS_PORT`: Redis connection
- `JWT_SECRET`: JWT signing secret (must be changed in production)
- `LOG_LEVEL`: Logging level (debug, info, warn, error)

## API Endpoints

### Health Checks
- `GET /health` - Basic health check
- `GET /ready` - Readiness check (includes database and Redis connectivity)

### Authentication (Coming Soon)
- `POST /auth/login` - User login
- `POST /auth/logout` - User logout
- `POST /auth/refresh` - Token refresh

### Products (Coming Soon)
- `GET /api/products` - List products
- `POST /api/products` - Create product
- `GET /api/products/{id}` - Get product details
- `PUT /api/products/{id}` - Update product
- `DELETE /api/products/{id}` - Delete product

### Stock Management (Coming Soon)
- `POST /api/stock/entry` - Record stock entry
- `POST /api/stock/exit` - Record stock exit
- `GET /api/stock/history` - Get movement history

### Alerts (Coming Soon)
- `GET /api/alerts` - Get active alerts
- `PUT /api/alerts/{id}/resolve` - Resolve alert

## Development Commands

```bash
# Build the application
make build

# Run tests
make test

# Start development dependencies
make dev-up

# Stop development dependencies
make dev-down

# Format code
make fmt

# Clean build artifacts
make clean
```

## Project Structure

```
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── server/          # HTTP server setup
│   ├── logger/          # Structured logging
│   ├── database/        # Database connection and health checks
│   └── cache/           # Redis cache management
├── scripts/             # Database initialization scripts
├── docker-compose.yml   # Production Docker Compose
├── docker-compose.dev.yml # Development Docker Compose
├── Dockerfile           # Application container
└── Makefile            # Development commands
```

## Architecture

The system follows Domain-Driven Design (DDD) principles with clear separation of concerns:

- **Multi-tenant data isolation** through tenant_id in all database tables
- **Middleware-based authentication** and authorization
- **Service layer** for business logic
- **Repository pattern** for data access
- **Caching layer** for performance optimization

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.