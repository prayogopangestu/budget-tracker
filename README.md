# Budget Tracker Backend

A full-featured budget tracker backend API built with Golang, Fiber, PostgreSQL, and Kafka following Clean Architecture principles.

## Tech Stack

- **Language**: Golang 1.21+
- **Web Framework**: Fiber v2
- **Database**: PostgreSQL 15+
- **Message Broker**: Apache Kafka
- **Authentication**: JWT + RBAC
- **Architecture Pattern**: Clean Architecture
- **Containerization**: Docker & Docker Compose

## Features

- User management with JWT authentication and RBAC
- Income and expense tracking
- Category management
- Budget tracking with progress monitoring
- Recurring transactions with automatic scheduling
- Reports and analytics (monthly, yearly, trends)
- Event sourcing for immutable audit logs
- RESTful API design

## Project Structure

```
backend-budget-tracker/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── domain/                     # Domain layer
│   │   ├── entity/                 # Business entities
│   │   ├── valueobject/            # Value objects
│   │   ├── repository/             # Repository interfaces
│   │   ├── service/                # Domain services
│   │   └── error/                 # Domain errors
│   ├── application/                # Application layer
│   │   ├── usecase/               # Use cases
│   │   ├── dto/                   # Data transfer objects
│   │   └── port/                  # Input ports
│   ├── infrastructure/             # Infrastructure layer
│   │   ├── persistence/           # Database implementations
│   │   ├── messaging/             # Kafka producer/consumer
│   │   ├── auth/                  # JWT and password hashing
│   │   ├── config/                # Configuration
│   │   └── logger/                # Logging
│   └── presentation/              # Presentation layer
│       ├── handler/                # HTTP handlers
│       ├── middleware/             # Fiber middleware
│       ├── route/                  # Route definitions
│       └── validator/             # Request validation
├── configs/                        # Configuration files
├── deployments/                   # Docker configurations
│   ├── Dockerfile
│   └── docker-compose.yml
├── migrations/                     # Database migrations
├── docs/                          # API documentation
└── scripts/                       # Utility scripts
```

## Getting Started

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)

### Quick Start with Docker

1. Clone the repository:

```bash
git clone <repository-url>
cd backend-budget-tracker
```

2. Copy environment file:

```bash
cp .env.example .env
```

3. Start all services:

```bash
docker-compose up -d
```

4. Check service status:

```bash
docker-compose ps
```

5. View logs:

```bash
docker-compose logs -f api
```

The API will be available at `http://localhost:3000`

### Local Development

1. Install dependencies:

```bash
go mod download
```

2. Set up PostgreSQL and Kafka using Docker Compose:

```bash
docker-compose up -d postgres kafka zookeeper
```

3. Run migrations:

```bash
psql -h localhost -U budgettracker -d budgettracker -f migrations/001_init_schema.sql
```

4. Run the application:

```bash
go run cmd/api/main.go
```

## API Endpoints

### Health Check

```
GET /health
```

### Authentication

```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout
```

### Users

```
GET    /api/v1/users/me
PUT    /api/v1/users/me
DELETE /api/v1/users/me
GET    /api/v1/users/:id (admin only)
```

### Categories

```
GET    /api/v1/categories
POST   /api/v1/categories
GET    /api/v1/categories/:id
PUT    /api/v1/categories/:id
DELETE /api/v1/categories/:id
```

### Transactions

```
GET    /api/v1/transactions
POST   /api/v1/transactions
GET    /api/v1/transactions/:id
PUT    /api/v1/transactions/:id
DELETE /api/v1/transactions/:id
GET    /api/v1/transactions/summary
```

### Budgets

```
GET    /api/v1/budgets
POST   /api/v1/budgets
GET    /api/v1/budgets/:id
PUT    /api/v1/budgets/:id
DELETE /api/v1/budgets/:id
GET    /api/v1/budgets/progress
```

### Recurring Transactions

```
GET    /api/v1/recurring
POST   /api/v1/recurring
GET    /api/v1/recurring/:id
PUT    /api/v1/recurring/:id
DELETE /api/v1/recurring/:id
POST   /api/v1/recurring/:id/skip
```

### Reports

```
GET    /api/v1/reports/monthly
GET    /api/v1/reports/yearly
GET    /api/v1/reports/category-breakdown
GET    /api/v1/reports/trends
```

## Environment Variables

| Variable             | Description                          | Default          |
| -------------------- | ------------------------------------ | ---------------- |
| `SERVER_PORT`        | Server port                          | 3000             |
| `SERVER_ENV`         | Environment (development/production) | development      |
| `DB_HOST`            | Database host                        | postgres         |
| `DB_PORT`            | Database port                        | 5432             |
| `DB_USER`            | Database user                        | budgettracker    |
| `DB_PASSWORD`        | Database password                    | budgettracker123 |
| `DB_NAME`            | Database name                        | budgettracker    |
| `KAFKA_BROKERS`      | Kafka brokers                        | kafka:9092       |
| `JWT_SECRET`         | JWT secret key                       | -                |
| `JWT_ACCESS_EXPIRY`  | Access token expiry                  | 15m              |
| `JWT_REFRESH_EXPIRY` | Refresh token expiry                 | 168h             |
| `LOG_LEVEL`          | Log level                            | debug            |

## Kafka Topics

- `transaction.created` - New transaction events
- `transaction.updated` - Transaction modification events
- `transaction.deleted` - Transaction deletion events
- `budget.exceeded` - Budget limit exceeded events
- `recurring.due` - Recurring transaction due events

## Architecture

This project follows Clean Architecture principles with clear separation of concerns:

- **Domain Layer**: Contains business logic, entities, and repository interfaces
- **Application Layer**: Contains use cases and application-specific business rules
- **Infrastructure Layer**: Contains external concerns (database, messaging, auth)
- **Presentation Layer**: Contains HTTP handlers, middleware, and routes

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o bin/api cmd/api/main.go
```

### Linting

```bash
golangci-lint run
```

## Security Considerations

- Passwords are hashed using bcrypt
- JWT tokens for authentication with configurable expiry
- RBAC for authorization (user, admin roles)
- SQL injection prevention with parameterized queries
- Input validation on all endpoints
- CORS configuration for cross-origin requests

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Write tests
5. Submit a pull request

## License

MIT License

## Support

For issues and questions, please open an issue on GitHub.
