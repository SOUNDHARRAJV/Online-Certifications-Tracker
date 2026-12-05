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
	ErrFirstProgressZero      = errors.New("first progress update must be greater than 0")
	ErrProgressUpdateConflict = errors.New("progress cannot be updated in the current state")
	ErrVerificationNotFound   = errors.New("verification not found")
	ErrVerificationConflict   = errors.New("verification is no longer pending")
	ErrMentorNotAssigned      = errors.New("mentor is not assigned to student")
	ErrProofNotReady          = errors.New("enrollment is not ready for proof submission")
	ErrAlreadySubmitted       = errors.New("completion proof has already been submitted")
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
	if errors.Is(err, sql.ErrNoRows) || active != 1 {
		return nil, ErrEnrollmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock enrollment for progress update: %w", err)
	}
	newStatus, err := models.TransitionEnrollment(status, models.ActionProgressUpdate, previous, progress)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrWorkflowFirstProgressZero):
			return nil, ErrFirstProgressZero
		case errors.Is(err, models.ErrWorkflowProgressDecrease):
			return nil, ErrProgressDecrease
		default:
			return nil, ErrProgressUpdateConflict
		}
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
  (enrollment_id, previous_progress, progress_percent, current_module, completed_modules, note, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		enrollmentID, previous, progress, nullableDBString(currentModule), modulesJSON, nullableDBString(note), studentID)
	if err != nil {
		return nil, fmt.Errorf("append progress history: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get progress record ID: %w", err)
	}
	record, err := scanProgress(tx.QueryRowContext(ctx, `
SELECT id, enrollment_id, previous_progress, progress_percent, current_module, completed_modules,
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

func (r *EnrollmentRepository) AdminOverrideProgress(
	ctx context.Context,
	enrollmentID, adminID uint64,
	progress uint8,
	currentModule string,
	completedModules []string,
	reason string,
) (*models.ProgressRecord, error) {
	modulesJSON, err := json.Marshal(completedModules)
	if err != nil {
		return nil, fmt.Errorf("encode completed modules: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin admin override transaction: %w", err)
	}
	defer tx.Rollback()

	var previous uint8
	var existingModule sql.NullString
	var status string
	var active uint8
	err = tx.QueryRowContext(ctx, `
SELECT progress_percent, current_module, enrollment_status, status
FROM certification_enrollments
WHERE id = ?
FOR UPDATE`, enrollmentID).Scan(&previous, &existingModule, &status, &active)
	if errors.Is(err, sql.ErrNoRows) || active != 1 {
		return nil, ErrEnrollmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock enrollment for admin override: %w", err)
	}
	if status == "verified" || status == "submitted" {
		return nil, ErrProgressUpdateConflict
	}

	newStatus := "in_progress"
	if progress == 0 {
		newStatus = "enrolled"
	} else if status == "rejected" && progress == 100 {
		newStatus = "rejected"
	}

	effectiveModule := strings.TrimSpace(currentModule)
	if effectiveModule == "" {
		effectiveModule = existingModule.String
	}
	auditNote := fmt.Sprintf("[Admin Override: %d%% -> %d%%] %s", previous, progress, strings.TrimSpace(reason))

	result, err := tx.ExecContext(ctx, `
UPDATE certification_enrollments
SET progress_percent = ?, current_module = ?, completed_modules = ?,
    enrollment_status = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND status = 1`,
		progress, nullableDBString(effectiveModule), modulesJSON, newStatus, enrollmentID)
	if err != nil {
		return nil, fmt.Errorf("override enrollment progress: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("check enrollment override update: %w", err)
	}
	if affected != 1 {
		return nil, ErrEnrollmentChanged
	}
	result, err = tx.ExecContext(ctx, `
INSERT INTO certification_progress_logs
  (enrollment_id, previous_progress, progress_percent, current_module, completed_modules, note, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		enrollmentID, previous, progress, nullableDBString(effectiveModule), modulesJSON, auditNote, adminID)
	if err != nil {
		return nil, fmt.Errorf("append admin override log: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get override progress record ID: %w", err)
	}
	record, err := scanProgress(tx.QueryRowContext(ctx, `
SELECT id, enrollment_id, previous_progress, progress_percent, current_module, completed_modules,
       note, created_by, created_at
FROM certification_progress_logs WHERE id = ?`, id))
	if err != nil {
		return nil, fmt.Errorf("read created override record: %w", err)
	}
	record.EnrollmentStatus = newStatus
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit admin override transaction: %w", err)
	}
	return record, nil
}

