// Package db: database manager
package db

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"

	"project/internal/store"
)

// TODO: New Convert Db To Pgxpool
func New(addr string) (*pgxpool.Pool, error) {
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(addr)
	if err != nil {
		return nil, err
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, time.Second*5)
	if err := pool.Ping(pingCtx); err != nil {
		defer pool.Close()
		log.Fatal("no ping in db! ")
		return nil, err
	}
	defer cancel()
	log.Print("db connected")
	return pool, nil
}

func NewDB(db *pgxpool.Pool) *store.Storage {
	return &store.Storage{
		Tasks: store.TaskDB{db},
		Users: store.UserDB{db},
	}
}
