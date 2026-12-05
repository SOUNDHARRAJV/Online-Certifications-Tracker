# Online Certifications Tracker

A full-stack campus and portfolio platform for students to discover approved online certifications, track module-by-module learning progress, submit completion proof, and receive audited mentor/admin verification.

---

## 1. Project Overview

Online Certifications Tracker replaces scattered spreadsheets with a role-based workflow backed by Go, Gin, React, and MySQL 8.0:

- **Students** browse the certification catalogue, enroll in courses, log non-decreasing progress milestones, submit proof at 100%, view mentor feedback/rejection reasons, and manage their profile.
- **Mentors** monitor assigned students, inspect active enrollments and learning logs, and approve or reject submitted completion proofs with mandatory rejection reasons.
- **Administrators** oversee platform metrics, administer the certification catalogue, manage user accounts and roles with last-admin/self-modification safeguards, and manage mentor-student allocations.

---

## 2. Features

- **Authentication & Security**: Bcrypt password hashing (8–72 bytes), HS256 JWTs (24-hour expiry), per-request MySQL active-status & role verification, per-IP rate limiting on login/registration, security headers, and strict CORS allowlisting.
- **Certification Catalogue**: Search, category/provider/difficulty filtering, sorting, pagination, detailed view, and soft activation/deactivation.
- **Concurrency-Safe Enrollments & Admin Assignment**: Database row locks (`FOR UPDATE`) and generated unique active-enrollment keys prevent duplicate active enrollments. Students self-enroll only in active, enrollment-open certifications; admins can assign active students to any active certification (including closed ones).
- **Transactional Progress, Admin Override & Audited Verification**: Progress updates update the enrollment and append immutable `certification_progress_logs` rows atomically (`enrolled` → `in_progress` on the first `> 0%` update; further updates remain `in_progress`). Reaching 100% unlocks proof submission (`submitted`), and only mentor/admin approval transitions to `verified` (`completed`), while rejections return to `rejected` with a mandatory remark for resubmission. Admins can perform audited progress overrides with a mandatory reason.
- **Mentor & Admin Dashboards**: Real-time MySQL-backed KPIs, student attention alerts, assignment history preservation, and full verification audit trails.

---

## 3. Technology Stack

| Layer | Technology |
| --- | --- |
| **Backend** | Go 1.23+, Gin v1.10, `golang-jwt/jwt/v5`, `golang.org/x/crypto` (bcrypt), `go-sql-driver/mysql` |
| **Frontend** | React 18, Vite 6, React Router DOM, Tailwind CSS 3 |
| **Database** | MySQL 8.0.16+ (InnoDB, enforced `CHECK` constraints, generated columns) |
| **Testing** | Go `testing` + `go-sqlmock` + MySQL integration suite, Vitest + React Testing Library |
| **Containers** | Multi-stage Dockerfiles (`backend/Dockerfile`, `frontend/Dockerfile`) + `docker-compose.yml` |

## 4. Prerequisites

- Go 1.23 or newer.
- Node.js and npm.
- MySQL 8.0.16 or newer and the MySQL command-line client.
- Git for cloning the repository. Docker Compose is optional.

---

## 5. Architecture

```mermaid
flowchart LR
    Browser["React + Vite SPA\n(Protected Routes & Role Dashboards)"] -->|HTTPS / Bearer JWT| API["Go + Gin REST API\n(Rate Limit, CORS, Auth & RBAC Middleware)"]
    API -->|Connection Pool / TLS| MySQL[("MySQL 8.0+\nInnoDB + Constraints + Audit Logs")]
```

Backend layers follow clean separation of concerns:
`routes` → `middleware` (CORS, SecurityHeaders, RateLimit, Authenticate, RequireRoles) → `handlers` → `services` → `repositories` → `MySQL`.

---

## 6. Folder Structure

