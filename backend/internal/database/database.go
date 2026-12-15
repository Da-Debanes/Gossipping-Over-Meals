package database

import (
	"log"

	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Set up a pgx database connection
func SetUpDB(url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		log.Fatal(err)
	}
	return db, err
}

// Store struct to access relevant database methods when query results needed
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}
