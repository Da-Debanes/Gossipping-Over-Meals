package database

import (
	"fmt"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
)

func (s *Store) GetAllTopics() ([]models.Topic, error) {
	topics := []models.Topic{}

	query := `SELECT 
				topic_id, 
				name, 
				created_by, 
				user_name
			FROM topics
			INNER JOIN users
				ON created_by = user_id`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var t models.Topic

		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedBy, &t.CreatorName); err != nil {
			return nil, fmt.Errorf("formatting data to model.Topic failed: %w", err)
		}

		topics = append(topics, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failure in iterating through rows: %w", err)
	}

	return topics, nil
}

func (s *Store) AddNewTopic(m models.Topic) (int, error) {
	query := `INSERT INTO topics
				(name, created_by)
				VALUES ($1,$2)
				RETURNING topic_id`

	topic_id_row := s.db.QueryRow(query, m.Name, m.CreatedBy)

	var topic_id int
	if err := topic_id_row.Scan(&topic_id); err != nil {
		return 0, fmt.Errorf("failure in inserting topic: %w", err)
	}

	return topic_id, nil
}
