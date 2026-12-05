package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	mysql "github.com/go-sql-driver/mysql"

	"online-certifications-tracker/backend/internal/models"
)

var (
	ErrAssignmentNotFound = errors.New("mentor assignment not found")
	ErrAssignmentExists   = errors.New("mentor is already assigned to student")
	ErrUserHasAssignment  = errors.New("user has an active mentor assignment")
	ErrLastAdmin          = errors.New("cannot remove the last active administrator")
)

type ManagementRepository struct {
	db *sql.DB
}

func NewManagementRepository(db *sql.DB) *ManagementRepository {
	return &ManagementRepository{db: db}
}

type AdminDashboard struct {
	TotalUsers                  int64 `json:"total_users"`
	TotalStudents               int64 `json:"total_students"`
	TotalMentors                int64 `json:"total_mentors"`
	TotalCertifications         int64 `json:"total_certifications"`
	ActiveEnrollments           int64 `json:"active_enrollments"`
	CompletedCertifications     int64 `json:"completed_certifications"`
	PendingVerificationRequests int64 `json:"pending_verification_requests"`
}

type PlatformActivity struct {
	Activity      string `json:"activity"`
	UserName      string `json:"user_name"`
	Certification string `json:"certification"`
	Details       string `json:"details"`
	CreatedAt     string `json:"created_at"`
}

type MentorDashboard struct {
	TotalAssignedStudents       int64 `json:"total_assigned_students"`
	ActiveStudents              int64 `json:"active_students"`
	CompletedCertifications     int64 `json:"completed_certifications"`
	PendingVerificationRequests int64 `json:"pending_verifications"`
}

func (r *ManagementRepository) ListUsers(
	ctx context.Context,
	search string,
	role models.UserRole,
	limit int,
	offset int64,
) ([]models.User, int64, error) {
	condition := "WHERE (? = '' OR name LIKE ? OR email LIKE ?)"
	searchPattern := "%" + search + "%"
	args := []any{search, searchPattern, searchPattern}
	if role != "" {
		condition += " AND role = ?"
		args = append(args, role)
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users "+condition, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	query := `
SELECT id, name, email, role, created_at, updated_at, status
FROM users ` + condition + `
ORDER BY created_at DESC, id DESC
LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	users := make([]models.User, 0)
	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.ID, &user.Name, &user.Email, &user.Role,
			&user.CreatedAt, &user.UpdatedAt, &user.Status,
		); err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate users: %w", err)
	}
	return users, total, nil
}

func (r *ManagementRepository) GetUser(ctx context.Context, id uint64) (*models.User, error) {
	user := &models.User{}
	err := r.db.QueryRowContext(ctx, `
SELECT id, name, email, role, created_at, updated_at, status
FROM users WHERE id = ? LIMIT 1`, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.Role,
		&user.CreatedAt, &user.UpdatedAt, &user.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get managed user: %w", err)
	}
	return user, nil
}

func (r *ManagementRepository) SetUserStatus(ctx context.Context, id uint64, status uint8) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin account status update: %w", err)
	}
	defer tx.Rollback()

	activeAdmins, err := lockActiveAdmins(ctx, tx)
	if err != nil {
		return err
	}
	var role models.UserRole
	var currentStatus uint8
	err = tx.QueryRowContext(ctx, `
SELECT role, status FROM users WHERE id = ? FOR UPDATE`, id).Scan(&role, &currentStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("lock account for status update: %w", err)
	}
	if role == models.RoleAdmin && currentStatus == 1 && status == 0 {
		if len(activeAdmins) <= 1 {
			return ErrLastAdmin
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET status = ? WHERE id = ?", status, id); err != nil {
		return fmt.Errorf("update account status: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit account status update: %w", err)
	}
	return nil
}

