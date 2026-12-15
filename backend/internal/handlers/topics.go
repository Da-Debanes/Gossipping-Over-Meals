package handlers

import (
	"log"
	"net/http"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/gin-gonic/gin"
)

// Prepare a function that releases a list of all the topics availabble
// Package it into a JSON response to be sent back
func GetTopics(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		topics, err := s.GetAllTopics()
		if err != nil {
			log.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load topics"})
			return
		}
		c.JSON(http.StatusOK, topics)
	}
}
