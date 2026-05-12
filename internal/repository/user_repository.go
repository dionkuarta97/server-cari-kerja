package repository

import (
	"database/sql"
	"fmt"
	"strconv"

	"server-cari-kerja/internal/model"
)

type UserRepository interface {
	FindAll() ([]model.User, error)
	FindByEmail(email string) (model.User, error)
	FindByUUID(uuid string) (model.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindAll() ([]model.User, error) {
	const q = `
		SELECT id, uuid::text, name, email, password, google_id, role, token_version, created_at, updated_at, deleted_at
		FROM users
		ORDER BY id
	`
	rows, err := r.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("find all users: %w", err)
	}
	defer rows.Close()

	var out []model.User
	for rows.Next() {
		var u model.User
		var id int
		var googleID sql.NullString
		var deletedAt sql.NullTime
		if err := rows.Scan(&id, &u.UUID, &u.Name, &u.Email, &u.Password, &googleID, &u.Role, &u.TokenVersion, &u.CreatedAt, &u.UpdatedAt, &deletedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		u.ID = strconv.Itoa(id)
		if googleID.Valid {
			u.GoogleID = googleID.String
		}
		if deletedAt.Valid {
			u.DeletedAt = &deletedAt.Time
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return out, nil
}

func (r *userRepository) FindByEmail(email string) (model.User, error) {
	const q = `
		SELECT id, uuid::text, name, email, password, google_id, role, token_version, created_at, updated_at, deleted_at
		FROM users WHERE email = $1 AND deleted_at IS NULL
	`
	var u model.User
	var id int
	var googleID sql.NullString
	var deletedAt sql.NullTime
	err := r.db.QueryRow(q, email).Scan(
		&id, &u.UUID, &u.Name, &u.Email, &u.Password, &googleID, &u.Role, &u.TokenVersion, &u.CreatedAt, &u.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return model.User{}, fmt.Errorf("find user by email: %w", err)
	}
	u.ID = strconv.Itoa(id)
	if googleID.Valid {
		u.GoogleID = googleID.String
	}
	if deletedAt.Valid {
		u.DeletedAt = &deletedAt.Time
	}
	return u, nil
}

func (r *userRepository) FindByUUID(uuid string) (model.User, error) {
	const q = `
		SELECT id, uuid::text, name, email, password, google_id, role, token_version, created_at, updated_at, deleted_at
		FROM users WHERE uuid = $1
	`
	var u model.User
	var id int
	var googleID sql.NullString
	var deletedAt sql.NullTime
	err := r.db.QueryRow(q, uuid).Scan(
		&id, &u.UUID, &u.Name, &u.Email, &u.Password, &googleID, &u.Role, &u.TokenVersion, &u.CreatedAt, &u.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return model.User{}, fmt.Errorf("find user by uuid: %w", err)
	}
	u.ID = strconv.Itoa(id)
	if googleID.Valid {
		u.GoogleID = googleID.String
	}
	if deletedAt.Valid {
		u.DeletedAt = &deletedAt.Time
	}
	return u, nil
}
