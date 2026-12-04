# Online Certifications Tracker

A campus portal for students to discover and track online certifications, update progress, submit completion proof, and receive mentor verification.

## Technology

- **Backend:** Go, Gin, JWT authentication and certification management APIs
- **Frontend:** React, Vite, Tailwind CSS 3
- **Database:** MySQL 8.0+

## Prerequisites

- MySQL 8.0.16 or later (enforced `CHECK` constraints require MySQL 8.0.16+)
- Go 1.23 or later
- Node.js 18 or later and npm

## Database setup

From the repository root, initialize the database and tables, then load the development seed data. MySQL prompts for the password of the account running each command:

```powershell
mysql --user=root --password --execute="source database/schema.sql"
mysql --user=root --password --database=online_certifications_tracker --execute="source database/seed.sql"
```

The schema creates `online_certifications_tracker` if it does not exist. The MySQL account needs permission to create the database and its tables. Seed the database once; the seed inserts fixed sample records and is not intended to be run repeatedly.

For databases initialized with an earlier schema, apply the migrations in order: `database/migrations/001_certification_management.sql`, `database/migrations/002_enrollment_lifecycle.sql`, `database/migrations/003_progress_verification.sql`, `database/migrations/004_mentor_admin_management.sql`, then `database/migrations/005_legacy_verification_submissions.sql`. The final migration imports existing submitted/verified `proof_file` references into the verification history and moves 100% in-progress records to pending completion. Do not apply these migrations after initializing a fresh database from the current `database/schema.sql`.

Create local configuration from the example and replace its placeholders:

```powershell
Copy-Item .env.example backend/.env
```

The backend loads `backend/.env` when started from the `backend` directory. Configuration uses `APP_PORT`, `APP_ENV`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, and `JWT_SECRET`. `DB_CONNECT_TIMEOUT` optionally sets the database connection and startup ping timeout (default `5s`). Keep real credentials and secrets only in local environment configuration.

`JWT_SECRET` must contain at least 32 bytes of cryptographically random secret material. Generate one locally, for example with `openssl rand -base64 32`, and store it only in `backend/.env`. The example value is a placeholder, not a production secret.

Run the backend from its module directory:

```powershell
Set-Location backend
go mod tidy
go test ./...
go run ./cmd/server
```

The server checks MySQL connectivity before listening. Confirm it is ready at `http://localhost:8080/api/health` (replace `8080` if `APP_PORT` differs). The endpoint reports `database: "connected"` only after a successful database ping.

## Authentication API (Stage 4)

