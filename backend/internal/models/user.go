package models

import "time"

type UserRole string

const (
	RoleStudent UserRole = "student"
	RoleMentor  UserRole = "mentor"
	RoleAdmin   UserRole = "admin"
)

func IsValidRole(role UserRole) bool {
	switch role {
	case RoleStudent, RoleMentor, RoleAdmin:
		return true
	default:
		return false
	}
}

type User struct {
	ID           uint64    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         UserRole  `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Status       uint8     `json:"status"`
}
