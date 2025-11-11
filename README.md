# Car Pooling Go

A modern, high-performance car-pooling service built with Go, gRPC, and REST APIs. This microservice enables users to organize and manage shared rides, including trip creation, booking management, vehicle registration, and real-time GTFS (General Transit Feed Specification) feed generation.

## Overview

Car Pooling Go is a comprehensive ride-sharing backend service that provides:

- **Trip Management**: Create, update, search, and manage carpooling trips
- **Booking System**: Handle passenger bookings with multi-tenant support
- **Vehicle Registry**: Manage vehicles and their availability
- **GTFS Integration**: Generate real-time transit feeds compatible with GTFS standards
- **Multi-Protocol Support**: Both gRPC and REST/HTTP APIs via gRPC Gateway
- **Authentication & Authorization**: JWT-based auth with JWKS support and role-based access control using Casbin
- **Notification System**: Integrated notification client for real-time updates
- **Multi-Tenancy**: Full tenant isolation for enterprise deployments

## Architecture

The service follows a clean architecture pattern with:

- **Controllers**: Handle HTTP/gRPC request routing and validation
- **Services**: Business logic layer for trips, bookings, vehicles, and GTFS
- **Repository**: Data access layer using SQLC for type-safe SQL queries
- **DTOs**: Protocol Buffers for API contracts
- **Middleware**: Authentication, logging, and recovery

### Technology Stack

- **Language**: Go 1.24+
- **API**: gRPC with gRPC Gateway for REST
- **Database**: PostgreSQL with TimescaleDB
- **ORM/Query Builder**: SQLC for compile-time SQL validation
- **Authentication**: JWT with JWKS, Casbin for authorization
- **Logging**: Zap logger with structured logging
- **Containerization**: Docker and Docker Compose
- **API Documentation**: Swagger/OpenAPI

## Getting Started

### Prerequisites

- Go 1.24 or higher
- Docker and Docker Compose
- Make
- Protocol Buffers compiler (`protoc`)

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd car-pooling-go
   ```

2. **Start the database**
   ```bash
   docker-compose up -d
   ```
   This will start a TimescaleDB PostgreSQL instance on port 5440.

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Configure the service**
   
   Edit `cmd/res/configuration.yaml` with your configuration settings:
   - Database connection details
   - Authentication settings (JWKS URL, claims)
   - Service ports (HTTP and gRPC)

5. **Run database migrations**
   ```bash
   go run cmd/main.go migrate
   ```

6. **Start the service**
   ```bash
   go run cmd/main.go
   ```

The service will start:
- HTTP/REST API on port 8080 (default)
- gRPC API on port 9090 (default)
- Swagger UI at `http://localhost:8080/swagger/`

### Software Dependencies

- **gRPC Ecosystem**: grpc-gateway for REST/gRPC transcoding
- **Database**: PostgreSQL driver (pgx/v5), SQLC for queries
- **Web Framework**: Echo v4 for HTTP routing
- **Authentication**: JWT libraries, Casbin for RBAC
- **GTFS**: MobilityData GTFS Realtime bindings
- **Configuration**: Viper for config management
- **Logging**: Uber Zap with Lumberjack for log rotation

## API Reference

### REST Endpoints

**Trips**
- `GET /api/v1/trip` - Get user's trips
- `GET /api/v1/trip/{id}` - Get trip details
- `POST /api/v1/trip` - Create a new trip
- `PUT /api/v1/trip` - Update a trip
- `DELETE /api/v1/trip/{id}` - Delete a trip
- `POST /api/v1/trip/search` - Search for available trips

**Vehicles**
- `GET /api/v1/vehicle` - List vehicles
- `POST /api/v1/vehicle` - Register a vehicle
- `PUT /api/v1/vehicle` - Update vehicle details
- `DELETE /api/v1/vehicle/{id}` - Remove a vehicle

**Bookings**
- `GET /api/v1/book` - Get user's bookings
- `GET /api/v1/book/{id}` - Get booking details
- `POST /api/v1/book` - Create a booking
- `PUT /api/v1/book` - Process/update a booking
- `DELETE /api/v1/book/{id}` - Cancel a booking

**GTFS**
- `GET /api/v1/gtfs/{tenant}` - Get GTFS Realtime feed for a tenant

Interactive API documentation is available at `/swagger/` when the service is running.

## Build and Test

### Build

```bash
# Build the binary
go build -o car-pooling-go ./cmd

# Build with Docker
docker build -t car-pooling-go -f docker/Dockerfile .
```

### Generate Code

```bash
# Generate SQLC queries
make sqlc-generate

# Generate Protocol Buffers and gRPC code
make proto
```

### Run Tests

```bash
# Run unit tests
make unit_test

# Run integration tests (requires database)
make integration_test

# Run all tests with coverage
go test ./... -cover
```

## Project Structure

```
car-pooling-go/
├── cmd/                    # Application entry points
│   ├── main.go            # Main application
│   ├── assets/swagger/    # Generated OpenAPI specs
│   └── res/               # Configuration files
├── internal/              # Private application code
│   ├── controller/        # gRPC/HTTP handlers
│   ├── service/           # Business logic
│   ├── repository/        # Data access layer
│   ├── models/            # Domain models
│   ├── dtos/              # Data transfer objects
│   ├── pb/                # Generated protobuf code
│   └── config/            # Configuration management
├── pkg/                   # Public, reusable packages
│   ├── authz/             # Authorization middleware
│   ├── logger/            # Logging utilities
│   ├── configloader/      # Config loading
│   └── notification-client/ # Notification service client
├── proto/                 # Protocol Buffer definitions
├── test/                  # Test suites
│   ├── integration/       # Integration tests
│   └── unit/              # Unit tests
└── docker/                # Docker configuration

```

## Configuration

The service is configured via YAML files in `cmd/res/configuration.yaml`. Key configuration sections:

- **Service**: Host, ports (HTTP/gRPC)
- **Database**: PostgreSQL connection details
- **Authentication**: JWT settings, JWKS URL, claim mappings
- **Logging**: Log levels and output paths