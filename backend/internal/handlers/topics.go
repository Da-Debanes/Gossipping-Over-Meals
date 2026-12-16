package handlers

import (
	"errors"
	"log"

	"net/http"
	"strconv"
	"strings"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// GetTopics handles GET/topics
func GetTopics(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		topics, err := s.GetAllTopics()
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Failed to load topics")
			return
		}
		c.JSON(http.StatusOK, topics)
	}
}

// GetTopicsByID handles GET/topics/:id
// Returns 400 for non-integer id, 404 for topic not found
func GetTopicByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		// Convert the given id to an integer first
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			// Ex: /topics/abc
			respondError(c, http.StatusBadRequest, CodeInvalidID, "ID given is not a valid integer")
			return
		}

		// Attempt to get the topic
		topic, err := s.GetTopicByID(id)
		if err != nil {
			// Topic not found case
			if errors.Is(err, database.ErrTopicNotFound) {
				respondError(c, http.StatusNotFound, CodeTopicNotFound, "Topic not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified topic")
			return
		}

		c.JSON(http.StatusOK, topic)
	}
}

// PostNewTopic handles /topic by saving a new topic in DB
// Returns 400 for poor syntax of JSON, 409 if there exists topic with same (case-insensitive) name
func PostNewTopic(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var topicNameStruct models.CreateTopicRequest

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&topicNameStruct); err != nil {
			log.Println(err)
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		// Catching the missing name before query to avoid backward error propagation
		topicName := strings.TrimSpace(topicNameStruct.Name)
		if topicName == "" {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, "Topic Name must not be empty")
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
				respondError(c, http.StatusConflict, CodeTopicAlreadyExists, "Topic with given name already exists")
				return
			}

			// Other server-side errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unablae to add topic")
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": topicID})
	}
}
