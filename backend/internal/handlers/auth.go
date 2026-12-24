package handlers

import (
	"errors"
	"log"

	"net/http"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/auth"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/database"
	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// PostNewUser handles POST /auth/register by saving a new user in DB
// Returns 400 for malformed JSON or invalid fields, 409 for duplicate user name
func PostNewUser(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var request models.RegisterRequest

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		// Catching the missing user name, name and password length issues before query to avoid backward error propagation
		if err := request.Validate(); err != nil {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, err.Error())
			return
		}

		passwordHash, err := auth.HashPassword(request.Password)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to add user")
			return
		}

		userID, err := s.AddNewUser(request.Name, passwordHash)
		if err != nil {
			// Duplicate user name error
			if errors.Is(err, database.ErrUserNameTaken) {
				respondError(c, http.StatusConflict, CodeUsernameTaken, "User Name already taken")
				return
			}

			// Other server-side errors
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to add user")
			return
		}

		user, err := s.GetUserByID(userID)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified topic")
			return
		}

		c.JSON(http.StatusCreated, user)
	}
}
