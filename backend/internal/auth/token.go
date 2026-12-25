package auth

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Constant set to determine when exactly login token expires
const ExpiryDuration = 24 * time.Hour

// CreateToken returns a JWT token generated using SigningMethodHS256
func CreateToken(userID int, secret string) (string, error) {
	nextDay := time.Now().Add(ExpiryDuration)
	claims := jwt.RegisteredClaims{Subject: strconv.Itoa(userID), ExpiresAt: jwt.NewNumericDate(nextDay)}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
