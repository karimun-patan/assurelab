package main

import (
	"context"
	"fmt"
	"os"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type seedUser struct {
	ID       string
	Name     string
	Email    string
	Password string
	Role     string
}

func seedTestUsers(ctx context.Context, pool *pgxpool.Pool) error {
	users := []seedUser{
		{
			ID:       uuid.New().String(),
			Name:     "Techie1",
			Email:    "tech@assurelab.local",
			Password: "ChangeMe!Tech123",
			Role:     "TECHNICIAN",
		},
		{
			ID:       uuid.New().String(),
			Name:     "Inspector1",
			Email:    "inspector@assurelab.local",
			Password: "ChangeMe!Insp123",
			Role:     "INSPECTOR",
		},
	}

	const query = `
		INSERT INTO users (id, name, email, password_hash, role)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (email) DO NOTHING
	`

	for _, u := range users {
		hash, err := bcrypt.GenerateFromPassword(
			[]byte(u.Password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			return fmt.Errorf("hash password for %s: %w", u.Email, err)
		}

		if _, err := pool.Exec(
			ctx,
			query,
			u.ID,
			u.Name,
			u.Email,
			string(hash),
			u.Role,
		); err != nil {
			return fmt.Errorf("insert user %s (%s): %w", u.Email, u.Role, err)
		}
	}

	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "POSTGRES_DSN is required")
		os.Exit(1)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect db: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := seedTestUsers(ctx, pool); err != nil {
		fmt.Fprintf(os.Stderr, "seed users: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Seeded test TECHNICIAN and INSPECTOR users.")
}
