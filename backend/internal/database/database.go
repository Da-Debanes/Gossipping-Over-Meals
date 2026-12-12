package database

import (
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
)

//Starting off with fixed list

var Init_topics = []models.Topic{
	{ID: 1, Name: "Indian", CreatedBy: 0},
	{ID: 2, Name: "Italian", CreatedBy: 0},
	{ID: 3, Name: "Mexican", CreatedBy: 0},
}
