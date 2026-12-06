# Online Certifications Tracker

**Project Demonstration:** [Watch the Complete Demo Video](https://drive.google.com/file/d/1d5U38XHt8e3WqpUoTRiYhrbpbVK_y6-B/view?usp=drive_link)

**Source Code:** [GitHub Repository](https://github.com/SOUNDHARRAJV/Online-Certifications-Tracker)

Online Certifications Tracker is a full-stack platform for managing online certification learning. It provides a certification catalogue, role-based dashboards, enrollment and progress tracking, proof submission, mentor/admin verification, and auditable mentor assignments.

The application uses React and Vite on the frontend, Go and Gin on the backend, and MySQL 8.0 for persistent storage.

## Table of Contents

- [Project Overview](#project-overview)
- [Features](#features)
- [Technology Stack](#technology-stack)
- [Architecture](#architecture)
- [Roles and Workflows](#roles-and-workflows)
- [Database Design](#database-design)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Local Installation](#local-installation)
- [Environment Configuration](#environment-configuration)
- [Database Setup and Migrations](#database-setup-and-migrations)
- [API Documentation](#api-documentation)
- [Security](#security)
- [Testing](#testing)
- [Production Build](#production-build)
- [Docker and Deployment](#docker-and-deployment)
- [Known Limitations](#known-limitations)
- [Future Improvements](#future-improvements)

## Project Overview

The system organizes the certification lifecycle into three role-specific experiences:

- **Students** browse active, enrollment-open certifications, enroll, record progress, submit proof, and view verification decisions.
- **Mentors** manage assigned students, review learning activity and pending proof submissions, and approve or reject submissions.
- **Administrators** manage certifications, users, mentor-student assignments, enrollments, progress overrides, and platform dashboards.

An enrollment progresses through `enrolled`, `in_progress`, `submitted`, `verified`, or `rejected`. Reaching 100% does not itself complete the certification; the student must submit proof and a mentor or administrator must approve it.

## Features

### Catalogue and Enrollment

- Public or role-aware certification listing.
- Search and filtering by title/provider/category/difficulty.
- Pagination and sorting.
- Certification details and administrative create, update, status, and soft-delete operations.
- Student self-enrollment for active certifications with open enrollment.
- Administrative assignment of a student to an active certification.
- Database constraints that prevent duplicate active enrollments.

### Learning Progress

- Non-decreasing progress updates from 0 to 100.
- Optional current module, completed modules, and progress note.
- Immutable progress history written with the enrollment update.
- Enrollment transition to `in_progress` after the first update above 0%.
- Administrative progress overrides that require a reason.

### Proof and Verification

- Proof submission using a URL, a reference, or both.
- One pending verification per submitted proof.
- Mentor review scoped to assigned students.
- Administrative review across the platform.
- Rejection with a mandatory reason.
- Re-submission after rejection.
- Audit information for the reviewer and decision timestamp.

### User and Mentor Management

- Student registration and login.
- Profile name and password updates.
- User activation/deactivation and role changes.
- Safeguards against self-deactivation, self-role changes, and removal of the final active administrator.
- Active mentor-student assignments with reassignment history.

### Dashboards

- Student dashboard with enrollment and completion information.
- Mentor dashboard with assigned students, pending reviews, recent progress, and attention items.
- Administrator dashboard with platform totals, enrollments, verification activity, and recent platform activity.

## Technology Stack

| Layer | Technologies |
| --- | --- |
| Backend | Go 1.23, Gin 1.10, `go-sql-driver/mysql`, JWT v5, bcrypt |
| Frontend | React 18, React Router 7, Vite 6, Tailwind CSS 3 |
| Database | MySQL 8.0, InnoDB, generated columns, foreign keys, and `CHECK` constraints |
| Backend testing | Go `testing`, `sqlmock`, MySQL integration tests |
| Frontend testing | Vitest, React Testing Library, jsdom |
| Deployment | Docker, Docker Compose, multi-stage Dockerfiles, Nginx |
| Automation | GitHub Actions |

## Architecture

```mermaid
flowchart LR
    Browser["React + Vite SPA"] -->|HTTP JSON / Bearer JWT| API["Go + Gin REST API"]
    API -->|Parameterised SQL| MySQL[("MySQL 8.0")]
```

The backend is divided into routes, middleware, handlers, services, repositories, models, configuration, and database connection code:

```text
HTTP request
  -> routes
  -> middleware
  -> handlers
  -> services
  -> repositories
  -> MySQL
```

The frontend is a protected single-page application with role-specific layouts and pages. API calls use a shared client that attaches the stored bearer token and handles unauthorized responses.

## Roles and Workflows

| Capability | Student | Mentor | Administrator |
| --- | --- | --- | --- |
| Browse the active catalogue | Yes | No dedicated catalogue page | Yes, plus management |
| Self-enroll | Yes | No | No, but may assign a student |
| Update progress | Own enrollments | No | Audited override only |
| Submit proof | Own completed enrollment | No | No |
| Review assigned proof | No | Assigned students | All |
| Manage certifications | No | No | Yes |
| Manage users and roles | No | No | Yes |
| Manage mentor assignments | No | No | Yes |

### Enrollment Workflow

1. A student or administrator creates an active enrollment.
2. Progress starts at 0% and `enrolled`.
3. The first positive progress update moves the enrollment to `in_progress`.
4. Progress can only increase, not decrease, through normal student updates.
5. At 100%, the student submits a proof URL, reference, or both.
6. Submission sets the enrollment to `submitted` and creates a pending verification.
7. An assigned mentor or an administrator approves or rejects the submission.
8. Approval sets the enrollment to `verified`; rejection sets it to `rejected` and supplies a reason.

## Database Design

The main tables are declared in `database/schema.sql`:

| Table | Purpose |
| --- | --- |
| `users` | Accounts, roles, password hashes, and active status |
| `certifications` | Catalogue records and enrollment/status flags |
| `mentor_student_mapping` | Mentor-student assignment history and active assignments |
| `certification_enrollments` | Enrollment progress, lifecycle state, proof pointer, and verification metadata |
| `certification_progress_logs` | Append-only progress history |
| `certification_verifications` | Proof submissions and approval/rejection audit records |

Important database controls include:

- Foreign keys for associated users, certifications, enrollments, and reviewers.
- `CHECK` constraints for status and progress ranges.
- Unique generated keys preventing duplicate active enrollments and multiple active mentors per student.
- Soft deletion through `status = 0` for certifications and enrollments.
- JSON storage for skills and completed modules.
- Rejection reasons enforced on rejected verification rows.

## Project Structure

```text
online-certifications-tracker/
├── backend/
│   ├── cmd/server/                 # Application entry point
│   ├── internal/
│   │   ├── config/                 # Environment loading and validation
│   │   ├── database/               # MySQL connection setup
│   │   ├── handlers/               # Gin HTTP handlers
│   │   ├── middleware/             # Authentication, RBAC, CORS, headers, limits
│   │   ├── models/                 # API/domain models
│   │   ├── repositories/           # SQL repositories
│   │   ├── routes/                 # Route registration
│   │   ├── services/               # Business logic
│   │   └── utils/
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── context/
│   │   ├── layouts/
│   │   ├── pages/
│   │   ├── services/
│   │   ├── test/
│   │   └── utils/
│   ├── Dockerfile
│   ├── nginx.conf
│   ├── vercel.json
│   └── public/_redirects
├── database/
│   ├── schema.sql
│   ├── seed.sql
│   ├── production_user.sql
│   └── migrations/
├── docs/
│   ├── api-demos.md
│   ├── demo-script.md
│   └── REQUIREMENT-COMPLIANCE.md
├── docker-compose.yml
├── .env.example
└── .env.production.example
```

## Prerequisites

- Go 1.23 or newer.
- Node.js 22 and npm for frontend parity with the Docker/CI setup.
- MySQL 8.0.
- Git.
- Docker and Docker Compose for the containerized setup.

## Local Installation

Run commands from the repository root.

### 1. Create the database

```powershell
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS online_certifications_tracker CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"
Get-Content database\schema.sql -Raw | mysql -u root -p online_certifications_tracker
Get-Content database\seed.sql -Raw | mysql -u root -p online_certifications_tracker
```

`schema.sql` and `seed.sql` create data in the database selected by the MySQL client. Review seed data before using it outside a disposable local environment.

### 2. Configure the backend

Create `backend/.env`:

```powershell
Copy-Item .env.example backend\.env
```

Update `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, and `JWT_SECRET`. The backend loads `.env` from its working directory.

### 3. Start the backend

```powershell
Set-Location backend
go mod download
go run ./cmd/server
```

The default API address is `http://localhost:8080`.

Health check:

```text
GET http://localhost:8080/api/health
```

### 4. Start the frontend

In another terminal:

```powershell
Set-Location frontend
npm ci
npm run dev
```

Open `http://localhost:5173`. The frontend defaults to `http://localhost:8080/api` when `VITE_API_BASE_URL` is not set.

## Environment Configuration

Backend variables are read by `backend/internal/config/config.go`.

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `DB_HOST` | Yes | None | MySQL host |
| `DB_PORT` | No | `3306` | MySQL port |
| `DB_USER` | Yes | None | MySQL user |
| `DB_PASSWORD` | No | Empty | MySQL password |
| `DB_NAME` | Yes | None | MySQL database name |
| `DB_CONNECT_TIMEOUT` | No | `5s` | Database connection timeout |
| `DB_TLS` | No | Empty | MySQL TLS mode: `false`, `true`, `skip-verify`, or `preferred` |
| `APP_PORT` | No | `8080` | HTTP port; takes precedence over `PORT` |
| `PORT` | No | `8080` | Fallback HTTP port |
| `APP_ENV` | No | `development` | `development` or `production` |
| `JWT_SECRET` | Yes | None | HS256 secret of at least 32 bytes |
| `CORS_ALLOWED_ORIGINS` | Required in production | Development defaults | Comma-separated allowed origins |

The frontend build variable `VITE_API_BASE_URL` defaults to `http://localhost:8080/api`.

Production configuration must not use placeholder secrets. The backend rejects short or placeholder `JWT_SECRET` values and rejects missing or wildcard CORS configuration in production.

## Database Setup and Migrations

Use `database/schema.sql` for a fresh installation. `database/seed.sql` is optional and supplies local demonstration users and workflow records.

Apply migrations 001 through 006 in numerical order only to an older database that already has the earlier schema:

```powershell
Get-Content database\migrations\001_certification_management.sql -Raw | mysql -u root -p
Get-Content database\migrations\002_enrollment_lifecycle.sql -Raw | mysql -u root -p online_certifications_tracker
Get-Content database\migrations\003_progress_verification.sql -Raw | mysql -u root -p online_certifications_tracker
Get-Content database\migrations\004_mentor_admin_management.sql -Raw | mysql -u root -p online_certifications_tracker
Get-Content database\migrations\005_legacy_verification_submissions.sql -Raw | mysql -u root -p online_certifications_tracker
Get-Content database\migrations\006_iecc_workflow_alignment.sql -Raw | mysql -u root -p online_certifications_tracker
```

Before upgrading, create a backup:

```powershell
mysqldump -h <HOST> -u <USER> -p --single-transaction --routines --triggers online_certifications_tracker > backup_pre_migration.sql
```

Migration summaries:

- `001`: catalogue fields, category, difficulty, skills, and indexes.
- `002`: legacy enrollment status additions.
- `003`: progress modules and verification table.
- `004`: mentor assignment status, end timestamp, and active-assignment uniqueness.
- `005`: conversion of legacy verification data and proof references.
- `006`: normalization of withdrawn/cancelled and deprecated workflow statuses, plus idempotent progress-log fields.

Migration `006` contains `INFORMATION_SCHEMA` checks intended to allow it to be re-run without duplicating the progress column or constraint.

### Seed Accounts

The seed is for disposable development databases. Seed users use the password `password`:

| Role | Emails |
| --- | --- |
| Admin | `avery.admin@example.test`, `jordan.admin@example.test` |
| Mentor | `morgan.mentor@example.test`, `riley.mentor@example.test` |
| Student | `casey.student@example.test`, `taylor.student@example.test`, `quinn.student@example.test` |

Production mode blocks these development seed accounts. Replace or remove seed accounts before shared or production use.

## API Documentation

All API routes are registered below `/api`. Authentication uses `Authorization: Bearer <JWT>`.

Executable examples are available in [docs/api-demos.md](docs/api-demos.md).

### Authentication and Profile

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| `POST` | `/api/auth/register` | Public, rate-limited | Register a student |
| `POST` | `/api/auth/login` | Public, rate-limited | Authenticate |
| `GET` | `/api/auth/me` | Authenticated | Read current profile |
| `PATCH` | `/api/auth/me` | Authenticated | Update display name |
| `POST` | `/api/auth/change-password` | Authenticated | Change password |
| `GET` | `/api/health` | Public | Check API and database connectivity |

### Certifications

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/certifications` | Public/role-aware | List, search, filter, sort, and paginate |
| `GET` | `/api/certifications/:id` | Public/role-aware | Read certification details |
| `POST` | `/api/certifications` | Admin | Create certification |
| `PUT` | `/api/certifications/:id` | Admin | Update certification |
| `PATCH` | `/api/certifications/:id/status` | Admin | Activate or deactivate |
| `DELETE` | `/api/certifications/:id` | Admin | Soft-delete |

The `/api/certs` aliases expose the same catalogue operations and the IECC enrollment workflow. Use `/api/certs/:id/enroll`, `/api/certs/enrollments/mine`, and `/api/certs/enrollments/:id/*` for the alias routes documented in [docs/api-demos.md](docs/api-demos.md).

### Enrollments and Progress

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| `POST` | `/api/enrollments` | Student | Enroll in a certification |
| `GET` | `/api/enrollments/me` | Student | List active enrollments |
| `GET` | `/api/enrollments/history` | Student | Read enrollment history |
| `GET` | `/api/enrollments/:id` | Owner, assigned mentor, or admin | Read enrollment |
| `POST` | `/api/enrollments/:id/progress` | Student owner | Add progress |
| `GET` | `/api/enrollments/:id/progress` | Owner, assigned mentor, or admin | Read progress history |
| `POST` | `/api/enrollments/:id/proof` | Student owner | Submit proof |
| `GET` | `/api/enrollments/:id/verifications` | Owner, assigned mentor, or admin | Read verification records |
| `PATCH` | `/api/enrollments/:id/status` | Student, mentor, or admin | Workflow status operation |

### Verification

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/verifications/pending` | Assigned mentor or admin | List pending reviews |
| `GET` | `/api/verifications/history` | Assigned mentor or admin | Read review history |
| `GET` | `/api/verifications/:id` | Owner, assigned mentor, or admin | Read one submission |
| `POST` | `/api/verifications/:id/approve` | Assigned mentor or admin | Approve submission |
| `POST` | `/api/verifications/:id/reject` | Assigned mentor or admin | Reject submission with reason |

### Dashboards and Administration

| Method | Path | Access |
| --- | --- | --- |
| `GET /api/student/dashboard` | Student |
| `GET /api/mentor/dashboard` | Mentor |
| `GET /api/mentor/students` | Mentor |
| `GET /api/mentor/students/:id` | Assigned mentor |
| `GET /api/admin/dashboard` | Admin |
| `GET /api/admin/enrollments` | Admin |
| `PUT /api/admin/enrollments/:id/progress` | Admin |
| `GET /api/admin/users` | Admin |
| `GET /api/admin/users/:id` | Admin |
| `PATCH /api/admin/users/:id/status` | Admin |
| `PATCH /api/admin/users/:id/role` | Admin |
| `POST /api/admin/mentor-assignments` | Admin |
| `GET /api/admin/mentor-assignments` | Admin |
| `DELETE /api/admin/mentor-assignments/:id` | Admin |

## Security

Implemented security controls include:

- bcrypt password hashing with 8–72 byte password bounds.
- HS256 JWT authentication with a 24-hour lifetime.
- Signature, expiration, account status, and current role verification on authenticated requests.
- Role and object ownership checks in routes and services.
- Per-IP in-memory rate limiting on login and registration.
- Request body limit of 1 MB for API routes.
- CORS allowlisting and production CORS validation.
- Security headers, including CSP, `X-Frame-Options`, `X-Content-Type-Options`, and referrer policy.
- SQL parameterization through repository queries.
- Frontend validation and safe handling of external HTTP(S) URLs.

JWT revocation is not implemented through a token blacklist. Account deactivation and role changes are enforced by reloading the user for each protected request.

## Testing

### Backend

```powershell
Set-Location backend
gofmt -w .
go vet ./...
go test -count=1 ./...
```

To run MySQL integration tests, create a disposable test database, apply the fresh schema and seed, and set integration environment variables:

```powershell
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS online_certifications_tracker_test CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"
Get-Content ..\database\schema.sql -Raw | mysql -u root -p online_certifications_tracker_test
Get-Content ..\database\seed.sql -Raw | mysql -u root -p online_certifications_tracker_test

$env:DB_HOST = "127.0.0.1"
$env:DB_PORT = "3306"
$env:DB_USER = "root"
$env:DB_PASSWORD = "<test-password>"
$env:DB_NAME = "online_certifications_tracker_test"
$env:JWT_SECRET = "ci-only-jwt-secret-at-least-32-bytes-long"
$env:MYSQL_INTEGRATION = "1"
go test -p 1 -v -count=1 ./...
```

Do not point integration tests at the development database. CI and integration test code are configured to require `DB_NAME=online_certifications_tracker_test`.

### Frontend

```powershell
Set-Location frontend
npm ci
npm test
npm run build
```

### Continuous Integration

`.github/workflows/ci.yml` runs Go formatting checks, `go vet`, Go/MySQL tests, frontend Vitest tests, and the Vite build on pushes and pull requests.

## Production Build

### Backend binary

```powershell
Set-Location backend
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w" -o bin/oct-server ./cmd/server
```

### Frontend bundle

```powershell
Set-Location frontend
npm ci
$env:VITE_API_BASE_URL = "https://api.example.com/api"
npm run build
```

The static bundle is written to `frontend/dist`.

## Docker and Deployment

### Docker Compose

Create a root `.env` from `.env.production.example` and replace every placeholder. Required Compose values include `MYSQL_ROOT_PASSWORD`, `DB_PASSWORD`, `JWT_SECRET`, and `CORS_ALLOWED_ORIGINS`.

```powershell
Copy-Item .env.production.example .env
docker compose up -d --build
```

Services:

- MySQL on its internal Compose network, initialized from `database/schema.sql`.
- Backend at `http://localhost:8080`.
- Frontend at `http://localhost:3000`.

The Compose setup does not run `database/seed.sql`. Seed it manually into the MySQL container only when demonstration data is explicitly needed.

### Container Details

- The backend Dockerfile builds a static Go binary and runs it as a non-root user.
- The frontend Dockerfile runs `npm ci`, creates the Vite bundle, and serves it through Nginx.
- Frontend SPA routing is handled through `frontend/nginx.conf`, `frontend/vercel.json`, and `frontend/public/_redirects`.
- MySQL data persists in the `mysql_data` Docker volume.

For managed hosting, a MySQL 8.0 database, the Go backend, and the generated `frontend/dist` bundle can be hosted separately. Configure `VITE_API_BASE_URL` at frontend build time and set backend CORS, database, TLS, JWT, and environment variables for production.

## Known Limitations

- Proof submission stores a URL or reference string; binary certificate uploads are not implemented.
- Login and registration rate limiting is in-memory and is not shared across multiple backend instances.
- JWT access tokens cannot be revoked through a blacklist; they expire after 24 hours and are also checked against current account status and role.
- Refresh tokens and password reset email workflows are not implemented.
- The Docker Compose setup initializes only `schema.sql`; seed data is not applied automatically.
- The repository includes deployment templates and Docker/CI configuration, but this README does not assert that any hosted deployment is currently live.

## Future Improvements

- Add object-storage uploads with file type and size validation.
- Add refresh tokens or an explicit session revocation mechanism.
- Add password reset and email verification flows.
- Add report exports for mentor and administrator views.
- Add shared/distributed rate limiting for horizontally scaled deployments.
- Add deployment-specific monitoring and backup automation.

## Demonstration

The project demo is available here:

[Watch the Complete Demo Video](https://drive.google.com/file/d/1d5U38XHt8e3WqpUoTRiYhrbpbVK_y6-B/view?usp=drive_link)
