package database

import (
	"fmt"
	//"log"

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
		if rows.Err() != nil {
			return nil, fmt.Errorf("failure to retrieve row: %w", err)
		}

		var t models.Topic

		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedBy); err != nil {
			return nil, fmt.Errorf("formatting data to model.Topic failed: %w", err)
		}

		topics = append(topics, t)
	}
	return topics, err
}
