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

-- Add previous_progress column and constraint only if not already present (safe on fresh schema.sql).
SET @has_prev_col := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'certification_progress_logs'
    AND COLUMN_NAME = 'previous_progress'
);
SET @add_col_sql := IF(
  @has_prev_col = 0,
  'ALTER TABLE certification_progress_logs ADD COLUMN previous_progress TINYINT UNSIGNED NULL AFTER enrollment_id',
  'SELECT 1'
);
PREPARE stmt_add_col FROM @add_col_sql;
EXECUTE stmt_add_col;
DEALLOCATE PREPARE stmt_add_col;

SET @has_prev_chk := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'certification_progress_logs'
    AND CONSTRAINT_NAME = 'chk_progress_logs_previous'
);
SET @add_chk_sql := IF(
  @has_prev_chk = 0,
  'ALTER TABLE certification_progress_logs ADD CONSTRAINT chk_progress_logs_previous CHECK (previous_progress IS NULL OR previous_progress BETWEEN 0 AND 100)',
  'SELECT 1'
);
PREPARE stmt_add_chk FROM @add_chk_sql;
EXECUTE stmt_add_chk;
DEALLOCATE PREPARE stmt_add_chk;
