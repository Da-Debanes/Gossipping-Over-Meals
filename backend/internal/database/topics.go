package database

import (
	"fmt"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
)

func (s *Store) GetAllTopics() ([]models.Topic, error) {
	var topics []models.Topic

	rows, err := s.db.Query("SELECT * FROM topics")
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var t models.Topic

		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedBy); err != nil {
			return nil, fmt.Errorf("formatting data to model.Topic failed: %w", err)
		}

		topics = append(topics, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failure in iterating through rows: %w", err)
	}

	return topics, err
}
