package store

import "context"

type Storage struct {
	Tasks taskInterface
}

type taskInterface interface {
	Create(context.Context, *Task) error
}
