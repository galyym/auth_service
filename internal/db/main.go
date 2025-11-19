package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

type DB struct {
	db *sql.DB
}

func NewDB() *DB {
	db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	return &DB{db: db}
}

func (d *DB) Close() error {
	return d.db.Close()
}
