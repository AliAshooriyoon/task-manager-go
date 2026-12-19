package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Role struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Level       int    `json:"level"`
}

type RoleDB struct {
	pool *pgxpool.Pool
}

func (r RoleDB) GetByName(ctx context.Context, roleName string) (*Role, error) {
	var role Role
	sql := `SELECT id,name,description,level FROM roles WHERE name=$1`
	if err := r.pool.QueryRow(ctx, sql, roleName).Scan(
		&role.ID,
		&role.Name,
		&role.Description,
		&role.Level); err != nil {
		return nil, err
	}
	return &role, nil
}
