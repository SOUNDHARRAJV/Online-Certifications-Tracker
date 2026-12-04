package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"online-certifications-tracker/backend/internal/models"
)

var (
	ErrProgressDecrease       = errors.New("progress cannot decrease")
	ErrProgressUpdateConflict = errors.New("progress cannot be updated in the current state")
	ErrVerificationNotFound   = errors.New("verification not found")
	ErrVerificationConflict   = errors.New("verification is no longer pending")
	ErrMentorNotAssigned      = errors.New("mentor is not assigned to student")
	ErrProofNotReady          = errors.New("enrollment is not ready for proof submission")
)

func (r *EnrollmentRepository) UpdateProgress(
	ctx context.Context,
	enrollmentID, studentID uint64,
	progress uint8,
	currentModule string,
	completedModules []string,
	note string,
) (*models.ProgressRecord, error) {
	modulesJSON, err := json.Marshal(completedModules)
	if err != nil {
		return nil, fmt.Errorf("encode completed modules: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin progress transaction: %w", err)
	}
	defer tx.Rollback()

	var previous uint8
	var status string
	var active uint8
	err = tx.QueryRowContext(ctx, `
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`, enrollmentID, studentID).Scan(&previous, &status, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnrollmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock enrollment for progress update: %w", err)
	}
	if active != 1 || status == "verified" || status == "submitted" ||
		status == "cancelled" || status == "withdrawn" {
		return nil, ErrProgressUpdateConflict
	}
	if progress < previous {
		return nil, ErrProgressDecrease
	}

	newStatus := "in_progress"
	if progress == 100 {
		newStatus = "pending_completion"
	}
	result, err := tx.ExecContext(ctx, `
UPDATE certification_enrollments
SET progress_percent = ?, current_module = ?, completed_modules = ?,
    enrollment_status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND user_id = ? AND status = 1`,
		progress, nullableDBString(currentModule), modulesJSON, newStatus, enrollmentID, studentID)
	if err != nil {
		return nil, fmt.Errorf("update enrollment progress: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("check enrollment progress update: %w", err)
	}
	if affected != 1 {
		return nil, ErrEnrollmentChanged
	}
	result, err = tx.ExecContext(ctx, `
INSERT INTO certification_progress_logs
  (enrollment_id, progress_percent, current_module, completed_modules, note, created_by)
VALUES (?, ?, ?, ?, ?, ?)`,
		enrollmentID, progress, nullableDBString(currentModule), modulesJSON, nullableDBString(note), studentID)
	if err != nil {
		return nil, fmt.Errorf("append progress history: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get progress record ID: %w", err)
	}
	record, err := scanProgress(tx.QueryRowContext(ctx, `
SELECT id, enrollment_id, progress_percent, current_module, completed_modules,
       note, created_by, created_at
FROM certification_progress_logs WHERE id = ?`, id))
	if err != nil {
		return nil, fmt.Errorf("read created progress record: %w", err)
	}
	record.EnrollmentStatus = newStatus
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit progress transaction: %w", err)
	}
	return record, nil
}

func (r *EnrollmentRepository) ProgressHistory(ctx context.Context, enrollmentID uint64) ([]models.ProgressRecord, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, enrollment_id, progress_percent, current_module, completed_modules,
       note, created_by, created_at
FROM certification_progress_logs
WHERE enrollment_id = ?
ORDER BY created_at ASC, id ASC`, enrollmentID)
	if err != nil {
		return nil, fmt.Errorf("list progress history: %w", err)
	}
	defer rows.Close()
	records := make([]models.ProgressRecord, 0)
	for rows.Next() {
		record, err := scanProgress(rows)
		if err != nil {
			return nil, fmt.Errorf("scan progress record: %w", err)
		}
		records = append(records, *record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate progress history: %w", err)
	}
	return records, nil
}

func (r *EnrollmentRepository) SubmitProof(
	ctx context.Context,
	enrollmentID, studentID uint64,
	proofURL, proofReference string,
) (*models.Verification, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin proof submission transaction: %w", err)
	}
	defer tx.Rollback()

	var progress uint8
	var status string
	var active uint8
	err = tx.QueryRowContext(ctx, `
SELECT progress_percent, enrollment_status, status
FROM certification_enrollments
WHERE id = ? AND user_id = ?
FOR UPDATE`, enrollmentID, studentID).Scan(&progress, &status, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEnrollmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock enrollment for proof submission: %w", err)
	}
	if active != 1 || progress != 100 || (status != "pending_completion" && status != "rejected") {
		return nil, ErrProofNotReady
	}
	result, err := tx.ExecContext(ctx, `
INSERT INTO certification_verifications
  (enrollment_id, student_id, proof_url, proof_reference)
VALUES (?, ?, ?, ?)`,
		enrollmentID, studentID, nullableDBString(proofURL), nullableDBString(proofReference))
	if err != nil {
		return nil, fmt.Errorf("create verification submission: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get verification ID: %w", err)
	}
	result, err = tx.ExecContext(ctx, `
UPDATE certification_enrollments
SET enrollment_status = 'submitted', updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND user_id = ? AND status = 1`,
		enrollmentID, studentID)
	if err != nil {
		return nil, fmt.Errorf("mark enrollment submitted: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("check submitted enrollment: %w", err)
	}
	if affected != 1 {
		return nil, ErrProofNotReady
	}
	verification, err := scanVerification(tx.QueryRowContext(ctx, verificationSelect+` WHERE v.id = ?`, id))
	if err != nil {
		return nil, fmt.Errorf("read created verification: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit proof submission: %w", err)
	}
	return verification, nil
}

func (r *EnrollmentRepository) ListPendingVerifications(
	ctx context.Context,
	mentorID uint64,
	admin bool,
) ([]models.Verification, error) {
	query := verificationSelect + ` WHERE v.submission_status = 'pending'`
	args := []any{}
	if !admin {
		query += ` AND EXISTS (
SELECT 1 FROM mentor_student_mapping m
WHERE m.mentor_id = ? AND m.student_id = v.student_id AND m.status = 1)`
		args = append(args, mentorID)
	}
	query += ` ORDER BY v.submitted_at ASC, v.id ASC`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list pending verifications: %w", err)
	}
	defer rows.Close()
	verifications := make([]models.Verification, 0)
	for rows.Next() {
		verification, err := scanVerification(rows)
		if err != nil {
			return nil, fmt.Errorf("scan pending verification: %w", err)
		}
		verifications = append(verifications, *verification)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pending verifications: %w", err)
	}
	return verifications, nil
}

func (r *EnrollmentRepository) GetVerification(ctx context.Context, id uint64) (*models.Verification, error) {
	verification, err := scanVerification(r.db.QueryRowContext(ctx, verificationSelect+` WHERE v.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrVerificationNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get verification: %w", err)
	}
	return verification, nil
}

