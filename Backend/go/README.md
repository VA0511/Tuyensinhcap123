# Admissions Backend - Go

Backend API for the Tuyensinhcap123 admission system built with Go.

## Tech Stack

- **Language**: Go 1.23
- **Framework**: Echo v4
- **Database**: PostgreSQL 16 (via pgx/v5)
- **Authentication**: JWT (golang-jwt/v5)
- **Password Hashing**: bcrypt (golang.org/x/crypto)

## Project Structure

```
backend/go/
├── cmd/
│   └── app/
│       └── main.go           # Application entry point
├── internal/
│   ├── domain/
│   │   ├── entity/           # Domain entities
│   │   └── usecase/          # Business logic
│   │       ├── auth_usecase/ # Authentication use cases
│   │       └── account_usecase/ # Account management use cases
│   ├── infra/
│   │   ├── api/
│   │   │   ├── dto/          # Data transfer objects
│   │   │   ├── handlers/     # HTTP handlers
│   │   │   ├── middleware/   # HTTP middleware
│   │   │   └── routes/       # Route registration
│   │   └── postgresql/       # Database connection
│   └── repository/           # Data access layer
├── tools/
│   └── seeder/               # Database seeding tools
├── uploads/                  # File uploads
├── docs/                     # API documentation
├── Dockerfile                # Docker build file
├── docker-compose.yml        # Local development stack
├── go.mod                    # Go module definition
├── go.sum                    # Go module checksums
├── Makefile                  # Build automation
└── .env.example              # Environment variables template
```

## Getting Started

### Prerequisites

- Go 1.23+
- PostgreSQL 16+
- Docker & Docker Compose (optional)

### Local Development with Docker

```bash
# Start all services
make docker-up

# View logs
make docker-logs

# Stop services
make docker-down
```

### Local Development without Docker

1. Start PostgreSQL database
2. Copy `.env.example` to `.env` and update values
3. Run database migrations (see Database section)
4. Start the server:

```bash
make run
```

The API will be available at `http://localhost:8080`

## API Endpoints

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/login` | User login |
| POST | `/api/v1/auth/refresh` | Refresh access token |
| POST | `/api/v1/auth/logout` | User logout |
| GET | `/api/v1/auth/me` | Get current user info |

### Account Management

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/accounts/profile` | Get user profile |
| PUT | `/api/v1/accounts/profile` | Update user profile |
| POST | `/api/v1/accounts/change-password` | Change password |

### Health Check

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check endpoint |

## Authentication

The API uses JWT tokens for authentication. Include the access token in the Authorization header:

```
Authorization: Bearer <access_token>
```

### Login Request

```json
POST /api/v1/auth/login
{
  "username": "your_username",
  "password": "your_password"
}
```

### Login Response

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "a1b2c3d4e5f6...",
  "expires_in": 86400,
  "account": {
    "id": "uuid",
    "username": "your_username",
    "email": "user@example.com",
    "display_name": "Your Name",
    "phone": "0900000000",
    "status": "active",
    "roles": [
      {
        "role_code": "student",
        "scope": "province",
        "province_code": "HN"
      }
    ]
  }
}
```

## Database Schema

The database schema is managed in the `../../database/postgresql/` directory:

- `central.sql` - Central database schema
- `province-template.sql` - Provincial database template
- `seed-central.sql` - Central database seed data
- `seed-province-hanoi.sql` - Hanoi provincial database seed data

## Roles & Permissions

The system supports the following roles:

| Role | Scope | Description |
|------|-------|-------------|
| system_admin | global | Manages the central platform |
| province_admin | province | Manages one province |
| department_admin | province | Manages a province department |
| district_admin | province | Manages a district |
| school_admin | province | Manages a school |
| teacher | province | Manages assigned class and student workflows |
| parent | province | Manages linked student records |
| student | province | Views and manages own admission records |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| DATABASE_URL | PostgreSQL connection string | `postgres://postgres:postgres@localhost:5432/admissions_main?sslmode=disable` |
| PORT | Server port | `8080` |
| JWT_SECRET | JWT signing secret | Required |
| JWT_EXPIRY | JWT token expiry | `24h` |

## Development

### Running Tests

```bash
make test
```

### Code Quality

```bash
# Format code
make fmt

# Vet code
make vet

# Lint (requires golangci-lint)
make lint
```

### Building

```bash
# Build binary
make build

# Build Docker image
docker build -t admissions-backend .
```

## License

MIT