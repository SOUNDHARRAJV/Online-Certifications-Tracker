# Requirements Traceability Matrix

This document maps every IECC Software Developer assignment requirement to its verified implementation files, executed tests, and compliance status.

## Classifications

- **PASS**: Implemented in source code and verified by executed automated tests in this repository.
- **PARTIAL**: Implemented and statically validated, with live runtime execution pending external host tooling (e.g. Docker daemon or live MySQL credentials in environment).
- **FAIL**: Missing or non-compliant.

---

## Complete Traceability Mapping

| Requirement | Relevant file | Implementation | Test | Result |
|---|---|---|---|---|
| Go + Gin backend separation of concerns | `backend/cmd/server/main.go`, `backend/internal/routes/routes.go` | Modular routing, middleware, handlers, services, repositories, server timeouts, graceful shutdown | `go vet ./...`, `backend/internal/handlers/*_test.go` | PASS |
| React + Vite frontend with protected routes & centralized API client | `frontend/src/App.jsx`, `frontend/src/components/ProtectedRoute.jsx`, `frontend/src/services/api.js`, `frontend/src/context/AuthContext.jsx` | Role-based routes, JWT hydration via `/api/auth/me`, centralized `apiRequest`/`apiFetchBlob`, 401 logout | `frontend/src/test/api.test.js`, `auth.test.jsx`, `workflows.test.jsx` | PASS |
| MySQL 8+ InnoDB schema, FKs, CHECKs, unique active keys, soft-delete `status='0'`/`'1'` | `database/schema.sql`, `database/migrations/001..007` | InnoDB tables, FKs (`ON DELETE RESTRICT`), `CHECK` constraints, generated `active_*` unique keys, idempotent `006` & `007` | Static SQL review + `backend/internal/repositories/*_integration_test.go` (`4` `TestMySQL*` skipped without `MYSQL_INTEGRATION=1` / `backend/.env` credentials) | PARTIAL |
| Seed data (2 admin, 2 mentor, 3 student, Coursera/NPTEL/LinkedIn/Internal, all 5 workflow states, idempotent) | `database/seed.sql` | 2 admins, 2 mentors, 3 students, mentor mappings, 11 certs (incl. Coursera, NPTEL, LinkedIn Learning, Internal), all 5 statuses, `INSERT IGNORE` | `database/seed.sql` inspection + `backend/internal/routes/iecc_e2e_mysql_test.go` (`TestMySQLIECCEndToEndCompliance` skipped without `MYSQL_INTEGRATION=1` / `backend/.env`) | PARTIAL |
| Authentication, bcrypt, HS256 JWT, expiry, disabled-user rejection, rate limiting | `backend/internal/services/auth.go`, `password.go`, `middleware/auth.go`, `middleware/security.go` | Bcrypt 8-72B, 24h HS256 JWT, per-request active-user & role lookup, IP rate limit (`20/min`) | `auth_test.go`, `password_test.go`, `middleware/auth_test.go`, `security_test.go` | PASS |
| RBAC & Ownership / IDOR protection (JWT identity, mentor mapping) | `backend/internal/middleware/auth.go`, `services/enrollment.go`, `services/progress_verification.go` | Never trusts body `user_id`/`student_id`; checks owner or `mentor_student_mapping.status=1` or Admin | `enrollment_test.go`, `progress_verification_test.go`, `iecc_requirements_test.go`, `proof_upload_test.go` | PASS |
| Admin certification catalog CRUD (`POST/GET/PUT/DELETE /api/certifications`) + open/close + soft delete | `backend/internal/handlers/certification.go`, `services/certification.go`, `repositories/certification_repository.go` | Full CRUD, URL/duration validation, `enrollment_open` toggle, `DELETE` sets `status=0`, deleted excluded from normal lists | `certification_test.go`, `iecc_requirements_test.go` | PASS |
| Enrollment & assignment (`POST /api/certifications/:id/enroll`, `/api/certs/:id/enroll`, `/api/enrollments`) | `backend/internal/routes/routes.go`, `handlers/enrollment.go`, `repositories/enrollment_repository.go` | Starts at 0% `enrolled`; student requires `enrollment_open=1`; admin validates active student role; DB `FOR UPDATE` + unique key blocks duplicates | `enrollment_test.go`, `iecc_requirements_test.go`, `proof_upload_test.go` | PASS |
| Progress updates & history (`GET /api/enrollments/me`, `:id`, `PUT/POST /api/enrollments/:id/progress`, `GET /api/enrollments/:id/logs`) | `backend/internal/handlers/progress_verification.go`, `repositories/progress_verification_repository.go` | Transactional enrollment update + log insert; 0-100; non-decreasing; first update > 0 moves `enrolled`->`in_progress`; verified read-only; admin override audited | `progress_verification_test.go`, `iecc_requirements_test.go`, `proof_upload_test.go` | PASS |
| Certificate proof upload (PDF/JPG/PNG, MIME+ext+magic bytes, size limit, safe filename, non-public dir, auth download) | `backend/internal/services/proof_storage.go`, `handlers/progress_verification.go`, `routes/routes.go` | Multipart upload + JSON URL/ref; magic-byte check; random hex filename in `PROOF_UPLOAD_DIR`; `GET /api/verifications/:id/proof` auth-gated | `proof_storage_test.go`, `proof_upload_test.go` | PASS |
| Submission & Mentor verification (`POST /api/enrollments/:id/submit`, `GET /api/verifications/pending`, `POST /api/verifications/:id/approve`, `reject`) | `backend/internal/handlers/progress_verification.go`, `repositories/progress_verification_repository.go` | Requires 100% + valid proof; blocks double submit (`409`); mentor scoped to mapped students; `FOR UPDATE` prevents concurrent conflict (`409`); mandatory rejection remark; resubmission after rejection | `progress_verification_test.go`, `iecc_requirements_test.go`, `proof_upload_test.go` | PASS |
| Centralized strict status workflow service | `backend/internal/models/workflow.go`, `backend/internal/services/workflow.go` | Single state-machine function `TransitionEnrollment` used by repositories | `backend/internal/services/workflow_test.go` | PASS |
| Input validation & consistent HTTP error codes (400/401/403/404/409/413) | `backend/internal/handlers/*.go`, `middleware/security.go` | Missing/0/non-numeric IDs -> 400; missing/bad auth -> 401; unauthorized -> 403; missing/soft-deleted -> 404; illegal transition/duplicate -> 409; no SQL error leaks | `handlers/*_test.go` | PASS |
| Frontend Screen A: Admin Certification Catalog | `frontend/src/pages/admin/AdminCertificationsPage.jsx` | List (defaults to active-only), create, edit, soft-delete confirm, open/close enrollment, student assign, loading/empty/toast states | `frontend/src/test/workflows.test.jsx` | PASS |
| Frontend Screen B: Student My Certifications | `frontend/src/pages/student/StudentCataloguePage.jsx`, `StudentCertificationsPage.jsx`, `StudentEnrollmentDetailPage.jsx` | Browse open certs, self-enroll, progress slider/module/note, PDF/JPG/PNG upload + URL/ref, submit, rejection banner, resubmit, read-only verified | `frontend/src/test/workflows.test.jsx` | PASS |
| Frontend Screen C: Student Progress History | `frontend/src/pages/student/StudentEnrollmentDetailPage.jsx` | Chronological timeline with percentage transitions, module, note, timestamp, and visual `Latest Update` vs `Previous Update` badges | `frontend/src/test/workflows.test.jsx` | PASS |
| Frontend Screen D: Mentor Pending Verifications (& Admin access) | `frontend/src/pages/mentor/MentorVerificationCentrePage.jsx`, `MentorStudentDetailPage.jsx`, `frontend/src/components/ProofActions.jsx` | Pending queue, student & cert details, expandable progress logs, authenticated Proof Preview modal & Download, Approve, Reject with mandatory remark | `frontend/src/test/workflows.test.jsx` | PASS |
| Documentation (`README.md`, `architecture.md`, `database-design.md`, `api-demos.md`, `manual-testing.md`, `demo-video-script.md`, `requirements-traceability.md`) | `README.md`, `docs/*.md` | Complete 22-section README + all 6 required docs including 5-8 min demo recording script | File inspection & `api-demos.md` route alignment | PASS |
| Docker & Compose deployment + persistent MySQL & proof storage | `docker-compose.yml`, `backend/Dockerfile`, `frontend/Dockerfile`, `frontend/nginx.conf` | Healthchecked MySQL -> Backend -> Frontend, persistent `mysql_data` and `proof_uploads` volumes, non-root user, CSP allowing `blob:` preview | Static inspection only (`docker.exe` and WSL not installed on verification host: `Wsl/CallMsi/Install/REGDB_E_CLASSNOTREG`) | PARTIAL |
| Automated unit, workflow, IDOR, security, and frontend tests | `backend/internal/**/*_test.go`, `frontend/src/test/*.test.*` | Go unit/handler/workflow/upload/security tests and Vitest UI workflow tests cover mocked/service layers; live MySQL `TestMySQL*` integration suite gated on `MYSQL_INTEGRATION=1` | `gofmt -l .`, `go vet ./...`, `go test -count=1 ./...` (`73` PASS, `5` `TestMySQL*` SKIP), `go build ./...`, `npm ci`, `npm test` (`4` files, `20` tests PASS), `npm run build` | PASS (Unit/Handler/UI) / PARTIAL (Live MySQL) |