func (r *EnrollmentRepository) ListEnrollmentVerifications(ctx context.Context, enrollmentID uint64) ([]models.VerificationHistoryItem, error) {
	rows, err := r.db.QueryContext(ctx, verificationHistorySelect+`
WHERE v.enrollment_id = ?
ORDER BY v.submitted_at DESC, v.id DESC`, enrollmentID)
	if err != nil {
		return nil, fmt.Errorf("list enrollment verifications: %w", err)
	}
	defer rows.Close()
	return scanVerificationHistoryItems(rows)
}

func (r *EnrollmentRepository) ListVerificationHistory(ctx context.Context, mentorID uint64, admin bool) ([]models.VerificationHistoryItem, error) {
	query := verificationHistorySelect + ` WHERE v.submission_status IN ('approved', 'rejected')`
	args := []any{}
	if !admin {
		query += ` AND EXISTS (
SELECT 1 FROM mentor_student_mapping m
WHERE m.mentor_id = ? AND m.student_id = v.student_id AND m.status = 1)`
		args = append(args, mentorID)
	}
	query += ` ORDER BY COALESCE(v.decided_at, v.submitted_at) DESC, v.id DESC LIMIT 100`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list verification history: %w", err)
	}
	defer rows.Close()
	return scanVerificationHistoryItems(rows)
}

func (r *EnrollmentRepository) DecideVerification(
	ctx context.Context,
	id, reviewerID uint64,
	admin, approve bool,
	rejectionReason string,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin verification decision transaction: %w", err)
	}
	defer tx.Rollback()

	var enrollmentID, studentID uint64
	var submissionStatus, enrollmentStatus string
	var enrollmentActive uint8
	err = tx.QueryRowContext(ctx, `
SELECT v.enrollment_id, v.student_id, v.submission_status, e.enrollment_status, e.status
FROM certification_verifications v
JOIN certification_enrollments e ON e.id = v.enrollment_id
WHERE v.id = ?
FOR UPDATE`, id).Scan(&enrollmentID, &studentID, &submissionStatus, &enrollmentStatus, &enrollmentActive)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrVerificationNotFound
	}
	if err != nil {
		return fmt.Errorf("lock verification for decision: %w", err)
	}
	if submissionStatus != "pending" || enrollmentStatus != "submitted" || enrollmentActive != 1 {
		return ErrVerificationConflict
	}
	if !admin {
		var assignmentID uint64
		if err := tx.QueryRowContext(ctx, `
SELECT id FROM mentor_student_mapping
WHERE mentor_id = ? AND student_id = ? AND status = 1
FOR UPDATE`, reviewerID, studentID).Scan(&assignmentID); errors.Is(err, sql.ErrNoRows) {
			return ErrMentorNotAssigned
		} else if err != nil {
			return fmt.Errorf("check verification mentor assignment: %w", err)
		}
	}

	newStatus, enrollmentTarget := "rejected", "rejected"
	var reason any = strings.TrimSpace(rejectionReason)
	if approve {
		newStatus, enrollmentTarget, reason = "approved", "verified", nil
	}
	result, err := tx.ExecContext(ctx, `
UPDATE certification_verifications
SET submission_status = ?, reviewer_id = ?, decided_at = CURRENT_TIMESTAMP,
    rejection_reason = ?
WHERE id = ? AND submission_status = 'pending'`,
		newStatus, reviewerID, reason, id)
	if err != nil {
		return fmt.Errorf("record verification decision: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check verification decision: %w", err)
	}
	if affected != 1 {
		return ErrVerificationConflict
	}
	if approve {
		result, err = tx.ExecContext(ctx, `
UPDATE certification_enrollments
SET enrollment_status = ?, verified_by = ?, verified_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND enrollment_status = 'submitted' AND status = 1`,
			enrollmentTarget, reviewerID, enrollmentID)
	} else {
		result, err = tx.ExecContext(ctx, `
UPDATE certification_enrollments
SET enrollment_status = ?, verified_by = NULL, verified_at = NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND enrollment_status = 'submitted' AND status = 1`,
			enrollmentTarget, enrollmentID)
	}
	if err != nil {
		return fmt.Errorf("update enrollment after verification: %w", err)
	}
	affected, err = result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check enrollment verification update: %w", err)
	}
	if affected != 1 {
		return ErrVerificationConflict
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit verification decision: %w", err)
	}
	return nil
}

