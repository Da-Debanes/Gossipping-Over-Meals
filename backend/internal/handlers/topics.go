package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// Send a list of all the topics availabble
func GetTopics(db *sql.DB) func(*gin.Context) {
	return func(c *gin.Context) {
		var topics []models.Topic
		rows, err := db.Query("SELECT * FROM topics")

		if err != nil || rows.Err() != nil {
			log.Println("query failed:", err)
		}
		defer rows.Close()
		for rows.Next() {
			var t models.Topic
			rows.Scan(&t.ID, &t.Name, &t.CreatedBy)

			topics = append(topics, t)
		}

		c.JSON(http.StatusOK, topics)
	}
}
