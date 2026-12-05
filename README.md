# Online Certifications Tracker

A full-stack campus and portfolio platform enabling students to discover approved online certifications, track module-by-module learning progress, upload completion proof certificates, and receive audited mentor/administrator verification.

---

## 1. Project Introduction

Online Certifications Tracker replaces ad-hoc spreadsheets with a secure, role-based workflow built with **Go + Gin**, **React**, and **MySQL 8.0+**. Every state transition is server-controlled, ownership-checked on every write, and backed by MySQL transactions and audit logs.

---

## 2. Features

- **Role-Based Workspaces**: Dedicated interfaces and API permissions for **Admin**, **Mentor / Faculty**, and **Student**.
- **Certification Catalog Management**: Admin CRUD, soft-deletion (`status = 0`), controlled `enrollment_open` toggling, search, category/provider/difficulty filtering, sorting, and pagination.
- **Self-Enrollment & Admin Assignment**: Concurrency-safe student self-enrollment on open certifications and direct admin assignment to active students (including closed certifications).
- **Monotonic Progress Tracking & Timeline**: Atomic MySQL transactions update the enrollment and append immutable `certification_progress_logs` entries with `previous_progress`, `progress_percent`, `current_module`, `completed_modules`, and `note`.
- **Certificate Proof File Upload & Verification**: Students upload PDF, JPG, or PNG certificates (validated by extension, size, and binary magic bytes) or provide verification URLs/references. Assigned mentors and admins preview/download proofs securely via authenticated endpoints and approve or reject with mandatory remarks.
- **Audited Mentor Mapping & Admin Overrides**: Full history for mentor-student assignments (`ended_at`, active uniqueness) and explicit reason-logged admin progress overrides.

---

## 3. Technology Stack

| Layer | Technology |
| --- | --- |
| **Backend** | Go 1.23+, Gin v1.10, `golang-jwt/jwt/v5`, `golang.org/x/crypto` (bcrypt), `go-sql-driver/mysql` |
| **Frontend** | React 18, Vite 6, React Router DOM 7, Tailwind CSS 3 |
| **Database** | MySQL 8.0+ (InnoDB, `CHECK` constraints, generated unique active keys, transactions) |
| **Testing** | Go `testing`, `go-sqlmock`, MySQL E2E integration tests, Vitest + React Testing Library |
| **Deployment** | Multi-stage Dockerfiles, `docker-compose.yml`, Nginx SPA reverse-proxy/static server |

---

## 4. Architecture

See [docs/architecture.md](docs/architecture.md) for detailed diagrams and layer responsibilities.

```text
React SPA (ProtectedRoute + Role Workspaces + Centralized API Client)
   │  Authorization: Bearer <HS256 JWT>
   ▼
Go + Gin API (SecurityHeaders, CORS, RateLimit, MaxBodyBytesForPaths, Authenticate, RequireRoles)
   │
   ▼
Services (Auth, Certification, Enrollment, Workflow State Machine, ProofStorage, Management)
   │
   ├──► MySQL 8.0+ Repositories (Parameterized SQL, Transactions, FOR UPDATE row locks)
   └──► Non-Public Proof Storage Directory (PROOF_UPLOAD_DIR)
```

---

## 5. Repository Structure