const verificationSelect = `
SELECT v.id, v.enrollment_id, v.student_id, u.name, v.proof_url, v.proof_reference,
       v.submission_status, v.reviewer_id, v.submitted_at, v.decided_at, v.rejection_reason
FROM certification_verifications v
JOIN users u ON u.id = v.student_id`

type progressScanner interface {
	Scan(dest ...any) error
}

func scanProgress(scanner progressScanner) (*models.ProgressRecord, error) {
	record := &models.ProgressRecord{}
	var currentModule, note sql.NullString
	var completedJSON []byte
	err := scanner.Scan(
		&record.ID,
		&record.EnrollmentID,
		&record.ProgressPercent,
		&currentModule,
		&completedJSON,
		&note,
		&record.CreatedBy,
		&record.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	record.CurrentModule = currentModule.String
	record.Note = note.String
	if err := json.Unmarshal(completedJSON, &record.CompletedModules); err != nil {
		return nil, fmt.Errorf("decode completed modules: %w", err)
	}
	if record.CompletedModules == nil {
		record.CompletedModules = []string{}
	}
	return record, nil
}

type verificationScanner interface {
	Scan(dest ...any) error
}

func scanVerification(scanner verificationScanner) (*models.Verification, error) {
	verification := &models.Verification{}
	var proofURL, proofReference, rejectionReason sql.NullString
	var reviewerID sql.NullInt64
	var decidedAt sql.NullTime
	err := scanner.Scan(
		&verification.ID,
		&verification.EnrollmentID,
		&verification.StudentID,
		&verification.StudentName,
		&proofURL,
		&proofReference,
		&verification.Status,
		&reviewerID,
		&verification.SubmittedAt,
		&decidedAt,
		&rejectionReason,
	)
	if err != nil {
		return nil, err
	}
	verification.ProofURL = proofURL.String
	verification.ProofReference = proofReference.String
	verification.RejectionReason = rejectionReason.String
	if reviewerID.Valid {
		id := uint64(reviewerID.Int64)
		verification.ReviewerID = &id
	}
	if decidedAt.Valid {
		verification.DecidedAt = &decidedAt.Time
	}
	return verification, nil
}

func nullableDBString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

const verificationHistorySelect = `
SELECT v.id, v.enrollment_id, v.student_id, u.name, u.email,
       c.id, c.title, c.provider,
       v.proof_url, v.proof_reference, v.submission_status,
       v.reviewer_id, reviewer.name, v.submitted_at, v.decided_at, v.rejection_reason
FROM certification_verifications v
JOIN users u ON u.id = v.student_id
JOIN certification_enrollments e ON e.id = v.enrollment_id
JOIN certifications c ON c.id = e.certification_id
LEFT JOIN users reviewer ON reviewer.id = v.reviewer_id`

func scanVerificationHistoryItems(rows *sql.Rows) ([]models.VerificationHistoryItem, error) {
	items := make([]models.VerificationHistoryItem, 0)
	for rows.Next() {
		var item models.VerificationHistoryItem
		var proofURL, proofReference, reviewerName, rejectionReason sql.NullString
		var reviewerID sql.NullInt64
		var decidedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.EnrollmentID, &item.StudentID, &item.StudentName, &item.StudentEmail,
			&item.CertificationID, &item.CertificationTitle, &item.CertificationProvider,
			&proofURL, &proofReference, &item.Status,
			&reviewerID, &reviewerName, &item.SubmittedAt, &decidedAt, &rejectionReason,
		); err != nil {
			return nil, fmt.Errorf("scan verification history item: %w", err)
		}
		item.ProofURL = proofURL.String
		item.ProofReference = proofReference.String
		item.ReviewerName = reviewerName.String
		item.RejectionReason = rejectionReason.String
		if reviewerID.Valid {
			id := uint64(reviewerID.Int64)
			item.ReviewerID = &id
		}
		if decidedAt.Valid {
			item.DecidedAt = &decidedAt.Time
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate verification history: %w", err)
	}
	return items, nil
}
