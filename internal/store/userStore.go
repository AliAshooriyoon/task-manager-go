package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID        int64     `json:"id"`
	UserName  string    `json:"username"`
	Password  string    `json:"password"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type UserDB struct {
	Pool *pgxpool.Pool
}

func (u UserDB) Create(ctx context.Context, user *User) error {
	sql := `INSERT INTO users (username,password,email) VALUES ($1,$2,$3)`
	_, err := u.Pool.Exec(ctx, sql, user.UserName, user.Password, user.Email)
	if err != nil {
		return err
	}
	return nil
}