```text
online-certifications-tracker/
├── backend/
│   ├── cmd/server/main.go            # HTTP server, timeouts, graceful shutdown
│   ├── database/                   # MySQL pool & optional TLS setup
│   ├── internal/
│   │   ├── config/                   # Environment config & validation
│   │   ├── database/                 # MySQL pool & optional TLS setup
│   │   ├── handlers/                 # Gin HTTP handlers + sqlmock tests
│   │   ├── middleware/               # Auth, RBAC, CORS, security headers, rate limiter
│   │   ├── models/                   # Domain structs & JSON serialization
│   │   ├── repositories/             # Parameterized MySQL queries & integration tests
│   │   ├── routes/                   # Route registration + E2E MySQL integration tests
│   │   └── services/                 # Business logic, validation, password/JWT
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── public/_redirects             # Netlify / Cloudflare Pages SPA fallback
│   ├── src/
│   │   ├── components/               # ProtectedRoute & reusable UI primitives
│   │   ├── context/                  # AuthContext & ToastContext
│   │   ├── layouts/                  # Responsive DashboardLayout & navigation
│   │   ├── pages/                    # Auth, Profile, Student, Mentor, Admin pages
│   │   ├── services/                 # Centralized API client & domain APIs
│   │   ├── test/                     # Vitest unit & component tests
│   │   └── utils/                    # Auth token helpers & safe URL/status formatters
│   ├── Dockerfile
│   ├── nginx.conf                    # Production Nginx SPA & security config
│   ├── vercel.json                   # Vercel SPA rewrite rules
│   └── package.json
├── database/
│   ├── schema.sql                    # Full MySQL 8.0+ schema
│   ├── seed.sql                      # Local development seed data
│   ├── production_user.sql           # Least-privilege MySQL user template
│   └── migrations/                   # Versioned incremental SQL migrations (001–006)
├── docs/
│   ├── api-demos.md                  # Executable Happy Path, IDOR & Conflict demos
│   └── REQUIREMENT-COMPLIANCE.md     # IECC requirement traceability matrix
├── docker-compose.yml
├── .env.example
└── .env.production.example
```

---

## 7. Database Overview

Core tables in `database/schema.sql`:

- `users`: Accounts (`student`, `mentor`, `admin`), unique `email`, bcrypt `password_hash`, soft `status` (`1` active / `0` inactive).
- `certifications`: Catalogue entries with `difficulty`, `hours`, JSON `skills`, `enrollment_open`, soft `status`.
- `mentor_student_mapping`: Mentor-student pairings with `status`, `ended_at`, and generated `active_student_id` unique key enforcing at most one active mentor per student.
- `certification_enrollments`: Enrollments with `progress_percent` (`0`–`100`), `current_module`, JSON `completed_modules`, `enrollment_status` (`enrolled`, `in_progress`, `submitted`, `verified`, `rejected`), `proof_file` (latest submitted proof pointer), soft-delete `status` (`1` active / `0` inactive), and generated `active_user_id` unique key preventing duplicate active enrollments.
- `certification_progress_logs`: Immutable chronological progress audit trail with `previous_progress`, `progress_percent`, `note`, and `created_by` written inside the same transaction as enrollment updates (including admin overrides).
- `certification_verifications`: Authoritative proof URL/reference submission history, `submission_status` (`pending`, `approved`, `rejected`), `reviewer_id`, `decided_at`, and mandatory `rejection_reason` on rejection.

---

## 8. Backend Installation

```powershell
Set-Location backend
go mod download
go test ./...
```

Copy environment configuration:

```powershell
Copy-Item ../.env.example .env
# Edit backend/.env with your MySQL credentials and a 32+ byte JWT_SECRET
```

Start the API server:

```powershell
go run ./cmd/server
```

Verify health: `GET http://localhost:8080/api/health` → `{"database":"connected","message":"API is running","success":true}`.

---

## 9. Frontend Installation

```powershell
Set-Location frontend
npm install
npm run dev
```

Optionally create `frontend/.env` with `VITE_API_BASE_URL=http://localhost:8080/api`. Open `http://localhost:5173`.

