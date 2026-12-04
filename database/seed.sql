USE online_certifications_tracker;

-- Development-only credentials: every seeded account uses the bcrypt hash for "password".
-- Replace these credentials before using the database outside a disposable local environment.
START TRANSACTION;

INSERT INTO users (id, name, email, password_hash, role) VALUES
  (1, 'Avery Admin', 'avery.admin@example.test', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'admin'),
  (2, 'Jordan Admin', 'jordan.admin@example.test', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'admin'),
  (3, 'Morgan Mentor', 'morgan.mentor@example.test', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'mentor'),
  (4, 'Riley Mentor', 'riley.mentor@example.test', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'mentor'),
  (5, 'Casey Student', 'casey.student@example.test', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'student'),
  (6, 'Taylor Student', 'taylor.student@example.test', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'student'),
  (7, 'Quinn Student', 'quinn.student@example.test', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'student');

INSERT INTO mentor_student_mapping (mentor_id, student_id) VALUES
  (3, 5),
  (3, 6),
  (4, 7);

INSERT INTO certifications
  (id, title, description, provider, category, difficulty, skills, url, hours, enrollment_open, created_by)
VALUES
  (1, 'Google Data Analytics Professional Certificate', 'Build job-ready data analytics skills through hands-on coursework.', 'Google', 'Data Analytics', 'beginner', JSON_ARRAY('Data analysis', 'SQL', 'Data visualization'), 'https://www.coursera.org/professional-certificates/google-data-analytics', 180.00, 1, 1),
  (2, 'AWS Certified Cloud Practitioner', 'Learn the fundamentals of AWS cloud services and cloud concepts.', 'Amazon Web Services', 'Cloud Computing', 'beginner', JSON_ARRAY('Cloud concepts', 'AWS', 'Security'), 'https://aws.amazon.com/certification/certified-cloud-practitioner/', 40.00, 1, 1),
  (3, 'IBM Data Science Professional Certificate', 'Develop practical data science skills with Python and machine learning.', 'IBM', 'Data Science', 'intermediate', JSON_ARRAY('Python', 'Data science', 'Machine learning'), 'https://www.coursera.org/professional-certificates/ibm-data-science', 120.00, 1, 2),
  (4, 'Microsoft Azure Fundamentals (AZ-900)', 'Understand core Azure services, architecture, and governance.', 'Microsoft', 'Cloud Computing', 'beginner', JSON_ARRAY('Azure', 'Cloud concepts', 'Governance'), 'https://learn.microsoft.com/credentials/certifications/azure-fundamentals/', 24.00, 1, 2),
  (5, 'Meta Front-End Developer Professional Certificate', 'Learn to build responsive web interfaces with modern front-end tools.', 'Meta', 'Web Development', 'intermediate', JSON_ARRAY('HTML', 'CSS', 'JavaScript', 'React'), 'https://www.coursera.org/professional-certificates/meta-front-end-developer', 120.00, 1, 1),
  (6, 'Cisco Certified Network Associate (CCNA)', 'Build foundational skills in networking, IP connectivity, and security.', 'Cisco', 'Networking', 'intermediate', JSON_ARRAY('Networking', 'IP connectivity', 'Network security'), 'https://www.cisco.com/site/us/en/learn/training-certifications/certifications/enterprise/ccna/index.html', 200.00, 1, 2),
  (7, 'Google Project Management Professional Certificate', 'Learn project planning, execution, and stakeholder communication.', 'Google', 'Project Management', 'beginner', JSON_ARRAY('Project planning', 'Agile', 'Communication'), 'https://www.coursera.org/professional-certificates/google-project-management', 120.00, 1, 1),
  (8, 'CompTIA Security+', 'Study practical cybersecurity principles and threat management.', 'CompTIA', 'Cybersecurity', 'intermediate', JSON_ARRAY('Cybersecurity', 'Threat management', 'Risk analysis'), 'https://www.comptia.org/certifications/security', 60.00, 0, 2);

INSERT INTO certification_enrollments
  (id, certification_id, user_id, progress_percent, current_module, enrollment_status, proof_file, verified_by, verified_at)
VALUES
  (1, 1, 5, 35, 'Analyze data', 'in_progress', NULL, NULL, NULL),
  (2, 3, 5, 100, 'Capstone project', 'submitted', 'proof/casey-ibm-data-science.pdf', NULL, NULL),
  (3, 2, 6, 100, 'Cloud concepts', 'verified', 'proof/taylor-aws-cloud-practitioner.pdf', 3, '2026-10-12 14:30:00'),
  (4, 4, 6, 60, 'Describe Azure architecture', 'in_progress', NULL, NULL, NULL),
  (5, 5, 7, 0, 'Introduction to front-end development', 'enrolled', NULL, NULL, NULL);

INSERT INTO certification_verifications
  (enrollment_id, student_id, proof_reference, submission_status, reviewer_id, submitted_at, decided_at)
VALUES
  (2, 5, 'proof/casey-ibm-data-science.pdf', 'pending', NULL, '2026-10-01 11:00:00', NULL),
  (3, 6, 'proof/taylor-aws-cloud-practitioner.pdf', 'approved', 3, '2026-10-10 09:00:00', '2026-10-12 14:30:00');

INSERT INTO certification_progress_logs
  (enrollment_id, progress_percent, note, created_by, created_at)
VALUES
  (1, 10, 'Completed the introductory lessons.', 5, '2026-09-02 10:00:00'),
  (1, 20, 'Finished the data cleaning module.', 5, '2026-09-10 10:00:00'),
  (1, 35, 'Started the analysis module.', 5, '2026-09-18 10:00:00'),
  (2, 70, 'Completed the specialization courses.', 5, '2026-09-20 11:00:00'),
  (2, 100, 'Submitted the capstone and completion proof.', 5, '2026-10-01 11:00:00'),
  (3, 50, 'Completed cloud fundamentals coursework.', 6, '2026-09-15 09:00:00'),
  (3, 100, 'Submitted certification proof.', 6, '2026-10-10 09:00:00'),
  (4, 60, 'Completed the first two learning paths.', 6, '2026-10-03 15:00:00');

COMMIT;
