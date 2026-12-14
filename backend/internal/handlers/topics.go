package handlers

import (
	"log"
	"net/http"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/gin-gonic/gin"
)

// Send a list of all the topics availabble
func GetTopics(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		topics, err := s.GetAllTopics()
		if err != nil {
			log.Println(err)
			return
		}
		c.JSON(http.StatusOK, topics)
	}
}
