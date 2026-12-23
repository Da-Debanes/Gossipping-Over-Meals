package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxCommentLength = 2000

type Comment struct {
	ID          int        `json:"id"`
	Post        int        `json:"post"`
	CreatedBy   int        `json:"created_by"`
	CreatorName string     `json:"creator_name"`
	Content     string     `json:"content"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

type CreateCommentRequest struct {
	Post    int    `json:"post"`
	Content string `json:"content"`
}

type UpdateCommentRequest struct {
	Content string `json:"content"`
}

type PostPage struct {
	Post     Post      `json:"post"`
	Comments []Comment `json:"comments"`
}

func (c CreateCommentRequest) Validate() error {
	c.Content = strings.TrimSpace(c.Content)

	if c.Content == "" {
		return errors.New("Comment is required")
	}

	if utf8.RuneCountInString(c.Content) > MaxCommentLength {
		return fmt.Errorf("Comment must be at most %d characters", MaxCommentLength)
	}

	return nil
}

func (c UpdateCommentRequest) Validate() error {
	c.Content = strings.TrimSpace(c.Content)

	if c.Content == "" {
		return errors.New("Comment is required")
	}

	if utf8.RuneCountInString(c.Content) > MaxCommentLength {
		return fmt.Errorf("Comment must be at most %d characters", MaxCommentLength)
	}

	return nil
}
