package cursor

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)


type CursorRepository struct {
	pool *pgxpool.Pool
}

func NewCursorRepository(pool *pgxpool.Pool) *CursorRepository {
	return &CursorRepository{pool: pool}
}

func (r *CursorRepository) Get(ctx context.Context, name string) (time.Time, error) {
    var cursor time.Time

    err := r.pool.QueryRow(ctx, `
        SELECT value
        FROM cursors
        WHERE name = $1
    `, name).Scan(&cursor)

    if err == pgx.ErrNoRows {
        return time.Now().Add(-5 * time.Second), nil
    }

    return cursor, err
}

func (r *CursorRepository) Save(ctx context.Context, name string, cursor time.Time) error {
    _, err := r.pool.Exec(ctx, `
        INSERT INTO cursors (name, value, updated_at)
        VALUES ($1, $2, now())
        ON CONFLICT (name)
        DO UPDATE SET
            value = EXCLUDED.value,
            updated_at = now()
    `, name, cursor)

    return err
}