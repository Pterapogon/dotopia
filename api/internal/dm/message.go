// Package dm defines a conversation between two accounts in one office.
package dm

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrBody = errors.New("invalid direct message")

func Body(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 500 || strings.ContainsRune(text, 0) {
		return "", ErrBody
	}
	return text, nil
}

type Pair struct{ Office, Self, Peer int64 }

func (p Pair) Valid() bool { return p.Office > 0 && p.Self > 0 && p.Peer > 0 && p.Self != p.Peer }

type Message struct {
	FileRemoved bool   `json:"fileRemoved,omitempty"`
	FileBytes   int    `json:"fileBytes,omitempty"`
	ID          int64  `json:"id"`
	Sender      int64  `json:"sender"`
	Body        string `json:"body"`
	Sent        int64  `json:"sent"`
}

type Page struct {
	Name     string    `json:"name"`
	Messages []Message `json:"messages"`
	More     bool      `json:"more"`
}

const PageSize = 50

type Thread struct {
	Office int64  `json:"office"`
	Peer   int64  `json:"peer"`
	Name   string `json:"name"`
	Unread int    `json:"unread"`
}
