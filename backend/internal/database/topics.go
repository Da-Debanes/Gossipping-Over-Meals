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

	err := row.Scan(&t.ID, &t.Name, &t.Description, &t.CreatedBy, &t.CreatorName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Topic{}, ErrTopicNotFound
		}
		return models.Topic{}, fmt.Errorf("querying for and scanning topic: %w", err)
	}

	return t, nil
}

var ErrDuplicateTopic = errors.New("topic already exists")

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

func (s *Store) UpdateTopicById(id int, desc string) error {
	query := `UPDATE topics
				SET description = $1
				WHERE topic_id = $2`

	res, err := s.db.Exec(query, desc, id)
	if err != nil {
		return fmt.Errorf("Update database with new description: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("Update rows of database: %w", err)
	}
	if rowsAffected == 0 {
		return ErrTopicNotFound
	}

	return nil
}