---

## 10. Environment Variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `DB_HOST` | Yes | — | MySQL hostname |
| `DB_PORT` | No | `3306` | MySQL TCP port |
| `DB_USER` | Yes | — | MySQL username |
| `DB_PASSWORD` | No | `""` | MySQL password |
| `DB_NAME` | Yes | — | MySQL database name |
| `DB_CONNECT_TIMEOUT` | No | `5s` | Startup ping & dial timeout |
| `DB_TLS` | No | `false` | MySQL TLS mode (`false`, `true`, `skip-verify`, `preferred`) |
| `APP_PORT` / `PORT` | No | `8080` | HTTP listen port (`APP_PORT` takes precedence over `PORT`) |
| `APP_ENV` | No | `development` | `development` or `production` (enables Gin release mode) |
| `JWT_SECRET` | Yes | — | Signing secret (minimum 32 bytes; never commit) |
| `CORS_ALLOWED_ORIGINS` | Prod | `http://localhost:5173,http://127.0.0.1:5173` | Comma-separated allowed frontend origins |
| `VITE_API_BASE_URL` | Frontend | `http://localhost:8080/api` | Public API base URL bundled into the React app |

---

## 11. Database Setup

### Fresh installation

```powershell
mysql --user=root --password --execute="CREATE DATABASE IF NOT EXISTS online_certifications_tracker CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"
mysql --user=root --password --database=online_certifications_tracker --execute="source database/schema.sql"
mysql --user=root --password --database=online_certifications_tracker --execute="source database/seed.sql"
```

`schema.sql` and `seed.sql` use the database selected by the MySQL client; neither script switches databases. To initialize a fresh isolated integration database, run:

```powershell
mysql --user=root --password --execute="CREATE DATABASE IF NOT EXISTS online_certifications_tracker_test CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"
mysql --user=root --password --database=online_certifications_tracker_test --execute="source database/schema.sql"
mysql --user=root --password --database=online_certifications_tracker_test --execute="source database/seed.sql"
```

Only seed the test database when the demonstration accounts and fixtures are absent. Never point integration tests at the development database.

### Upgrading an older database

Apply `database/migrations/001_certification_management.sql` through `006_iecc_workflow_alignment.sql` in order. Migration `006_iecc_workflow_alignment.sql` is idempotent and checks `INFORMATION_SCHEMA` before altering `certification_progress_logs`, so it will not fail on duplicate columns if accidentally re-applied.

### Migration & recovery procedure

1. **Pre-migration backup** (required before applying any DDL/DML migration):
   ```powershell
   mysqldump --single-transaction --routines --triggers -h <HOST> -u <USER> -p online_certifications_tracker > backup_pre_migration.sql
   ```
2. **Apply migration in a maintenance window**:
   ```powershell
   Get-Content database\migrations\006_iecc_workflow_alignment.sql -Raw | & "C:\Program Files\MySQL\MySQL Server 8.0\bin\mysql.exe" --host=<HOST> --user=<USER> --password
   ```
3. **Post-migration verification**:
   - Confirm zero legacy statuses remain: `SELECT DISTINCT enrollment_status FROM certification_enrollments;` (only `enrolled`, `in_progress`, `submitted`, `verified`, `rejected`).
   - Confirm `previous_progress` exists on `certification_progress_logs`.
4. **Rollback / recovery** if verification fails:
   ```powershell
   Get-Content backup_pre_migration.sql -Raw | & "C:\Program Files\MySQL\MySQL Server 8.0\bin\mysql.exe" --host=<HOST> --user=<USER> --password online_certifications_tracker
   ```

### Production database hardening & backup

1. Create a least-privilege application account using `database/production_user.sql` (`SELECT, INSERT, UPDATE, DELETE` only).
2. Enable `DB_TLS=true` when connecting to managed cloud MySQL instances.
3. Ensure `APP_ENV=production` is set along with an explicit `CORS_ALLOWED_ORIGINS` allowlist and a non-placeholder 32+ byte `JWT_SECRET`. In `APP_ENV=production`, development `@example.test` seed accounts are blocked from logging in.

