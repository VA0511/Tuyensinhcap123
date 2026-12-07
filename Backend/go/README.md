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
│   │       ├── account_usecase/ # Account management use cases
│   │       └── student_usecase/ # Student admission workflows
│   ├── infra/
│   │   ├── api/
│   │   │   ├── dto/          # Data transfer objects
│   │   │   ├── handlers/     # HTTP handlers
│   │   │   ├── middleware/   # HTTP middleware
│   │   │   └── routes/       # Route registration
│   │   └── postgresql/       # Database connection
│   └── repository/           # Data access layer
├── tools/
│   ├── seeder/               # Database migrations and seeding
│   └── <command>/            # Standalone diagnostics and maintenance utilities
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
| GET | `/api/v1/auth/provinces` | List configured provinces available for sign-in |
| GET | `/api/v1/auth/me` | Get current user info |

### Account Management

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/accounts/profile` | Get user profile |
| PUT | `/api/v1/accounts/profile` | Update user profile |
| POST | `/api/v1/accounts/change-password` | Change password |

### Student (student role required)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/students/profile` | Get the authenticated student's profile |
| GET | `/api/v1/students/admission-options` | List open exams; pass `?exam_id=<uuid>` to load schools/programs with quotas |
| GET | `/api/v1/students/applications` | List the authenticated student's applications |
| POST | `/api/v1/students/applications` | Submit an application for an open exam |
| GET | `/api/v1/students/applications/:id` | Read one of the authenticated student's applications |
| GET | `/api/v1/students/results` | List the authenticated student's published results |
| GET | `/api/v1/students/results/:applicationNo` | Look up one of the authenticated student's published results |

Student routes derive the student record from the authenticated account ID; request bodies and URL parameters cannot select another student. Provincial records are routed to the database selected at login; the signed token binds each request to that province, and province-scoped roles must match it. The student API currently does not expose application document uploads/downloads. Province and education level are not fields on student applications in the current schema; the UI instead uses persisted school, district, class, program, academic-year, exam, review, and published-result data.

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
  "password": "your_password",
  "province_code": "HN"
}
```

The login screen loads province choices from `GET /api/v1/auth/provinces`. Province codes must be configured on the backend, registered as active in `core.provinces` and `core.province_databases`, and assigned to the account unless it has the global `system_admin` role.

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
- `seed-province-hcm.sql` - Ho Chi Minh City provincial database seed data

## Standalone Tools

Run these commands from `Backend/go` so their relative SQL-file paths resolve
correctly. `tools/seeder` loads `.env` from the current directory. Its `migrate`
command applies central migrations to `DATABASE_URL` and province migrations to
each configured `PROVINCE_DATABASE_URL_<CODE>`.

| Command | Purpose |
|---------|---------|
| `go run ./tools/check-accounts` | List usernames/statuses for accounts matching `test_%` |
| `go run ./tools/debug-seed` | Report statement count/lengths for the central seed without printing SQL |
| `go run ./tools/gen-hash` | Print a bcrypt hash for the `PASSWORD` environment variable |
| `go run ./tools/test-hash <bcrypt-hash>` | Verify `PASSWORD` against a supplied bcrypt hash |
| `go run ./tools/run-central-seed` | Execute `seed-central.sql` against `DATABASE_URL` |
| `go run ./tools/run-province-migration` | Execute the province schema migration against `PROVINCE_DATABASE_URL` |
| `go run ./tools/run-province-seed` | Execute the Hanoi province seed against `PROVINCE_DATABASE_URL` |
| `go run ./tools/reset-test-accounts -confirm` | Delete the seeded test accounts, then re-run the central seed |
| `go run ./tools/seeder migrate` | Apply central and province migrations to their configured databases |
| `go run ./tools/seeder seed` | Run the central and all configured province seeds |
| `go run ./tools/seeder reset` | Run migrations and all configured seeds |

`reset-test-accounts` is destructive and should only be used with a disposable
development database. The `-confirm` flag is required. Hash utilities do not
contain a built-in password; supply sensitive values through the environment
and avoid sharing their output.

Create each province database before running `tools/seeder migrate`. Set a
`PROVINCE_DATABASE_URL_<CODE>` variable for every province (for example
`PROVINCE_DATABASE_URL_HN` and `PROVINCE_DATABASE_URL_HCM`). The seeder applies
the shared provincial schema and the corresponding seed to each configured DB;
each seed runs as one transaction and processing stops on any SQL error.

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

School admin endpoints are available under `/api/v1/school-admin`. Requests require
the `school_admin` role and an active school assignment in the province database;
the school ID is resolved from the authenticated account, not supplied by clients.
Class management lists only that school's classes and provides admitted students
for class assignment through `GET /classes/students`; assignments are submitted
with `POST /classes/assign`.

District admin read endpoints are available under `/api/v1/district-admin` for
the dashboard, schools, exams, applications, assigned management accounts, and
reports. Requests require the `district_admin` role and an active district
assignment in the province database; the district ID is resolved from the
authenticated account.

Province admin read endpoints are available under `/api/v1/province-admin`:
`/dashboard`, `/units`, `/schools`, `/exams`, `/applications`, `/quotas`,
`/accounts`, and `/reports`. Each request requires the `province_admin` role and
an active province assignment in the province database.

Department admin read endpoints are available under `/api/v1/department-admin`:
`/dashboard`, `/schools`, `/applications`, `/quotas`, `/inspections`,
`/accounts`, and `/reports`. Each request requires the `department_admin` role;
the department ID is resolved from the account's active assignment. As the
current schema links departments to quotas but not directly to schools, related
schools and applications are derived from matching department/exam/program
quota records. These management endpoints are currently read-only.

Student and parent screens use the authenticated student/guardian endpoints
under `/api/v1/students` and `/api/v1/parents`; parent child IDs are validated
against the authenticated parent's linked children.

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| DATABASE_URL | PostgreSQL connection string for the central database | Configured in `.env` or process environment |
| `PROVINCE_DATABASE_URL_<CODE>` | Connection string for the province database identified by its province code; required for each province served and seeded | unset |
| `PROVINCE_DATABASE_URL` | Legacy alias for `PROVINCE_DATABASE_URL_HN` | unset |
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