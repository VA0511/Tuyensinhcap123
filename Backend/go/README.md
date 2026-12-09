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

Student routes need a session bound to a province (otherwise `409 province_required`): a shared student account chooses it with `POST /api/v1/auth/select-province` (see Student Registration). Student routes derive the student record from the authenticated account ID; request bodies and URL parameters cannot select another student. Provincial records are routed to the database selected at login; the signed token binds each request to that province, and province-scoped roles must match it. The student API currently does not expose application document uploads/downloads. Province and education level are not fields on student applications in the current schema; the UI instead uses persisted school, district, class, program, academic-year, exam, review, and published-result data.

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

`province_code` is optional. When it is omitted the backend signs the account in to the province of its province-scoped roles in `core.account_roles` (a shared student account, which holds the global `student` role, reopens the province it used last, or signs in without a province before its first application). An account with roles in several provinces gets `409 province_selection_required` with the list of its `provinces`, and signs in again with one `province_code`. An account without any province role gets `403 province_required`. When a `province_code` is given, the account must hold a role in it unless it has the global `system_admin` role.

`year_code` is optional; when omitted the current academic year (`core.academic_years.is_current`) is used. The signed token and refresh session keep the province and year, so every request is routed to the same node. The response's `province_code` names the province of the session.

A global `system_admin` who sends no `province_code` signs in to the gateway: the token can only reach the gateway administration endpoints (`/api/v1/system-admin`).

### Student Registration

Student accounts are shared by every province and are not created by administrators: a student registers once, without choosing a province. The province is chosen when the student applies for admission. There is no parent role and no parent account: the parent or guardian is entered at registration (`guardian`, required) and shown on the student's profile.

```json
POST /api/v1/auth/register
{
  "username": "nguyenvanan2011",
  "password": "at-least-8-chars",
  "last_name": "Nguyễn Văn",
  "first_name": "An",
  "date_of_birth": "2011-05-20",
  "gender": "male",
  "email": "optional@example.com",
  "phone": "optional",
  "guardian": {
    "full_name": "Nguyễn Thị Lan",
    "relationship": "mother",
    "phone": "0909123456",
    "email": "optional@example.com",
    "occupation": "optional",
    "address": "optional"
  }
}
```

`guardian.relationship` is `mother`, `father`, `guardian` or `other`; `full_name`, `relationship` and `phone` are required. Registration writes only to the gateway: the account, the global `student` role and the personal details (`core.student_identities`); the account is removed again if a step fails. Errors: `400 validation_error`, `409 username_taken`, `409 email_taken`. After `201` the student signs in without a province.

#### Choosing the province

```json
POST /api/v1/auth/select-province
{ "refresh_token": "a1b2c3d4e5f6...", "province_code": "HCM" }
```

Moves the session of the refresh token to the province (current academic year) and returns new tokens, like a login response. The first time a student chooses a province, the student record (`admissions.students`, with a generated `student_code`) and its primary guardian are created in that province's node from `core.student_identities`, and the province is recorded in `core.student_provinces`; the next sign-in reopens the province used last. Accounts registered before the gateway kept these details have them recovered from their existing provincial record. Other accounts can move only to a province where they hold a role. Errors: `400 province_unavailable`, `401 token_expired`, `403 province_access_denied`, `422 student_details_missing`.

`GET /api/v1/auth/student-provinces` (student token, with or without a province) lists the provinces a student may apply in, with `enrolled` (the node holds the student's record), `student_code` and `current` (the session's province). `GET /api/v1/auth/me` returns the session's `province_code`.

