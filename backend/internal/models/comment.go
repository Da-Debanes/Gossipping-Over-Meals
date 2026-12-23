package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Holds the maximum allowable lengths for these fields
// Check with schema.sql to ensure they align
const MaxCommentLength = 2000

// Comment holds the details for each individual comment
type Comment struct {
	ID          int        `json:"id"`
	Post        int        `json:"post"`
	CreatedBy   int        `json:"created_by"`
	CreatorName string     `json:"creator_name"`
	Content     string     `json:"content"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

// PostPage contains the json of all the information for a given Post
type PostPage struct {
	Post     Post      `json:"post"`
	Comments []Comment `json:"comments"`
}

// CreateCommentRequest accepts the fields needed to create a new comment
type CreateCommentRequest struct {
	Post    int    `json:"post"`
	Content string `json:"content"`
}

// UpdateCommentRequest accepts the field needed to modify a comment
type UpdateCommentRequest struct {
	Content string `json:"content"`
}

// Validate returns error which specifies which validation check failed for CreateCommentRequest
// For string fields any spaces are also trimmed
func (c *CreateCommentRequest) Validate() error {
	c.Content = strings.TrimSpace(c.Content)

	if c.Content == "" {
		return errors.New("Comment is required")
	}

	if utf8.RuneCountInString(c.Content) > MaxCommentLength {
		return fmt.Errorf("Comment must be at most %d characters", MaxCommentLength)
	}

	return nil
}

// Validate returns error which specifies which validation check failed for UpdateCommentRequest
// For string fields any spaces are also trimmed
func (c *UpdateCommentRequest) Validate() error {
	c.Content = strings.TrimSpace(c.Content)

	if c.Content == "" {
		return errors.New("Comment is required")
	}

	if utf8.RuneCountInString(c.Content) > MaxCommentLength {
		return fmt.Errorf("Comment must be at most %d characters", MaxCommentLength)
	}

	return nil
}
