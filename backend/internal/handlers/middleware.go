package handlers

import (
	"net/http"
	"strings"

	"github.com/Da-Debanes/Gossipping-Over-Meals/backend/internal/auth"
	"github.com/gin-gonic/gin"
)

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
		c.Set("userID", userID)
	}
}
