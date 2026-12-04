USE online_certifications_tracker;

ALTER TABLE certification_enrollments
  MODIFY COLUMN enrollment_status
    ENUM('enrolled', 'in_progress', 'pending_completion', 'submitted', 'verified', 'rejected', 'cancelled', 'withdrawn')
    NOT NULL DEFAULT 'enrolled',
  ADD COLUMN completed_modules JSON NULL AFTER proof_file;

ALTER TABLE certification_progress_logs
  ADD COLUMN current_module VARCHAR(255) NULL AFTER progress_percent,
  ADD COLUMN completed_modules JSON NULL AFTER current_module;

UPDATE certification_enrollments
SET completed_modules = JSON_ARRAY()
WHERE completed_modules IS NULL;

UPDATE certification_progress_logs
SET completed_modules = JSON_ARRAY()
WHERE completed_modules IS NULL;

ALTER TABLE certification_enrollments
  MODIFY COLUMN completed_modules JSON NOT NULL DEFAULT (JSON_ARRAY());

ALTER TABLE certification_progress_logs
  MODIFY COLUMN completed_modules JSON NOT NULL DEFAULT (JSON_ARRAY());

CREATE TABLE certification_verifications (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  enrollment_id BIGINT UNSIGNED NOT NULL,
  student_id BIGINT UNSIGNED NOT NULL,
  proof_url VARCHAR(2048) NULL,
  proof_reference VARCHAR(255) NULL,
  submission_status ENUM('pending', 'approved', 'rejected') NOT NULL DEFAULT 'pending',
  reviewer_id BIGINT UNSIGNED NULL,
  submitted_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  decided_at TIMESTAMP NULL,
  rejection_reason TEXT NULL,
  PRIMARY KEY (id),
  KEY idx_verifications_status_submitted (submission_status, submitted_at, id),
  KEY idx_verifications_student (student_id, submitted_at),
  KEY idx_verifications_reviewer (reviewer_id),
  KEY idx_verifications_enrollment (enrollment_id, submitted_at, id),
  CONSTRAINT chk_verifications_proof CHECK (proof_url IS NOT NULL OR proof_reference IS NOT NULL),
  CONSTRAINT chk_verifications_rejection_reason CHECK (
    submission_status <> 'rejected' OR rejection_reason IS NOT NULL
  ),
  CONSTRAINT fk_verifications_enrollment
    FOREIGN KEY (enrollment_id) REFERENCES certification_enrollments (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT,
  CONSTRAINT fk_verifications_student
    FOREIGN KEY (student_id) REFERENCES users (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT,
  CONSTRAINT fk_verifications_reviewer
    FOREIGN KEY (reviewer_id) REFERENCES users (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB;
