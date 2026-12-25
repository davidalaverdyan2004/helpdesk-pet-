package users

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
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

func (r *Repository) ListUsers(ctx context.Context) ([]User, error) {
	sqlQuare := `SELECT id, full_name, phone_number, created_at
	FROM users
	ORDER BY id`

	rows, err := r.pool.Query(ctx, sqlQuare)
	if err != nil {
		return nil, fmt.Errorf("quare users: %w", err)
	}

	defer rows.Close()

	result := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.FullName, &user.PhoneNumber, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("err scan user %w", err)
		}
		result = append(result, user)

	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read user %w", err)
	}

	return result, nil
}
