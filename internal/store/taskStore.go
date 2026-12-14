// Package store: storage package
package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Task struct {
	ID          int
	Title       string
	Description string
	Priority    int
	Tags        []string
	UserID      int
	Date        time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TaskDB struct {
	DB *pgxpool.Pool
}

func (t TaskDB) Create(ctx context.Context, task *Task) error {
	return nil
}
