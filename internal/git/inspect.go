package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Commit is one parsed commit from explicit git log formatting.
type Commit struct {
	Hash    string
	Short   string
	Author  string
	Email   string
	Date    time.Time
	Subject string
}

// Branch describes a local branch and its latest commit.
type Branch struct {
	Name     string
	Upstream string
	Track    string
	Current  bool
	Hash     string
	Author   string
	Subject  string
	Date     time.Time
}

// Remote describes configured fetch and push URLs. URLs are redacted for
// display before they are returned.
type Remote struct {
	Name    string
	URL     string
	PushURL string
}

// Contributor is one entry from git shortlog.
type Contributor struct {
	Name    string
	Email   string
	Commits int
}

// DayCount is one bucket of the commit-frequency visualization.
type DayCount struct {
	Label string
	Count int
}

// RepoState reports in-progress Git operations detected in the git directory.
type RepoState struct {
	Merge      bool
	Rebase     bool
	CherryPick bool
	Revert     bool
}

func (s RepoState) Active() bool {
	return s.Merge || s.Rebase || s.CherryPick || s.Revert
}

func (s RepoState) String() string {
	var parts []string
	if s.Merge {
		parts = append(parts, "merge")
	}
	if s.Rebase {
		parts = append(parts, "rebase")
	}
	if s.CherryPick {
		parts = append(parts, "cherry-pick")
	}
	if s.Revert {
		parts = append(parts, "revert")
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

// Snapshot is a complete, display-ready inspection of the focused repository.
type Snapshot struct {
	Context      Context
	Name         string
	Root         string
	Branch       string
	Detached     bool
	HeadOID      string
	HeadShort    string
	Upstream     string
	Ahead        int
	Behind       int
	Empty        bool
	CommitCount  int
	Latest       Commit
	Status       Status
	Branches     []Branch
	Remotes      []Remote
	Stashes      int
	Tags         []string
	State        RepoState
	Commits      []Commit
	Contributors []Contributor
	Frequency    []DayCount
	LastFetch    time.Time
}

type historyCache struct {
	key          string
	commits      []Commit
	count        int
	contributors []Contributor
	frequency    []DayCount
}

// Inspector caches expensive history queries until HEAD changes or a mutation
// invalidates the cache. Status, branches and remotes are always refreshed.
type Inspector struct {
	mu    sync.Mutex
	cache historyCache
}

// Invalidate discards cached history; call after successful mutations.
func (i *Inspector) Invalidate() {
	if i == nil {
		return
	}
	i.mu.Lock()
	i.cache = historyCache{}
	i.mu.Unlock()
}

// Inspect gathers repository overview, working tree, branches, remotes, state
// and activity. Expensive history is cached per HEAD.
func (i *Inspector) Inspect(ctx context.Context, c Context) (*Snapshot, error) {
	status, err := c.Status(ctx)
	if err != nil {
		return nil, err
	}
	snap := &Snapshot{
		Context:  c,
		Name:     filepath.Base(c.Root),
		Root:     c.Root,
		Branch:   status.Branch,
		Detached: status.Detached,
		HeadOID:  status.HeadOID,
		Upstream: status.Upstream,
		Ahead:    status.Ahead,
		Behind:   status.Behind,
		Status:   status,
		Empty:    status.Empty,
		State:    readRepoState(c),
	}
	if len(snap.HeadOID) > 7 {
		snap.HeadShort = snap.HeadOID[:7]
	} else {
		snap.HeadShort = snap.HeadOID
	}
	if branches, err := c.branches(ctx); err == nil {
		snap.Branches = branches
	} else {
		return nil, err
	}
	if snap.Branch != "" && !snap.Detached {
		found := false
		for _, b := range snap.Branches {
			if b.Name == snap.Branch {
				found = true
				break
			}
		}
		if !found {
			snap.Branches = append([]Branch{{Name: snap.Branch, Current: true}}, snap.Branches...)
		}
	}
	remotes, err := c.remotes(ctx)
	if err != nil {
		return nil, err
	}
	snap.Remotes = remotes
	if tags, err := c.Run(ctx, "tag", "--list"); err == nil {
		for _, line := range splitLines(tags) {
			snap.Tags = append(snap.Tags, line)
		}
	}
	if stash, err := c.Run(ctx, "stash", "list", "--format=%gd"); err == nil {
		snap.Stashes = len(splitLines(stash))
	}
	snap.LastFetch = lastFetchTime(c)

	if !status.Empty && snap.HeadOID != "" {
		hist := i.historyFor(ctx, c, snap.HeadOID)
		if hist != nil {
			snap.CommitCount = hist.count
			snap.Commits = hist.commits
			snap.Contributors = hist.contributors
			snap.Frequency = hist.frequency
			if len(hist.commits) > 0 {
				snap.Latest = hist.commits[0]
			}
		}
	}
	return snap, nil
}

func (i *Inspector) historyFor(ctx context.Context, c Context, head string) *historyCache {
	key := c.GitDir + "\x00" + head
	if i != nil {
		i.mu.Lock()
		if i.cache.key == key {
			cached := i.cache
			i.mu.Unlock()
			return &cached
		}
		i.mu.Unlock()
	}
	hist := &historyCache{key: key}
	if out, err := c.Run(ctx, "log", "--max-count=12", "--format=%x1e%H%x00%h%x00%an%x00%ae%x00%aI%x00%s"); err == nil {
		hist.commits = parseLog(out)
	}
	if out, err := c.Run(ctx, "rev-list", "--count", "HEAD"); err == nil {
		hist.count, _ = strconv.Atoi(strings.TrimSpace(out))
	}
	if out, err := c.Run(ctx, "shortlog", "-sne", "HEAD"); err == nil {
		hist.contributors = parseShortlog(out)
	}
	if out, err := c.Run(ctx, "log", "--since=84.days", "--date=short", "--format=%ad", "HEAD"); err == nil {
		hist.frequency = parseFrequency(out, time.Now())
	}
	if i != nil {
		i.mu.Lock()
		i.cache = *hist
		i.mu.Unlock()
	}
	return hist
}

func parseLog(out string) []Commit {
	var commits []Commit
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.TrimLeft(rec, "\r\n")
		rec = strings.TrimRight(rec, "\r\n")
		if rec == "" {
			continue
		}
		fields := strings.SplitN(rec, "\x00", 6)
		if len(fields) < 6 {
			continue
		}
		date, _ := time.Parse(time.RFC3339, fields[4])
		commits = append(commits, Commit{
			Hash: fields[0], Short: fields[1], Author: fields[2], Email: fields[3],
			Date: date, Subject: fields[5],
		})
	}
	return commits
}

func parseShortlog(out string) []Contributor {
	var list []Contributor
	for _, line := range splitLines(out) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		i := strings.IndexAny(line, "\t ")
		if i < 0 {
			continue
		}
		count, err := strconv.Atoi(line[:i])
		if err != nil {
			continue
		}
		rest := strings.TrimSpace(line[i:])
		name, email := rest, ""
		if open := strings.LastIndex(rest, " <"); open >= 0 && strings.HasSuffix(rest, ">") {
			name = strings.TrimSpace(rest[:open])
			email = strings.TrimSuffix(rest[open+2:], ">")
		}
		list = append(list, Contributor{Name: name, Email: email, Commits: count})
	}
	if len(list) > 20 {
		list = list[:20]
	}
	return list
}

