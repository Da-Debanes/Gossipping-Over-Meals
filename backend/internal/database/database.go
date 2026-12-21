package database

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Set up a pgx database connection
func SetUpDB(url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("database set-up failed: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}
	return db, err
}

// Store struct to access relevant database methods when query results needed
type Store struct {
	db *sql.DB
}

// NewStore creates a Store wrapping the given database connection
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// checkRowsAffected checks an sql.Result to see if any rows affected
// If not, return the respective error
func checkRowsAffected(res sql.Result, errNotFound error) error {
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return errNotFound
	}

	return nil
}
