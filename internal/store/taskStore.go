// Package store: storage package
package store

import (
	"context"
	"database/sql"
)

type Task struct {
	ID          int
	Title       string
	Description string
	Priority    int
	Tags        []string
	UserID      int
}

type TaskDB struct {
	DB *sql.DB
}

func (t TaskDB) Create(ctx context.Context, task *Task) error {
	return nil
}