func startOfWeek(t time.Time) time.Time {
	t = t.UTC()
	yd := (int(t.Weekday()) + 6) % 7 // Monday
	return time.Date(t.Year(), t.Month(), t.Day()-yd, 0, 0, 0, 0, time.UTC)
}

func parseFrequency(out string, now time.Time) []DayCount {
	nowWeek := startOfWeek(now)
	freq := make([]DayCount, 12)
	for i := range freq {
		week := nowWeek.AddDate(0, 0, -7*(11-i))
		freq[i].Label = week.Format("01-02")
	}
	counts := map[int]int{}
	for _, line := range splitLines(out) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		d, err := time.Parse("2006-01-02", line)
		if err != nil {
			continue
		}
		weeksAgo := int(nowWeek.Sub(startOfWeek(d)).Hours() / (24 * 7))
		if weeksAgo < 0 || weeksAgo > 11 {
			continue
		}
		counts[11-weeksAgo]++
	}
	for i := range freq {
		freq[i].Count = counts[i]
	}
	return freq
}

func (c Context) branches(ctx context.Context) ([]Branch, error) {
	out, err := c.Run(ctx, "for-each-ref", "--sort=-committerdate",
		"--format=%(refname:short)%00%(upstream:short)%00%(upstream:track)%00%(HEAD)%00%(objectname:short)%00%(authorname)%00%(subject)%00%(committerdate:iso-strict)",
		"refs/heads")
	if err != nil {
		return nil, err
	}
	var branches []Branch
	for _, line := range splitLines(out) {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) < 8 {
			continue
		}
		date, _ := time.Parse(time.RFC3339, parts[7])
		branches = append(branches, Branch{
			Name: parts[0], Upstream: parts[1], Track: parts[2], Current: strings.TrimSpace(parts[3]) == "*",
			Hash: parts[4], Author: parts[5], Subject: parts[6], Date: date,
		})
	}
	return branches, nil
}

func (c Context) remotes(ctx context.Context) ([]Remote, error) {
	out, err := c.Run(ctx, "remote", "-v")
	if err != nil {
		return nil, err
	}
	byName := map[string]*Remote{}
	for _, line := range splitLines(out) {
		name, rest, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		url, kind, ok := strings.Cut(rest, " (")
		if !ok || !strings.HasSuffix(kind, ")") {
			continue
		}
		kind = strings.TrimSuffix(kind, ")")
		r := byName[name]
		if r == nil {
			r = &Remote{Name: name}
			byName[name] = r
		}
		if kind == "push" {
			r.PushURL = RedactURL(url)
		} else {
			r.URL = RedactURL(url)
		}
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	remotes := make([]Remote, 0, len(names))
	for _, name := range names {
		r := byName[name]
		if r.PushURL == r.URL {
			r.PushURL = ""
		}
		remotes = append(remotes, *r)
	}
	return remotes, nil
}

func readRepoState(c Context) RepoState {
	exists := func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	}
	if c.GitDir == "" {
		return RepoState{}
	}
	return RepoState{
		Merge:      exists(filepath.Join(c.GitDir, "MERGE_HEAD")),
		Rebase:     exists(filepath.Join(c.GitDir, "rebase-merge")) || exists(filepath.Join(c.GitDir, "rebase-apply")),
		CherryPick: exists(filepath.Join(c.GitDir, "CHERRY_PICK_HEAD")),
		Revert:     exists(filepath.Join(c.GitDir, "REVERT_HEAD")),
	}
}

func lastFetchTime(c Context) time.Time {
	dirs := []string{c.CommonDir, c.GitDir}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(dir, "FETCH_HEAD")); err == nil {
			return info.ModTime()
		}
	}
	return time.Time{}
}

func splitLines(out string) []string {
	if out == "" {
		return nil
	}
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// IsConflict reports whether err describes unresolved Git conflicts.
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }
