package models

import "time"

type Certification struct {
	ID             uint64    `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Provider       string    `json:"provider"`
	Category       string    `json:"category"`
	Difficulty     string    `json:"difficulty"`
	Duration       float64   `json:"duration"`
	Skills         []string  `json:"skills"`
	URL            string    `json:"url,omitempty"`
	ImageURL       string    `json:"image_url,omitempty"`
	EnrollmentOpen uint8     `json:"enrollment_open"`
	CreatedBy      uint64    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Status         uint8     `json:"status"`
}
