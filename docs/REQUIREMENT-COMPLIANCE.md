# IECC Requirement Compliance & Traceability Matrix

> **Note on source specification:** The original 5-page PDF binary was not attached inside this repository workspace. Every requirement below is traced directly against the authoritative IECC specification items provided in the assignment brief (Phases 2–9) and verified against the implemented codebase and executed test suites.

---

## 1. Technology Stack & Architecture

| Brief Section / PDF Ref | Exact Requirement | Source File & Implementation | Test Covering Requirement | Actual Test Result | Status |
| --- | --- | --- | --- | --- | --- |
| Phase 2.A (PDF file not in workspace) | Backend in Go + Gin; Frontend in React; Database in MySQL 8.0+; JWT auth; Student/Mentor/Admin roles | `backend/go.mod`, `backend/cmd/server/main.go`, `frontend/package.json`, `database/schema.sql` | `go test -p 1 -count=1 ./...`, `npm test`, `npm run build` | Backend unit + MySQL integration pass; 14/14 Vitest tests pass; Vite build succeeds | PASS |

---

## 2. Authentication, Ownership & IDOR Security (30 Marks)

| Brief Section / PDF Ref | Exact Requirement | Source File & Implementation | Test Covering Requirement | Actual Test Result | Status |
| --- | --- | --- | --- | --- | --- |
| Phase 2.B.1–2 | JWT identifies caller; role authorization checks endpoint access | `backend/internal/middleware/auth.go` (`Authenticate`, `RequireRoles`, `CheckRoles`) | `backend/internal/middleware/auth_test.go`, `TestMySQLIECCEndToEndCompliance` | Passed | PASS |
| Phase 2.B.3–5 | Every write validates ownership/mapping; student ID derived from JWT; ignore client `user_id`/`student_id`/`verified_by` | `backend/internal/handlers/enrollment.go` (`EnrollForCert`, `Create`), `backend/internal/services/enrollment.go` (`GetAuthorized`) | `TestCreateEnrollmentUsesAuthenticatedStudentAndHandlesConflicts`, `TestCertsEnrollStudentAndAdminAssignment`, `TestMySQLIECCEndToEndCompliance` | Passed (verified `student_id=5` even when `{"user_id":6}` sent) | PASS |
| Phase 2.B.6 | Mentor access restricted to actively assigned students (`mentor_student_mapping.status = 1`) | `backend/internal/repositories/enrollment_repository.go` (`IsMentorAssigned`), `progress_verification_repository.go`, `management_repository.go` | `TestEnrollmentDetailsEnforceStudentMentorAndAdminAccess`, `TestMentorCannotReadUnassignedStudent`, `TestMySQLIECCEndToEndCompliance` | Passed (403 on unassigned enrollment/verify, 404 on unassigned `/mentor/students/:id`) | PASS |
| Phase 2.B.7 | Admin authorization enforces admin role on catalog, assignment, override, and user management | `backend/internal/routes/routes.go`, `backend/internal/middleware/auth.go` | `TestCertificationAdminOperationsRejectStudentMentorAndAnonymous`, `TestManagementRoutesEnforceRoles` | Passed | PASS |
| Phase 2.B.8 | Invalid, missing, empty, zero, or non-numeric IDs return HTTP 400 | `backend/internal/handlers/certification.go` (`certificationID`), `enrollment.go` (`enrollmentID`), `management.go` (`positivePathID`) | `TestCertsAliasesCatalogueAndInvalidIDs`, `TestCertsEnrollmentRoutesProgressOverrideSubmitAndVerify`, `TestMySQLIECCEndToEndCompliance` | Passed (0 and `abc` return 400) | PASS |
| Phase 2.B.9 | Missing database records return HTTP 404 | `backend/internal/handlers/*.go` mapping `ErrCertificationNotFound`, `ErrEnrollmentNotFound`, `ErrVerificationNotFound`, `ErrUserNotFound` | `TestGetCertificationNotFoundAndHidesInactive`, `TestMySQLIECCEndToEndCompliance` | Passed | PASS |
| Phase 2.B.10 | Unauthorized cross-student reads & writes return HTTP 403 | `backend/internal/services/enrollment.go` (`GetAuthorized`), `progress_verification.go` (`GetVerification`) | `TestEnrollmentDetailsEnforceStudentMentorAndAdminAccess`, `TestStudentDashboardAndVerificationHistoryAuthorization`, `TestMySQLIECCEndToEndCompliance` | Passed (cross-student read/write returns 403) | PASS |
| Phase 2.B.11 & 2.I | Soft-deleted records (`status = 0`) never leak through list, detail, logs, verifications, or mentor/admin views | `enrollment_repository.go` (`GetByID`, `ListByStudent`, `StudentDashboard`), `progress_verification_repository.go` (`ListPendingVerifications`, `GetVerification`, `ListEnrollmentVerifications`, `ListVerificationHistory`, `ProgressHistory`), `management_repository.go` | `TestMySQLConcurrentEnrollment` (soft-delete check), `TestMySQLIECCEndToEndCompliance`, `TestCertsEnrollmentRoutesProgressOverrideSubmitAndVerify` | Passed (soft-deleted enrollment returns 404 on detail & logs) | PASS |