```text
online-certifications-tracker/
├── .env.example
├── .github/workflows/ci.yml            # Automated Go, MySQL, Vitest & Vite CI
├── docker-compose.yml                  # MySQL + Backend + Frontend + persistent volumes
├── README.md
├── backend/
│   ├── cmd/server/main.go              # Server startup, timeouts, graceful shutdown
│   ├── internal/
│   │   ├── config/                     # Environment loading & security validation
│   │   ├── database/                   # MySQL pool & TLS connection
│   │   ├── handlers/                   # Gin HTTP handlers + sqlmock/upload tests
│   │   ├── middleware/                 # JWT auth, RBAC, CORS, security headers, rate limit
│   │   ├── models/                     # Domain models & centralized workflow state machine
│   │   ├── repositories/               # Parameterized MySQL queries & integration tests
│   │   ├── routes/                     # Route registration & E2E MySQL compliance test
│   │   └── services/                   # Business logic, bcrypt, JWT, ProofStorage
│   ├── Dockerfile
│   └── go.mod
├── database/
│   ├── schema.sql                      # Complete MySQL 8.0+ schema
│   ├── seed.sql                        # Idempotent dev seed data
│   ├── production_user.sql             # Least-privilege MySQL runtime user template
│   └── migrations/                     # Ordered migrations 001..007
├── docs/
│   ├── api-demos.md                    # Reproducible curl demonstrations
│   ├── architecture.md                 # System & security architecture
│   ├── database-design.md              # ER diagram, constraints, migration & rollback guide
│   ├── demo-video-script.md            # 5–8 minute recording script
│   ├── manual-testing.md               # QA manual verification checklist
│   └── requirements-traceability.md    # Requirement-to-test traceability matrix
└── frontend/
    ├── src/
    │   ├── components/                 # ProtectedRoute, ProofActions, UI primitives
    │   ├── context/                    # AuthContext, ToastContext
    │   ├── layouts/                    # Responsive DashboardLayout
    │   ├── pages/                      # Admin, Mentor, Student, Auth & Profile pages
    │   ├── services/                   # Centralized fetch/blob API client & domain modules
    │   ├── test/                       # Vitest unit & workflow tests
    │   └── utils/                      # Auth storage & XSS-safe formatters
    ├── Dockerfile
    ├── nginx.conf
    └── package.json
```

---

## 6. Prerequisites

- **Go**: 1.23 or higher
- **Node.js**: 20+ (tested with Node 22/24) and `npm`
- **MySQL**: 8.0.16+ (InnoDB + `CHECK` constraints + generated columns)
- **Docker & Docker Compose** (optional, for containerized startup)

---

## 7. MySQL Installation

Install MySQL Community Server 8.0+ for your OS (or run the official `mysql:8.0` container via Docker Compose) and ensure the `MySQL80` / `mysqld` service is running on port `3306`.

---

## 8. Database Creation

Initialize the database and all tables, constraints, and indexes using `database/schema.sql`:

```powershell
mysql --user=root --password --execute="source database/schema.sql"
```

---

## 9. Migration Instructions

- **Fresh database**: Run `database/schema.sql` directly. Migrations `006` and `007` are also safe/idempotent to run on a fresh schema.
- **Existing older database**: Back up first (`mysqldump --single-transaction ...`), then apply `database/migrations/001_certification_management.sql` through `007_proof_file_uploads.sql` in numeric order. See [docs/database-design.md](docs/database-design.md) for rollback guidance.

---

## 10. Seed Instructions

Load reproducible, idempotent sample data (2 admins, 2 mentors, 3 students, mentor mappings, Coursera/NPTEL/LinkedIn Learning/Internal Institute certifications, and enrollments across all 5 states):

```powershell
mysql --user=root --password --database=online_certifications_tracker --execute="source database/seed.sql"
```

Re-running `database/seed.sql` uses `INSERT IGNORE` and will not create duplicate active records.

---

## 11. Backend Setup

```powershell
Copy-Item .env.example backend\.env
# Edit backend\.env with your MySQL credentials and a unique 32+ byte JWT_SECRET
Set-Location backend
go mod download
go run ./cmd/server
```

Verify health: `GET http://localhost:8080/api/health` → `{"database":"connected","message":"API is running","success":true}`.

---

## 12. Frontend Setup

```powershell
Set-Location frontend
npm ci
npm run dev
```

Open `http://localhost:5173`. Set `frontend/.env` (`VITE_API_BASE_URL=http://localhost:8080/api`) if your backend port differs.

---

## 13. Environment Variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `DB_HOST` | Yes | — | MySQL hostname |
| `DB_PORT` | No | `3306` | MySQL TCP port |
| `DB_USER` | Yes | — | MySQL username |
| `DB_PASSWORD` | No | `""` | MySQL password |
| `DB_NAME` | Yes | — | MySQL database name |
| `DB_CONNECT_TIMEOUT` | No | `5s` | Startup ping & dial timeout |
| `DB_TLS` | No | `false` | MySQL TLS mode (`false`, `true`, `skip-verify`, `preferred`) |
| `APP_PORT` / `PORT` | No | `8080` | Backend HTTP port (`APP_PORT` takes precedence) |
| `APP_ENV` | No | `development` | `development` or `production` |
| `JWT_SECRET` | Yes | — | HS256 signing secret (min 32 bytes, non-placeholder) |
| `CORS_ALLOWED_ORIGINS` | Prod | `http://localhost:5173,http://127.0.0.1:5173` | Comma-separated explicit origins (wildcard `*` rejected in production) |
| `PROOF_UPLOAD_DIR` | No | `data/proofs` | Non-public directory for uploaded certificate proofs |
| `PROOF_MAX_BYTES` | No | `5242880` | Max certificate upload size in bytes (5 MiB default) |
| `VITE_API_BASE_URL` | Frontend | `http://localhost:8080/api` | API base URL compiled into Vite bundle |

