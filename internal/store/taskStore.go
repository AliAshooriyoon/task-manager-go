// Package store: storage package
package store

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Priority    int       `json:"priority"`
	Tags        []string  `json:"tags"`
	UserID      int       `json:"user_id"`
	Date        time.Time `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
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

func (t TaskDB) GETBeyID(ctx context.Context, id int) (*Task, error) {
	var task Task
	sql := `SELECT title,description,priority,id FROM tasks WHERE id=$1`
	if err := t.Pool.QueryRow(ctx, sql, id).Scan(&task.Title, &task.Description, &task.Priority, &task.ID); err != nil {
		return nil, err
	}
	return &task, nil
}

func (t TaskDB) Update(ctx context.Context, task *Task) (*Task, error) {
	var updatedTask Task
	sql := `UPDATE tasks 
		SET title=$1,
		description=$2,
		priority=$3,
		updated_at=$4
		WHERE id=$5 
		RETURNING 
	  id,
		title,
	 	description,
		priority,
		tags,
		date,
		updated_at`
	err := t.Pool.QueryRow(ctx, sql, task.Title, task.Description, task.Priority, time.Now(),
		task.ID).Scan(&updatedTask.ID, &updatedTask.Title, &updatedTask.Description, &updatedTask.Priority,
		&updatedTask.Tags, &updatedTask.Date, &updatedTask.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &updatedTask, nil
}

func (t TaskDB) GETAllTasks(ctx context.Context, userID int64, pagin *PaginnationStruct) (*[]Task, error) {
	var tasks []Task
	sql := `SELECT title,
	description,
	priority,
	tags,
	date,
	created_at,
	updated_at 
	FROM tasks
	WHERE user_id=$1
	ORDER BY created_at ` + pagin.Sort + `
	OFFSET $2
	LIMIT $3
	`
	rows, err := t.Pool.Query(ctx, sql, userID, pagin.Offset, pagin.Limit)
	if err != nil {
		log.Print(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		currentTask := Task{}
		if err := rows.Scan(
			&currentTask.Title,
			&currentTask.Description,
			&currentTask.Priority,
			&currentTask.Tags,
			&currentTask.Date,
			&currentTask.CreatedAt,
			&currentTask.UpdatedAt); err != nil {
			log.Print(err)
			return nil, err
		}
		tasks = append(tasks, currentTask)
	}
	return &tasks, nil
}
