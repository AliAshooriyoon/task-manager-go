package store

import "context"

type Storage struct {
	Tasks taskInterface
	Users userInterface
}

type taskInterface interface {
	Create(context.Context, *Task) error
	GETBeyID(ctx context.Context, id int) (*Task, error)
	Update(context.Context, *Task) (*Task, error)
	GETAllTasks(context.Context, int64, *PaginnationStruct) (*[]Task, error)
}

type userInterface interface {
	Create(context.Context, *User) error
}
