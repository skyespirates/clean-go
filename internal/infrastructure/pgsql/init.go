package pgsql

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func Init() (*sqlx.DB, error) {
	dsn := os.Getenv("DSN")
	if dsn == "" {
		return nil, errors.New("dsn nya mana woiii")
	}

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to postgres: %w", err)
	}

	log.Println("database connection established")

	return db, nil
}