### Local development seed accounts

All local seed accounts in `database/seed.sql` use the development password `password` (replace or remove before any shared deployment):

- **Admin**: `avery.admin@example.test`, `jordan.admin@example.test`
- **Mentor**: `morgan.mentor@example.test`, `riley.mentor@example.test`
- **Student**: `casey.student@example.test`, `taylor.student@example.test`, `quinn.student@example.test`

---

## 12. API Documentation

See [docs/api-demos.md](docs/api-demos.md) for three executable PowerShell/HTTP demonstrations (Happy Path, IDOR Protection, and Illegal Transition / Double Submission).

### Mandatory IECC API Routes

| Method & Path | Access | Description |
| --- | --- | --- |
| `POST /api/certs` | Admin | Create certification |
| `GET /api/certs` | Student (open+active) / Admin (all) | List certifications (`enrollment_open = 1, status = 1` for students; all for admins) |
| `PUT /api/certs/:id` | Admin | Update certification fields / open or close enrollment |
| `DELETE /api/certs/:id` | Admin | Soft-delete certification (`status = 0`) |
| `POST /api/certs/:id/enroll` | Student or Admin | Student self-enroll (ID from JWT) or Admin assign (`{"user_id": <id>}`) |
| `GET /api/certs/enrollments/mine` | Student | List student's active enrollments |
| `GET /api/certs/enrollments/:id` | Owner / Assigned Mentor / Admin | Get enrollment details |
| `PUT /api/certs/enrollments/:id/progress` | Student (owner) | Log non-decreasing progress (`> 0%` on first update) |
| `POST /api/certs/enrollments/:id/submit` | Student (owner, at 100%) | Submit proof (`proof_url` or `proof_reference`) |
| `GET /api/certs/enrollments/pending` | Mentor (assigned) / Admin | List pending verifications |
| `POST /api/certs/enrollments/:id/verify` | Mentor (assigned) / Admin | Approve (`action: "verify"`) or reject (`action: "reject"`, mandatory `remark`) |
| `GET /api/certs/enrollments/:id/logs` | Owner / Assigned Mentor / Admin | Chronological progress history |

### Preserved & Management Routes

