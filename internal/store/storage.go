package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	Tasks taskInterface
	Users userInterface
	Roles RolesInterface
}
type RolesInterface interface {
	GetByName(context.Context, string) (*Role, error)
}
type taskInterface interface {
	Create(context.Context, *Task) error
	GETBeyID(ctx context.Context, id int) (*Task, error)
	Update(context.Context, *Task) (*Task, error)
	GETAllTasks(context.Context, int64, *PaginnationStruct) (*[]Task, error)
}

type userInterface interface {
	Create(context.Context, pgx.Tx, *User) error
	CreateAndInvite(ctx context.Context, user *User, token []byte, invitationExp time.Duration) error
	Active(ctx context.Context, token string) error
	Delete(ctx context.Context, userID int) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, userID int64) (*User, error)
}

func withTx(pool *pgxpool.Pool, ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}
