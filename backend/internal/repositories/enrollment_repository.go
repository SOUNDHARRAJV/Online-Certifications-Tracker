package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	mysql "github.com/go-sql-driver/mysql"

	"online-certifications-tracker/backend/internal/models"
)

var (
	ErrEnrollmentNotFound       = errors.New("enrollment not found")
	ErrCertificationUnavailable = errors.New("certification unavailable")
	ErrEnrollmentAlreadyExists  = errors.New("active enrollment already exists")
	ErrEnrollmentChanged        = errors.New("enrollment changed")
	ErrInvalidAssignmentTarget  = errors.New("selected user must be an active student")
)

type EnrollmentRepository struct {
	db *sql.DB
}

func NewEnrollmentRepository(db *sql.DB) *EnrollmentRepository {
	return &EnrollmentRepository{db: db}
}

func (r *EnrollmentRepository) Create(ctx context.Context, studentID, certificationID uint64) (*models.Enrollment, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin enrollment transaction: %w", err)
	}
	defer tx.Rollback()

	var available uint64
	err = tx.QueryRowContext(ctx, `
SELECT id FROM certifications
WHERE id = ? AND status = 1 AND enrollment_open = 1
FOR UPDATE`, certificationID).Scan(&available)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCertificationUnavailable
	}
	if err != nil {
		return nil, fmt.Errorf("check certification availability: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
INSERT INTO certification_enrollments (certification_id, user_id, enrollment_status)
VALUES (?, ?, 'enrolled')`, certificationID, studentID)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, ErrEnrollmentAlreadyExists
		}
		return nil, fmt.Errorf("create enrollment: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get created enrollment ID: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit enrollment transaction: %w", err)
	}
	return r.GetByID(ctx, uint64(id))
}

func (r *EnrollmentRepository) AdminAssign(ctx context.Context, studentID, certificationID uint64) (*models.Enrollment, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin admin assignment transaction: %w", err)
	}
	defer tx.Rollback()

	var role models.UserRole
	var userStatus uint8
	err = tx.QueryRowContext(ctx, `
SELECT role, status FROM users WHERE id = ? FOR UPDATE`, studentID).Scan(&role, &userStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("check student for admin assignment: %w", err)
	}
	if userStatus != 1 || role != models.RoleStudent {
		return nil, ErrInvalidAssignmentTarget
	}

	var certID uint64
	err = tx.QueryRowContext(ctx, `
SELECT id FROM certifications
WHERE id = ? AND status = 1
FOR UPDATE`, certificationID).Scan(&certID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCertificationUnavailable
	}
	if err != nil {
		return nil, fmt.Errorf("check certification for admin assignment: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
INSERT INTO certification_enrollments (certification_id, user_id, enrollment_status)
VALUES (?, ?, 'enrolled')`, certificationID, studentID)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, ErrEnrollmentAlreadyExists
		}
		return nil, fmt.Errorf("create admin assignment enrollment: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get assigned enrollment ID: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit admin assignment transaction: %w", err)
	}
	return r.GetByID(ctx, uint64(id))
}

func (r *EnrollmentRepository) ListAllActive(
	ctx context.Context,
	studentID uint64,
	enrollmentStatus string,
	limit int,
	offset int64,
) ([]models.Enrollment, int64, error) {
	condition := "certification_enrollments.status = 1"
	args := make([]any, 0, 2)
	if studentID > 0 {
		condition += " AND certification_enrollments.user_id = ?"
		args = append(args, studentID)
	}
	if enrollmentStatus != "" {
		condition += " AND certification_enrollments.enrollment_status = ?"
		args = append(args, enrollmentStatus)
	}

	var total int64
	if err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM certification_enrollments WHERE "+condition,
		args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count active enrollments: %w", err)
	}

	query := `
SELECT certification_enrollments.id, certification_enrollments.user_id,
       users.name, users.email,
       certifications.id, certifications.title, certifications.provider,
       certifications.category, certifications.difficulty, certifications.hours,
       certification_enrollments.progress_percent,
       certification_enrollments.current_module, certification_enrollments.completed_modules,
       certification_enrollments.enrollment_status,
       certification_enrollments.created_at, certification_enrollments.status,
       certification_enrollments.proof_file
FROM certification_enrollments
JOIN users ON users.id = certification_enrollments.user_id
JOIN certifications ON certifications.id = certification_enrollments.certification_id
WHERE ` + condition + `
ORDER BY certification_enrollments.updated_at DESC, certification_enrollments.id DESC
LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list active enrollments: %w", err)
	}
	defer rows.Close()

	enrollments := make([]models.Enrollment, 0)
	for rows.Next() {
		enrollment, err := scanAdminEnrollment(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan active enrollment: %w", err)
		}
		enrollments = append(enrollments, *enrollment)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate active enrollments: %w", err)
	}
	return enrollments, total, nil
}

func (r *EnrollmentRepository) ListByStudent(
	ctx context.Context,
	studentID uint64,
	_ bool,
	limit int,
	offset int64,
) ([]models.Enrollment, int64, error) {
	condition := "user_id = ? AND certification_enrollments.status = 1"
	args := []any{studentID}
	var total int64
	if err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM certification_enrollments WHERE "+condition,
		args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count enrollments: %w", err)
	}

	query := enrollmentSelect + " WHERE " + condition +
		" ORDER BY certification_enrollments.created_at DESC, certification_enrollments.id DESC LIMIT ? OFFSET ?"
	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list enrollments: %w", err)
	}
	defer rows.Close()

	enrollments := make([]models.Enrollment, 0)
	for rows.Next() {
		enrollment, err := scanEnrollment(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan enrollment: %w", err)
		}
		enrollments = append(enrollments, *enrollment)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate enrollments: %w", err)
	}
	return enrollments, total, nil
}

func (r *EnrollmentRepository) GetByID(ctx context.Context, id uint64) (*models.Enrollment, error) {
	enrollment, err := scanEnrollment(r.db.QueryRowContext(
		ctx,
		enrollmentSelect+" WHERE certification_enrollments.id = ? AND certification_enrollments.status = 1",
		id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnrollmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get enrollment: %w", err)
	}
	return enrollment, nil
}

func (r *EnrollmentRepository) IsMentorAssigned(ctx context.Context, mentorID, studentID uint64) (bool, error) {
	var assigned bool
	if err := r.db.QueryRowContext(ctx, `
