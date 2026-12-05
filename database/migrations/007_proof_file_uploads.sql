USE online_certifications_tracker;

-- Add proof_file column to certification_verifications if not already present (idempotent).
SET @has_ver_proof_file := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'certification_verifications'
    AND COLUMN_NAME = 'proof_file'
);
SET @add_ver_proof_col := IF(
  @has_ver_proof_file = 0,
  'ALTER TABLE certification_verifications ADD COLUMN proof_file VARCHAR(512) NULL AFTER proof_reference',
  'SELECT 1'
);
PREPARE stmt_add_ver_proof_col FROM @add_ver_proof_col;
EXECUTE stmt_add_ver_proof_col;
DEALLOCATE PREPARE stmt_add_ver_proof_col;

-- Refresh chk_verifications_proof so proof_file alone satisfies the proof requirement.
SET @chk_clause := (
  SELECT CHECK_CLAUSE
  FROM INFORMATION_SCHEMA.CHECK_CONSTRAINTS
  WHERE CONSTRAINT_SCHEMA = DATABASE()
    AND CONSTRAINT_NAME = 'chk_verifications_proof'
  LIMIT 1
);
SET @needs_chk_refresh := IF(
  @chk_clause IS NULL OR @chk_clause NOT LIKE '%proof_file%',
  1,
  0
);
SET @drop_chk_sql := IF(
  @needs_chk_refresh = 1 AND @chk_clause IS NOT NULL,
  'ALTER TABLE certification_verifications DROP CHECK chk_verifications_proof',
  'SELECT 1'
);
PREPARE stmt_drop_chk FROM @drop_chk_sql;
EXECUTE stmt_drop_chk;
DEALLOCATE PREPARE stmt_drop_chk;

SET @add_chk_sql := IF(
  @needs_chk_refresh = 1,
  'ALTER TABLE certification_verifications ADD CONSTRAINT chk_verifications_proof CHECK (proof_url IS NOT NULL OR proof_reference IS NOT NULL OR proof_file IS NOT NULL)',
  'SELECT 1'
);
PREPARE stmt_add_chk FROM @add_chk_sql;
EXECUTE stmt_add_chk;
DEALLOCATE PREPARE stmt_add_chk;
