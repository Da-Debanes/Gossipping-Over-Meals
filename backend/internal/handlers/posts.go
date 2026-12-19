package handlers

import (
	"errors"
	"log"

	"net/http"
	"strconv"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// GetTopicPosts handles GET topics/:id/posts by returning a topic and the list of posts under it
// Returns 400 for non-integer id, 404 for topic not found
func GetTopicPosts(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		topicID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			// Ex: /topics/abc
			respondError(c, http.StatusBadRequest, CodeInvalidID, "ID given is not a valid integer")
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

		//Attempt to get the posts
		posts, err := s.GetAllPosts(topicID)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Failed to load posts for specified topic")
			return
		}

		c.JSON(http.StatusOK, models.TopicPage{Topic: topic, Posts: posts})
	}
}

// GetPostByID handles GET /posts/:id
// Returns 400 for non-integer id, 404 for topic not found
func GetPostByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		postID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			// Ex: /posts/abc
			respondError(c, http.StatusBadRequest, CodeInvalidID, "ID given is not a valid integer")
			return
		}

		// Attempt to get the post
		post, err := s.GetPostByID(postID)
		if err != nil {
			// Post not found case
			if errors.Is(err, database.ErrPostNotFound) {
				respondError(c, http.StatusNotFound, CodePostNotFound, "Post not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified post")
			return
		}

		c.JSON(http.StatusOK, post)
	}
}

// PostNewPost handles POST /posts by saving a new post in DB
// Returns 400 for malformed JSON or invalid fields
func PostNewPost(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var request models.CreatePostRequest

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		// Catching missing field and field length issues before query
		if err := request.Validate(); err != nil {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, err.Error())
			return
		}

		// TODO: reqplace the logged-in user's ID once auth exists.
		// Currently using Admin (me) as base userID(Hardcoded)
		createdBy := 1

		postID, err := s.AddNewPost(request, createdBy)
		if err != nil {
			if errors.Is(err, database.ErrTopicNotFound) {
				respondError(c, http.StatusNotFound, CodeTopicNotFound, "Topic not found")
				return
			}

			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to add post")
			return
		}

		post, err := s.GetPostByID(postID)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified post")
			return
		}
		c.JSON(http.StatusCreated, post)
	}
}

// PutPostByID handles PUT /posts/:id
// Returns 400 for malformed JSON or invalid rquests, 404 for missing post
func PutPostByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var request models.UpdatePostRequest

		postID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			// Ex: /posts/abc
			respondError(c, http.StatusBadRequest, CodeInvalidID, "ID given is not a valid integer")
			return
		}

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		// Catching missing field and field length issues before query
		if err := request.Validate(); err != nil {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, err.Error())
			return
		}

		// See if the post even exists
		if _, err := s.GetPostByID(postID); err != nil {
			// Post not found case
			if errors.Is(err, database.ErrPostNotFound) {
				respondError(c, http.StatusNotFound, CodePostNotFound, "Post not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to delete post")
			return
		}

		//TODO: Authorisation checks

		if err := s.UpdatePost(request, postID); err != nil {
			if errors.Is(err, database.ErrPostNotFound) {
				respondError(c, http.StatusNotFound, CodePostNotFound, "Post not found")
				return
			}

			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to update post")
			return
		}

		post, err := s.GetPostByID(postID)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified post")
			return
		}

		c.JSON(http.StatusOK, post)
	}
}

// DeletePostByID handles DELETE /posts/:id
// Returns 400 for invalid ID, 404 for post not found
func DeletePostByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		postID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			// Ex: /topics/abc
			respondError(c, http.StatusBadRequest, CodeInvalidID, "ID given is not a valid integer")
			return
		}

		// See if the post even exists
		if _, err := s.GetPostByID(postID); err != nil {
			// Post not found case
			if errors.Is(err, database.ErrPostNotFound) {
				respondError(c, http.StatusNotFound, CodePostNotFound, "Post not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to delete post")
			return
		}

		// TODO: Authorisation checks

		if err := s.DeletePost(postID); err != nil {
			if errors.Is(err, database.ErrPostNotFound) {
				respondError(c, http.StatusNotFound, CodePostNotFound, "Post not found")
				return
			}

			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to delete post")
			return
		}

		c.Status(http.StatusNoContent)
	}
}
