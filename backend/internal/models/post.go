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
const MaxPostNameLength = 100
const MaxPostReviewLength = 10_000
const MaxPostAreaLength = 80
const MaxPostLinkLength = 500

// PostSimple holds the basic information of a post
// This information will be shown together with that of all other posts of a topic
type PostSimple struct {
	ID          int       `json:"id"`
	Topic       int       `json:"topic"`
	Name        string    `json:"name"`
	CreatedBy   int       `json:"created_by"`
	CreatorName string    `json:"creator_name"`
	CreatedAt   time.Time `json:"created_at"`
	Area        string    `json:"area"`
	Rating      int       `json:"rating"`
}

type Post struct {
	ID          int        `json:"id"`
	Topic       int        `json:"topic"`
	Name        string     `json:"name"`
	CreatedBy   int        `json:"created_by"`
	CreatorName string     `json:"creator_name"`
	CreatedAt   time.Time  `json:"created_at"`
	Rating      int        `json:"rating"`
	Review      string     `json:"review"`
	Area        string     `json:"area"`
	MapLink     string     `json:"maps_link"`
	MenuLink    string     `json:"menu_link"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

// TopicPage contains the json of all the information for a given Topic
type TopicPage struct {
	Topic Topic        `json:"topic"`
	Posts []PostSimple `json:"posts"`
}

// CreatePostRequest accepts the fields needed to create a new post
type CreatePostRequest struct {
	Topic    int    `json:"topic"`
	Name     string `json:"name"`
	Rating   int    `json:"rating"`
	Review   string `json:"review"`
	Area     string `json:"area"`
	MapLink  string `json:"maps_link"`
	MenuLink string `json:"menu_link"`
}

// UpdatePostRequest accepts the fields needed to modify a post
type UpdatePostRequest struct {
	Rating   int    `json:"rating"`
	Review   string `json:"review"`
	Area     string `json:"area"`
	MapLink  string `json:"maps_link"`
	MenuLink string `json:"menu_link"`
}

// Validate returns error which specifies which validation check failed for CreatePostRequest
// For string fields any spaces are also trimmed
func (r *CreatePostRequest) Validate() error {
	if r.Topic == 0 {
		return errors.New("Topic Post belongs to is required")
	}

	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return errors.New("Post name is required")
	}

	if utf8.RuneCountInString(r.Name) > MaxPostNameLength {
		return fmt.Errorf("Post name must be at most %d characters", MaxPostNameLength)
	}

	if r.Rating == 0 {
		return errors.New("Post rating is required")
	}

	if r.Rating < 1 || r.Rating > 5 {
		return errors.New("Post rating must be between 1 and 5")
	}

	r.Review = strings.TrimSpace(r.Review)
	if utf8.RuneCountInString(r.Review) > MaxPostReviewLength {
		return fmt.Errorf("Post review must be at most %d characters", MaxPostReviewLength)
	}

	r.Area = strings.TrimSpace(r.Area)
	if utf8.RuneCountInString(r.Area) > MaxPostAreaLength {
		return fmt.Errorf("Post area must be at most %d characters", MaxPostAreaLength)
	}

	r.MapLink = strings.TrimSpace(r.MapLink)
	r.MenuLink = strings.TrimSpace(r.MenuLink)
	if utf8.RuneCountInString(r.MapLink) > MaxPostLinkLength || utf8.RuneCountInString(r.MenuLink) > MaxPostLinkLength {
		return fmt.Errorf("Links in a post must be at most %d characters", MaxPostLinkLength)
	}

	return nil
}

// Validate returns error which specifies which validation check failed for UpdatePostRequest
// For string fields any spaces are also trimmed
func (r *UpdatePostRequest) Validate() error {
	if r.Rating == 0 {
		return errors.New("Post rating is required")
	}

	if r.Rating < 1 || r.Rating > 5 {
		return errors.New("Post rating must be between 1 and 5")
	}

	r.Review = strings.TrimSpace(r.Review)
	if utf8.RuneCountInString(r.Review) > MaxPostReviewLength {
		return fmt.Errorf("Post review must be at most %d characters", MaxPostReviewLength)
	}

	r.Area = strings.TrimSpace(r.Area)
	if utf8.RuneCountInString(r.Area) > MaxPostAreaLength {
		return fmt.Errorf("Post area must be at most %d characters", MaxPostAreaLength)
	}

	r.MapLink = strings.TrimSpace(r.MapLink)
	r.MenuLink = strings.TrimSpace(r.MenuLink)
	if utf8.RuneCountInString(r.MapLink) > MaxPostLinkLength || utf8.RuneCountInString(r.MenuLink) > MaxPostLinkLength {
		return fmt.Errorf("Links in a post must be at most %d characters", MaxPostLinkLength)
	}

	return nil
}
