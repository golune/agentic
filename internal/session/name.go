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

// Short returns the readable name inside a generated session name.
// A title that is not generated comes back unchanged.
func Short(name string) string {
	parts := strings.Split(name, "-")
	if len(parts) < 8 || parts[0] != "agentic" {
		return name
	}
	if !isUUID(strings.Join(parts[len(parts)-5:], "-")) {
		return name
	}
	mid := parts[1 : len(parts)-6]
	if len(mid) == 0 {
		return name
	}
	return strings.Join(mid, "-")
}

func isUUID(s string) bool {
	groups := strings.Split(s, "-")
	if len(groups) != 5 {
		return false
	}
	for i, g := range groups {
		if i < 4 && len(g) != []int{8, 4, 4, 4}[i] || i == 4 && (len(g) < 8 || len(g) > 16) {
			return false
		}
		for _, r := range g {
			if !('0' <= r && r <= '9' || 'a' <= r && r <= 'f') {
				return false
			}
		}
	}
	return true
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
