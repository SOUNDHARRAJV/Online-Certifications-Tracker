USE online_certifications_tracker;

ALTER TABLE certifications
  MODIFY COLUMN url VARCHAR(2048) NULL,
  ADD COLUMN description TEXT NULL AFTER title,
  ADD COLUMN category VARCHAR(100) NOT NULL DEFAULT 'General' AFTER provider,
  ADD COLUMN difficulty ENUM('beginner', 'intermediate', 'advanced')
    NOT NULL DEFAULT 'beginner' AFTER category,
  ADD COLUMN skills JSON NULL AFTER difficulty,
  ADD COLUMN image_url VARCHAR(2048) NULL AFTER url,
  ADD KEY idx_certifications_category_status (category, status),
  ADD KEY idx_certifications_provider_status (provider, status),
  ADD KEY idx_certifications_difficulty_status (difficulty, status);

UPDATE certifications SET description = '' WHERE description IS NULL;

ALTER TABLE certifications
  MODIFY COLUMN description TEXT NOT NULL;
