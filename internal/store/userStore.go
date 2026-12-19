package store

import (
	"context"
	"crypto/sha256"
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
	IsActive  bool      `json:"is_active"`
	RoleID    int       `json:"role_id"`
	Role      Role      `json:"role"`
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
	sql := `INSERT INTO users (username,password,email,role_id) VALUES ($1,$2,$3,$4) RETURNING id`
	err := tx.QueryRow(ctx, sql, user.UserName, user.Password.hash, user.Email, user.RoleID).Scan(&user.ID)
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

func (u UserDB) Active(ctx context.Context, token string) error {
	// Nutzer finden
	return withTx(u.Pool, ctx, func(tx pgx.Tx) error {
		user, err := u.getUserFromInvitation(ctx, tx, token)
		if err != nil {
			return err
		}
		// Nutzer  aktualisieren
		user.IsActive = true
		if err := u.updateUser(ctx, tx, user); err != nil {
			return err
		}
		// Invitation sauber machen
		return nil
	})
}

func (u UserDB) Delete(ctx context.Context, userID int) error {
	return withTx(u.Pool, ctx, func(tx pgx.Tx) error {
		if err := u.delete(ctx, tx, userID); err != nil {
			return err
		}
		if err := u.deleteUserInvitation(ctx, tx, userID); err != nil {
			return err
		}
		return nil
	})
}

func (u UserDB) GetByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	sql := `SELECT id,username,email,password,created_at FROM users WHERE email=$1 AND is_active = true`
	if err := u.Pool.QueryRow(ctx, sql, email).Scan(
		&user.ID,
		&user.UserName,
		&user.Email,
		&user.Password.hash,
		&user.CreatedAt); err != nil {
		return nil, err
	}
	return &user, nil
}

func (u UserDB) GetByID(ctx context.Context, userID int64) (*User, error) {
	var user User
	sql := `SELECT users.id,
	username,
	email,
	created_at,
	updated_at,
	roles.*
	FROM users 
	JOIN roles ON (users.role_id=roles.id)
	WHERE users.id=$1 AND is_active=true`
	if err := u.Pool.QueryRow(ctx, sql, userID).Scan(
		&user.ID,
		&user.UserName,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.Role.ID,
		&user.Role.Name,
		&user.Role.Level,
		&user.Role.Description); err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserDB) deleteUserInvitation(ctx context.Context, tx pgx.Tx, userID int) error {
	sql := `DELETE FROM user_invitations WHERE user_id=$1`
	_, err := tx.Exec(ctx, sql, userID)
	if err != nil {
		return err
	}
	return nil
}

func (u *UserDB) delete(ctx context.Context, tx pgx.Tx, userID int) error {
	sql := `DELETE FORM users WHERE id=$1`
	_, err := tx.Exec(ctx, sql, userID)
	if err != nil {
		return err
	}
	return nil
}

func (u *UserDB) getUserFromInvitation(ctx context.Context, tx pgx.Tx, token string) (*User, error) {
	var user User
	sql := `SELECT u.id, u.email, u.username, u.created_at, u.is_active
FROM users AS u
JOIN user_invitations AS ui ON u.id = ui.user_id
WHERE ui.token = $1 AND ui.expiry > $2`
	hash := sha256.Sum256([]byte(token))
	if err := tx.QueryRow(ctx, sql, hash[:], time.Now()).Scan(
		&user.ID,
		&user.Email,
		&user.UserName,
		&user.CreatedAt,
		&user.IsActive,
	); err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserDB) updateUser(ctx context.Context, tx pgx.Tx, user *User) error {
	sql := `UPDATE users SET username = $1,email=$2, is_active=$3 WHERE id=$4`
	_, err := tx.Exec(ctx, sql, user.UserName, user.Email, user.IsActive, user.ID)
	return err
}