---

## Verification Evidence & Environment Scope

### Verified Commands (Observed Outputs)

- **Backend formatting (`gofmt -l .`)**: Exit `0` (zero unformatted files).
- **Backend static analysis (`go vet ./...`)**: Exit `0`.
- **Backend tests (`go test -count=1 ./...`)**: Exit `0` — `73` unit, service, middleware, model, config, sqlmock repository, and HTTP handler tests passed (`config` 5, `database` 1, `handlers` 36, `middleware` 7, `models` 2, `repositories` 12, `services` 10); `5` live-MySQL integration tests (`TestMySQLConcurrentEnrollment`, `TestMySQLStage8AssignmentsAndDashboardMetrics`, `TestMySQLProgressAndVerificationWorkflow`, `TestMySQLStage11ProfileDashboardAndVerificationHistory`, `TestMySQLIECCEndToEndCompliance`) were skipped because `MYSQL_INTEGRATION=1` and `backend/.env` DB credentials were not provided.
- **Backend build (`go build ./...`)**: Exit `0` when VCS metadata outside the worktree is accessible (unsandboxed, or with `-buildvcs=false` when `.git` worktree pointer is outside sandbox).
- **Frontend dependencies, tests, and build (`npm ci`, `npm test`, `npm run build`)**: All exited `0`; Vitest ran `4` files / `20` tests (`utils.test.js` 4, `api.test.js` 3, `auth.test.jsx` 3, `workflows.test.jsx` 10) with `20` passing; Vite transformed `78` modules.

### Environment Blockers Not Executed Locally

1. **Live MySQL 8.0 Migrations (`001`–`007`), `seed.sql`, and `MYSQL_INTEGRATION=1`**: Windows service `MySQL80` is listening on `127.0.0.1:3306`, but `backend/.env` and DB credentials were absent from the environment, so clean schema/migration execution and live-DB `TestMySQL*` / curl E2E runs were not executed.
2. **Docker Compose Runtime**: Docker Desktop (`docker.exe`) and WSL are not installed on the verification host (`REGDB_E_CLASSNOTREG`).
3. **GitHub Remote Push**: `git push -u origin complete_iecc_compliance` failed with exit `128` (`fatal: could not read Username for 'https://github.com': terminal prompts disabled`) because no non-interactive GitHub credential helper, token, `gh` CLI, or SSH key is configured.
