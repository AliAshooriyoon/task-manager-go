package store

import "context"

type Storage struct {
	Tasks taskInterface
}

type taskInterface interface {
	Create(context.Context, *Task) error
	GETBeyID(ctx context.Context, id int) (*Task, error)
	Update(context.Context, *Task) (*Task, error)
}
