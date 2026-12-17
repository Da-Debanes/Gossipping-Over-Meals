package models

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Holds the maximum allowable lengths for these fields
// Check with schema.sql to ensure they align
const MaxTopicNameLength int = 80
const MaxTopicDescriptionLength int = 1000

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

// Validate returns error which specifies which validation check failed for CreateTopicRequest
// For string fields any spaces are also trimmed
func (r *CreateTopicRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return errors.New("Topic name is required")
	}

	if utf8.RuneCountInString(r.Name) > MaxTopicNameLength {
		return fmt.Errorf("Topic name must be at most %d characters", MaxTopicNameLength)
	}

	r.Description = strings.TrimSpace(r.Description)
	if utf8.RuneCountInString(r.Description) > MaxTopicDescriptionLength {
		return fmt.Errorf("Description must be at most %d characters", MaxTopicDescriptionLength)
	}

	return nil
}

// Validate returns error which specifies whether the description length validation check failed for PatchTopicRequest
// For string fields any spaces are also trimmed
func (r *PatchTopicRequest) Validate() error {
	r.Description = strings.TrimSpace(r.Description)
	if utf8.RuneCountInString(r.Description) > MaxTopicDescriptionLength {
		return fmt.Errorf("Description must be at most %d characters", MaxTopicDescriptionLength)
	}

	return nil
}
