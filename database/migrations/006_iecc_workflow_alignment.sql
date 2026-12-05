USE online_certifications_tracker;

-- Map deprecated workflow statuses safely without losing historical rows.
UPDATE certification_enrollments
SET enrollment_status = 'in_progress'
WHERE enrollment_status = 'pending_completion';

UPDATE certification_enrollments
SET status = 0,
    enrollment_status = CASE
      WHEN progress_percent > 0 THEN 'in_progress'
      ELSE 'enrolled'
    END
WHERE enrollment_status IN ('cancelled', 'withdrawn');

ALTER TABLE certification_enrollments
  MODIFY COLUMN enrollment_status
    ENUM('enrolled', 'in_progress', 'submitted', 'verified', 'rejected')
    NOT NULL DEFAULT 'enrolled';

ALTER TABLE certification_progress_logs
  ADD COLUMN previous_progress TINYINT UNSIGNED NULL AFTER enrollment_id,
  ADD CONSTRAINT chk_progress_logs_previous
    CHECK (previous_progress IS NULL OR previous_progress BETWEEN 0 AND 100);
