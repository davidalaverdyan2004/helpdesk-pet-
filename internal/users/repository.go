package users

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func (r *Repository) CreateUser(
	ctx context.Context,
	fullName string,
	phoneNumber *string,
) (int, time.Time, error) {
	sqlQuere := `INSERT INTO users (full_name, phone_number)
	VALUES ($1, $2) RETURNING id, created_at`

	var id int
	var createdAt time.Time

	err := r.pool.QueryRow(ctx, sqlQuere, fullName, phoneNumber).Scan(&id, &createdAt)
	if err != nil {
		return 0, time.Time{}, err
	}

	return id, createdAt, nil
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}
