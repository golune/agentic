package utility

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Provider struct {
	ID, Name, Status string
	FreeCatalog      bool
	endpoint, key    string
}

func (p Provider) Ready() bool { return p.key != "" }

type Model struct {
	ID         string
	Free, Paid bool
}
type catalogEntry struct {
	ID           string
	Pricing      map[string]json.RawMessage
	Architecture struct {
		OutputModalities []string `json:"output_modalities"`
	}
}

// ACP session/prompt and Codex turn/start can execute tools. Use only
// independent text generation endpoints and credentials for that exact host.
func discover() []Provider {
	providers := []Provider{
		{ID: "kilo", Name: "Kilo Gateway", endpoint: "https://ai-gateway.kilo.ai/api/v1", key: os.Getenv("KILO_API_KEY"), FreeCatalog: true},
		{ID: "openrouter", Name: "OpenRouter", endpoint: "https://openrouter.ai/api/v1", key: os.Getenv("OPENROUTER_API_KEY"), FreeCatalog: true},
		{ID: "openai", Name: "OpenAI", endpoint: "https://api.openai.com/v1", key: os.Getenv("OPENAI_API_KEY")},
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		if home, err := os.UserHomeDir(); err == nil {
			base = filepath.Join(home, ".local", "share")
		}
	}
	for i := range providers {
		p := &providers[i]
		p.Status = "Credentials needed"
		if p.ID == "openai" && os.Getenv("OPENAI_BASE_URL") != "" && strings.TrimSuffix(os.Getenv("OPENAI_BASE_URL"), "/") != p.endpoint {
			p.key = ""
			p.Status = "Custom URL unsupported"
			continue
		}
		if p.key != "" {
			p.Status = "API key"
			continue
		}
		if !filepath.IsAbs(base) {
			continue
		}
		for _, agent := range []string{"kilo", "opencode"} {
			var auth map[string]struct {
				Type, Key, Access string
				Expires           int64
			}
			f, err := os.Open(filepath.Join(base, agent, "auth.json"))
			if err != nil {
				continue
			}
			err = json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&auth)
			_ = f.Close()
			if err != nil {
				continue
			}
			entry := auth[p.ID]
			if entry.Type == "api" {
				p.key = entry.Key
			}
			if p.ID == "kilo" && entry.Type == "oauth" {
				if entry.Expires > 0 && entry.Expires <= time.Now().UnixMilli() {
					p.Status = "Sign in again"
					continue
				}
				p.key = entry.Access
			}
			if p.key != "" {
				p.Status = agent + " credentials"
				break
			}
		}
	}
	return providers
}

// OpenAI's catalog includes non-chat endpoints and models that require
// Responses, audio or a tool runtime. Offer only text chat families.
func chatModel(id string) bool {
	if !strings.HasPrefix(id, "gpt-") && !strings.HasPrefix(id, "o1") && !strings.HasPrefix(id, "o3") && !strings.HasPrefix(id, "o4") {
		return false
	}
	for _, other := range []string{"image", "tts", "audio", "realtime", "transcribe", "codex", "deep-research", "instruct", "search", "-pro"} {
		if strings.Contains(id, other) {
			return false
		}
	}
	return true
}

func models(entries []catalogEntry, provider string) []Model {
	var list []Model
	for _, v := range entries {
		if v.ID == "" || len(v.ID) > 256 || strings.IndexFunc(v.ID, unicode.IsControl) >= 0 || len(v.Architecture.OutputModalities) > 0 && !slices.Contains(v.Architecture.OutputModalities, "text") {
			continue
		}
		if provider == "openai" && !chatModel(v.ID) {
			continue
		}
		m := Model{ID: v.ID}
		_, prompt := v.Pricing["prompt"]
		_, completion := v.Pricing["completion"]
		zero := prompt && completion
		for key, b := range v.Pricing {
			if key == "discount" {
				continue
			}
			n, err := strconv.ParseFloat(strings.Trim(string(b), "\""), 64)
			if err != nil || n != 0 {
				zero = false
			}
			if err == nil && n > 0 {
				m.Paid = true
			}
		}
		m.Free = zero && (strings.HasSuffix(v.ID, ":free") || v.ID == "kilo-auto/free" || v.ID == "openrouter/free" || strings.HasSuffix(v.ID, "-free"))
		list = append(list, m)
	}
	rank := func(m Model) int {
		if !m.Free {
			return 3
		}
		if strings.Contains(m.ID, "toolcall") || strings.Contains(m.ID, "reasoning") {
			return 2
		}
		for _, hint := range []string{"mini", "flash", "lightning", "nano", "fast"} {
			if strings.Contains(m.ID, hint) {
				return 0
			}
		}
		return 1
	}
	slices.SortStableFunc(list, func(a, b Model) int { return rank(a) - rank(b) })
	return list
}
func (s Service) call(ctx context.Context, p Provider, path string, body, out any) error {
	method := http.MethodGet
	var payload io.Reader
	if body != nil {
		method = http.MethodPost
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, p.endpoint+path, payload)
	if err != nil {
		return &Error{p.Name, 0, "Invalid endpoint"}
	}
	req.Header.Set("Authorization", "Bearer "+p.key)
	req.Header.Set("Content-Type", "application/json")
	httpClient := s.Client
	if httpClient == nil {
		httpClient = client
	}
	res, err := httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &Error{p.Name, 0, "Provider unavailable"}
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != 200 {
		reason := map[int]string{401: "Sign in again", 403: "Access denied", 402: "Quota exhausted", 429: "Rate limited or quota exhausted", 400: "Model rejected the request", 404: "Model unavailable"}[res.StatusCode]
		if reason == "" {
			reason = "Provider unavailable"
		}
		return &Error{p.Name, res.StatusCode, reason}
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(out); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &Error{p.Name, 0, "Invalid provider response"}
	}
	return nil
}
