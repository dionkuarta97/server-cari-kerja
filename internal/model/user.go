package model

import "time"

type User struct {
	ID           string     `json:"id"`
	UUID         string     `json:"uuid"`
	Name         string     `json:"name"`
	Email        string     `json:"email"`
	Password     string     `json:"password"`
	Role         string     `json:"role"`
	TokenVersion int        `json:"token_version"`
	GoogleID     string     `json:"google_id"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}
