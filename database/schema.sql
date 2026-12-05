CREATE DATABASE IF NOT EXISTS online_certifications_tracker
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_0900_ai_ci;

USE online_certifications_tracker;

CREATE TABLE IF NOT EXISTS users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name VARCHAR(150) NOT NULL,
  email VARCHAR(254) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  role ENUM('student', 'mentor', 'admin') NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  status TINYINT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (id),
  UNIQUE KEY uq_users_email (email),
  KEY idx_users_role_status (role, status),
  CONSTRAINT chk_users_status CHECK (status IN (0, 1))
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS certifications (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  title VARCHAR(255) NOT NULL,
  description TEXT NOT NULL,
  provider VARCHAR(150) NOT NULL,
  category VARCHAR(100) NOT NULL DEFAULT 'General',
  difficulty ENUM('beginner', 'intermediate', 'advanced') NOT NULL DEFAULT 'beginner',
  skills JSON NULL,
  url VARCHAR(2048) NULL,
  image_url VARCHAR(2048) NULL,
  hours DECIMAL(7, 2) NOT NULL,
  enrollment_open TINYINT(1) NOT NULL DEFAULT 1,
  created_by BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  status TINYINT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (id),
  KEY idx_certifications_status_open (status, enrollment_open),
  KEY idx_certifications_category_status (category, status),
  KEY idx_certifications_provider_status (provider, status),
  KEY idx_certifications_difficulty_status (difficulty, status),
  KEY idx_certifications_created_by (created_by),
  CONSTRAINT chk_certifications_hours CHECK (hours > 0),
  CONSTRAINT chk_certifications_enrollment_open CHECK (enrollment_open IN (0, 1)),
  CONSTRAINT chk_certifications_status CHECK (status IN (0, 1)),
  CONSTRAINT fk_certifications_created_by
    FOREIGN KEY (created_by) REFERENCES users (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS mentor_student_mapping (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  mentor_id BIGINT UNSIGNED NOT NULL,
  student_id BIGINT UNSIGNED NOT NULL,
  status TINYINT UNSIGNED NOT NULL DEFAULT 1,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  ended_at TIMESTAMP NULL,
  active_student_id BIGINT UNSIGNED
    GENERATED ALWAYS AS (CASE WHEN status = 1 THEN student_id ELSE NULL END) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_active_mentor_assignment (active_student_id),
  KEY idx_mapping_mentor_status (mentor_id, status),
  KEY idx_mapping_student (student_id),
  CONSTRAINT chk_mapping_status CHECK (status IN (0, 1)),
  CONSTRAINT chk_mapping_different_users CHECK (mentor_id <> student_id),
  CONSTRAINT fk_mapping_mentor
    FOREIGN KEY (mentor_id) REFERENCES users (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT,
  CONSTRAINT fk_mapping_student
    FOREIGN KEY (student_id) REFERENCES users (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS certification_enrollments (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  certification_id BIGINT UNSIGNED NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  progress_percent TINYINT UNSIGNED NOT NULL DEFAULT 0,
  current_module VARCHAR(255) NULL,
  enrollment_status ENUM('enrolled', 'in_progress', 'submitted', 'verified', 'rejected')
    NOT NULL DEFAULT 'enrolled',
  proof_file VARCHAR(1024) NULL,
  completed_modules JSON NOT NULL DEFAULT (JSON_ARRAY()),
  verified_by BIGINT UNSIGNED NULL,
  verified_at TIMESTAMP NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  status TINYINT UNSIGNED NOT NULL DEFAULT 1,
  active_user_id BIGINT UNSIGNED
    GENERATED ALWAYS AS (CASE WHEN status = 1 THEN user_id ELSE NULL END) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_active_certification_enrollment (active_user_id, certification_id),
  KEY idx_enrollments_user_status (user_id, status),
  KEY idx_enrollments_certification_status (certification_id, status),
  KEY idx_enrollments_verification (verified_by),
  CONSTRAINT chk_enrollments_progress CHECK (progress_percent BETWEEN 0 AND 100),
  CONSTRAINT chk_enrollments_status CHECK (status IN (0, 1)),
  CONSTRAINT fk_enrollments_certification
    FOREIGN KEY (certification_id) REFERENCES certifications (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT,
  CONSTRAINT fk_enrollments_user
    FOREIGN KEY (user_id) REFERENCES users (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT,
  CONSTRAINT fk_enrollments_verified_by
    FOREIGN KEY (verified_by) REFERENCES users (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS certification_progress_logs (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  enrollment_id BIGINT UNSIGNED NOT NULL,
  previous_progress TINYINT UNSIGNED NULL,
  progress_percent TINYINT UNSIGNED NOT NULL,
  current_module VARCHAR(255) NULL,
  completed_modules JSON NOT NULL DEFAULT (JSON_ARRAY()),
  note TEXT NULL,
  created_by BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_progress_logs_enrollment_created (enrollment_id, created_at),
  KEY idx_progress_logs_created_by (created_by),
  CONSTRAINT chk_progress_logs_previous CHECK (previous_progress IS NULL OR previous_progress BETWEEN 0 AND 100),
  CONSTRAINT chk_progress_logs_progress CHECK (progress_percent BETWEEN 0 AND 100),
  CONSTRAINT fk_progress_logs_enrollment
    FOREIGN KEY (enrollment_id) REFERENCES certification_enrollments (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT,
  CONSTRAINT fk_progress_logs_created_by
    FOREIGN KEY (created_by) REFERENCES users (id)
    ON UPDATE RESTRICT ON DELETE RESTRICT
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS certification_verifications (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  enrollment_id BIGINT UNSIGNED NOT NULL,
  student_id BIGINT UNSIGNED NOT NULL,
  proof_url VARCHAR(2048) NULL,
  proof_reference VARCHAR(255) NULL,
  proof_file VARCHAR(512) NULL,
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
  CONSTRAINT chk_verifications_proof CHECK (proof_url IS NOT NULL OR proof_reference IS NOT NULL OR proof_file IS NOT NULL),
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
