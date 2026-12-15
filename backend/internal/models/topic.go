package models

type Topic struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	CreatedBy   int    `json:"created_by"`
	CreatorName string `json:"creator_name"`
}
