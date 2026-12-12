package handlers

import (
	"net/http"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/gin-gonic/gin"
)

// Send a list of all the topics availabble
func GetTopics(c *gin.Context) {
	c.JSON(http.StatusOK, database.Init_topics)
}
