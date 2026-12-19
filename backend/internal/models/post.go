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

// ValidatePostContent returns error which specifies which validation check failed for the following 5 fields
func validatePostContent(rating int, review string, area string, maplink string, menulink string) error {
	if rating == 0 {
		return errors.New("Post rating is required")
	}

	if rating < 1 || rating > 5 {
		return errors.New("Post rating must be between 1 and 5")
	}

	if utf8.RuneCountInString(review) > MaxPostReviewLength {
		return fmt.Errorf("Post review must be at most %d characters", MaxPostReviewLength)
	}

	if utf8.RuneCountInString(area) > MaxPostAreaLength {
		return fmt.Errorf("Post area must be at most %d characters", MaxPostAreaLength)
	}

	if utf8.RuneCountInString(maplink) > MaxPostLinkLength || utf8.RuneCountInString(menulink) > MaxPostLinkLength {
		return fmt.Errorf("Links in a post must be at most %d characters", MaxPostLinkLength)
	}

	return nil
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

	r.Review = strings.TrimSpace(r.Review)
	r.Area = strings.TrimSpace(r.Area)
	r.MapLink = strings.TrimSpace(r.MapLink)
	r.MenuLink = strings.TrimSpace(r.MenuLink)

	return validatePostContent(r.Rating, r.Review, r.Area, r.MapLink, r.MenuLink)
}

// Validate returns error which specifies which validation check failed for UpdatePostRequest
// For string fields any spaces are also trimmed
func (r *UpdatePostRequest) Validate() error {
	r.Review = strings.TrimSpace(r.Review)
	r.Area = strings.TrimSpace(r.Area)
	r.MapLink = strings.TrimSpace(r.MapLink)
	r.MenuLink = strings.TrimSpace(r.MenuLink)

	return validatePostContent(r.Rating, r.Review, r.Area, r.MapLink, r.MenuLink)
}
