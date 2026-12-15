package handlers

import (
	"log"
	"net/http"
	"strings"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// Prepare a function that releases a list of all the topics available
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

// Prepare a function that accepts a new topic to be added
// Package the new topic_id as part of success message
func PostNewTopic(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var t models.TopicName
		if err := c.ShouldBindJSON(&t); err != nil {
			log.Println(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Request does not match format"})
			return
		}

		// TODO: replace with logged-in user's ID once auth exists.
		// Currently using Admin (me) as base userID
		m := models.Topic{Name: strings.TrimSpace(t.Name), CreatedBy: 1}

		topicID, err := s.AddNewTopic(m)
		if err != nil {
			// Duplicate topic name error
			if err == database.ErrDuplicateTopic {
				c.JSON(http.StatusConflict, gin.H{"error": "Request contains duplicate topic"})
				return
			}

			// Other server-side errors
			log.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to add topic"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": topicID})
	}
}
