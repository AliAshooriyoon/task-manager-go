// Package store: storage package
package store

import (
	"context"
	"log"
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
	Pool *pgxpool.Pool
}

func (t TaskDB) Create(ctx context.Context, task *Task) error {
	sql := `INSERT INTO tasks (title,description,user_id,date) VALUES($1,$2,$3,$4) RETURNING id`
	var taskID int
	if err := t.Pool.QueryRow(ctx, sql, task.Title, task.Description, task.UserID,
		time.Now()).Scan(&taskID); err != nil {
		log.Print(err)
		return err
	}
	return nil
}