| Method & Path | Access | Description |
| --- | --- | --- |
| `GET /api/health` | Public | Server & MySQL connectivity check |
| `POST /api/auth/register` | Public (rate-limited) | Register a student account |
| `POST /api/auth/login` | Public (rate-limited) | Authenticate and receive HS256 JWT |
| `GET /api/auth/me` | Authenticated | Get current user profile |
| `PATCH /api/auth/me` | Authenticated | Update current user's display name |
| `POST /api/auth/change-password` | Authenticated | Verify current password and set a new password |
| `GET /api/certifications` | Public/Student (`open+active`) / Admin | List & filter certifications |
| `GET /api/certifications/:id` | Public / Admin (`inactive`) | Get certification details |
| `POST /api/certifications` | Admin | Create certification |
| `PUT /api/certifications/:id` | Admin | Update certification fields |
| `PATCH /api/certifications/:id/status` | Admin | Activate (`1`) or deactivate (`0`) certification |
| `DELETE /api/certifications/:id` | Admin | Soft-deactivate certification |
| `GET /api/student/dashboard` | Student | Student KPI counts & recent activity |
| `POST /api/enrollments` | Student | Enroll in active open certification |
| `GET /api/enrollments/me` | Student | List active enrollments |
| `GET /api/enrollments/history` | Student | List student's non-deleted enrollments |
| `GET /api/enrollments/:id` | Student (owner) / Mentor (assigned) / Admin | Get enrollment details |
| `POST /api/enrollments/:id/progress` | Student (owner) | Log non-decreasing progress update |
| `GET /api/enrollments/:id/progress` | Student (owner) / Mentor (assigned) / Admin | Read chronological progress history |
| `POST /api/enrollments/:id/proof` | Student (owner, at 100%) | Submit `proof_url` or `proof_reference` |
| `GET /api/enrollments/:id/verifications` | Student (owner) / Mentor (assigned) / Admin | List verification submissions & rejection reasons |
| `GET /api/verifications/pending` | Mentor (assigned) / Admin | List pending proof reviews |
| `GET /api/verifications/history` | Mentor (assigned) / Admin | List approved/rejected verification history |
| `GET /api/verifications/:id` | Student (owner) / Mentor (assigned) / Admin | Read single verification submission |
| `POST /api/verifications/:id/approve` | Mentor (assigned) / Admin | Approve proof and verify enrollment |
| `POST /api/verifications/:id/reject` | Mentor (assigned) / Admin | Reject proof with mandatory `reason` |
| `GET /api/mentor/dashboard` | Mentor | Mentor KPIs, recent progress, students needing attention |
| `GET /api/mentor/students` | Mentor | List assigned active students |
| `GET /api/mentor/students/:id` | Mentor (assigned) | Get student enrollments, activity, and proof history |
| `GET /api/admin/dashboard` | Admin | Platform-wide KPIs & recent activity |
| `GET /api/admin/enrollments` | Admin | List active enrollments with student & certification details |
| `PUT /api/admin/enrollments/:id/progress` | Admin | Audited progress override (requires `reason`, blocks `verified`/`submitted`) |
| `GET /api/admin/users` | Admin | Search & filter users by role |
| `GET /api/admin/users/:id` | Admin | Get user details |
| `PATCH /api/admin/users/:id/status` | Admin | Activate (`1`) or deactivate (`0`) account |
| `PATCH /api/admin/users/:id/role` | Admin | Update user role (`student`, `mentor`, `admin`) |
| `POST /api/admin/mentor-assignments` | Admin | Assign or reassign a mentor to a student |
| `GET /api/admin/mentor-assignments` | Admin | List active & ended mentor assignments |
| `DELETE /api/admin/mentor-assignments/:id` | Admin | End active mentor assignment |

---

## 13. Authentication Workflow

1. User submits credentials to `POST /api/auth/login`.
2. Backend validates email, enforces password length bounds, verifies `status == 1`, checks bcrypt hash, and signs a 24-hour HS256 JWT containing `sub` (user ID) and `role`.
3. Frontend stores the JWT token in `localStorage` (never passwords) and attaches `Authorization: Bearer <token>` via `frontend/src/services/api.js`.
4. On every protected API call, `middleware.Authenticate` verifies the signature/expiration AND reloads the user from MySQL to enforce immediate revocation on account deactivation (`status != 1`) or role changes.
5. On app load or any `401` response, `AuthContext` clears the stored token and redirects to `/login`.

---

## 14. Role-Based Access

| Capability | Student | Mentor | Admin |
| --- | --- | --- | --- |
| Browse open catalogue & self-enroll | Yes | No | Catalogue + Assign |
| Update own progress & submit proof | Yes | No | Override (with reason) |
| View assigned students & approve/reject proofs | No | Assigned only | All proofs |
| Create/edit/soft-delete certifications | No | No | Yes |
| Manage users, roles, & mentor assignments | No | No | Yes |

Frontend `ProtectedRoute` guards prevent unauthorized navigation, while Go middleware (`RequireRoles`) and service/repository ownership checks remain the authoritative security boundary.

---

## 15. Testing Instructions

### Backend unit & handler tests

```powershell
Set-Location backend
go vet ./...
go test -count=1 ./...
```

### Backend MySQL integration tests

Requires a running MySQL 8.0+ database configured in `backend/.env` with `database/schema.sql` applied:

```powershell
Set-Location backend
$env:DB_NAME = "online_certifications_tracker_test"
$env:MYSQL_INTEGRATION = "1"
go test ./internal/repositories ./internal/routes -run 'TestMySQL' -v -count=1
```

