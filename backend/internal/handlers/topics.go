package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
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

func GetTopicByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no topic_id included"})
			return
		}

		intID, err := strconv.Atoi(id)
		if err != nil {
			log.Println(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "topic_id not a valid integer"})
			return
		}

		topic, err := s.GetTopicByID(intID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "topic not found"})
				return
			}
			log.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to obtain specified topic"})
			return
		}

		c.JSON(http.StatusOK, topic)
	}
}

// Prepare a function that accepts a new topic to be added
// Package the new topic_id as part of success message
func PostNewTopic(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var topicNameStruct models.CreateTopicRequest
		if err := c.ShouldBindJSON(&topicNameStruct); err != nil {
			log.Println(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Request does not match format"})
			return
		}

		topicName := strings.TrimSpace(topicNameStruct.Name)
		if topicName == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Topic Name must not be empty"})
			return
		}

		topicDescription := strings.TrimSpace(topicNameStruct.Description)

		// TODO: replace with logged-in user's ID once auth exists.
		// Currently using Admin (me) as base userID
		model := models.Topic{Name: topicName, Description: topicDescription, CreatedBy: 1}

		topicID, err := s.AddNewTopic(model)
		if err != nil {
			// Duplicate topic name error
			if errors.Is(err, database.ErrDuplicateTopic) {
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
