package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
)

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
		return nil, fmt.Errorf("query failed: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var t models.Topic

		// Try to put the row's contents into a t variable
		err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.CreatedBy, &t.CreatorName)
		if err != nil {
			return nil, fmt.Errorf("formatting data to model.Topic failed: %w", err)
		}

		topics = append(topics, t)
	}

	// Error arising from iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failure in iterating through rows: %w", err)
	}

	return topics, nil
}

var ErrTopicNotFound = errors.New("no such topic exists")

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

	if err := row.Scan(&t.ID, &t.Name, &t.Description, &t.CreatedBy, &t.CreatorName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Topic{}, ErrTopicNotFound
		}
		return models.Topic{}, fmt.Errorf("failure to query or scan topic: %w", err)
	}

	return t, nil
}

var ErrDuplicateTopic = errors.New("topic already exists")

func (s *Store) AddNewTopic(m models.Topic) (int, error) {
	// $1, $2 serve as placeholders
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
		return 0, fmt.Errorf("failure in inserting topic: %w", err)
	}

	return topicID, nil
}
