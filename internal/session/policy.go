package session

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var Modes = []string{"collaborative", "sequential", "parallel", "adversarial", "supervisor", "consensus", "manual"}

type Policy struct {
	Mode       string `json:"mode"`
	Supervisor string `json:"supervisor,omitempty"`
	Prompt     string `json:"prompt,omitempty"`
	Turns      int    `json:"turns"`
	Iterations int    `json:"iterations"`
	Concurrent int    `json:"concurrent"`
	Timeout    int    `json:"timeout"`
	Context    int    `json:"context"`
	Retain     int    `json:"retain"`
	Summary    int    `json:"summary"`
	Tokens     int    `json:"tokens"`
	Cents      int    `json:"cents"`
}

func DefaultPolicy() Policy {
	return Policy{Mode: "collaborative", Turns: 18, Iterations: 3, Concurrent: 3, Timeout: 300, Context: 12288}
}

type Profile struct {
	Participation                                     string
	Role, Prompt, Provider, Avatar, Color, Permission string
	Muted                                             bool
	Context                                           int
	Rate                                              int // user supplied microdollars per token
}

func ValidName(s string) bool {
	return len(s) > 0 && len(s) <= 64 && strings.IndexFunc(s, func(c rune) bool { return unicode.IsSpace(c) || unicode.IsControl(c) || strings.ContainsRune("@/:", c) }) < 0
}

var Limits = map[string][2]int{
	"turns": {1, 36}, "iterations": {1, 6}, "concurrent": {1, 6}, "timeout": {1, 3600},
	"context": {128, 65536}, "retain": {0, 128}, "summary": {0, 4096}, "tokens": {0, 100000000}, "cents": {0, 10000000},
}

func (p *Policy) fields() map[string]*int {
	return map[string]*int{"turns": &p.Turns, "iterations": &p.Iterations, "concurrent": &p.Concurrent, "timeout": &p.Timeout, "context": &p.Context, "retain": &p.Retain, "summary": &p.Summary, "tokens": &p.Tokens, "cents": &p.Cents}
}
func (p Policy) Validate() error {
	if !slices.Contains(Modes, p.Mode) {
		return errors.New("unknown mode")
	}
	if len(p.Prompt) > 16384 || p.Supervisor != "" && !ValidName(p.Supervisor) {
		return errors.New("invalid room prompt or supervisor")
	}
	for key, v := range p.fields() {
		b := Limits[key]
		if *v < b[0] || *v > b[1] {
			return fmt.Errorf("%s must be %d–%d", key, b[0], b[1])
		}
	}
	return nil
}
func (p *Policy) Set(key, value string) error {
	next := *p
	switch key {
	case "mode":
		next.Mode = value
	case "supervisor":
		next.Supervisor = value
	case "roomprompt":
		next.Prompt = value
	default:
		v := next.fields()[key]
		n, err := strconv.Atoi(value)
		if v == nil || err != nil {
			return errors.New("choose a budget key and integer")
		}
		*v = n
	}
	if err := next.Validate(); err != nil {
		return err
	}
	*p = next
	return nil
}
func (p Profile) Validate() error {
	if p.Participation != "" && p.Participation != "assisted" && p.Participation != "manual" {
		return fmt.Errorf("choose assisted or manual participation")
	}
	if p.Permission != "" && p.Permission != "ask" && p.Permission != "deny" {
		return errors.New("permissions: ask or deny")
	}
	if p.Context != 0 && (p.Context < 128 || p.Context > 65536) || p.Rate < 0 || p.Rate > 1000000 {
		return errors.New("context 128–65536 or 0 to inherit, rate 0–1000000")
	}
	if len(p.Role) > 256 || len(p.Prompt) > 16384 || len(p.Provider) > 96 || utf8.RuneCountInString(p.Avatar) > 1 || strings.IndexFunc(p.Avatar+p.Provider, unicode.IsControl) >= 0 {
		return errors.New("invalid profile or avatar")
	}
	if p.Color != "" {
		if _, err := strconv.ParseUint(p.Color, 16, 24); len(p.Color) != 6 || err != nil {
			return errors.New("use #RRGGBB")
		}
	}
	return nil
}
