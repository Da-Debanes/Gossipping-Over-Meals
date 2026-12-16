package models

import (
	"errors"
	"unicode/utf8"
)

type Topic struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedBy   int    `json:"created_by"`
	CreatorName string `json:"creator_name"`
}

type CreateTopicRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type PatchTopicRequest struct {
	Description string `json:"description"`
}

const MaxNameLength int = 80
const MaxDescriptionLength int = 1000

func (r *CreateTopicRequest) Validate() error {
	if r.Name == "" {
		return errors.New("Topic Name must not be empty")
	}

	if utf8.RuneCountInString(r.Name) > MaxNameLength {
		return errors.New("Topic name must be at most 80 characters")
	}

	if utf8.RuneCountInString(r.Description) > MaxDescriptionLength {
		return errors.New("Description must be at most 1000 characters")
	}

	return nil
}

func (r *PatchTopicRequest) Validate() error {
	if utf8.RuneCountInString(r.Description) > MaxDescriptionLength {
		return errors.New("Description must be at most 1000 characters")
	}

	return nil
}