SELECT EXISTS(
	SELECT 1 FROM mentor_student_mapping
	WHERE mentor_id = ? AND student_id = ? AND status = 1
)`, mentorID, studentID).Scan(&assigned); err != nil {
		return false, fmt.Errorf("check mentor assignment: %w", err)
	}
	return assigned, nil
}

func (r *EnrollmentRepository) UpdateStatus(
	ctx context.Context,
	id uint64,
	currentStatus string,
	wasActive bool,
	newStatus string,
	actorID uint64,
) error {
	active := uint8(1)
	if newStatus == "cancelled" || newStatus == "withdrawn" {
		active = 0
	}
	var verifiedBy any
	if newStatus == "verified" {
		verifiedBy = actorID
	}

	var result sql.Result
	var err error
	if newStatus == "verified" {
		result, err = r.db.ExecContext(ctx, `
UPDATE certification_enrollments
SET enrollment_status = ?, status = ?, verified_by = ?, verified_at = CURRENT_TIMESTAMP
WHERE id = ? AND enrollment_status = ? AND status = ?`,
			newStatus, active, verifiedBy, id, currentStatus, boolToStatus(wasActive))
	} else {
		result, err = r.db.ExecContext(ctx, `
UPDATE certification_enrollments
SET enrollment_status = ?, status = ?, verified_by = NULL, verified_at = NULL
WHERE id = ? AND enrollment_status = ? AND status = ?`,
			newStatus, active, id, currentStatus, boolToStatus(wasActive))
	}
	if err != nil {
		return fmt.Errorf("update enrollment status: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated enrollment: %w", err)
	}
	if affected != 1 {
		return ErrEnrollmentChanged
	}
	return nil
}

const enrollmentSelect = `
SELECT certification_enrollments.id, certification_enrollments.user_id,
       certifications.id, certifications.title, certifications.provider,
       certifications.category, certifications.difficulty, certifications.hours,
       certification_enrollments.progress_percent,
       certification_enrollments.current_module, certification_enrollments.completed_modules,
       certification_enrollments.enrollment_status,
       certification_enrollments.created_at, certification_enrollments.status,
       certification_enrollments.proof_file
