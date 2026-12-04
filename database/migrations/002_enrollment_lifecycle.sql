USE online_certifications_tracker;

ALTER TABLE certification_enrollments
  MODIFY COLUMN enrollment_status
    ENUM('enrolled', 'in_progress', 'submitted', 'verified', 'rejected', 'cancelled', 'withdrawn')
    NOT NULL DEFAULT 'enrolled';
