package services

import (
	"context"
	"errors"
	"math"
	"net/url"
	"strings"
	"unicode/utf8"

	"online-certifications-tracker/backend/internal/models"
	"online-certifications-tracker/backend/internal/repositories"
)

const (
	maxCertificationTitleRunes = 255
	maxCertificationProvider   = 150
	maxCertificationCategory   = 100
	maxCertificationURLBytes   = 2048
	maxCertificationDuration   = 99999.99
)

var ErrInvalidCertification = errors.New("invalid certification")

type CertificationStore interface {
	Create(context.Context, *models.Certification) error
	List(context.Context, repositories.CertificationFilter) ([]models.Certification, int64, error)
	GetByID(context.Context, uint64) (*models.Certification, error)
	Update(context.Context, uint64, repositories.CertificationUpdate) (*models.Certification, error)
	SetStatus(context.Context, uint64, uint8) (*models.Certification, error)
}

type CertificationPage struct {
	Certifications []models.Certification
	Page           int64
	PageSize       int
	Total          int64
}

type CreateCertificationInput struct {
	Title          string
	Description    string
	Provider       string
	Category       string
	Difficulty     string
	Duration       float64
	Skills         []string
	URL            string
	ImageURL       string
	EnrollmentOpen uint8
	Status         uint8
	CreatedBy      uint64
}

type CertificationService struct {
	certifications CertificationStore
}

func NewCertificationService(certifications CertificationStore) *CertificationService {
	return &CertificationService{certifications: certifications}
}

func (s *CertificationService) Create(ctx context.Context, input CreateCertificationInput) (*models.Certification, error) {
	certification := &models.Certification{
		Title:          strings.TrimSpace(input.Title),
		Description:    strings.TrimSpace(input.Description),
		Provider:       strings.TrimSpace(input.Provider),
		Category:       strings.TrimSpace(input.Category),
		Difficulty:     strings.ToLower(strings.TrimSpace(input.Difficulty)),
		Duration:       input.Duration,
		Skills:         cleanSkills(input.Skills),
		URL:            strings.TrimSpace(input.URL),
		ImageURL:       strings.TrimSpace(input.ImageURL),
		EnrollmentOpen: input.EnrollmentOpen,
		Status:         input.Status,
		CreatedBy:      input.CreatedBy,
	}
	if err := validateCertification(certification, true); err != nil {
		return nil, err
	}
	if err := s.certifications.Create(ctx, certification); err != nil {
		return nil, err
	}
	return certification, nil
}

func (s *CertificationService) List(ctx context.Context, filter repositories.CertificationFilter, page int64) (*CertificationPage, error) {
	certifications, total, err := s.certifications.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &CertificationPage{
		Certifications: certifications,
		Page:           page,
		PageSize:       filter.Limit,
		Total:          total,
	}, nil
}

func (s *CertificationService) GetByID(ctx context.Context, id uint64) (*models.Certification, error) {
	return s.certifications.GetByID(ctx, id)
}

func (s *CertificationService) Update(ctx context.Context, id uint64, update repositories.CertificationUpdate) (*models.Certification, error) {
	if update.Title != nil {
		value := strings.TrimSpace(*update.Title)
		update.Title = &value
	}
	if update.Description != nil {
		value := strings.TrimSpace(*update.Description)
		update.Description = &value
	}
	if update.Provider != nil {
		value := strings.TrimSpace(*update.Provider)
		update.Provider = &value
	}
	if update.Category != nil {
		value := strings.TrimSpace(*update.Category)
		update.Category = &value
	}
	if update.Difficulty != nil {
		value := strings.ToLower(strings.TrimSpace(*update.Difficulty))
		update.Difficulty = &value
	}
	if update.URL != nil {
		value := strings.TrimSpace(*update.URL)
		update.URL = &value
	}
	if update.ImageURL != nil {
		value := strings.TrimSpace(*update.ImageURL)
		update.ImageURL = &value
	}
	if update.Skills != nil {
		value := cleanSkills(*update.Skills)
		update.Skills = &value
	}
	if err := validateUpdate(update); err != nil {
		return nil, err
	}
	return s.certifications.Update(ctx, id, update)
}

func (s *CertificationService) SetStatus(ctx context.Context, id uint64, status uint8) (*models.Certification, error) {
	if status > 1 {
		return nil, ErrInvalidCertification
	}
	return s.certifications.SetStatus(ctx, id, status)
}