func (r *ManagementRepository) SetUserRole(ctx context.Context, id uint64, role models.UserRole) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin account role update: %w", err)
	}
	defer tx.Rollback()

	activeAdmins, err := lockActiveAdmins(ctx, tx)
	if err != nil {
		return err
	}
	var currentRole models.UserRole
	var status uint8
	err = tx.QueryRowContext(ctx, "SELECT role, status FROM users WHERE id = ? FOR UPDATE", id).
		Scan(&currentRole, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("lock account for role update: %w", err)
	}
	if currentRole == models.RoleAdmin && status == 1 && role != models.RoleAdmin {
		if len(activeAdmins) <= 1 {
			return ErrLastAdmin
		}
	}
	if currentRole != role && (currentRole == models.RoleMentor || currentRole == models.RoleStudent) {
		var hasAssignment bool
		if err := tx.QueryRowContext(ctx, `
SELECT EXISTS(
  SELECT 1 FROM mentor_student_mapping
  WHERE status = 1 AND (mentor_id = ? OR student_id = ?)
)`, id, id).Scan(&hasAssignment); err != nil {
			return fmt.Errorf("check active mentor assignments: %w", err)
		}
		if hasAssignment {
			return ErrUserHasAssignment
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET role = ? WHERE id = ?", role, id); err != nil {
		return fmt.Errorf("update account role: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit account role update: %w", err)
	}
	return nil
}

func lockActiveAdmins(ctx context.Context, tx *sql.Tx) ([]uint64, error) {
	rows, err := tx.QueryContext(ctx, `
SELECT id FROM users WHERE role = 'admin' AND status = 1 ORDER BY id FOR UPDATE`)
	if err != nil {
		return nil, fmt.Errorf("lock active administrators: %w", err)
	}
	defer rows.Close()
	admins := make([]uint64, 0)
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan active administrator: %w", err)
		}
		admins = append(admins, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active administrators: %w", err)
	}
	return admins, nil
}

func (r *ManagementRepository) CreateAssignment(
	ctx context.Context,
	mentorID, studentID uint64,
) (*models.MentorAssignment, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin mentor assignment: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
SELECT id, role, status FROM users WHERE id IN (?, ?) ORDER BY id FOR UPDATE`,
		mentorID, studentID,
	)
	if err != nil {
		return nil, fmt.Errorf("lock assignment users: %w", err)
	}
	users := make(map[uint64]struct {
		role   models.UserRole
		status uint8
	}, 2)
	for rows.Next() {
		var id uint64
		var role models.UserRole
		var status uint8
		if err := rows.Scan(&id, &role, &status); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan assignment user: %w", err)
		}
		users[id] = struct {
			role   models.UserRole
			status uint8
		}{role, status}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate assignment users: %w", err)
	}
	rows.Close()
	mentor, mentorExists := users[mentorID]
	student, studentExists := users[studentID]
	if !mentorExists || !studentExists ||
		mentor.role != models.RoleMentor || mentor.status != 1 ||
		student.role != models.RoleStudent || student.status != 1 {
		return nil, ErrUserNotFound
	}

	var activeID uint64
	var currentMentor uint64
	err = tx.QueryRowContext(ctx, `
SELECT id, mentor_id FROM mentor_student_mapping
WHERE student_id = ? AND status = 1 FOR UPDATE`, studentID).Scan(&activeID, &currentMentor)
	if err == nil {
		if currentMentor == mentorID {
			return nil, ErrAssignmentExists
		}
		if _, err := tx.ExecContext(ctx, `
UPDATE mentor_student_mapping
SET status = 0, ended_at = CURRENT_TIMESTAMP
WHERE id = ? AND status = 1`, activeID); err != nil {
			return nil, fmt.Errorf("end previous mentor assignment: %w", err)
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("check existing mentor assignment: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
INSERT INTO mentor_student_mapping (mentor_id, student_id)
VALUES (?, ?)`, mentorID, studentID)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, ErrAssignmentExists
		}
		return nil, fmt.Errorf("create mentor assignment: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("read created mentor assignment ID: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit mentor assignment: %w", err)
	}
	return r.GetAssignment(ctx, uint64(id))
}

func (r *ManagementRepository) EndAssignment(ctx context.Context, id uint64) error {
	result, err := r.db.ExecContext(ctx, `
UPDATE mentor_student_mapping
SET status = 0, ended_at = CURRENT_TIMESTAMP
WHERE id = ? AND status = 1`, id)
	if err != nil {
		return fmt.Errorf("end mentor assignment: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check ended mentor assignment: %w", err)
	}
	if affected != 1 {
		return ErrAssignmentNotFound
	}
	return nil
}

