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

		request.Name = strings.TrimSpace(request.Name)
		request.Description = strings.TrimSpace(request.Description)

		// Catching the missing name, name and description length issues before query to avoid backward error propagation
		if err := request.Validate(); err != nil {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, err.Error())
			return
		}

		// TODO: replace with logged-in user's ID once auth exists.
		// Currently using Admin (me) as base userID
		model := models.Topic{Name: request.Name, Description: request.Description, CreatedBy: 1}

		topicID, err := s.AddNewTopic(model)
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
// Returns 400 for malformed JSON or invalid fields, 404 for topic not found
func PatchTopicByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			// Ex: /topics/abc
			respondError(c, http.StatusBadRequest, CodeInvalidID, "ID given is not a valid integer")
			return
		}

		var request models.PatchTopicRequest

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		request.Description = strings.TrimSpace(request.Description)
		// Catching description length issues before query to avoid backward error propagation
		if err := request.Validate(); err != nil {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, err.Error())
			return
		}

		// See if the topic even exists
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

		if err := s.UpdateTopicDescription(id, request.Description); err != nil {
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
// Returns 400 for invalid ID, 404 if not found, 409 if the topic has posts
func DeleteTopicByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			// Ex: /topics/abc
			respondError(c, http.StatusBadRequest, CodeInvalidID, "ID given is not a valid integer")
			return
		}

		// See if the topic even exists
		if _, err := s.GetTopicByID(id); err != nil {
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
