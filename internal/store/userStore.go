package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        int64     `json:"id"`
	UserName  string    `json:"username"`
	Password  password  `json:"-"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type password struct {
	text *string
	hash []byte
}

func (p *password) Set(text string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	p.text = &text
	p.hash = hashed
	return nil
}

type UserDB struct {
	Pool *pgxpool.Pool
}

func (u UserDB) Create(ctx context.Context, tx pgx.Tx, user *User) error {
	sql := `INSERT INTO users (username,password,email) VALUES ($1,$2,$3) RETURNING id`
	err := tx.QueryRow(ctx, sql, user.UserName, user.Password.hash, user.Email).Scan(&user.ID)
	if err != nil {
		return err
	}
	return nil
}

func (u UserDB) CreateAndInvite(ctx context.Context, user *User, token []byte, invitationExp time.Duration) error {
	return withTx(u.Pool, ctx, func(tx pgx.Tx) error {
		if err := u.Create(ctx, tx, user); err != nil {
			return err
		}
		if err := u.createUserInvitation(ctx, tx, token, invitationExp, user.ID); err != nil {
			return err
		}
		return nil
	})
}

func (u *UserDB) createUserInvitation(ctx context.Context, tx pgx.Tx, token []byte, exp time.Duration, userID int64) error {
	query := `INSERT INTO user_invitations (token, user_id, expiry) VALUES ($1, $2, $3)`

	ctx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	_, err := tx.Exec(ctx, query, token, userID, time.Now().Add(exp))
	if err != nil {
		return err
	}

	return nil
}
