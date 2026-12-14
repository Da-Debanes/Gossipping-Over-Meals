package database

import (
	"log"

	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Set up the database connection using pgx
func SetUpDB(url string) (*sql.DB, error) {
	DB, err := sql.Open("pgx", url)
	if err != nil {
		log.Fatal(err)
	}
	return DB, err
}
