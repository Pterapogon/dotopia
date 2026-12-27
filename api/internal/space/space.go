// Package space defines the office hierarchy and its membership rules.
package space

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Role string

const (
	Owner Role = "owner"
	Admin Role = "admin"
	Guest Role = "guest"
)

func (r Role) CanEdit() bool { return r == Owner || r == Admin }

var ErrDenied = errors.New("space unavailable")
var ErrName = errors.New("invalid space name")
var ErrConflict = errors.New("membership conflict")

func Name(raw string) (string, error) {
	n := strings.TrimSpace(raw)
	if n == "" || utf8.RuneCountInString(n) > 60 || strings.IndexFunc(n, unicode.IsControl) >= 0 {
		return "", ErrName
	}
	return n, nil
}

type Room struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
type Floor struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Rooms []Room `json:"rooms"`
}
type Office struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Role   Role    `json:"role"`
	Floors []Floor `json:"floors"`
}

func (r Role) CanManageAdmins() bool { return r == Owner }
