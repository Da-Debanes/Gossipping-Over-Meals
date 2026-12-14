package main

import (
	"github.com/joho/godotenv"
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file:", err)
	}

	router := gin.Default()

	db, err := database.SetUpDB(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Println("unable to setup database connection", err)
	}
	defer db.Close()

	routes.SetupRoutes(router, db)

	router.Run("localhost:8000")
}
