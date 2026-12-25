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
// Returns 400 for malformed JSON or invalid fields, 409 for duplicate username
func PostNewUser(s *database.Store) func(*gin.Context) {
	return func(c *gin.Context) {
		var request models.RegisterRequest

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		// Catching the missing username, username and password length issues before query to avoid backward error propagation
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
			// Duplicate username error
			if errors.Is(err, database.ErrUsernameTaken) {
				respondError(c, http.StatusConflict, CodeUsernameTaken, "Username already taken")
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
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to obtain specified user")
			return
		}

		c.JSON(http.StatusCreated, user)
	}
}

// PostLogIn handles POST /auth/login by returning JWT with each login
// Returns 400 for malformed JSON or empty username/password, 401 for unknown username or wrong passwords
func PostLogIn(s *database.Store, jwtSecret string) func(*gin.Context) {
	return func(c *gin.Context) {
		var request models.LoginRequest

		// Error arising from not being able to fit the JSON into the Struct
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, CodeInvalidRequest, "Request does not match format")
			return
		}

		// Catching the missing username, username and password length issues before query to avoid backward error propagation
		if err := request.Validate(); err != nil {
			respondError(c, http.StatusBadRequest, CodeValidationFailed, err.Error())
			return
		}

		user, storedPasswordHash, err := s.GetUserByName(request.Name)
		if err != nil {
			if errors.Is(err, database.ErrUserNotFound) {
				respondError(c, http.StatusUnauthorized, CodeInvalidCredentials, "Username or Password is incorrect")
				return
			}

			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to log in")
			return
		}

		if err := auth.CheckPassword(storedPasswordHash, request.Password); err != nil {
			if errors.Is(err, auth.ErrWrongPassword) {
				respondError(c, http.StatusUnauthorized, CodeInvalidCredentials, "Username or Password is incorrect")
				return
			}

			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to log in")
			return
		}

		token, err := auth.CreateToken(user.ID, jwtSecret)
		if err != nil {
			log.Println(err)
			respondError(c, http.StatusInternalServerError, CodeInternalError, "Unable to log in")
			return
		}

		c.JSON(http.StatusOK, models.LoginResponse{User: user, Token: token})
	}
}
