package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/routes"
)

func main() {
	// Load .env variables to the program for access
	// If not there will assume it might be in system environment
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, using system environment")
	}

	// Actually check for the presence of the DATABASE_URL
	// Fatal if absent
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	// Set-up gin.Default() router which already has Logger and Recovery middleware
	router := gin.Default()
	router.SetTrustedProxies(nil)

	db, err := database.SetUpDB(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalln("unable to setup database connection: ", err)
	}
	defer db.Close()

	// Access the routes prepared for this project
	routes.SetupRoutes(router, database.NewStore(db))

	router.Run("localhost:8000")
}
