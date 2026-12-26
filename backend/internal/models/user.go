package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Holds the maximum allowable length for Username Length
// Check with schema.sql to ensure they align
const MinPasswordLength = 8
const MaxPasswordBytes = 72
const MaxUsernameLength = 80

// User holds the public details for each individual user
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

// RegisterRequest accepts the username and raw password needed to create a new user
type RegisterRequest struct {
	Name     string `json:"username"`
	Password string `json:"password"`
}

// Validate returns error which specifies which validation check failed for RegisterRequest
// For string field Username any spaces are trimmed, not so for PasswordHash as those might be deliberate
func (u *RegisterRequest) Validate() error {
	u.Name = strings.TrimSpace(u.Name)
	if u.Name == "" {
		return errors.New("Username is required")
	}

	if utf8.RuneCountInString(u.Name) > MaxUsernameLength {
		return fmt.Errorf("Username must be at most %d characters", MaxUsernameLength)
	}

	if utf8.RuneCountInString(u.Password) < MinPasswordLength {
		return fmt.Errorf("Password length must be at least %d characters", MinPasswordLength)
	}

	if len(u.Password) > MaxPasswordBytes {
		return errors.New("Password is too long")
	}

	return nil
}

// LoginRequest accepts the username and raw password of an existing user
type LoginRequest struct {
	Name     string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse returns JWT token and User details upon successful login
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// Validate returns error which specifies which validation check failed for LoginRequest
// Username is trimmed. Only checking for empty as otherwise poor formatting is just wrong
func (u *LoginRequest) Validate() error {
	u.Name = strings.TrimSpace(u.Name)
	if u.Name == "" {
		return errors.New("Username is required")
	}

	if u.Password == "" {
		return errors.New("Password is required")
	}

	return nil
}
