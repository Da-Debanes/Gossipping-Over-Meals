package handlers

import (
	"net/http"
	"strings"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/auth"
	"github.com/gin-gonic/gin"
)

// userIDKey is where RequireLogin stores the logged-in user's ID
const userIDKey = "userID"

// RequireLogin loggedIn routes by storing the user's ID under "userID" for the handler to identify who requested
func RequireLogin(jwtSecret string) func(*gin.Context) {
	return func(c *gin.Context) {
		tokenString, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found {
			respondError(c, http.StatusUnauthorized, CodeUnauthorized, "You need to log in")
			c.Abort()
			return
		}
		userID, err := auth.ParseToken(tokenString, jwtSecret)
		if err != nil {
			respondError(c, http.StatusUnauthorized, CodeUnauthorized, "You need to log in")
			c.Abort()
			return
		}
		c.Set(userIDKey, userID)
	}
}
