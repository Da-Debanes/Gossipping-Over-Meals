package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword: plain password in, hash string out (or an error)
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

var ErrWrongPassword = errors.New("wrong password")

// CheckPassword: does this password match this stored hash?
func CheckPassword(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return ErrWrongPassword
		}

		return err
	}
	return nil
}