All endpoints are under `/api/auth`. Registration accepts only a name, email, and password; submitted role fields are ignored and new users receive the `student` role. Names are trimmed, emails are trimmed and lowercased, and passwords must contain 8–72 bytes (bcrypt's maximum is 72 bytes). Email is unique according to the existing MySQL constraint. No schema migration is required.

### Register

`POST /api/auth/register` — returns `201 Created`, `400 Bad Request` for invalid input, or `409 Conflict` for an existing email.

```json
{
  "name": "Test Student",
  "email": "student@example.com",
  "password": "SecurePassword123"
}
```

```json
{
  "message": "Registration successful",
  "user": {
    "id": 8,
    "name": "Test Student",
    "email": "student@example.com",
    "role": "student"
  }
}
```

### Log in

`POST /api/auth/login` — returns a signed HS256 JWT on success. Invalid credentials and disabled accounts use the same `401 Unauthorized` response. Tokens expire after 24 hours.

```json
{
  "email": "student@example.com",
  "password": "SecurePassword123"
}
```

The response contains `message`, `token`, and a safe `user` object. It never contains the password or its hash.

### Current user

`GET /api/auth/me` requires a valid token and returns the latest user record. Include the token in the request header:

```http
Authorization: Bearer <JWT_TOKEN>
```

The response's user object contains `id`, `name`, `email`, `role`, and active `status`; disabled or deleted accounts cannot use the endpoint.

### Roles

The supported roles are `student`, `mentor`, and `admin`. Authentication and reusable role-authorization middleware are available for route groups. `/api/auth/me` is available to all authenticated roles; certification management operations require an admin token.

### Testing with Postman

1. Send the registration JSON above to `POST http://localhost:8080/api/auth/register`.
2. Send the login JSON above to `POST http://localhost:8080/api/auth/login`, then copy `token`.
3. Send `GET http://localhost:8080/api/auth/me` with `Authorization` set to `Bearer <copied token>`.

The sample addresses above are examples only. Do not place a real JWT secret in Postman requests, frontend variables, source files, or documentation.

## Certification API (Stage 5)

The public catalogue exposes active certifications at `/api/certifications`. It supports `page`, `page_size` (maximum 100), `search`, `category`, `provider`, `difficulty`, `sort` (`name` or `created_at`), and `order` (`asc` or `desc`) query parameters. Inactive certifications are hidden from public listings and details; only admins can request `status=inactive` with an admin bearer token.

Creating, updating, changing status, or deactivating a certification requires an admin token. Certification data includes title, description, provider, category, difficulty (`beginner`, `intermediate`, or `advanced`), duration in hours, skills, optional URL and image URL, enrollment availability, and status. `DELETE` soft-deactivates the certification so enrollment and progress history is retained. Full request examples are in [docs/api-demos.md](docs/api-demos.md).

## Enrollment API (Stage 6)

All enrollment endpoints require a bearer token. Students can enroll in active certifications that have enrollment open; the student ID always comes from the authenticated token. `POST /api/enrollments` accepts `certification_id` and returns `409 Conflict` for an existing active enrollment. A database unique key and a certification-row transaction lock make duplicate submissions safe under concurrency.

Students can list active enrollments at `GET /api/enrollments/me` and all their records, including cancelled and completed history, at `GET /api/enrollments/history`. Both accept `page` and `page_size` (maximum 100). `GET /api/enrollments/:id` allows students to read their own records, assigned mentors to read mapped students' records, and admins to read any record.

`PATCH /api/enrollments/:id/status` permits students to move `enrolled` to `in_progress`, or cancel/withdraw eligible active enrollments. Verification decisions must use the audited verification endpoints below; the status endpoint cannot approve or reject a submission. Cancelled and withdrawn records are soft-deactivated and remain available in history.

## Progress and certification verification (Stage 7)

Students can append a progress update with `POST /api/enrollments/:id/progress`. Updates support `progress_percent` (0–100), `current_module`, `completed_modules`, and `note`. Percentages cannot decrease; enrollment state and an immutable history row are written in one transaction. When progress reaches 100%, the enrollment becomes `pending_completion`, not completed. `GET /api/enrollments/:id/progress` returns the chronologically ordered history to the owning student, an assigned mentor, or an admin.

At 100%, the student submits either `proof_url` (absolute HTTP(S) URL) or `proof_reference` with `POST /api/enrollments/:id/proof`. Uploads are not supported. Each submission is retained in `certification_verifications` and changes the enrollment to `submitted`; it is not considered complete until an authorized reviewer approves it.

- `GET /api/verifications/pending` lists pending submissions for the authenticated mentor's assigned students, or all pending submissions for an admin.
- `GET /api/verifications/:id` retrieves proof for the owning student, assigned mentor, or admin.
- `POST /api/verifications/:id/approve` approves a pending submission.
- `POST /api/verifications/:id/reject` requires a non-empty `{"reason":"..."}`.

Approval/rejection, reviewer identity, timestamp, and rejection reason are retained with each submission. Transactions lock the request and enrollment to prevent competing or repeated decisions. A rejected enrollment may submit new proof; old submissions and decisions remain in history. Only `verified` enrollments are reported as completed.

See [docs/api-demos.md](docs/api-demos.md) for request examples. To run opt-in MySQL integration tests from `backend/` against a configured database with the current schema, set `$env:MYSQL_INTEGRATION = "1"` and run `go test ./internal/repositories -run 'TestMySQL(ConcurrentEnrollment|ProgressAndVerificationWorkflow)' -count=1`.

## Mentor and administrator APIs (Stage 8)

All management routes require a bearer token. Authentication reloads the account from MySQL on every request; deactivated accounts and tokens whose role no longer matches the account are rejected immediately.

Admins can manage student/mentor assignments at `/api/admin/mentor-assignments`. `POST` accepts `mentor_id` and `student_id`; reassigning a student ends the former assignment and creates a new history row. Repeating the current assignment returns `409`. `GET` lists active and ended history, and `DELETE /api/admin/mentor-assignments/:id` ends an active assignment without deleting its record. One active mentor is allowed per student.

`GET /api/mentor/dashboard` reports actual assignment, account, enrollment, and pending Stage 7 verification counts, plus recent progress and students needing attention. `GET /api/mentor/students` lists assigned active students; `/api/mentor/students/:id` returns their profile, active enrollment progress, recent activity, and proof/review history. Mentors can access enrollment progress history through `GET /api/enrollments/:id/progress` and review proofs through the Stage 7 `/api/verifications` endpoints. All student data is scoped to the mentor's active assignment.

Admins can retrieve MySQL-backed counts and recent activity from `GET /api/admin/dashboard`; search/filter users with `GET /api/admin/users?search=casey&role=student`; and view safe user details at `/api/admin/users/:id`. `PATCH /api/admin/users/:id/status` accepts `{"status":0}` to deactivate or `{"status":1}` to reactivate. `PATCH /api/admin/users/:id/role` accepts `student`, `mentor`, or `admin`. Admins cannot change their own role or deactivate themselves, remove the last active admin, or change roles for users with active mentor assignments. All admin endpoints reject non-admin roles.

Apply `database/migrations/004_mentor_admin_management.sql` after migrations 001–003 when upgrading an existing database. It converts mentor mappings to soft-ended assignment history and keeps the newest existing mapping active per student; a fresh installation receives the same schema from `database/schema.sql`.

Manual examples and role/access checks are in [docs/api-demos.md](docs/api-demos.md).

### Backend test commands

From `backend/`, run `go test ./...`, `go test -race ./...`, `go vet ./...`, and `go build ./...`. Unit and HTTP tests use SQL mocks; the health endpoint's actual database connectivity still requires a running MySQL server.

All seed accounts use a bcrypt-compatible hash for the development-only password `password`. Seed users are:

- Admin: `avery.admin@example.test`, `jordan.admin@example.test`
- Mentor: `morgan.mentor@example.test`, `riley.mentor@example.test`
- Student: `casey.student@example.test`, `taylor.student@example.test`, `quinn.student@example.test`

Do not use the seed credentials outside a disposable local database. Change or remove them before any shared or deployed use. The seed stores hashes, never plaintext passwords.

## Database design and application requirements

- User accounts have unique emails and `student`, `mentor`, or `admin` roles. Passwords are stored only as hashes.
- Certifications, enrollments, and users use `status = 1` for active and `status = 0` for soft-deleted/inactive records.
- A generated nullable key and unique index prevent duplicate **active** student/certification enrollments, while allowing a new enrollment after the earlier enrollment is soft-deleted.
- Mentor assignments are soft-ended and retain their history; a generated nullable key permits at most one active mentor per student.
- Foreign keys use `RESTRICT` deletion behavior to preserve enrollment and audit history. Normal application operations must update soft-delete status rather than physically delete certifications or enrollments.
- Filter inactive records (`status = 1`) from normal application queries. The schema provides relationships and constraints; role checks and authenticated identity checks remain application responsibilities.
- Student identity, certification `created_by`, progress-log `created_by`, and `verified_by` must be derived from the authenticated JWT principal, not request-body values. The application must also enforce that only authorized mentors/admins verify enrollments and that mentor/student mappings are respected.
- Every progress change must update the enrollment and append its corresponding `certification_progress_logs` row in the same database transaction. A rollback must undo both writes.
- Verification submissions preserve proof, reviewer, decision timestamp, and rejection reason. Only an assigned mentor or admin can decide a pending submission.

## Project structure

```text
backend/                 Go + Gin API foundation and MySQL connection
frontend/                React + Vite scaffold
database/
  schema.sql             MySQL database, tables, indexes, and constraints
  seed.sql               Local development accounts and sample records
docs/
  api-demos.md           Reserved for API examples
```

Vite only exposes variables prefixed with `VITE_` to browser code. Never put database credentials, JWT secrets, or other secrets in `VITE_` variables. The frontend scaffold can be run with:

```powershell
Set-Location frontend
npm install
npm run dev
```

The backend provides configuration, MySQL connectivity, CORS, graceful shutdown, `GET /api/health`, Stage 4 authentication, and Stage 5 certification management APIs. The frontend remains a scaffold; certification-related UI components have not yet been added.