`GET /api/v1/auth/student-details` and `PUT /api/v1/auth/student-details` (student token, with or without a province) read and edit the personal details entered at registration: `last_name`, `first_name`, `date_of_birth`, `gender`, `email`, `phone` and `guardian`, with the registration rules. An edit updates `core.student_identities`, the account's display name, email and phone, and the student record and primary guardian in every province the student applied in (a guardian shared with another student is left to that student; the edited student gets its own). `unsynced_provinces` lists provinces whose node could not be updated; saving again retries them. `complete: false` means an older account has no stored details yet. Errors: `400 validation_error`, `409 email_taken`.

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
        "scope": "global"
      }
    ],
    "province_code": "HN"
  },
  "province_code": "HN"
}
```

## Database Node Routing

Business data (exams, applications, results) lives in provincial database
nodes. The gateway (central) database decides which node serves a request:

- `core.database_nodes` – one row per node. `connection_env` names the backend
  environment variable that holds the node's connection string; the string
  itself is never stored in the database. The variable must start with
  `PROVINCE_DATABASE_URL_` or `NODE_DATABASE_URL_`.
- `core.province_year_routes` – maps `(province_code, year_code)` to a
  `node_code`. A route is used only when it is active and its node is `active`.

The backend loads this mapping at start-up, refreshes it every 30 seconds and
immediately after a system-admin change, and opens one connection pool per node
on first use. A node set to `maintenance`/`disabled`, a deleted route or a
missing connection variable makes that province/year unavailable.

### System Admin (global `system_admin` role required)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/system-admin/overview` | Counts and active provinces without a route for the current year |
| GET/POST | `/api/v1/system-admin/provinces` | List / create provinces |
| PUT | `/api/v1/system-admin/provinces/:code` | Rename or (de)activate a province |
| GET/POST | `/api/v1/system-admin/nodes` | List (with `env_configured`) / create nodes |
| PUT/DELETE | `/api/v1/system-admin/nodes/:code` | Update / delete a node (delete fails with `409` while routed) |
| POST | `/api/v1/system-admin/nodes/:code/check` | Test the node connection |
| GET/POST | `/api/v1/system-admin/academic-years` | List / create academic years |
| PUT | `/api/v1/system-admin/academic-years/:code/current` | Make a year current |
| GET/PUT | `/api/v1/system-admin/routes` | List / create-or-replace a province-year route |
| DELETE | `/api/v1/system-admin/routes/:province/:year` | Delete a route |

### User Management

Administrators create and lock accounts within their own scope under
`/api/v1/users` (roles `system_admin`, `province_admin`, `department_admin`,
`district_admin`):

| Actor | May create | Scope |
|-------|------------|-------|
| `system_admin` | `province_admin` | Any active, routed province; one active admin per province |
| `province_admin` | `department_admin`, `district_admin`, `school_admin`, `teacher` | Units of the province selected at sign-in |
| `department_admin` / `district_admin` | `school_admin`, `teacher` | Schools of their department (via quotas) / district |

