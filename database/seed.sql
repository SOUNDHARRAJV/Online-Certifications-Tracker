USE online_certifications_tracker;

-- Development-only credentials: every seeded account uses the bcrypt hash for "password".
-- Replace these credentials before using the database outside a disposable local environment.
-- Uses INSERT IGNORE with explicit primary keys so re-execution is idempotent and creates no duplicates.
START TRANSACTION;

INSERT IGNORE INTO users (id, name, email, password_hash, role) VALUES
  (1, 'Avery Admin', 'avery.admin@example.test', '$2a$10$rYVzV.gTdj/yIzVJEu5s3OLWzaneyYiuUIm.vf5MAdTN3GUk9CHoe', 'admin'),
  (2, 'Jordan Admin', 'jordan.admin@example.test', '$2a$10$rYVzV.gTdj/yIzVJEu5s3OLWzaneyYiuUIm.vf5MAdTN3GUk9CHoe', 'admin'),
  (3, 'Morgan Mentor', 'morgan.mentor@example.test', '$2a$10$rYVzV.gTdj/yIzVJEu5s3OLWzaneyYiuUIm.vf5MAdTN3GUk9CHoe', 'mentor'),
  (4, 'Riley Mentor', 'riley.mentor@example.test', '$2a$10$rYVzV.gTdj/yIzVJEu5s3OLWzaneyYiuUIm.vf5MAdTN3GUk9CHoe', 'mentor'),
  (5, 'Casey Student', 'casey.student@example.test', '$2a$10$rYVzV.gTdj/yIzVJEu5s3OLWzaneyYiuUIm.vf5MAdTN3GUk9CHoe', 'student'),
  (6, 'Taylor Student', 'taylor.student@example.test', '$2a$10$rYVzV.gTdj/yIzVJEu5s3OLWzaneyYiuUIm.vf5MAdTN3GUk9CHoe', 'student'),
  (7, 'Quinn Student', 'quinn.student@example.test', '$2a$10$rYVzV.gTdj/yIzVJEu5s3OLWzaneyYiuUIm.vf5MAdTN3GUk9CHoe', 'student');

INSERT IGNORE INTO mentor_student_mapping (id, mentor_id, student_id) VALUES
  (1, 3, 5),
  (2, 3, 6),
  (3, 4, 7);

INSERT IGNORE INTO certifications
  (id, title, description, provider, category, difficulty, skills, url, hours, enrollment_open, created_by, status)
VALUES
  (1, 'Google Data Analytics Professional Certificate', 'Build job-ready data analytics skills through hands-on coursework.', 'Coursera (Google)', 'Data Analytics', 'beginner', JSON_ARRAY('Data analysis', 'SQL', 'Data visualization'), 'https://www.coursera.org/professional-certificates/google-data-analytics', 180.00, 1, 1, 1),
  (2, 'AWS Certified Cloud Practitioner', 'Learn the fundamentals of AWS cloud services and cloud concepts.', 'Amazon Web Services', 'Cloud Computing', 'beginner', JSON_ARRAY('Cloud concepts', 'AWS', 'Security'), 'https://aws.amazon.com/certification/certified-cloud-practitioner/', 40.00, 1, 1, 1),
  (3, 'IBM Data Science Professional Certificate', 'Develop practical data science skills with Python and machine learning.', 'Coursera (IBM)', 'Data Science', 'intermediate', JSON_ARRAY('Python', 'Data science', 'Machine learning'), 'https://www.coursera.org/professional-certificates/ibm-data-science', 120.00, 1, 2, 1),
  (4, 'Microsoft Azure Fundamentals (AZ-900)', 'Understand core Azure services, architecture, and governance.', 'Microsoft', 'Cloud Computing', 'beginner', JSON_ARRAY('Azure', 'Cloud concepts', 'Governance'), 'https://learn.microsoft.com/credentials/certifications/azure-fundamentals/', 24.00, 1, 2, 1),
  (5, 'Meta Front-End Developer Professional Certificate', 'Learn to build responsive web interfaces with modern front-end tools.', 'Coursera (Meta)', 'Web Development', 'intermediate', JSON_ARRAY('HTML', 'CSS', 'JavaScript', 'React'), 'https://www.coursera.org/professional-certificates/meta-front-end-developer', 120.00, 1, 1, 1),
  (6, 'Cisco Certified Network Associate (CCNA)', 'Build foundational skills in networking, IP connectivity, and security.', 'Cisco', 'Networking', 'intermediate', JSON_ARRAY('Networking', 'IP connectivity', 'Network security'), 'https://www.cisco.com/site/us/en/learn/training-certifications/certifications/enterprise/ccna/index.html', 200.00, 1, 2, 1),
  (7, 'Programming, Data Structures and Algorithms using Python', 'NPTEL SWAYAM university-accredited algorithms and Python course.', 'NPTEL', 'Computer Science', 'intermediate', JSON_ARRAY('Python', 'Algorithms', 'Data Structures'), 'https://nptel.ac.in/courses/106106145', 45.00, 1, 1, 1),
  (8, 'CompTIA Security+', 'Study practical cybersecurity principles and threat management.', 'CompTIA', 'Cybersecurity', 'intermediate', JSON_ARRAY('Cybersecurity', 'Threat management', 'Risk analysis'), 'https://www.comptia.org/certifications/security', 60.00, 0, 2, 1),
  (9, 'Legacy Linux Systems Administration', 'Archived certification kept for historical audit records.', 'Linux Foundation', 'Systems', 'advanced', JSON_ARRAY('Linux', 'Shell Scripting'), 'https://training.linuxfoundation.org/', 80.00, 0, 1, 0),
  (10, 'Becoming a Software Developer Learning Path', 'Build core software engineering workflows, Git, and API fundamentals.', 'LinkedIn Learning', 'Software Engineering', 'beginner', JSON_ARRAY('Git', 'Software Engineering', 'APIs'), 'https://www.linkedin.com/learning/paths/become-a-software-developer', 30.00, 1, 1, 1),
  (11, 'Institute Full-Stack Secure Engineering Bootcamp', 'Internal institute certification covering Go services, React, and AppSec.', 'Internal Institute', 'Full-Stack Development', 'intermediate', JSON_ARRAY('Go', 'React', 'MySQL', 'AppSec'), 'https://portal.institute.example.test/courses/fullstack-appsec', 60.00, 1, 2, 1);

