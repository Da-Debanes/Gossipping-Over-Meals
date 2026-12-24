package auth

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword: plain password in, hash string out (or an error)
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// CheckPassword: does this password match this stored hash?
func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
