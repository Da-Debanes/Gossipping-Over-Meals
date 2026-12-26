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

// ParseToken returns the user ID or an error if the token is invalid or expired
func ParseToken(tokenString, secret string) (int, error) {
	claim := jwt.RegisteredClaims{}
	keyFunc := func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	}
	_, err := jwt.ParseWithClaims(tokenString, &claim, keyFunc, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(claim.Subject)
}
