package database

import (
	_ "embed"
	"fmt"

	_ "github.com/glebarez/go-sqlite"
	"github.com/jmoiron/sqlx"
)

func New() (*sqlx.DB, error) {
	db, err := sqlx.Connect("sqlite", "./database/maindb.db")
	if err != nil {
		return nil, err
	}

	return db, nil
}

//go:embed schema.sql
var query string

func CreateTables(db *sqlx.DB) error {
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to initialize the tables: %w", err)
	}
	return nil
}
