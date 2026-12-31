package group

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const FileLimit = 1 << 20

var ErrFile = errors.New("invalid group attachment")

func ValidFile(name string, size int) bool {
	if size < 1 || size > FileLimit || len(name) > 180 || !utf8.ValidString(name) || strings.TrimSpace(name) != name || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\\:*?\"<>|") {
		return false
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	i := strings.LastIndexByte(name, '.')
	if i <= 0 {
		return false
	}
	switch strings.ToLower(name[i:]) {
	case ".txt", ".png", ".jpg", ".jpeg", ".pdf":
		return true
	}
	return false
}
