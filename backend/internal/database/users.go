package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrUserNotFound returned when there is no user at a given userID
var ErrUserNotFound = errors.New("no such user exists")

// GetUserByID returns the respective User for a given userID
func (s *Store) GetUserByID(userID int) (models.User, error) {
	query := `SELECT 
				user_id,
				user_name,
				created_at
			FROM users
			WHERE user_id = $1`

	row := s.db.QueryRow(query, userID)

	var u models.User

	err := row.Scan(&u.ID, &u.Name, &u.CreatedAt)
	if err != nil {
		// Isolate case where no match for userID
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, ErrUserNotFound
		}

		// Other server/database errors
		return models.User{}, fmt.Errorf("querying for and scanning user: %w", err)
	}

	return u, nil
}

// GetUserByName returns the respective User and passwordHash for a given username
func (s *Store) GetUserByName(username string) (models.User, string, error) {
	query := `SELECT 
				user_id,
				user_name,
				created_at,
				password_hash
			FROM users
			WHERE LOWER(user_name) = LOWER($1)`

	row := s.db.QueryRow(query, username)

	var u models.User
	var passwordHash string

	err := row.Scan(&u.ID, &u.Name, &u.CreatedAt, &passwordHash)
	if err != nil {
		// Isolate case where no match for userID
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, "", ErrUserNotFound
		}

		// Other server/database errors
		return models.User{}, "", fmt.Errorf("querying for and scanning user: %w", err)
	}

	return u, passwordHash, nil
}

// ErrUsernameTaken returned when there is conflict with a pre-existing username
var ErrUsernameTaken = errors.New("username already taken")

// AddNewUser returns the userID of the new user formed from the values of m
func (s *Store) AddNewUser(username, passwordHash string) (int, error) {
	query := `INSERT INTO users
				(user_name, password_hash)
				VALUES ($1,$2)
				RETURNING user_id`

	userRow := s.db.QueryRow(query, username, passwordHash)

	var userID int
	if err := userRow.Scan(&userID); err != nil {
		var pgErr *pgconn.PgError

		// Duplicate Case where the failure of the query is not server's fault
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return 0, ErrUsernameTaken
		}
		return 0, fmt.Errorf("inserting user: %w", err)
	}

	return userID, nil
}
