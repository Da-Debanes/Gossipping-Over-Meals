package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorCode string

const (
	CodeInvalidRequest     ErrorCode = "INVALID_REQUEST"      // 400 - malformed JSON, or wrong shape
	CodeValidationFailed   ErrorCode = "VALIDATION_FAILED"    // 400 - a field breaks a rule
	CodeInvalidID          ErrorCode = "INVALID_ID"           // 400 - /topics/abc
	CodeUnauthorized       ErrorCode = "UNAUTHORIZED"         // 401 - not logged in
	CodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"  // 401 - wrong username or password
	CodeForbidden          ErrorCode = "FORBIDDEN"            // 403 - not your topic, post or comment
	CodeTopicNotFound      ErrorCode = "TOPIC_NOT_FOUND"      // 404
	CodePostNotFound       ErrorCode = "POST_NOT_FOUND"       // 404
	CodeCommentNotFound    ErrorCode = "COMMENT_NOT_FOUND"    // 404
	CodeTopicAlreadyExists ErrorCode = "TOPIC_ALREADY_EXISTS" // 409 - duplicate name
	CodeTopicNotEmpty      ErrorCode = "TOPIC_NOT_EMPTY"      // 409 - deleting a topic with posts
	CodeUsernameTaken      ErrorCode = "USERNAME_TAKEN"       // 409 - register clash
	CodeInternalError      ErrorCode = "INTERNAL_ERROR"       // 500 - anything server-side
)

// errorResponse packages the details of the error
type errorResponse struct {
	Error string    `json:"error"`
	Code  ErrorCode `json:"code"`
}

// respondError sends the appropriate JSON for given error
func respondError(c *gin.Context, status int, code ErrorCode, msg string) {
	response := errorResponse{Error: msg, Code: code}
	c.JSON(status, response)
}

// checkOwner sends a 403 and returns false if the logged-in user isn't the owner
func checkOwner(c *gin.Context, ownerID int, msg string) bool {
	if c.GetInt(userIDKey) != ownerID {
		respondError(c, http.StatusForbidden, CodeForbidden, msg)
		return false
	}

	return true
}