func (r *ManagementRepository) ListAssignments(
	ctx context.Context,
	limit int,
	offset int64,
) ([]models.MentorAssignment, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM mentor_student_mapping",
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count mentor assignments: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, assignmentSelect+`
ORDER BY m.created_at DESC, m.id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list mentor assignments: %w", err)
	}
	defer rows.Close()
	assignments := make([]models.MentorAssignment, 0)
	for rows.Next() {
		assignment, err := scanAssignment(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan mentor assignment: %w", err)
		}
		assignments = append(assignments, *assignment)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate mentor assignments: %w", err)
	}
	return assignments, total, nil
}

func (r *ManagementRepository) GetAssignment(ctx context.Context, id uint64) (*models.MentorAssignment, error) {
	assignment, err := scanAssignment(r.db.QueryRowContext(
		ctx, assignmentSelect+"WHERE m.id = ?", id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAssignmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get mentor assignment: %w", err)
	}
	return assignment, nil
}

const assignmentSelect = `
SELECT m.id, m.created_at, m.ended_at, m.status,
       mentor.id, mentor.name, mentor.email, mentor.role,
       student.id, student.name, student.email, student.role
FROM mentor_student_mapping AS m
JOIN users AS mentor ON mentor.id = m.mentor_id
JOIN users AS student ON student.id = m.student_id `

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAssignment(scanner rowScanner) (*models.MentorAssignment, error) {
	assignment := &models.MentorAssignment{}
	var endedAt sql.NullTime
	var status uint8
	err := scanner.Scan(
		&assignment.ID, &assignment.CreatedAt, &endedAt, &status,
		&assignment.Mentor.ID, &assignment.Mentor.Name, &assignment.Mentor.Email, &assignment.Mentor.Role,
		&assignment.Student.ID, &assignment.Student.Name, &assignment.Student.Email, &assignment.Student.Role,
	)
	if err != nil {
		return nil, err
	}
	assignment.Active = status == 1
	if endedAt.Valid {
		assignment.EndedAt = &endedAt.Time
	}
	return assignment, nil
}

func (r *ManagementRepository) AdminDashboard(ctx context.Context) (*AdminDashboard, error) {
	result := &AdminDashboard{}
	err := r.db.QueryRowContext(ctx, `
SELECT
  (SELECT COUNT(*) FROM users),
  (SELECT COUNT(*) FROM users WHERE role = 'student'),
  (SELECT COUNT(*) FROM users WHERE role = 'mentor'),
  (SELECT COUNT(*) FROM certifications),
  (SELECT COUNT(*) FROM certification_enrollments WHERE status = 1),
  (SELECT COUNT(*) FROM certification_enrollments WHERE status = 1 AND enrollment_status = 'verified'),
  (SELECT COUNT(*) FROM certification_verifications v
   JOIN certification_enrollments e ON e.id = v.enrollment_id
   WHERE v.submission_status = 'pending' AND e.status = 1)
`).Scan(
		&result.TotalUsers, &result.TotalStudents, &result.TotalMentors,
		&result.TotalCertifications, &result.ActiveEnrollments,
		&result.CompletedCertifications, &result.PendingVerificationRequests,
	)
	if err != nil {
		return nil, fmt.Errorf("calculate admin dashboard: %w", err)
	}
	return result, nil
}

func (r *ManagementRepository) RecentPlatformActivity(ctx context.Context, limit int) ([]PlatformActivity, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT activity, user_name, certification, details, created_at
FROM (
  SELECT 'progress' AS activity, actor.name AS user_name, c.title AS certification,
         CONCAT(pl.progress_percent, '% progress', IFNULL(CONCAT(': ', pl.note), '')) AS details,
         pl.created_at AS created_at
  FROM certification_progress_logs AS pl
  JOIN certification_enrollments AS e ON e.id = pl.enrollment_id
  JOIN certifications AS c ON c.id = e.certification_id
  JOIN users AS actor ON actor.id = pl.created_by
  WHERE e.status = 1
  UNION ALL
  SELECT e.enrollment_status AS activity, student.name AS user_name, c.title AS certification,
         CONCAT(e.progress_percent, '% progress') AS details,
         e.updated_at AS created_at
  FROM certification_enrollments AS e
  JOIN certifications AS c ON c.id = e.certification_id
  JOIN users AS student ON student.id = e.user_id
  WHERE e.status = 1
  UNION ALL
  SELECT CONCAT('verification_', v.submission_status) AS activity, student.name AS user_name,
         c.title AS certification,
         COALESCE(v.rejection_reason, CONCAT('Proof submitted: ', COALESCE(v.proof_reference, v.proof_url))) AS details,
         COALESCE(v.decided_at, v.submitted_at) AS created_at
  FROM certification_verifications AS v
  JOIN certification_enrollments AS e ON e.id = v.enrollment_id
  JOIN certifications AS c ON c.id = e.certification_id
  JOIN users AS student ON student.id = v.student_id
  WHERE e.status = 1
) AS platform_activity
ORDER BY created_at DESC
LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("query recent platform activity: %w", err)
	}
	defer rows.Close()
	activities := make([]PlatformActivity, 0)
	for rows.Next() {
		var activity PlatformActivity
		var createdAt sql.NullTime
		if err := rows.Scan(
			&activity.Activity, &activity.UserName, &activity.Certification,
			&activity.Details, &createdAt,
		); err != nil {
			return nil, fmt.Errorf("scan platform activity: %w", err)
		}
		if createdAt.Valid {
			activity.CreatedAt = createdAt.Time.Format("2006-01-02T15:04:05Z07:00")
		}
		activities = append(activities, activity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate platform activity: %w", err)
	}
	return activities, nil
}

func (r *ManagementRepository) MentorDashboard(ctx context.Context, mentorID uint64) (*MentorDashboard, error) {
	result := &MentorDashboard{}
	err := r.db.QueryRowContext(ctx, `
SELECT
  (SELECT COUNT(*) FROM mentor_student_mapping WHERE mentor_id = ? AND status = 1),
  (SELECT COUNT(*) FROM mentor_student_mapping m
   JOIN users u ON u.id = m.student_id
   WHERE m.mentor_id = ? AND m.status = 1 AND u.status = 1),
  (SELECT COUNT(*) FROM certification_enrollments e
   JOIN mentor_student_mapping m ON m.student_id = e.user_id AND m.status = 1
   WHERE m.mentor_id = ? AND e.status = 1 AND e.enrollment_status = 'verified'),
  (SELECT COUNT(*) FROM certification_verifications v
   JOIN certification_enrollments e ON e.id = v.enrollment_id
   JOIN mentor_student_mapping m ON m.student_id = v.student_id AND m.status = 1
   WHERE m.mentor_id = ? AND v.submission_status = 'pending' AND e.status = 1)
`, mentorID, mentorID, mentorID, mentorID).Scan(
		&result.TotalAssignedStudents, &result.ActiveStudents,
		&result.CompletedCertifications, &result.PendingVerificationRequests,
	)
	if err != nil {
		return nil, fmt.Errorf("calculate mentor dashboard: %w", err)
	}
	return result, nil
}

func (r *ManagementRepository) MentorRecentProgress(
	ctx context.Context,
	mentorID uint64,
	limit int,
) ([]models.ProgressActivity, error) {
	return r.progressActivity(ctx, `
WHERE m.mentor_id = ? AND m.status = 1 AND e.status = 1`, []any{mentorID}, limit)
}

func (r *ManagementRepository) MentorStudents(
	ctx context.Context,
	mentorID uint64,
	limit int,
	offset int64,
) ([]models.MentorStudentListItem, int64, error) {
	const joins = `
FROM mentor_student_mapping m
JOIN users u ON u.id = m.student_id
LEFT JOIN certification_enrollments e ON e.user_id = u.id AND e.status = 1
LEFT JOIN certification_progress_logs pl ON pl.enrollment_id = e.id`
	var total int64
	if err := r.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM mentor_student_mapping m
JOIN users u ON u.id = m.student_id
WHERE m.mentor_id = ? AND m.status = 1 AND u.status = 1`, mentorID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count mentor students: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT u.id, u.name, u.email, u.role,
       COUNT(DISTINCT e.id) AS active_enrollment_count,
       MAX(pl.created_at) AS last_activity_at
`+joins+`
WHERE m.mentor_id = ? AND m.status = 1 AND u.status = 1
GROUP BY u.id, u.name, u.email, u.role
ORDER BY u.name, u.id
LIMIT ? OFFSET ?`, mentorID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list mentor students: %w", err)
	}
	defer rows.Close()
	students := make([]models.MentorStudentListItem, 0)
	for rows.Next() {
		var item models.MentorStudentListItem
		var lastActivity sql.NullTime
		if err := rows.Scan(
			&item.Student.ID, &item.Student.Name, &item.Student.Email, &item.Student.Role,
			&item.ActiveEnrollmentCount, &lastActivity,
		); err != nil {
			return nil, 0, fmt.Errorf("scan mentor student: %w", err)
		}
		if lastActivity.Valid {
			item.LastActivityAt = &lastActivity.Time
		}
		students = append(students, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate mentor students: %w", err)
	}
	return students, total, nil
}

func (r *ManagementRepository) MentorStudent(
	ctx context.Context,
	mentorID, studentID uint64,
) (*models.MentorStudent, error) {
	result := &models.MentorStudent{}
	err := r.db.QueryRowContext(ctx, `
SELECT u.id, u.name, u.email, u.role
FROM users u
JOIN mentor_student_mapping m ON m.student_id = u.id
WHERE m.mentor_id = ? AND m.student_id = ? AND m.status = 1
  AND u.role = 'student' AND u.status = 1`, mentorID, studentID).Scan(
		&result.Student.ID, &result.Student.Name, &result.Student.Email, &result.Student.Role,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load assigned student: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, `
SELECT e.id, e.certification_id, c.title, e.progress_percent, e.enrollment_status,
       e.updated_at, e.verified_by, e.verified_at
FROM certification_enrollments e
JOIN certifications c ON c.id = e.certification_id
WHERE e.user_id = ? AND e.status = 1
ORDER BY e.updated_at DESC, e.id DESC`, studentID)
	if err != nil {
		return nil, fmt.Errorf("list student enrollments: %w", err)
	}
	result.ActiveEnrollments = make([]models.MentorEnrollment, 0)
	for rows.Next() {
		var enrollment models.MentorEnrollment
		var verifiedBy sql.NullInt64
		var verifiedAt sql.NullTime
		if err := rows.Scan(
			&enrollment.ID, &enrollment.CertificationID, &enrollment.Certification,
			&enrollment.ProgressPercent, &enrollment.Status, &enrollment.UpdatedAt,
			&verifiedBy, &verifiedAt,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan student enrollment: %w", err)
		}
		if verifiedBy.Valid {
			value := uint64(verifiedBy.Int64)
			enrollment.VerifiedBy = &value
		}
		if verifiedAt.Valid {
			enrollment.VerifiedAt = &verifiedAt.Time
		}
		result.ActiveEnrollments = append(result.ActiveEnrollments, enrollment)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate student enrollments: %w", err)
	}
	rows.Close()

	result.RecentActivity, err = r.studentProgress(ctx, studentID, 10)
	if err != nil {
		return nil, err
	}
	result.VerificationHistory, err = r.studentVerificationHistory(ctx, studentID)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *ManagementRepository) StudentNeedsAttention(ctx context.Context, mentorID uint64, limit int) ([]models.MentorStudentListItem, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT DISTINCT u.id, u.name, u.email, u.role,
       (SELECT COUNT(*) FROM certification_enrollments active_e
        WHERE active_e.user_id = u.id AND active_e.status = 1) AS active_enrollments,
       NULL AS last_activity_at
FROM mentor_student_mapping m
JOIN users u ON u.id = m.student_id
JOIN certification_enrollments e ON e.user_id = u.id AND e.status = 1
WHERE m.mentor_id = ? AND m.status = 1 AND u.status = 1
  AND (EXISTS (
         SELECT 1 FROM certification_verifications v
         JOIN certification_enrollments ve ON ve.id = v.enrollment_id
         WHERE v.student_id = u.id AND v.submission_status = 'pending' AND ve.status = 1
       )
       OR (e.enrollment_status IN ('enrolled', 'in_progress')
           AND e.updated_at < DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 14 DAY)))
ORDER BY u.name, u.id LIMIT ?`, mentorID, limit)
	if err != nil {
		return nil, fmt.Errorf("query students requiring attention: %w", err)
	}
	defer rows.Close()
	students := make([]models.MentorStudentListItem, 0)
	for rows.Next() {
		var item models.MentorStudentListItem
		var lastActivity sql.NullTime
		if err := rows.Scan(
			&item.Student.ID, &item.Student.Name, &item.Student.Email, &item.Student.Role,
			&item.ActiveEnrollmentCount, &lastActivity,
		); err != nil {
			return nil, fmt.Errorf("scan student requiring attention: %w", err)
		}
		if lastActivity.Valid {
			item.LastActivityAt = &lastActivity.Time
		}
		students = append(students, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate students requiring attention: %w", err)
	}
	return students, nil
}