FROM certification_enrollments
JOIN certifications ON certifications.id = certification_enrollments.certification_id`

type enrollmentScanner interface {
	Scan(dest ...any) error
}

func scanEnrollment(scanner enrollmentScanner) (*models.Enrollment, error) {
	enrollment := &models.Enrollment{}
	var active uint8
	var proofFile, currentModule sql.NullString
	var completedModulesJSON []byte
	err := scanner.Scan(
		&enrollment.ID,
		&enrollment.StudentID,
		&enrollment.Certification.ID,
		&enrollment.Certification.Title,
		&enrollment.Certification.Provider,
		&enrollment.Certification.Category,
		&enrollment.Certification.Difficulty,
		&enrollment.Certification.Duration,
		&enrollment.ProgressPercent,
		&currentModule,
		&completedModulesJSON,
		&enrollment.EnrollmentStatus,
		&enrollment.EnrollmentDate,
		&active,
		&proofFile,
	)
	if err != nil {
		return nil, err
	}
	enrollment.Active = active == 1
	enrollment.CurrentModule = currentModule.String
	if err := json.Unmarshal(completedModulesJSON, &enrollment.CompletedModules); err != nil {
		return nil, fmt.Errorf("decode enrollment completed modules: %w", err)
	}
	if enrollment.CompletedModules == nil {
		enrollment.CompletedModules = []string{}
	}
	enrollment.HasProof = proofFile.Valid && proofFile.String != ""
	enrollment.ProofFile = proofFile.String
	enrollment.CompletionStatus = deriveCompletionStatus(enrollment.EnrollmentStatus)
	return enrollment, nil
}

func scanAdminEnrollment(scanner enrollmentScanner) (*models.Enrollment, error) {
	enrollment := &models.Enrollment{}
	var active uint8
	var proofFile, currentModule sql.NullString
	var completedModulesJSON []byte
	err := scanner.Scan(
		&enrollment.ID,
		&enrollment.StudentID,
		&enrollment.StudentName,
		&enrollment.StudentEmail,
		&enrollment.Certification.ID,
		&enrollment.Certification.Title,
		&enrollment.Certification.Provider,
		&enrollment.Certification.Category,
		&enrollment.Certification.Difficulty,
		&enrollment.Certification.Duration,
		&enrollment.ProgressPercent,
		&currentModule,
		&completedModulesJSON,
		&enrollment.EnrollmentStatus,
		&enrollment.EnrollmentDate,
		&active,
		&proofFile,
	)
	if err != nil {
		return nil, err
	}
	enrollment.Active = active == 1
	enrollment.CurrentModule = currentModule.String
	if err := json.Unmarshal(completedModulesJSON, &enrollment.CompletedModules); err != nil {
		return nil, fmt.Errorf("decode enrollment completed modules: %w", err)
	}
	if enrollment.CompletedModules == nil {
		enrollment.CompletedModules = []string{}
	}
	enrollment.HasProof = proofFile.Valid && proofFile.String != ""
	enrollment.ProofFile = proofFile.String
	enrollment.CompletionStatus = deriveCompletionStatus(enrollment.EnrollmentStatus)
	return enrollment, nil
}

func deriveCompletionStatus(enrollmentStatus string) string {
	switch enrollmentStatus {
	case "verified":
		return "completed"
	case "submitted":
		return "pending_verification"
	case "rejected":
		return "rejected"
	default:
		return "pending"
	}
}

func boolToStatus(active bool) uint8 {
	if active {
		return 1
	}
	return 0
}

func (r *EnrollmentRepository) StudentDashboard(ctx context.Context, studentID uint64) (*models.StudentDashboard, []models.StudentActivity, error) {
	dashboard := &models.StudentDashboard{}
	var overall sql.NullFloat64
	err := r.db.QueryRowContext(ctx, `
SELECT
  (SELECT COUNT(*) FROM certification_enrollments WHERE user_id = ? AND status = 1),
  (SELECT COUNT(*) FROM certification_enrollments WHERE user_id = ? AND status = 1 AND enrollment_status IN ('enrolled', 'in_progress', 'submitted', 'rejected')),
  (SELECT COUNT(*) FROM certification_enrollments WHERE user_id = ? AND status = 1 AND enrollment_status = 'verified'),
  (SELECT COUNT(*) FROM certification_verifications v
   JOIN certification_enrollments e ON e.id = v.enrollment_id
   WHERE v.student_id = ? AND v.submission_status = 'pending' AND e.status = 1),
  (SELECT COALESCE(AVG(progress_percent), 0) FROM certification_enrollments WHERE user_id = ? AND status = 1)
`, studentID, studentID, studentID, studentID, studentID).Scan(
		&dashboard.TotalEnrolled,
		&dashboard.ActiveCertifications,
		&dashboard.CompletedCerts,
		&dashboard.PendingVerifications,
		&overall,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("calculate student dashboard: %w", err)
	}
	if overall.Valid {
		dashboard.OverallProgress = overall.Float64
	}

	rows, err := r.db.QueryContext(ctx, `
SELECT activity, enrollment_id, certification, details, created_at
FROM (
  SELECT 'progress' AS activity, e.id AS enrollment_id, c.title AS certification,
         CONCAT(pl.progress_percent, '% progress', IFNULL(CONCAT(' — ', pl.note), '')) AS details,
         pl.created_at AS created_at
  FROM certification_progress_logs pl
  JOIN certification_enrollments e ON e.id = pl.enrollment_id
  JOIN certifications c ON c.id = e.certification_id
  WHERE e.user_id = ? AND e.status = 1
  UNION ALL
  SELECT CONCAT('verification_', v.submission_status) AS activity, e.id AS enrollment_id, c.title AS certification,
         COALESCE(v.rejection_reason, CONCAT('Proof submitted: ', COALESCE(v.proof_reference, v.proof_url))) AS details,
         COALESCE(v.decided_at, v.submitted_at) AS created_at
  FROM certification_verifications v
  JOIN certification_enrollments e ON e.id = v.enrollment_id
  JOIN certifications c ON c.id = e.certification_id
  WHERE v.student_id = ? AND e.status = 1
) AS student_activity
ORDER BY created_at DESC
LIMIT 10`, studentID, studentID)
	if err != nil {
		return nil, nil, fmt.Errorf("query student activity: %w", err)
	}
	defer rows.Close()

	activities := make([]models.StudentActivity, 0)
	for rows.Next() {
		var item models.StudentActivity
		if err := rows.Scan(&item.Activity, &item.EnrollmentID, &item.Certification, &item.Details, &item.CreatedAt); err != nil {
			return nil, nil, fmt.Errorf("scan student activity: %w", err)
		}
		activities = append(activities, item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate student activity: %w", err)
	}
	return dashboard, activities, nil
}
