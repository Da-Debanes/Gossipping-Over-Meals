package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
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
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("database url cannot be accessed")
	}

	// Actually check for the presence of the FRONTEND_URL
	// Fatal if absent
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		log.Fatal("frontend url cannot be accessed")
	}

	// Similarly check for the presence of the JWT_SECRET
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT secret key cannot be accessed")
	}

	// Set-up gin.Default() router which already has Logger and Recovery middleware
	router := gin.Default()

	// Set-up CORS to allow front-end to make the respective requests
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{frontendURL},
		AllowMethods: []string{"DELETE", "GET", "PATCH", "POST", "PUT"},
		AllowHeaders: []string{"Authorization", "Content-Type"},
	}))
	router.SetTrustedProxies(nil)

	db, err := database.SetUpDB(databaseURL)
	if err != nil {
		log.Fatalln("setup database connection: ", err)
	}
	defer db.Close()

	// Access the routes prepared for this project
	routes.SetupRoutes(router, database.NewStore(db), jwtSecret)

	router.Run("localhost:8000")
}