func (r *ManagementRepository) progressActivity(
	ctx context.Context,
	filter string,
	args []any,
	limit int,
) ([]models.ProgressActivity, error) {
	query := `
SELECT u.id, u.name, e.id, c.title, pl.progress_percent, pl.note, pl.created_at
FROM certification_progress_logs pl
JOIN certification_enrollments e ON e.id = pl.enrollment_id
JOIN certifications c ON c.id = e.certification_id
JOIN users u ON u.id = e.user_id
JOIN mentor_student_mapping m ON m.student_id = u.id ` + filter + `
ORDER BY pl.created_at DESC, pl.id DESC LIMIT ?`
	listArgs := append(append([]any{}, args...), limit)
	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, fmt.Errorf("query progress activity: %w", err)
	}
	defer rows.Close()
	return scanProgressActivities(rows)
}

func (r *ManagementRepository) studentProgress(
	ctx context.Context,
	studentID uint64,
	limit int,
) ([]models.ProgressActivity, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT u.id, u.name, e.id, c.title, pl.progress_percent, pl.note, pl.created_at
FROM certification_progress_logs pl
JOIN certification_enrollments e ON e.id = pl.enrollment_id
JOIN certifications c ON c.id = e.certification_id
JOIN users u ON u.id = e.user_id
WHERE u.id = ? AND e.status = 1
ORDER BY pl.created_at DESC, pl.id DESC LIMIT ?`, studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("query student progress activity: %w", err)
	}
	defer rows.Close()
	return scanProgressActivities(rows)
}

func scanProgressActivities(rows *sql.Rows) ([]models.ProgressActivity, error) {
	activities := make([]models.ProgressActivity, 0)
	for rows.Next() {
		var activity models.ProgressActivity
		var note sql.NullString
		if err := rows.Scan(
			&activity.StudentID, &activity.StudentName, &activity.EnrollmentID,
			&activity.Certification, &activity.ProgressPercent, &note, &activity.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan progress activity: %w", err)
		}
		if note.Valid {
			activity.Note = note.String
		}
		activities = append(activities, activity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate progress activity: %w", err)
	}
	return activities, nil
}

func (r *ManagementRepository) studentVerificationHistory(
	ctx context.Context,
	studentID uint64,
) ([]models.Verification, error) {
	rows, err := r.db.QueryContext(
		ctx,
		verificationSelect+` WHERE v.student_id = ? AND e.status = 1 ORDER BY v.submitted_at DESC, v.id DESC`,
		studentID,
	)
	if err != nil {
		return nil, fmt.Errorf("query student verification history: %w", err)
	}
	defer rows.Close()
	history := make([]models.Verification, 0)
	for rows.Next() {
		review, err := scanVerification(rows)
		if err != nil {
			return nil, fmt.Errorf("scan verification review: %w", err)
		}
		history = append(history, *review)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate verification history: %w", err)
	}
	return history, nil
}
