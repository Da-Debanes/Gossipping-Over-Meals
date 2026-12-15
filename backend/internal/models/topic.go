package models

type Topic struct {
	ID          int    `json:"id"`
	Name        string `json:"name" binding:"required,max=80"`
	CreatedBy   int    `json:"created_by" binding:"required"`
	CreatorName string `json:"creator_name"`
}

type TopicName struct {
	Name string `json:"name" binding:"required,max=80"`
}