func (r *EnrollmentRepository) ProgressHistory(ctx context.Context, enrollmentID uint64) ([]models.ProgressRecord, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT pl.id, pl.enrollment_id, pl.previous_progress, pl.progress_percent, pl.current_module, pl.completed_modules,
       pl.note, pl.created_by, pl.created_at
FROM certification_progress_logs pl
JOIN certification_enrollments e ON e.id = pl.enrollment_id
WHERE pl.enrollment_id = ? AND e.status = 1
ORDER BY pl.created_at ASC, pl.id ASC`, enrollmentID)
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
	proofURL, proofReference, proofFile string,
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
	if errors.Is(err, sql.ErrNoRows) || active != 1 {
		return nil, ErrEnrollmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock enrollment for proof submission: %w", err)
	}
	if _, err := models.TransitionEnrollment(status, models.ActionSubmitProof, progress, progress); err != nil {
		if errors.Is(err, models.ErrWorkflowAlreadySubmitted) {
			return nil, ErrAlreadySubmitted
		}
		return nil, ErrProofNotReady
	}
	result, err := tx.ExecContext(ctx, `
INSERT INTO certification_verifications
  (enrollment_id, student_id, proof_url, proof_reference, proof_file)
VALUES (?, ?, ?, ?, ?)`,
		enrollmentID, studentID, nullableDBString(proofURL), nullableDBString(proofReference), nullableDBString(proofFile))
	if err != nil {
		return nil, fmt.Errorf("create verification submission: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get verification ID: %w", err)
	}
	proofSummary := proofFile
	if proofSummary == "" {
		proofSummary = proofURL
	}
	if proofSummary == "" {
		proofSummary = proofReference
	}
	if len(proofSummary) > 1024 {
		proofSummary = proofSummary[:1024]
	}
	result, err = tx.ExecContext(ctx, `
UPDATE certification_enrollments
SET enrollment_status = 'submitted', proof_file = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND user_id = ? AND status = 1`,
		nullableDBString(proofSummary), enrollmentID, studentID)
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
	query := verificationSelect + ` WHERE v.submission_status = 'pending' AND e.status = 1`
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
	verification, err := scanVerification(r.db.QueryRowContext(ctx, verificationSelect+` WHERE v.id = ? AND e.status = 1`, id))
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
WHERE v.enrollment_id = ? AND e.status = 1
ORDER BY v.submitted_at DESC, v.id DESC`, enrollmentID)
	if err != nil {
		return nil, fmt.Errorf("list enrollment verifications: %w", err)
	}
	defer rows.Close()
	return scanVerificationHistoryItems(rows)
}

func (r *EnrollmentRepository) ListVerificationHistory(ctx context.Context, mentorID uint64, admin bool) ([]models.VerificationHistoryItem, error) {
	query := verificationHistorySelect + ` WHERE v.submission_status IN ('approved', 'rejected') AND e.status = 1`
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

	if err := applyVerificationDecision(ctx, tx, id, enrollmentID, reviewerID, approve, rejectionReason); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit verification decision: %w", err)
	}
	return nil
}

func (r *EnrollmentRepository) DecideVerificationByEnrollment(
	ctx context.Context,
	enrollmentID, reviewerID uint64,
	admin, approve bool,
	rejectionReason string,
) (uint64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin enrollment verification transaction: %w", err)
	}
	defer tx.Rollback()

	var studentID uint64
	var enrollmentStatus string
	var enrollmentActive uint8
	err = tx.QueryRowContext(ctx, `
SELECT user_id, enrollment_status, status
FROM certification_enrollments
WHERE id = ?
FOR UPDATE`, enrollmentID).Scan(&studentID, &enrollmentStatus, &enrollmentActive)
	if errors.Is(err, sql.ErrNoRows) || enrollmentActive != 1 {
		return 0, ErrEnrollmentNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("lock enrollment for verification: %w", err)
	}
	if !admin {
		var assignmentID uint64
		if err := tx.QueryRowContext(ctx, `
SELECT id FROM mentor_student_mapping
WHERE mentor_id = ? AND student_id = ? AND status = 1
FOR UPDATE`, reviewerID, studentID).Scan(&assignmentID); errors.Is(err, sql.ErrNoRows) {
			return 0, ErrMentorNotAssigned
		} else if err != nil {
			return 0, fmt.Errorf("check verification mentor assignment: %w", err)
		}
	}
	if enrollmentStatus != "submitted" {
		return 0, ErrVerificationConflict
	}

	var verificationID uint64
	err = tx.QueryRowContext(ctx, `
SELECT id FROM certification_verifications
WHERE enrollment_id = ? AND submission_status = 'pending'
ORDER BY id DESC LIMIT 1
FOR UPDATE`, enrollmentID).Scan(&verificationID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrVerificationConflict
	}
	if err != nil {
		return 0, fmt.Errorf("lock pending verification for enrollment: %w", err)
	}

	if err := applyVerificationDecision(ctx, tx, verificationID, enrollmentID, reviewerID, approve, rejectionReason); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit enrollment verification decision: %w", err)
	}
	return verificationID, nil
}