func validateCertification(certification *models.Certification, requireAll bool) error {
	if !utf8.ValidString(certification.Title) || runeLength(certification.Title) == 0 ||
		runeLength(certification.Title) > maxCertificationTitleRunes {
		return ErrInvalidCertification
	}
	if requireAll && certification.Description == "" {
		return ErrInvalidCertification
	}
	if !utf8.ValidString(certification.Description) || len(certification.Description) > 65535 {
		return ErrInvalidCertification
	}
	if !utf8.ValidString(certification.Provider) || runeLength(certification.Provider) == 0 ||
		runeLength(certification.Provider) > maxCertificationProvider {
		return ErrInvalidCertification
	}
	if !utf8.ValidString(certification.Category) || runeLength(certification.Category) == 0 ||
		runeLength(certification.Category) > maxCertificationCategory {
		return ErrInvalidCertification
	}
	if !validDifficulty(certification.Difficulty) {
		return ErrInvalidCertification
	}
	if certification.Duration <= 0 || certification.Duration > maxCertificationDuration ||
		math.Abs(certification.Duration*100-math.Round(certification.Duration*100)) > 1e-7 {
		return ErrInvalidCertification
	}
	if requireAll && len(certification.Skills) == 0 {
		return ErrInvalidCertification
	}
	for _, skill := range certification.Skills {
		if skill == "" || runeLength(skill) > 255 {
			return ErrInvalidCertification
		}
	}
	if !validOptionalURL(certification.URL) || !validOptionalURL(certification.ImageURL) {
		return ErrInvalidCertification
	}
	if certification.Status > 1 || certification.EnrollmentOpen > 1 || certification.CreatedBy == 0 {
		return ErrInvalidCertification
	}
	return nil
}

func validateUpdate(update repositories.CertificationUpdate) error {
	if update.Title == nil && update.Description == nil && update.Provider == nil &&
		update.Category == nil && update.Difficulty == nil && update.Duration == nil &&
		update.Skills == nil && update.URL == nil && update.ImageURL == nil &&
		update.EnrollmentOpen == nil && update.Status == nil {
		return ErrInvalidCertification
	}
	if update.Title != nil && (!utf8.ValidString(*update.Title) || runeLength(*update.Title) == 0 ||
		runeLength(*update.Title) > maxCertificationTitleRunes) {
		return ErrInvalidCertification
	}
	if update.Description != nil && (!utf8.ValidString(*update.Description) || len(*update.Description) > 65535) {
		return ErrInvalidCertification
	}
	if update.Provider != nil && (!utf8.ValidString(*update.Provider) || runeLength(*update.Provider) == 0 ||
		runeLength(*update.Provider) > maxCertificationProvider) {
		return ErrInvalidCertification
	}
	if update.Category != nil && (!utf8.ValidString(*update.Category) || runeLength(*update.Category) == 0 ||
		runeLength(*update.Category) > maxCertificationCategory) {
		return ErrInvalidCertification
	}
	if update.Difficulty != nil && !validDifficulty(*update.Difficulty) {
		return ErrInvalidCertification
	}
	if update.Duration != nil && (*update.Duration <= 0 || *update.Duration > maxCertificationDuration ||
		math.Abs(*update.Duration*100-math.Round(*update.Duration*100)) > 1e-7) {
		return ErrInvalidCertification
	}
	if update.Skills != nil {
		for _, skill := range *update.Skills {
			if skill == "" || runeLength(skill) > 255 {
				return ErrInvalidCertification
			}
		}
	}
	if update.URL != nil && !validOptionalURL(*update.URL) {
		return ErrInvalidCertification
	}
	if update.ImageURL != nil && !validOptionalURL(*update.ImageURL) {
		return ErrInvalidCertification
	}
	if update.EnrollmentOpen != nil && *update.EnrollmentOpen > 1 {
		return ErrInvalidCertification
	}
	if update.Status != nil && *update.Status > 1 {
		return ErrInvalidCertification
	}
	return nil
}

func validDifficulty(difficulty string) bool {
	switch difficulty {
	case "beginner", "intermediate", "advanced":
		return true
	default:
		return false
	}
}

func validOptionalURL(value string) bool {
	if value == "" {
		return true
	}
	if len(value) > maxCertificationURLBytes {
		return false
	}
	parsed, err := url.ParseRequestURI(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func cleanSkills(skills []string) []string {
	cleaned := make([]string, 0, len(skills))
	for _, skill := range skills {
		cleaned = append(cleaned, strings.TrimSpace(skill))
	}
	return cleaned
}

func runeLength(value string) int {
	if !utf8.ValidString(value) {
		return 0
	}
	return utf8.RuneCountInString(value)
}