Nobody can create a `system_admin`. A new account gets its central role
(`core.account_roles`) and its unit assignment in the province database
(`admissions.local_account_assignments`); if the provincial write fails the
central account is removed. Creations and status changes are written to
`core.audit_logs`.

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/users/options` | Roles, units (and provinces for system admins) the caller may use |
| GET | `/api/v1/users` | Accounts the caller manages (`?province_code=` for system admins) |
| POST | `/api/v1/users` | Create an account (`username`, `password`, `display_name`, `email`, `phone`, `role_code`, `unit_id` or `province_code`) |
| PUT | `/api/v1/users/:id/status` | Lock (`locked`) or unlock (`active`) an account; every role of the target must be in the caller's scope |

Locking revokes the account's refresh sessions; an access token already issued
stays valid until it expires (`JWT_EXPIRY`).

### Permissions

Access tokens carry the permissions (`core.role_permissions`) of the roles that
are active in the signed-in province; the login response and `/auth/me` return
them as `account.permissions` so the web app can build its menu and guard its
routes. `middleware.RequirePermission(...)` protects the system-admin
(`system.manage`), user-management (`account.manage`) and province write
endpoints below. Migration `06_permission_matrix_and_preschool.sql` aligns the
grants with the functional matrix: department/district administrators may
manage users, school administrators may not, and department administrators
only view exams. Tokens issued before this version carry no permissions; sign
in again.

Every authenticated request also checks that the account is still active, so a
locked account is refused immediately. The status is cached for 30 seconds in
Redis when `REDIS_URL` is set (shared by all instances), otherwise in memory.

### Province Administration (writes)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| GET | `/api/v1/province-admin/academic-years` | `exam.manage` | Academic years of the province database |
| GET/PUT | `/api/v1/province-admin/exams/:id` | `exam.manage` | Read / replace an exam (code, name, year, education stage, application window, exam date, status) |
| POST | `/api/v1/province-admin/exams` | `exam.manage` | Create an exam |
| PUT | `/api/v1/province-admin/exams/:id/status` | `exam.manage` | Open, close, ... an exam |
| POST | `/api/v1/province-admin/exams/:id/publish-results` | `result.publish` | Publish the results of reviewed applications |
| GET/PUT | `/api/v1/province-admin/schools/:id` | `school.manage` | Read / replace a school |
| POST | `/api/v1/province-admin/schools` | `school.manage` | Create a school (types include `preschool`) |

Publishing results is repeatable: approved applications are admitted to the
reviewing school's choice while its program quota has free seats (otherwise
waitlisted), rejected ones are not admitted, results entered beforehand are
published unchanged, and applications still under review are left for a later
run. Students with an account receive a notification. Province writes are
recorded in the province database's `admissions.audit_logs`; sign-ins, account
changes and gateway configuration changes in `core.audit_logs`.

Preschool (Mầm non) is supported: `core.grade_levels` -2..0 (Lớp Mầm, Chồi,
Lá), school type `preschool`, and an optional `education_stage` on exams
(migration `07_province_preschool_and_exam_stage.sql`, applied to every
province database).

### Docker

`docker-compose.yml` at the repository root runs Nginx (built Vue app and
reverse proxy for `/api`), this API, Redis and PostgreSQL. PostgreSQL creates
the gateway database and the Hà Nội / TP.HCM node databases from
`database/postgresql/` on first start:

```bash
JWT_SECRET=<long random value> docker compose up --build
# http://localhost:8088
```

Existing databases must apply `05_add_database_nodes.sql`
(`go run ./tools/seeder migrate`) before starting this backend version. It
creates `core.database_nodes`, registers a node for every existing route
(reading `PROVINCE_DATABASE_URL_<PROVINCE>`), and adds `core.sessions.year_code`.

`08_remove_parent_role_province.sql` and `09_remove_parent_role_central.sql`
remove the former parent role: parent unit assignments and notifications,
the `parent` check-constraint values, `admissions.guardians.account_id`, the
role and its permissions. Accounts that held only the parent role are set to
`disabled`; guardian details stay with the students.

`10_shared_student_accounts_central.sql` makes student accounts shared by every
province: the `student` role becomes global, `core.student_identities` keeps the
details entered at registration and `core.student_provinces` lists the provinces
holding a student's record. Existing students keep the province they registered
in (it is reopened at sign-in); their details are copied from that record the
first time they choose another province.

`11_menu_items_central.sql` adds `core.menu_items`, the menu catalog of each
role; `GET /api/v1/auth/menu` returns the items of the session's active roles
whose permission it holds (a system administrator working in a province also
gets the province administrator's items). The frontend falls back to its
built-in menu when the call fails.

### Reviewing applications above the school

Province, department and district administrators approve or reject
applications in their scope with `POST /api/v1/{province,department,district}-admin/applications/bulk-status`
(`application_ids`, `status` = `approved` or `rejected`, optional `review_note`;
permission `application.review`). The scope is the whole province, the
department's programs (`department_quotas`) or the district's schools; an
application outside it returns `404 application_not_found` and nothing changes.
Department administrators view exams with `GET /api/v1/department-admin/exams`.

### Admission settings

`GET/PUT /api/v1/province-admin/settings` reads and edits (permission
`settings.manage`) the province's `support_email`, `hotline`, `notice` and
`max_application_choices` (1–5, default 3), stored in `admissions.system_settings`.
Students see them in `GET /api/v1/students/admission-options` (`max_choices`,
`contact`), and an application may list at most `max_application_choices`
choices. `GET /api/v1/department-admin/settings` shows them read-only with the
department.

### System administrators in a province

A global system administrator chooses a province with
`POST /api/v1/auth/select-province` and then uses the `/api/v1/province-admin`
endpoints (dashboard, reviews, exam configuration, results, reports, settings)
without a provincial assignment. Without a province those endpoints return
`409 province_required`.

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
| student | global | Shared self-registered account for every province; chooses the province when applying |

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

Student screens use the authenticated student endpoints under
`/api/v1/students`. There are no parent endpoints: the student's profile
(`GET /api/v1/students/profile`) includes the primary guardian entered at
registration.

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| DATABASE_URL | PostgreSQL connection string for the central database | Configured in `.env` or process environment |
| `PROVINCE_DATABASE_URL_<CODE>` | Connection string for a province database. The seeder migrates/seeds each one; at runtime it is read by any node whose `connection_env` names it | unset |
| `NODE_DATABASE_URL_<NAME>` | Connection string for an additional node (for example a new academic-year node), referenced by `core.database_nodes.connection_env` | unset |
| `PROVINCE_DATABASE_URL` | Legacy alias for `PROVINCE_DATABASE_URL_HN` | unset |
| REDIS_URL | Redis for the account-status cache, e.g. `redis://localhost:6379/0`; in-memory cache when unset | unset |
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