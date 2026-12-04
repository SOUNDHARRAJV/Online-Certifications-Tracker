-- Least-privilege MySQL application user for production runtime.
-- Replace 'REPLACE_WITH_STRONG_PASSWORD' and host restriction before executing as DBA.

CREATE USER IF NOT EXISTS 'oct_app'@'%' IDENTIFIED BY 'REPLACE_WITH_STRONG_PASSWORD';

GRANT SELECT, INSERT, UPDATE, DELETE
  ON online_certifications_tracker.*
  TO 'oct_app'@'%';

FLUSH PRIVILEGES;
