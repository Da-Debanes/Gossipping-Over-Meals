package models

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

// Topic holds the details for each individual topic
type Topic struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedBy   int    `json:"created_by"`
	CreatorName string `json:"creator_name"`
}

// CreateTopicRequest accepts the fields needed to create a new topic
type CreateTopicRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// PatchTopicRequest accepts the new description when a topic is to be updated
type PatchTopicRequest struct {
	Description string `json:"description"`
}

// Holds the maximum allowable lengths for these fields
// Check with schema.sql to ensure they align
const MaxTopicNameLength int = 80
const MaxTopicDescriptionLength int = 1000

// Validate returns error which specifies which validation check failed for each request type
func (r *CreateTopicRequest) Validate() error {
	if r.Name == "" {
		return errors.New("Topic name is required")
	}

	if utf8.RuneCountInString(r.Name) > MaxTopicNameLength {
		return fmt.Errorf("Topic name must be at most %d characters", MaxTopicNameLength)
	}

	if utf8.RuneCountInString(r.Description) > MaxTopicDescriptionLength {
		return fmt.Errorf("Description must be at most %d characters", MaxTopicDescriptionLength)
	}

	return nil
}

func (r *PatchTopicRequest) Validate() error {
	if utf8.RuneCountInString(r.Description) > MaxTopicDescriptionLength {
		return fmt.Errorf("Description must be at most %d characters", MaxTopicDescriptionLength)
	}

	return nil
}
