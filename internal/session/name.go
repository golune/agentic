package session

import (
	"crypto/rand"
	"fmt"
	"strings"
	"unicode"
)

// NewUUID returns a random version 4 UUID in lowercase.
func NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("session: cannot read random bytes: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Slug folds a name into lowercase words separated by single dashes.
func Slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			dash = false
			continue
		}
		if b.Len() > 0 && !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if r := []rune(s); len(r) > 48 {
		s = strings.Trim(string(r[:48]), "-")
	}
	return s
}

// Name builds the generated session name agentic-<name>-<type>-<uuid>.
func Name(name, protocol, uuid string) string {
	parts := []string{"agentic"}
	if s := Slug(name); s != "" {
		parts = append(parts, s)
	}
	if s := Slug(protocol); s != "" {
		parts = append(parts, s)
	}
	if uuid != "" {
		parts = append(parts, strings.ToLower(uuid))
	}
	return strings.Join(parts, "-")
}