INSERT IGNORE INTO certification_enrollments
  (id, certification_id, user_id, progress_percent, current_module, enrollment_status, proof_file, verified_by, verified_at)
VALUES
  (1, 1, 5, 35, 'Analyze data', 'in_progress', NULL, NULL, NULL),
  (2, 3, 5, 100, 'Capstone project', 'submitted', 'proof/casey-ibm-data-science.pdf', NULL, NULL),
  (3, 2, 6, 100, 'Cloud concepts', 'verified', 'proof/taylor-aws-cloud-practitioner.pdf', 3, '2026-10-12 14:30:00'),
  (4, 4, 6, 60, 'Describe Azure architecture', 'in_progress', NULL, NULL, NULL),
  (5, 5, 7, 0, 'Introduction to front-end development', 'enrolled', NULL, NULL, NULL),
  (6, 6, 7, 100, 'Network automation', 'rejected', 'https://certificates.example.test/quinn-ccna-v1', NULL, NULL);

INSERT IGNORE INTO certification_verifications
  (id, enrollment_id, student_id, proof_url, proof_reference, submission_status, reviewer_id, submitted_at, decided_at, rejection_reason)
VALUES
  (1, 2, 5, NULL, 'proof/casey-ibm-data-science.pdf', 'pending', NULL, '2026-10-01 11:00:00', NULL, NULL),
  (2, 3, 6, NULL, 'proof/taylor-aws-cloud-practitioner.pdf', 'approved', 3, '2026-10-10 09:00:00', '2026-10-12 14:30:00', NULL),
  (3, 6, 7, 'https://certificates.example.test/quinn-ccna-v1', NULL, 'rejected', 4, '2026-10-08 10:00:00', '2026-10-09 16:00:00', 'Certificate credential ID is missing from the submitted proof.');

INSERT IGNORE INTO certification_progress_logs
  (id, enrollment_id, previous_progress, progress_percent, current_module, note, created_by, created_at)
VALUES
  (1, 1, 0, 10, 'Foundations', 'Completed the introductory lessons.', 5, '2026-09-02 10:00:00'),
  (2, 1, 10, 20, 'Data cleaning', 'Finished the data cleaning module.', 5, '2026-09-10 10:00:00'),
  (3, 1, 20, 35, 'Analyze data', 'Started the analysis module.', 5, '2026-09-18 10:00:00'),
  (4, 2, 0, 70, 'Machine learning', 'Completed the specialization courses.', 5, '2026-09-20 11:00:00'),
  (5, 2, 70, 100, 'Capstone project', 'Submitted the capstone and completion proof.', 5, '2026-10-01 11:00:00'),
  (6, 3, 0, 50, 'AWS Core Services', 'Completed cloud fundamentals coursework.', 6, '2026-09-15 09:00:00'),
  (7, 3, 50, 100, 'Cloud concepts', 'Submitted certification proof.', 6, '2026-10-10 09:00:00'),
  (8, 4, 0, 60, 'Describe Azure architecture', 'Completed the first two learning paths.', 6, '2026-10-03 15:00:00'),
  (9, 6, 0, 40, 'IP connectivity', 'Completed routing fundamentals.', 7, '2026-10-02 09:30:00'),
  (10, 6, 40, 100, 'Network automation', 'Finished all CCNA modules and lab assessment.', 7, '2026-10-07 14:15:00');

COMMIT;
