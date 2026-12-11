package telegram

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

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
