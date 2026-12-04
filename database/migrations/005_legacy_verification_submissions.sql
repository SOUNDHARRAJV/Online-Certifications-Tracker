USE online_certifications_tracker;

UPDATE certification_enrollments
SET enrollment_status = 'pending_completion'
WHERE status = 1
  AND progress_percent = 100
  AND enrollment_status = 'in_progress';

UPDATE certification_enrollments
SET enrollment_status = 'pending_completion'
WHERE status = 1
  AND enrollment_status = 'submitted'
  AND (proof_file IS NULL OR proof_file = '');

INSERT INTO certification_verifications (
  enrollment_id, student_id, proof_reference, submission_status, submitted_at
)
SELECT id, user_id, proof_file, 'pending', updated_at
FROM certification_enrollments
WHERE enrollment_status = 'submitted'
  AND proof_file IS NOT NULL
  AND proof_file <> '';

INSERT INTO certification_verifications (
  enrollment_id, student_id, proof_reference, submission_status,
  reviewer_id, submitted_at, decided_at
)
SELECT id, user_id, proof_file, 'approved', verified_by,
       COALESCE(verified_at, updated_at), verified_at
FROM certification_enrollments
WHERE enrollment_status = 'verified'
  AND proof_file IS NOT NULL
  AND proof_file <> ''
  AND verified_by IS NOT NULL;
