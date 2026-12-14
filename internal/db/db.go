package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"

	"project/internal/store"
)

func New(addr string) (*sql.DB, error) {
	db, err := sql.Open("postgres", addr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	log.Print("db connected! ")
	return db, nil
}

func NewDB(db *sql.DB) *store.Storage {
	return &store.Storage{
		Tasks: store.TaskDB{db},
	}
}
