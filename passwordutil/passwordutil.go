// Package passwordutil contains utility functions for working with passwords.
package passwordutil

import (
	"crypto/sha512"
	"encoding/base64"
	"errors"
)

// ErrEmptyPassword is returned when an empty password is supplied.
var ErrEmptyPassword = errors.New("password must not be empty")

// GeneratePasswordHash returns the base64-encoded SHA-512 hash of password.
// The password is hashed exactly as given; whitespace is significant.
//
// Note: unsalted SHA-512 is NOT suitable for storing real user passwords
// (use bcrypt, scrypt or argon2 instead). It is used here because the
// assignment requires it.
func GeneratePasswordHash(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}
	sum := sha512.Sum512([]byte(password))
	return base64.StdEncoding.EncodeToString(sum[:]), nil
}