---

## 3. Admin Certification Catalogue & Enrollment Assignment

| Brief Section / PDF Ref | Exact Requirement | Source File & Implementation | Test Covering Requirement | Actual Test Result | Status |
| --- | --- | --- | --- | --- | --- |
| Phase 2.C | Admin creates, edits, soft-deletes, activates/deactivates, opens/closes enrollment, and views active & inactive certifications | `handlers/certification.go`, `repositories/certification_repository.go`, `frontend/src/pages/admin/AdminCertificationsPage.jsx` | `TestCreateCertificationRequiresAdminAndValidFields`, `TestDeleteCertificationSoftDeactivatesWithoutPhysicalDeletion`, `TestCertsAliasesCatalogueAndInvalidIDs`, `workflows.test.jsx` | Passed | PASS |
| Phase 2.C | Students only see active (`status=1`), enrollment-open (`enrollment_open=1`) certifications; soft-deleted certs never accept new enrollments | `handlers/certification.go` (`listWithScope`), `repositories/enrollment_repository.go` (`Create`, `AdminAssign`) | `TestCertsAliasesCatalogueAndInvalidIDs`, `TestCertsEnrollStudentAndAdminAssignment`, `TestMySQLIECCEndToEndCompliance` | Passed | PASS |
| Phase 2.D (Student) | Student self-enroll requires `enrollment_open=1` & `status=1`, JWT ID, initial status `enrolled` & `0%`, prevents duplicate active enrollment | `repositories/enrollment_repository.go` (`Create`), `handlers/enrollment.go` | `TestCreateEnrollmentUsesAuthenticatedStudentAndHandlesConflicts`, `TestMySQLConcurrentEnrollment`, `TestMySQLIECCEndToEndCompliance` | Passed (409 on concurrent/duplicate, 404 on closed) | PASS |
| Phase 2.D (Admin) | Admin assigns active student (`user_id`) to active cert even when `enrollment_open=0`; validates active student role; prevents duplicates; admin UI included | `repositories/enrollment_repository.go` (`AdminAssign`), `handlers/enrollment.go` (`EnrollForCert`), `AdminCertificationsPage.jsx`, `AdminEnrollmentsPage.jsx` | `TestCertsEnrollStudentAndAdminAssignment`, `TestMySQLIECCEndToEndCompliance`, `workflows.test.jsx` | Passed | PASS |

---

## 4. Enrollment Status Workflow, Progress & Admin Override (25 Marks)

| Brief Section / PDF Ref | Exact Requirement | Source File & Implementation | Test Covering Requirement | Actual Test Result | Status |
| --- | --- | --- | --- | --- | --- |
| Phase 2.E.1–4, 13 | Exact 5-state workflow (`enrolled` → `in_progress` → `submitted` → `verified`, `submitted` → `rejected` → `submitted`); deprecated statuses removed/mapped; students cannot set status directly; first update > 0%; further updates remain `in_progress` | `database/schema.sql`, `database/migrations/006_iecc_workflow_alignment.sql`, `repositories/progress_verification_repository.go` (`UpdateProgress`), `services/enrollment.go` (`ChangeStatus`) | `TestProgressUpdateValidatesAndPreservesHistory`, `TestStudentCannotCompleteWithoutVerification`, `TestCertsEnrollmentRoutesProgressOverrideSubmitAndVerify`, `TestMySQLIECCEndToEndCompliance` | Passed (0% first update returns 400; 100% stays `in_progress`; direct status patch returns 403; migration 006 verified on MySQL) | PASS |
| Phase 2.E.5–12 | Submission requires 100% progress; double submit returns 409; verify/reject only from `submitted`; reject requires non-empty remark; resubmission after rejection creates new verification while keeping rejected audit row; double decision returns 409; verified is read-only | `repositories/progress_verification_repository.go` (`SubmitProof`, `DecideVerification`, `DecideVerificationByEnrollment`), `handlers/progress_verification.go` | `TestProofSubmissionAndVerificationAuthorization`, `TestCertsEnrollmentRoutesProgressOverrideSubmitAndVerify`, `TestMySQLProgressAndVerificationWorkflow`, `TestMySQLIECCEndToEndCompliance` | Passed | PASS |
| Phase 2.F (Student) | Progress 0–100, non-decreasing, transactional enrollment + log insert, chronological history, records actor | `repositories/progress_verification_repository.go` (`UpdateProgress`, `ProgressHistory`) | `TestProgressUpdateValidatesAndPreservesHistory`, `TestProgressHistoryIsChronologicalAndEnrollmentScoped`, `TestMySQLProgressAndVerificationWorkflow` | Passed | PASS |
| Phase 2.F (Admin Override) | Separate admin-only override can increase/decrease progress, requires reason, records admin ID, previous/new progress, transactional log, blocks inactive/missing/verified/submitted; mentor forbidden; UI provided | `repositories/progress_verification_repository.go` (`AdminOverrideProgress`), `services/progress_verification.go`, `handlers/progress_verification.go`, `AdminEnrollmentsPage.jsx` | `TestCertsEnrollmentRoutesProgressOverrideSubmitAndVerify`, `TestMySQLIECCEndToEndCompliance`, `workflows.test.jsx` | Passed | PASS |
| Phase 2.G | Proof URL/reference validated, `proof_file` synced with latest submission, rejection reason visible to student, history preserved | `repositories/progress_verification_repository.go` (`SubmitProof`), `models/enrollment.go`, `StudentEnrollmentDetailPage.jsx` | `TestProofSubmissionAndVerificationAuthorization`, `TestMySQLStage11ProfileDashboardAndVerificationHistory`, `workflows.test.jsx` | Passed | PASS |
| Phase 2.H | Mentor/Admin view pending verifications, enrollment details, progress logs, proof, approve/reject with remark, view history | `MentorVerificationCentrePage.jsx`, `MentorStudentDetailPage.jsx`, `handlers/progress_verification.go` | `TestProofSubmissionAndVerificationAuthorization`, `TestMentorCanReadAssignedStudentAndProofHistory`, `workflows.test.jsx` | Passed | PASS |

