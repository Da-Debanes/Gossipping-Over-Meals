package handlers

import (
	"errors"
	"log"

	"net/http"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// GetPostComments handles GET posts/:id/comments by returning a post and the list of comments under it
// Returns 400 for non-integer id, 404 for post not found
func GetPostComments(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		postID, err := parseID(c)
		if err != nil {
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

		//Attempt to get the comments
		comments, err := s.GetAllComments(postID)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Failed to load comments for specified post")
			return
		}

		c.JSON(http.StatusOK, models.PostPage{Post: post, Comments: comments})
	}
}

// PostNewComment handles POST /comments by saving a new comment in DB
// Returns 400 for malformed JSON or invalid fields
func PostNewComment(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var request models.CreateCommentRequest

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

		createdBy := c.GetInt(userIDKey)

		commentID, err := s.AddNewComment(request, createdBy)
		if err != nil {
			if errors.Is(err, database.ErrPostNotFound) {
				respondError(c, http.StatusNotFound, CodePostNotFound, "Post not found")
				return
			}

			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to add comment")
			return
		}

		comment, err := s.GetCommentByID(commentID)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified comment")
			return
		}
		c.JSON(http.StatusCreated, comment)
	}
}

// PatchCommentByID handles PATCH /comments/:id by replacing the content of comment at id
// Returns 400 for malformed JSON or invalid fields, 404 for comment not found, 403 for not your comment
func PatchCommentByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		commentID, err := parseID(c)
		if err != nil {
			return
		}

		var request models.UpdateCommentRequest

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

		// See if the comment even exists
		comment, err := s.GetCommentByID(commentID)
		if err != nil {
			// Comment not found case
			if errors.Is(err, database.ErrCommentNotFound) {
				respondError(c, http.StatusNotFound, CodeCommentNotFound, "Comment not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified comment")
			return
		}

		// Check if comment even is yours
		if !checkOwner(c, comment.CreatedBy, "You can only modify your own comments") {
			return
		}

		if err := s.UpdateComment(commentID, request.Content); err != nil {
			// Topic not found case
			if errors.Is(err, database.ErrCommentNotFound) {
				respondError(c, http.StatusNotFound, CodeCommentNotFound, "Comment not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to update comment")
			return
		}

		// Refresh the comment to be used
		comment, err = s.GetCommentByID(commentID)
		if err != nil {
			// Comment not found case
			if errors.Is(err, database.ErrCommentNotFound) {
				respondError(c, http.StatusNotFound, CodeCommentNotFound, "Comment not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified comment")
			return
		}
		c.JSON(http.StatusOK, comment)
	}
}

// DeleteCommentByID handles DELETE /comments/:id
// Returns 400 for invalid ID, 403 for unauthorised delete, 404 for post not found
func DeleteCommentByID(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		commentID, err := parseID(c)
		if err != nil {
			return
		}

		// See if the comment even exists
		comment, err := s.GetCommentByID(commentID)
		if err != nil {
			// Comment not found case
			if errors.Is(err, database.ErrCommentNotFound) {
				respondError(c, http.StatusNotFound, CodeCommentNotFound, "Comment not found")
				return
			}

			// All other server errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to delete comment")
			return
		}

		// Check if comment even is yours
		if !checkOwner(c, comment.CreatedBy, "You can only delete your own comments") {
			return
		}

		if err := s.DeleteComment(commentID); err != nil {
			if errors.Is(err, database.ErrCommentNotFound) {
				respondError(c, http.StatusNotFound, CodeCommentNotFound, "Comment not found")
				return
			}

			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to delete comment")
			return
		}

		c.Status(http.StatusNoContent)
	}
}
