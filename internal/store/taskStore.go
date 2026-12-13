// Package store: storage package
package store

import (
	"context"
	"database/sql"
)

type Task struct {
	ID          int
	title       string
	description string
	priority    int
	tags        []string
}

type TaskDB struct {
	DB *sql.DB
}

func (t TaskDB) Create(ctx context.Context, task *Task) error {
	return nil
}