func applyVerificationDecision(
	ctx context.Context,
	tx *sql.Tx,
	verificationID, enrollmentID, reviewerID uint64,
	approve bool,
	rejectionReason string,
) error {
	action := models.ActionRejectVerification
	if approve {
		action = models.ActionApproveVerification
	}
	enrollmentTarget, err := models.TransitionEnrollment(models.EnrollmentStatusSubmitted, action, 100, 100)
	if err != nil {
		return ErrVerificationConflict
	}
	newStatus := "rejected"
	var reason any = strings.TrimSpace(rejectionReason)
	if approve {
		newStatus, reason = "approved", nil
	}
	result, err := tx.ExecContext(ctx, `
UPDATE certification_verifications
SET submission_status = ?, reviewer_id = ?, decided_at = CURRENT_TIMESTAMP,
    rejection_reason = ?
WHERE id = ? AND submission_status = 'pending'`,
		newStatus, reviewerID, reason, verificationID)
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
	return nil
}

const verificationSelect = `
SELECT v.id, v.enrollment_id, v.student_id, u.name, v.proof_url, v.proof_reference,
       v.proof_file, v.submission_status, v.reviewer_id, v.submitted_at, v.decided_at, v.rejection_reason
FROM certification_verifications v
JOIN certification_enrollments e ON e.id = v.enrollment_id
JOIN users u ON u.id = v.student_id`

type progressScanner interface {
	Scan(dest ...any) error
}

func scanProgress(scanner progressScanner) (*models.ProgressRecord, error) {
	record := &models.ProgressRecord{}
	var previous sql.NullInt64
	var currentModule, note sql.NullString
	var completedJSON []byte
	err := scanner.Scan(
		&record.ID,
		&record.EnrollmentID,
		&previous,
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
	if previous.Valid {
		val := uint8(previous.Int64)
		record.PreviousProgress = &val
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
	var proofURL, proofReference, proofFile, rejectionReason sql.NullString
	var reviewerID sql.NullInt64
	var decidedAt sql.NullTime
	err := scanner.Scan(
		&verification.ID,
		&verification.EnrollmentID,
		&verification.StudentID,
		&verification.StudentName,
		&proofURL,
		&proofReference,
		&proofFile,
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
	verification.ProofFile = proofFile.String
	if verification.ProofFile != "" {
		verification.ProofFileURL = fmt.Sprintf("/api/verifications/%d/proof", verification.ID)
	}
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
       v.proof_url, v.proof_reference, v.proof_file, v.submission_status,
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
		var proofURL, proofReference, proofFile, reviewerName, rejectionReason sql.NullString
		var reviewerID sql.NullInt64
		var decidedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.EnrollmentID, &item.StudentID, &item.StudentName, &item.StudentEmail,
			&item.CertificationID, &item.CertificationTitle, &item.CertificationProvider,
			&proofURL, &proofReference, &proofFile, &item.Status,
			&reviewerID, &reviewerName, &item.SubmittedAt, &decidedAt, &rejectionReason,
		); err != nil {
			return nil, fmt.Errorf("scan verification history item: %w", err)
		}
		item.ProofURL = proofURL.String
		item.ProofReference = proofReference.String
		item.ProofFile = proofFile.String
		if item.ProofFile != "" {
			item.ProofFileURL = fmt.Sprintf("/api/verifications/%d/proof", item.ID)
		}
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
