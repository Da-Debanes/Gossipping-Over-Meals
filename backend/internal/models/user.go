package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Holds the maximum allowable length for User Name Length
// Check with schema.sql to ensure they align
const MinPasswordLength = 8
const MaxPasswordLength = 72
const MaxUserNameLength = 80

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Name     string `json:"username"`
	Password string `json:"password"`
}

// Validate returns error which specifies which validation check failed for RegisterRequest
// For string field UserName any spaces are trimmed, not so for PasswordHash as those might be deliberate
func (u *RegisterRequest) Validate() error {
	u.Name = strings.TrimSpace(u.Name)
	if u.Name == "" {
		return errors.New("User Name is required")
	}

	if utf8.RuneCountInString(u.Name) > MaxUserNameLength {
		return fmt.Errorf("User Name must be at most %d characters", MaxUserNameLength)
	}

	if utf8.RuneCountInString(u.Password) < MinPasswordLength {
		return fmt.Errorf("Password length must be at least %d characters", MinPasswordLength)
	}

	if len(u.Password) > MaxPasswordLength {
		return errors.New("Password is too long")
	}

	return nil
}