---

## 14. Development Startup

1. Start MySQL 8.0 and run `schema.sql` + `seed.sql`.
2. Terminal 1: `cd backend && go run ./cmd/server`
3. Terminal 2: `cd frontend && npm run dev`
4. Visit `http://localhost:5173`.

---

## 15. Docker Startup

```bash
cp .env.example .env
# Set strong DB_PASSWORD, MYSQL_ROOT_PASSWORD, JWT_SECRET (32+ chars), CORS_ALLOWED_ORIGINS=http://localhost:3000
docker compose config
docker compose up -d --build
```

Services start in order (`mysql` healthy -> `backend` healthy -> `frontend` on `http://localhost:3000`), with persistent volumes `mysql_data` and `proof_uploads`.

---

## 16. API Endpoint Reference

See [docs/api-demos.md](docs/api-demos.md) for full curl examples.

| Method & Endpoint | Access | Purpose |
| --- | --- | --- |
| `GET /api/health` | Public | API & MySQL health check |
| `POST /api/auth/register` | Public (rate-limited) | Register student account |
| `POST /api/auth/login` | Public (rate-limited) | Authenticate & issue HS256 JWT |
| `GET /api/auth/me` | Authenticated | Current user profile |
| `PATCH /api/auth/me` | Authenticated | Update display name |
| `POST /api/auth/change-password` | Authenticated | Update password |
| `GET /api/certifications` | Public / Student (active+open) / Admin | List & filter certifications |
| `GET /api/certifications/:id` | Public / Admin (`inactive`) | Certification details |
| `POST /api/certifications` | Admin | Create certification |
| `PUT /api/certifications/:id` | Admin | Update certification / toggle `enrollment_open` |
| `PATCH /api/certifications/:id/status` | Admin | Set active (`1`) / inactive (`0`) |
| `DELETE /api/certifications/:id` | Admin | Soft delete (`status = 0`) |
| `POST /api/certifications/:id/enroll` | Student (self) / Admin (`user_id`) | Enroll or assign student (`0%`, `enrolled`) |
| `GET /api/enrollments/me` | Student | List active enrollments |
| `GET /api/enrollments/history` | Student | List enrollment history |
| `GET /api/enrollments/:id` | Owner / Assigned Mentor / Admin | Enrollment details |
| `PUT /api/enrollments/:id/progress` | Student Owner | Monotonic progress update + log append |
| `GET /api/enrollments/:id/logs` | Owner / Assigned Mentor / Admin | Chronological progress history |
| `POST /api/enrollments/:id/proof` & `/submit` | Student Owner (at `100%`) | Upload PDF/JPG/PNG or submit proof URL/ref (`submitted`) |
| `GET /api/enrollments/:id/verifications` | Owner / Assigned Mentor / Admin | Verification attempts for enrollment |
| `GET /api/verifications/pending` | Mapped Mentor / Admin | Pending verification queue |
| `GET /api/verifications/history` | Mapped Mentor / Admin | Audited decision history |
| `GET /api/verifications/:id` | Owner / Assigned Mentor / Admin | Single verification record |
| `GET /api/verifications/:id/proof` | Owner / Assigned Mentor / Admin | Secure preview/download of uploaded proof file |
| `POST /api/verifications/:id/approve` | Assigned Mentor / Admin | Approve proof -> `verified` |
| `POST /api/verifications/:id/reject` | Assigned Mentor / Admin | Reject proof with mandatory `reason` -> `rejected` |
| `PUT /api/admin/enrollments/:id/progress` | Admin | Audited progress override with mandatory `reason` |
| `GET /api/admin/enrollments`, `/users`, `/dashboard`, `/mentor-assignments` | Admin | Platform administration endpoints |
| `GET /api/mentor/dashboard`, `/students`, `/students/:id` | Mentor | Mentor workspace endpoints |

*(Compatibility aliases under `/api/certs/...` are also mounted.)*

