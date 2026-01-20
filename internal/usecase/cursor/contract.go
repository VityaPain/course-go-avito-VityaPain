package cursor

import (
	"context"
	"time"
)

type CursorRepository interface {
    Get(ctx context.Context, name string) (time.Time, error)
    Save(ctx context.Context, name string, cursor time.Time) error
}