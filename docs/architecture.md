# System Architecture

## 1. High-Level Overview

Online Certifications Tracker is a three-tier web application structured around strict separation of concerns:

```mermaid
flowchart LR
    Client["React 18 + Vite SPA\nProtected Routes & Role Dashboards"]
    API["Go + Gin HTTP API\nSecurity Headers, CORS, Rate Limit, JWT Auth & RBAC"]
    Svc["Domain Services\nValidation, Workflow State Machine, Proof Storage"]
    Repo["MySQL Repositories\nParameterized SQL, Transactions, Row Locks"]
    DB[("MySQL 8.0+ InnoDB\nConstraints, Generated Active Keys, Audit Logs")]
    FS[("Private Proof Storage\nNon-public Disk / Volume")]

    Client -->|"REST / JSON / Multipart + Bearer JWT"| API
    API --> Svc
    Svc --> Repo
    Svc --> FS
    Repo --> DB
```

---

## 2. Backend Layered Architecture (`backend/`)

- **Entrypoint (`cmd/server/main.go`)**: Loads validated configuration, opens the MySQL connection pool, applies HTTP server timeouts (`ReadHeaderTimeout: 5s`, `ReadTimeout: 15s`, `WriteTimeout: 30s`, `IdleTimeout: 60s`), and handles graceful shutdown on `SIGINT`/`SIGTERM`.
- **Configuration (`internal/config`)**: Validates required DB credentials, rejects weak/placeholder `JWT_SECRET`, enforces explicit `CORS_ALLOWED_ORIGINS` (no `*` wildcard) in `production`, and configures `PROOF_UPLOAD_DIR` / `PROOF_MAX_BYTES`.
- **Middleware (`internal/middleware`)**:
  - `SecurityHeaders`: Sets `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`, `Content-Security-Policy`, and HTTPS `Strict-Transport-Security`.
  - `CORSWithOrigins`: Explicit origin allowlist.
  - `MaxBodyBytesForPaths`: Enforces 1 MiB body limit on JSON endpoints and bounded upload limit (`PROOF_MAX_BYTES + 1 MiB`) only on `/proof` and `/submit` endpoints.
  - `RateLimit`: Per-IP sliding window rate limiter (`20 req/min`) on `/api/auth/login` and `/api/auth/register`.
  - `Authenticate` & `RequireRoles`: Verifies HS256 JWT signature and expiration, then loads the user from MySQL on every request so deactivated accounts (`status = 0`) and role changes take effect immediately.
- **Handlers (`internal/handlers`)**: Parse path IDs (`400` on missing/zero/non-numeric), bind JSON or multipart payloads, delegate to services, and map typed domain errors to consistent HTTP status codes (`400`, `401`, `403`, `404`, `409`, `413`, `422`, `500`) without leaking SQL errors or stack traces.
- **Services (`internal/services`)**:
  - `AuthService` & `password.go`: Bcrypt hashing (8–72 bytes), HS256 JWT issuance/verification (24h expiry).
  - `CertificationService`: Validates catalog inputs (title, provider, category, difficulty, duration, skills, HTTP/HTTPS URLs).
  - `EnrollmentService`: Enforces ownership (`student_id == actorID`), mentor mapping checks (`mentor_student_mapping.status = 1`), and admin assignment authorization.
  - `ProgressVerificationService`: Enforces progress validation, proof validation, and verification decision authorization.
  - `ProofStorage`: Validates uploaded PDF/JPG/PNG files by extension, size limit, and binary magic bytes (`http.DetectContentType` + magic header), stores under server-generated random filenames outside public web roots, and blocks path traversal.
- **Centralized State Machine (`internal/models/workflow.go`)**:

```mermaid
stateDiagram-v2
    [*] --> enrolled: Student enrolls or Admin assigns (0%)
    enrolled --> in_progress: First progress update > 0%
    in_progress --> in_progress: Monotonic progress update (<= 100%)
    in_progress --> submitted: Submit valid proof at 100%
    submitted --> verified: Assigned Mentor or Admin approves
    submitted --> rejected: Assigned Mentor or Admin rejects (mandatory remark)
    rejected --> rejected: Student corrects progress/modules
    rejected --> submitted: Student resubmits corrected proof
    verified --> [*]: Read-only terminal state
```

- **Repositories (`internal/repositories`)**: Use parameterized SQL queries (`?` placeholders) exclusively, `FOR UPDATE` row locks inside `sql.Tx` transactions for enrollments, progress updates + log appends, proof submissions, mentor reassignments, and verification decisions.

---

## 3. Frontend Architecture (`frontend/`)

- **Centralized API Client (`src/services/api.js`)**: Attaches `Authorization: Bearer <token>`, enforces request timeouts (`15s`), supports JSON and `FormData` multipart uploads, provides `apiFetchBlob` for authenticated proof previews/downloads, and triggers global session cleanup on `401`.
- **Auth State (`src/context/AuthContext.jsx`) & Route Guards (`src/components/ProtectedRoute.jsx`)**: Hydrates user identity from `/api/auth/me` on load rather than trusting client-stored roles.
- **Role Workspaces (`src/pages/`)**:
  - **Admin**: Dashboard, Certification Catalog CRUD + Open/Close Enrollment + Soft Delete + Student Assignment (`AdminCertificationsPage.jsx`), Enrollment Management & Audited Progress Override (`AdminEnrollmentsPage.jsx`), User Management (`AdminUsersPage.jsx`), Mentor Assignment Management (`AdminMentorsPage.jsx`), Verification Centre.
  - **Student**: Dashboard, Catalogue Discovery & Self-Enrollment (`StudentCataloguePage.jsx`), My Certifications (`StudentCertificationsPage.jsx`), Enrollment Detail with Monotonic Progress Updates, Certificate File/URL Proof Upload, and Chronological Progress Timeline (`StudentEnrollmentDetailPage.jsx`).
  - **Mentor**: Dashboard, Assigned Students (`MentorStudentsPage.jsx`), Student Detail (`MentorStudentDetailPage.jsx`), Verification Centre with Proof Preview/Download, Progress Logs Inspection, Approve, and Reject with Mandatory Remark (`MentorVerificationCentrePage.jsx`).
