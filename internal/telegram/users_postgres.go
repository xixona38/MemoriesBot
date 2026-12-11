package telegram

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Model struct {
	ID   int64
	Name string
}

type UsersRepository struct {
	pool *pgxpool.Pool
}

func NewUsersRepositriy(pool *pgxpool.Pool) *UsersRepository {
	return &UsersRepository{
		pool: pool,
	}
}

func (r *UsersRepository) AddUser(ctx context.Context, id int64, name string) error {
	query := `
		INSERT INTO users (id, name)
		VALUES ($1, $2)
		ON CONFLICT (id) DO NOTHING;
	`

	if _, err := r.pool.Exec(ctx, query, id, name); err != nil {
		return fmt.Errorf("failed to execute an sql query: %w", err)
	}

	return nil
}

func (r *UsersRepository) Check(ctx context.Context) ([]Model, error) {
	users := make([]Model, 0)
	query := `
		UPDATE users
		SET next_prompt_at = next_prompt_at + (
			FLOOR(EXTRACT(EPOCH FROM(now() - next_prompt_at)) / 86400) + 1
		) * INTERVAL '24 hours'
		WHERE next_prompt_at <= now()
		RETURNING id, name;
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute sql query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user Model
		if err := rows.Scan(
			&user.ID,
			&user.Name,
		); err != nil {
			return nil, fmt.Errorf("failed to read a row: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("an error occurred while reading rows: %w", err)
	}

	return users, nil
}