The integration tests refuse to connect unless `DB_NAME` is exactly `online_certifications_tracker_test`. Do not run these tests against `online_certifications_tracker`. Apply the final `database/schema.sql` directly to a fresh test database; do not run migrations 001–007 against it.

### Frontend unit, component & build checks

```powershell
Set-Location frontend
npm test
npm run build
```

---

## 16. Production Build

### Backend optimized binary

```powershell
Set-Location backend
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w" -o bin/oct-server ./cmd/server
```

### Frontend static bundle

```powershell
Set-Location frontend
$env:VITE_API_BASE_URL = "https://your-api-domain.example.com/api"
npm run build
# Output written to frontend/dist/
```

---

## 17. Deployment Instructions

### Recommended Hosting Comparison (Student Portfolio Cost Analysis)

| Component | Recommended Provider | Free Tier | Paid Starting Cost | Notes |
| --- | --- | --- | --- | --- |
| **Frontend SPA** | **Vercel** or **Cloudflare Pages** | Free (Hobby / Unlimited bandwidth on CF Pages) | \$0 for portfolio | Automatic HTTPS, global CDN, SPA rewrite via `vercel.json` / `_redirects` |
| **Go Backend** | **Render** (Web Service) or **Fly.io** | Free tier on Render (spins down on idle) | ~\$5–\$7/mo for always-on | Uses `backend/Dockerfile`, reads `PORT` automatically, HTTPS included |
| **MySQL 8.0 DB** | **Aiven for MySQL** or **TiDB Cloud** / **Railway MySQL** | Aiven Free MySQL tier / TiDB Serverless free tier | ~\$5–\$15/mo paid | TLS supported via `DB_TLS=true` |

### Option A: Docker Compose (Self-hosted / VPS)

```bash
cp .env.production.example .env
# Populate DB_PASSWORD, MYSQL_ROOT_PASSWORD, JWT_SECRET, CORS_ALLOWED_ORIGINS, VITE_API_BASE_URL
docker compose up -d --build
```

### Option B: Managed Cloud Deployment (Vercel + Render + Aiven/TiDB)

1. **Database**: Provision MySQL 8.0, execute `database/schema.sql`, create a least-privilege user (`database/production_user.sql`), and note host/port/TLS settings.
2. **Backend (Render/Fly.io)**: Deploy from `backend/` using `backend/Dockerfile`. Set `APP_ENV=production`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_TLS=true`, `JWT_SECRET` (32+ random bytes), and `CORS_ALLOWED_ORIGINS=https://<your-frontend-domain>`. Verify `GET https://<backend>/api/health`.
3. **Frontend (Vercel/Cloudflare Pages)**: Root directory `frontend/`, build command `npm run build`, output directory `dist`, environment variable `VITE_API_BASE_URL=https://<backend>/api`. `frontend/vercel.json` and `frontend/public/_redirects` handle client-side SPA routing on refresh.

---

## 18. Known Limitations

- Proof submission supports verification URLs (`http://` / `https://`) and certificate reference IDs rather than binary file uploads to object storage.
- Authentication rate limiting is in-memory per backend instance (sufficient for single-instance portfolio deployments; multi-replica production clusters should back rate limiting with Redis).
- Refresh tokens and token blacklisting are not implemented; JWTs expire after 24 hours, while account deactivation or role change takes effect immediately via per-request database lookup.

---

## 19. Future Improvements

- Add S3 / R2 presigned certificate PDF/image uploads with MIME/size validation.
- Add email verification and password-reset flows via transactional email.
- Add CSV/PDF reporting exports for mentors and administrators.
- Add automated CI/CD (GitHub Actions) running `go test`, `vitest`, and container builds on pull requests.

## 20. Demo Recording

The 5–8 minute demonstration sequence, safe local setup, and role-by-role narration are in [docs/demo-script.md](docs/demo-script.md). No demo video is included in this repository.
