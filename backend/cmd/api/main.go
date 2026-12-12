package main

import (
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	routes.SetupRoutes(router)
	router.Run("localhost:8000")
}
