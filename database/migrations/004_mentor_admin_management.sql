USE online_certifications_tracker;

ALTER TABLE mentor_student_mapping
  DROP INDEX uq_mentor_student,
  ADD COLUMN status TINYINT UNSIGNED NOT NULL DEFAULT 1 AFTER student_id,
  ADD COLUMN ended_at TIMESTAMP NULL AFTER created_at,
  ADD KEY idx_mapping_mentor_status (mentor_id, status);

UPDATE mentor_student_mapping AS old_assignment
JOIN (
  SELECT student_id, MAX(id) AS retained_id
  FROM mentor_student_mapping
  GROUP BY student_id
) AS newest ON newest.student_id = old_assignment.student_id
SET old_assignment.status = 0,
    old_assignment.ended_at = old_assignment.created_at
WHERE old_assignment.id <> newest.retained_id;

ALTER TABLE mentor_student_mapping
  ADD COLUMN active_student_id BIGINT UNSIGNED
    GENERATED ALWAYS AS (CASE WHEN status = 1 THEN student_id ELSE NULL END) STORED,
  ADD UNIQUE KEY uq_active_mentor_assignment (active_student_id),
  ADD CONSTRAINT chk_mapping_status CHECK (status IN (0, 1));
