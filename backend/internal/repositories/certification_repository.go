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

var ErrCertificationNotFound = errors.New("certification not found")

type CertificationFilter struct {
	Search             string
	Category           string
	Provider           string
	Difficulty         string
	Status             uint8
	IncludeAllStatuses bool
	EnrollmentOpen     *uint8
	SortBy             string
	SortOrder          string
	Limit              int
	Offset             int64
}

type CertificationUpdate struct {
	Title          *string
	Description    *string
	Provider       *string
	Category       *string
	Difficulty     *string
	Duration       *float64
	Skills         *[]string
	URL            *string
	ImageURL       *string
	EnrollmentOpen *uint8
	Status         *uint8
}

type CertificationRepository struct {
	db *sql.DB
}

func NewCertificationRepository(db *sql.DB) *CertificationRepository {
	return &CertificationRepository{db: db}
}

func (r *CertificationRepository) Create(ctx context.Context, certification *models.Certification) error {
	skills, err := json.Marshal(certification.Skills)
	if err != nil {
		return fmt.Errorf("encode certification skills: %w", err)
	}

	const query = `
INSERT INTO certifications (
	title, description, provider, category, difficulty, hours, skills,
	url, image_url, enrollment_open, status, created_by
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`
	result, err := r.db.ExecContext(
		ctx,
		query,
		certification.Title,
		certification.Description,
		certification.Provider,
		certification.Category,
		certification.Difficulty,
		certification.Duration,
		string(skills),
		nullableString(certification.URL),
		nullableString(certification.ImageURL),
		certification.EnrollmentOpen,
		certification.Status,
		certification.CreatedBy,
	)
	if err != nil {
		return fmt.Errorf("create certification: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get created certification ID: %w", err)
	}
	created, err := r.GetByID(ctx, uint64(id))
	if err != nil {
		return fmt.Errorf("retrieve created certification: %w", err)
	}
	*certification = *created
	return nil
}

func (r *CertificationRepository) List(ctx context.Context, filter CertificationFilter) ([]models.Certification, int64, error) {
	conditions := make([]string, 0, 6)
	args := make([]any, 0, 6)
	if !filter.IncludeAllStatuses {
		conditions = append(conditions, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.EnrollmentOpen != nil {
		conditions = append(conditions, "enrollment_open = ?")
		args = append(args, *filter.EnrollmentOpen)
	}
	if filter.Search != "" {
		conditions = append(conditions, "title LIKE ?")
		args = append(args, "%"+filter.Search+"%")
	}
	if filter.Category != "" {
		conditions = append(conditions, "category = ?")
		args = append(args, filter.Category)
	}
	if filter.Provider != "" {
		conditions = append(conditions, "provider = ?")
		args = append(args, filter.Provider)
	}
	if filter.Difficulty != "" {
		conditions = append(conditions, "difficulty = ?")
		args = append(args, filter.Difficulty)
	}
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := "SELECT COUNT(*) FROM certifications" + whereClause
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count certifications: %w", err)
	}

	sortColumn := "created_at"
	if filter.SortBy == "name" {
		sortColumn = "title"
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query := certificationSelect + whereClause +
		" ORDER BY " + sortColumn + " " + sortOrder +
		" LIMIT ? OFFSET ?"
	listArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list certifications: %w", err)
	}
	defer rows.Close()

	certifications := make([]models.Certification, 0)
	for rows.Next() {
		certification, err := scanCertification(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan certification: %w", err)
		}
		certifications = append(certifications, *certification)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate certifications: %w", err)
	}
	return certifications, total, nil
}

func (r *CertificationRepository) GetByID(ctx context.Context, id uint64) (*models.Certification, error) {
	certification, err := scanCertification(r.db.QueryRowContext(
		ctx,
		certificationSelect+" WHERE id = ? LIMIT 1",
		id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCertificationNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get certification by ID: %w", err)
	}
	return certification, nil
}

func (r *CertificationRepository) Update(ctx context.Context, id uint64, update CertificationUpdate) (*models.Certification, error) {
	sets := make([]string, 0, 11)
	args := make([]any, 0, 12)
	appendString := func(column string, value *string) {
		if value != nil {
			sets = append(sets, column+" = ?")
			args = append(args, *value)
		}
	}
	appendString("title", update.Title)
	appendString("description", update.Description)
	appendString("provider", update.Provider)
	appendString("category", update.Category)
	appendString("difficulty", update.Difficulty)
	if update.Duration != nil {
		sets = append(sets, "hours = ?")
		args = append(args, *update.Duration)
	}
	if update.Skills != nil {
		skills, err := json.Marshal(*update.Skills)
		if err != nil {
			return nil, fmt.Errorf("encode certification skills: %w", err)
		}
		sets = append(sets, "skills = ?")
		args = append(args, string(skills))
	}
	if update.URL != nil {
		sets = append(sets, "url = ?")
		args = append(args, nullableString(*update.URL))
	}
	if update.ImageURL != nil {
		sets = append(sets, "image_url = ?")
		args = append(args, nullableString(*update.ImageURL))
	}
	if update.EnrollmentOpen != nil {
		sets = append(sets, "enrollment_open = ?")
		args = append(args, *update.EnrollmentOpen)
	}
	if update.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *update.Status)
	}
	args = append(args, id)

	query := "UPDATE certifications SET " + strings.Join(sets, ", ") + " WHERE id = ?"
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return nil, fmt.Errorf("update certification: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *CertificationRepository) SetStatus(ctx context.Context, id uint64, status uint8) (*models.Certification, error) {
	if _, err := r.db.ExecContext(ctx, "UPDATE certifications SET status = ? WHERE id = ?", status, id); err != nil {
		return nil, fmt.Errorf("set certification status: %w", err)
	}
	return r.GetByID(ctx, id)
}

const certificationSelect = `
SELECT id, title, description, provider, category, difficulty, hours, skills,
       url, image_url, enrollment_open, created_by, created_at, updated_at, status
FROM certifications`

type certificationScanner interface {
	Scan(dest ...any) error
}

func scanCertification(scanner certificationScanner) (*models.Certification, error) {
	certification := &models.Certification{}
	var skillsJSON []byte
	var url, imageURL sql.NullString
	err := scanner.Scan(
		&certification.ID,
		&certification.Title,
		&certification.Description,
		&certification.Provider,
		&certification.Category,
		&certification.Difficulty,
		&certification.Duration,
		&skillsJSON,
		&url,
		&imageURL,
		&certification.EnrollmentOpen,
		&certification.CreatedBy,
		&certification.CreatedAt,
		&certification.UpdatedAt,
		&certification.Status,
	)
	if err != nil {
		return nil, err
	}
	if len(skillsJSON) > 0 {
		if err := json.Unmarshal(skillsJSON, &certification.Skills); err != nil {
			return nil, fmt.Errorf("decode certification skills: %w", err)
		}
	}
	if certification.Skills == nil {
		certification.Skills = []string{}
	}
	if url.Valid {
		certification.URL = url.String
	}
	if imageURL.Valid {
		certification.ImageURL = imageURL.String
	}
	return certification, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