---

## 17. Role Permissions

| Capability | Admin | Mentor / Faculty | Student |
| --- | --- | --- | --- |
| Certification catalog CRUD & open/close | Yes | No | Read active+open |
| Self-enroll in open certification | No | No | Yes |
| Assign student to active certification | Yes | No | No |
| Update own progress & upload proof | No | No | Yes (owner only) |
| View progress logs & download proof | All | Assigned students only | Own only |
| Approve / reject submitted proof | All | Assigned students only | No |
| Manage users & mentor assignments | Yes | No | No |

---

## 18. Workflow Explanation

1. **Enrolled (`0%`)**: Created by student self-enrollment or admin assignment.
2. **In Progress (`1%–100%`)**: First progress update `> 0%` transitions `enrolled` -> `in_progress`. Progress cannot decrease, and every update appends an immutable `certification_progress_logs` row inside a MySQL transaction.
3. **Submitted**: At `100%`, the student uploads a valid PDF/JPG/PNG certificate (or URL/reference). Status transitions `in_progress` -> `submitted`; double submission returns `409`.
4. **Verified**: An assigned mentor or admin approves the submission -> `verified` (terminal, read-only).
5. **Rejected -> Resubmitted**: An assigned mentor or admin rejects with a mandatory remark -> `rejected`. The student corrects proof/progress and resubmits -> `submitted`.

---

## 19. Demo Accounts (Development Only)

All local development accounts in `database/seed.sql` use the password **`password`**. **Change or remove these accounts before any production or shared deployment** (`APP_ENV=production` automatically blocks `@example.test` logins).

| Role | Email | Password | Notes |
| --- | --- | --- | --- |
| **Admin** | `avery.admin@example.test` | `password` | Primary admin |
| **Admin** | `jordan.admin@example.test` | `password` | Secondary admin |
| **Mentor** | `morgan.mentor@example.test` | `password` | Mapped to Casey & Taylor |
| **Mentor** | `riley.mentor@example.test` | `password` | Mapped to Quinn |
| **Student** | `casey.student@example.test` | `password` | Has `in_progress` & `submitted` enrollments |
| **Student** | `taylor.student@example.test` | `password` | Has `verified` & `in_progress` enrollments |
| **Student** | `quinn.student@example.test` | `password` | Has `enrolled` & `rejected` enrollments |

---

## 20. Test Commands

### Backend Unit, Security, Workflow & Upload Tests
```powershell
Set-Location backend
gofmt -l .
go vet ./...
go test -count=1 ./...
```

### Backend MySQL Integration & E2E Suite
Requires `backend/.env` pointing to a running MySQL 8.0+ database initialized with `schema.sql` and `seed.sql`:
```powershell
Set-Location backend
$env:MYSQL_INTEGRATION = "1"
go test -p 1 -v -count=1 ./internal/repositories ./internal/routes -run 'TestMySQL'
```

### Frontend Tests & Production Build
```powershell
Set-Location frontend
npm ci
npm test
npm run build
```

---

## 21. Troubleshooting

- **`JWT_SECRET must not use a placeholder value`**: Replace `replace_with_at_least_32_random_bytes` in `backend/.env` with a unique 32+ character secret.
- **`CORS_ALLOWED_ORIGINS must configure at least one explicit origin in production`**: Set `CORS_ALLOWED_ORIGINS=http://localhost:3000` (or your domain) when `APP_ENV=production`.
- **Uploads fail with permission denied in Docker**: Ensure `proof_uploads` volume is writable by container user `appuser` (handled in `backend/Dockerfile`).
- **401 after deactivating a user**: Expected behavior — `Authenticate` checks MySQL `status = 1` on every request so deactivated accounts lose access immediately.

---

## 22. Security Notes

- Passwords are never returned in API responses and are hashed with `bcrypt.DefaultCost`.
- Server-controlled fields (`user_id`, `student_id`, `verified_by`, `enrollment_status`) are never trusted from client request bodies for ownership or state transitions.
- Uploaded proof files are validated by extension, size, and binary magic bytes (`%PDF-`, JPEG, PNG), stored under random hex filenames in a non-public directory, and served only after ownership/mentor-mapping authorization with `X-Content-Type-Options: nosniff`.
- All MySQL queries use parameterized placeholders (`?`).
- Authentication endpoints are IP-rate-limited (`20/min`).
