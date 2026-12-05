# Database Design & Migration Guide

## 1. Engine & Character Set

- **Database**: MySQL 8.0+ (`InnoDB`, `utf8mb4`, `utf8mb4_0900_ai_ci`)
- **Soft-Delete Convention**: `status = 1` denotes active records; `status = 0` denotes soft-deleted/inactive records. Historical enrollment, progress, and verification audit trails are never physically deleted by application workflows.

---

## 2. Entity-Relationship Diagram

```mermaid
erDiagram
    users ||--o{ certifications : "created_by"
    users ||--o{ mentor_student_mapping : "mentor_id / student_id"
    users ||--o{ certification_enrollments : "user_id / verified_by"
    certifications ||--o{ certification_enrollments : "certification_id"
    certification_enrollments ||--o{ certification_progress_logs : "enrollment_id"
    certification_enrollments ||--o{ certification_verifications : "enrollment_id"
    users ||--o{ certification_progress_logs : "created_by"
    users ||--o{ certification_verifications : "student_id / reviewer_id"
```

---

## 3. Core Tables & Integrity Constraints

### `users`
- Primary key `id`, `name`, unique `email` (`uq_users_email`), `password_hash` (bcrypt), `role ENUM('student', 'mentor', 'admin')`, `status TINYINT UNSIGNED DEFAULT 1` (`chk_users_status`), timestamps.
- Indexed on `(role, status)`.

### `certifications`
- Primary key `id`, `title`, `description`, `provider`, `category`, `difficulty ENUM('beginner', 'intermediate', 'advanced')`, `skills JSON`, `url`, `image_url`, `hours DECIMAL(7,2)` (`chk_certifications_hours`: `hours > 0`), `enrollment_open TINYINT(1)` (`chk_certifications_enrollment_open`), `created_by` FK -> `users(id)`, `status` (`chk_certifications_status`).
- Indexed on `(status, enrollment_open)`, `(category, status)`, `(provider, status)`, `(difficulty, status)`, `(created_by)`.

### `mentor_student_mapping`
- Primary key `id`, `mentor_id`, `student_id`, `status`, `created_at`, `ended_at`.
- Generated stored column `active_student_id` (`CASE WHEN status = 1 THEN student_id ELSE NULL END`) with `UNIQUE KEY uq_active_mentor_assignment (active_student_id)` enforces at most one active mentor per student while preserving full historical reassignments.
- `CHECK (mentor_id <> student_id)` prevents self-assignment.

### `certification_enrollments`
- Primary key `id`, `certification_id`, `user_id`, `progress_percent` (`BETWEEN 0 AND 100`), `current_module`, `enrollment_status ENUM('enrolled', 'in_progress', 'submitted', 'verified', 'rejected')`, `proof_file`, `completed_modules JSON`, `verified_by`, `verified_at`, `status`.
- Generated stored column `active_user_id` (`CASE WHEN status = 1 THEN user_id ELSE NULL END`) with `UNIQUE KEY uq_active_certification_enrollment (active_user_id, certification_id)` prevents duplicate active enrollments under concurrent requests.

### `certification_progress_logs`
- Primary key `id`, `enrollment_id` FK -> `certification_enrollments(id)`, `previous_progress` (`NULL` or `0..100`), `progress_percent` (`0..100`), `current_module`, `completed_modules JSON`, `note`, `created_by` FK -> `users(id)`, `created_at`.
- Append-only inside the same transaction as `certification_enrollments` progress updates.

### `certification_verifications`
- Primary key `id`, `enrollment_id`, `student_id`, `proof_url`, `proof_reference`, `proof_file`, `submission_status ENUM('pending', 'approved', 'rejected')`, `reviewer_id`, `submitted_at`, `decided_at`, `rejection_reason`.
- `chk_verifications_proof`: requires at least one of `proof_url`, `proof_reference`, or `proof_file`.
- `chk_verifications_rejection_reason`: enforces non-null `rejection_reason` whenever `submission_status = 'rejected'`.

---

## 4. Migration Ordering & Rollback Guidance

For **fresh installations**, run `database/schema.sql` followed by `database/seed.sql`.
For **existing databases**, apply migrations in strict numeric order:

| Order | File | Purpose | Rollback Guidance |
|---|---|---|---|
| 001 | `database/migrations/001_certification_management.sql` | Adds catalog metadata columns & indexes | Drop added indexes/columns after backing up catalog metadata |
| 002 | `database/migrations/002_enrollment_lifecycle.sql` | Extends `enrollment_status` lifecycle values | Map statuses cleanly before narrowing `ENUM` |
| 003 | `database/migrations/003_progress_verification.sql` | Adds module tracking & `certification_verifications` table | Export `certification_verifications`, then `DROP TABLE` if reverting |
| 004 | `database/migrations/004_mentor_admin_management.sql` | Adds soft-ended mentor mapping & active uniqueness key | Drop `uq_active_mentor_assignment` and generated column |
| 005 | `database/migrations/005_legacy_verification_submissions.sql` | Backfills legacy submitted/verified rows into `certification_verifications` | Delete backfilled rows created by migration timestamp |
| 006 | `database/migrations/006_iecc_workflow_alignment.sql` | Idempotently aligns 5-state enum & adds `previous_progress` | Restore backup before altering `ENUM`; drop `previous_progress` |
| 007 | `database/migrations/007_proof_file_uploads.sql` | Idempotently adds `proof_file` column & updates proof check | Drop `chk_verifications_proof`, restore prior check, drop `proof_file` |

Migrations `006` and `007` query `INFORMATION_SCHEMA` before altering columns or constraints, making them safe to re-run against both fresh and upgraded schemas.

---

## 5. Seed Strategy

`database/seed.sql` uses `INSERT IGNORE INTO ...` with explicit primary keys inside a transaction so re-running the seed script never creates duplicate users, mappings, certifications, enrollments, logs, or verifications.
