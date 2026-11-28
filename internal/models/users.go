package models

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost       = 12
	defaultDBTimeout = 3 * time.Second
)

type Role string

const (
	RoleTechnician Role = "TECHNICIAN"
	RoleInspector  Role = "INSPECTOR"
)

type User struct {
	ID        string
	Name      string
	Email     string
	Password  password
	Role      Role
	CreatedAt time.Time
}

type password struct {
	hash []byte
}

func (p *password) Set(plaintextPassword string) error {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(plaintextPassword),
		bcryptCost,
	)
	if err != nil {
		return err
	}
	p.hash = hash
	return nil
}

func (p *password) Matches(plaintextPassword string) (bool, error) {
	err := bcrypt.CompareHashAndPassword(p.hash, []byte(plaintextPassword))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

type UserModel struct {
	DB *pgxpool.Pool
}

func (m UserModel) Insert(ctx context.Context, user *User) error {
	user.Email = normalizeEmail(user.Email)

	query := `
		INSERT INTO users (id, name, email, password_hash, role)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	return m.DB.QueryRow(
		ctx,
		query,
		user.ID,
		user.Name,
		user.Email,
		user.Password.hash,
		user.Role,
	).Scan(&user.ID, &user.CreatedAt)
}

func (m UserModel) GetByID(ctx context.Context, id string) (*User, error) {
	query := `
		SELECT id, name, email, password_hash, role, created_at
		FROM users
		WHERE id = $1
	`

	var user User

	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	err := m.DB.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password.hash,
		&user.Role,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (m UserModel) GetByEmail(
	ctx context.Context,
	email string,
) (*User, error) {
	query := `
		SELECT id, name, email, password_hash, role, created_at
		FROM users
		WHERE email = $1
	`

	var user User

	ctx, cancel := context.WithTimeout(ctx, defaultDBTimeout)
	defer cancel()

	err := m.DB.QueryRow(ctx, query, normalizeEmail(email)).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password.hash,
		&user.Role,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	return &user, nil
}
