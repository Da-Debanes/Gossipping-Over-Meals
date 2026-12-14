package database

import (
	_ "database/sql"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"log"
)

func (s *Store) GetAllTopics() ([]models.Topic, error) {
	var topics []models.Topic
	rows, err := s.db.Query("SELECT * FROM topics")
	if err != nil || rows.Err() != nil {
		log.Fatal("query failed:", err)
	}

	defer rows.Close()

	for rows.Next() {
		var t models.Topic

		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedBy); err != nil {
			log.Println("formatting data to model.Topic failed", err)
		}

		topics = append(topics, t)
	}
	return topics, err
}
