package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
)

// GetAllTopics returns every topic with its creator's username.
func (s *Store) GetAllTopics() ([]models.Topic, error) {
	topics := []models.Topic{}

	query := `SELECT 
				topic_id, 
				name, 
				description,
				created_by,
				user_name
			FROM topics
			INNER JOIN users
				ON created_by = user_id
			ORDER BY name`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("obtain query: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var t models.Topic

		err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.CreatedBy, &t.CreatorName)
		if err != nil {
			return nil, fmt.Errorf("formatting data to model.Topic: %w", err)
		}

		topics = append(topics, t)
	}

	// Error arising from iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating through rows: %w", err)
	}

	return topics, nil
}

// ErrTopicNotFound returned when there is no topic at a given ID
var ErrTopicNotFound = errors.New("no such topic exists")

// GetTopicByID returns the respective Topic for a given ID
func (s *Store) GetTopicByID(id int) (models.Topic, error) {
	query := `SELECT 
				topic_id, 
				name, 
				description,
				created_by,
				user_name
			FROM topics
			INNER JOIN users
				ON created_by = user_id
			WHERE topic_id = $1`

	row := s.db.QueryRow(query, id)

	var t models.Topic

	err := row.Scan(&t.ID, &t.Name, &t.Description, &t.CreatedBy, &t.CreatorName)
	if err != nil {
		// Isolate case where no match for ID
		if errors.Is(err, sql.ErrNoRows) {
			return models.Topic{}, ErrTopicNotFound
		}

		// Other server/database errors
		return models.Topic{}, fmt.Errorf("querying for and scanning topic: %w", err)
	}

	return t, nil
}

// ErrDuplicateTopic returned when there is conflict with a pre-existing topic name
var ErrDuplicateTopic = errors.New("topic already exists")

// AddNewTopic returns the ID of the new topic formed from the values of m
func (s *Store) AddNewTopic(m models.Topic) (int, error) {
	query := `INSERT INTO topics
				(name, description, created_by)
				VALUES ($1,$2,$3)
				RETURNING topic_id`

	topicRow := s.db.QueryRow(query, m.Name, m.Description, m.CreatedBy)

	var topicID int
	if err := topicRow.Scan(&topicID); err != nil {
		var pgErr *pgconn.PgError

		// Duplicate Case where the failure of the query is not server's fault
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return 0, ErrDuplicateTopic
		}
		return 0, fmt.Errorf("inserting topic: %w", err)
	}

	return topicID, nil
}

// UpdateTopicDescription replaces the description of the topic at id
func (s *Store) UpdateTopicDescription(id int, desc string) error {
	query := `UPDATE topics
				SET description = $1
				WHERE topic_id = $2`

	res, err := s.db.Exec(query, desc, id)
	if err != nil {
		return fmt.Errorf("update topic description: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update rows of database: %w", err)
	}
	if rowsAffected == 0 {
		return ErrTopicNotFound
	}

	return nil
}

// ErrTopicNotEmpty returned when client tries to delete a topic with posts already in them
var ErrTopicNotEmpty = errors.New("topic not empty")

// DeleteEmptyTopic deletes a topic only if it is empty, otherwise return error
func (s *Store) DeleteEmptyTopic(id int) error {
	query := `DELETE FROM topics WHERE topic_id = $1`

	res, err := s.db.Exec(query, id)
	if err != nil {
		var pgErr *pgconn.PgError

		// Non-empty topic resulting in foreign key violation error
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.RestrictViolation {
			return ErrTopicNotEmpty
		}

		return fmt.Errorf("delete topic: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update rows of database: %w", err)
	}
	if rowsAffected == 0 {
		return ErrTopicNotFound
	}

	return nil
}
