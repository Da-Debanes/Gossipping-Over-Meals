package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/handlers"
)

func SetupRoutes(router *gin.Engine, db *sql.DB) {
	router.GET("/topics", handlers.GetTopics(db))
}
