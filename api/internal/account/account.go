// Package account owns the identity rules for all offices.
package account

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
)

type User struct {
	Avatar
	DisplayName string `json:"displayName,omitempty"`
	ID          int64  `json:"id"`
	Email       string `json:"email"`
}

var ErrInvalid = errors.New("invalid email or password format")
var ErrConflict = errors.New("address unavailable")
var ErrDenied = errors.New("authentication failed")

// Addresses are case-insensitive. Do not collapse provider-specific aliases.
func Address(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	a, err := mail.ParseAddress(value)
	if err != nil || a.Address != value || len(value) > 254 || strings.ContainsAny(value, " \"<>\r\n") {
		return "", ErrInvalid
	}
	return value, nil
}

func ValidatePassword(value string) error {
	// bcrypt has a 72-byte limit. Never truncate or trim a passphrase.
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) < 12 || len(value) > 72 || strings.TrimSpace(value) == "" {
		return ErrInvalid
	}
	return nil
}
