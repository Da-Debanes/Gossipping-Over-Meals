package handlers

import (
	"errors"
	"log"

	"net/http"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// GetTopics handles GET /topics by returning a list of all topics sorted alphabetically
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

// GetTopicByID handles GET /topics/:id
// Returns 400 for non-integer id, 404 for topic not found
func GetTopicByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		topicID, err := parseID(c)
		if err != nil {
			return
		}

		// Attempt to get the topic
		topic, err := s.GetTopicByID(topicID)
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

// PostNewTopic handles POST /topics by saving a new topic in DB
// Returns 400 for malformed JSON or invalid fields, 409 for duplicate (case-insensitive) topic name
func PostNewTopic(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var request models.CreateTopicRequest

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		// Catching the missing name, name and description length issues before query to avoid backward error propagation
		if err := request.Validate(); err != nil {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, err.Error())
			return
		}

		createdBy := c.GetInt("userID")

		topicID, err := s.AddNewTopic(request, createdBy)
		if err != nil {
			// Duplicate topic name error
			if errors.Is(err, database.ErrDuplicateTopic) {
				respondError(c, http.StatusConflict, CodeTopicAlreadyExists, "Topic with given name already exists")
				return
			}

			// Other server-side errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to add topic")
			return
		}

		topic, err := s.GetTopicByID(topicID)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified topic")
			return
		}
		c.JSON(http.StatusCreated, topic)
	}
}

// PatchTopicByID handles PATCH /topics/:id by replacing the description of topic at id
// Returns 400 for malformed JSON or invalid fields, 403 for unauthorised modification 404 for topic not found
func PatchTopicByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		topicID, err := parseID(c)
		if err != nil {
			return
		}

		var request models.PatchTopicRequest

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		// Catching description length issues before query to avoid backward error propagation
		if err := request.Validate(); err != nil {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, err.Error())
			return
		}

		// See if the topic even exists and is yours
		topic, err := s.GetTopicByID(topicID)
		if err != nil {
			// Topic not found case
			if errors.Is(err, database.ErrTopicNotFound) {
				respondError(c, http.StatusNotFound, CodeTopicNotFound, "Topic not found")
				return
			}

			// Not your topic case
			if !checkOwner(c, topic.ID, "You can only modify your own topic") {
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified topic")
			return
		}

		if err := s.UpdateTopicDescription(topicID, request.Description); err != nil {
			// Topic not found case
			if errors.Is(err, database.ErrTopicNotFound) {
				respondError(c, http.StatusNotFound, CodeTopicNotFound, "Topic not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to update topic description")
			return
		}

		topic.Description = request.Description
		c.JSON(http.StatusOK, topic)
	}
}

// DeleteTopicByID handles DELETE /topics/:id by deleting a topic only if it is empty
// Returns 400 for invalid ID, 403 for unauthorised delete, 404 if not found, 409 if the topic has posts
func DeleteTopicByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		id, err := parseID(c)
		if err != nil {
			return
		}

		// See if the topic even exists and is yours
		if topic, err := s.GetTopicByID(id); err != nil {
			// Topic not found case
			if errors.Is(err, database.ErrTopicNotFound) {
				respondError(c, http.StatusNotFound, CodeTopicNotFound, "Topic not found")
				return
			}

			// Not your topic case
			if !checkOwner(c, topic.ID, "You can only delete your own topic") {
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to delete topic")
			return
		}

		// TODO: Authorisation checks

		if err := s.DeleteEmptyTopic(id); err != nil {
			// Topic not empty case
			if errors.Is(err, database.ErrTopicNotEmpty) {
				respondError(c, http.StatusConflict, CodeTopicNotEmpty, "Topic not empty")
				return
			}

			// Topic not found case
			if errors.Is(err, database.ErrTopicNotFound) {
				respondError(c, http.StatusNotFound, CodeTopicNotFound, "Topic not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to delete topic")
			return
		}

		c.Status(http.StatusNoContent)
	}
}
