# Online Certifications Tracker

A campus portal for students to discover and track online certifications, update progress, submit completion proof, and receive mentor verification.

## Technology

- **Backend:** Go, Gin, JWT authentication (API implementation is not part of this stage)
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

The supported roles are `student`, `mentor`, and `admin`. Authentication and reusable role-authorization middleware are available for route groups. This stage has no certification or other role-specific feature endpoints; `/api/auth/me` is available to all authenticated roles.

### Testing with Postman

1. Send the registration JSON above to `POST http://localhost:8080/api/auth/register`.
2. Send the login JSON above to `POST http://localhost:8080/api/auth/login`, then copy `token`.
3. Send `GET http://localhost:8080/api/auth/me` with `Authorization` set to `Bearer <copied token>`.

The sample addresses above are examples only. Do not place a real JWT secret in Postman requests, frontend variables, source files, or documentation.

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
- Foreign keys use `RESTRICT` deletion behavior to preserve enrollment and audit history. Normal application operations must update soft-delete status rather than physically delete certifications or enrollments.
- Filter inactive records (`status = 1`) from normal application queries. The schema provides relationships and constraints; role checks and authenticated identity checks remain application responsibilities.
- Student identity, certification `created_by`, progress-log `created_by`, and `verified_by` must be derived from the authenticated JWT principal, not request-body values. The application must also enforce that only authorized mentors/admins verify enrollments and that mentor/student mappings are respected.
- Every progress change must update the enrollment and append its corresponding `certification_progress_logs` row in the same database transaction. A rollback must undo both writes.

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

The backend provides configuration, MySQL connectivity, CORS, graceful shutdown, `GET /api/health`, Stage 4 authentication, and JWT validation. Certification APIs remain out of scope.
