package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/handlers"
)

func SetupRoutes(router *gin.Engine) {
	router.GET("/topics", handlers.GetTopics)
}
