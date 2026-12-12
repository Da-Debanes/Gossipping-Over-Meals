package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

//Starting off with fixed list

type topic struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	CreatedBy int    `json:"created_by"`
}

var init_topics = []topic{
	{ID: 1, Name: "Indian", CreatedBy: 0},
	{ID: 2, Name: "Italian", CreatedBy: 0},
	{ID: 3, Name: "Mexican", CreatedBy: 0},
}

func getTopics(c *gin.Context) {
	c.JSON(http.StatusOK, init_topics)
}

func main() {
	router := gin.Default()
	router.GET("/topics", getTopics)

	router.Run("localhost:8000")
}