---

## 5. Mandatory PDF API Routes & Database / Seed (20 Marks)

| Brief Section / PDF Ref | Exact Requirement | Source File & Implementation | Test Covering Requirement | Actual Test Result | Status |
| --- | --- | --- | --- | --- | --- |
| Phase 3 | All 12 exact `/api/certs` routes implemented & tested (`POST/GET /api/certs`, `PUT/DELETE /api/certs/:id`, `POST /api/certs/:id/enroll`, `GET /api/certs/enrollments/mine|pending|:id|:id/logs`, `PUT .../progress`, `POST .../submit|verify`) | `backend/internal/routes/routes.go` (`registerCertAliases`) | `backend/internal/handlers/iecc_requirements_test.go`, `backend/internal/routes/iecc_e2e_mysql_test.go` | Passed (all 12 routes verified end-to-end against MySQL) | PASS |
| Phase 4 | Schema tables, FKs, PKs, unique active enrollment key, CHECK constraints, and seed data (2–3 per role, open, closed, inactive certs, progress history, pending & rejected verifications, valid bcrypt `"password"` hashes) | `database/schema.sql`, `database/seed.sql`, `database/migrations/006_iecc_workflow_alignment.sql` | MySQL 8.0.46 initialization + `TestMySQLIECCEndToEndCompliance` (logs in with all seed emails + `"password"`), CHECK constraint violation test (`progress=101` rejected with `ERROR 3819`) | Passed | PASS |

---

## 6. Frontend UI Completeness & Deliverables (15 + 10 Marks)

| Brief Section / PDF Ref | Exact Requirement | Source File & Implementation | Test Covering Requirement | Actual Test Result | Status |
| --- | --- | --- | --- | --- | --- |
| Phase 5.1 | Admin Certification Catalog (create, edit, soft-delete, open/close enrollment, view active/inactive, assign student) + Admin Enrollments override UI | `frontend/src/pages/admin/AdminCertificationsPage.jsx`, `frontend/src/pages/admin/AdminEnrollmentsPage.jsx` | `frontend/src/test/workflows.test.jsx`, `npm run build` | Passed (Vitest + production build) | PASS |
| Phase 5.2–3 | Student My Certifications & Progress History (browse open certs, enroll, update progress, submit proof, see verification result & rejection reason, resubmit, timeline) | `frontend/src/pages/student/StudentCataloguePage.jsx`, `StudentCertificationsPage.jsx`, `StudentEnrollmentDetailPage.jsx` | `frontend/src/test/workflows.test.jsx`, `npm run build` | Passed | PASS |
| Phase 5.4 | Mentor Pending Verifications (assigned students only, enrollment info, progress logs, proof, approve/reject, mandatory remark) | `frontend/src/pages/mentor/MentorVerificationCentrePage.jsx`, `MentorStudentDetailPage.jsx` | `frontend/src/test/workflows.test.jsx`, `npm run build` | Passed | PASS |
| Phase 6 | `docs/api-demos.md` with Happy Path, IDOR Protection, and Illegal Transition / Double Submission using real seed IDs | `docs/api-demos.md` | Executed live against Go HTTP server + freshly seeded MySQL 8.0.46 | Passed (`Scenario 1 PASS`, `Scenario 2 PASS`, `Scenario 3 PASS`) | PASS |
| Phase 7 (Docker) | Validate `docker-compose.yml` & Dockerfiles | `docker-compose.yml`, `backend/Dockerfile`, `frontend/Dockerfile` | Inspected configuration; `docker` CLI not installed in local environment | Not executed locally (`docker` binary absent) | PARTIAL |
| Phase 8 | Accurate `README.md`, `.env.example`, `.env.production.example`, clean placeholders, no committed `.env` secrets | `README.md`, `.env.example`, `.env.production.example` | Inspected files & `git` workspace | Passed | PASS |
| Phase 9 (Video) | 5–8 minute demo video deliverable | Out of band (manual screen recording by user) | N/A | Not completed by AI agent (requires user screen recording) | FAIL (User action required) |
