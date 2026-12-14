package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/handlers"
)

func SetupRoutes(router *gin.Engine, s *database.Store) {
	router.GET("/topics", handlers.GetTopics(s))
}
