package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// FileChange is one entry from git status --porcelain=v2 -z. Index and
// Worktree use Git's status letters, or '.' when unchanged.
type FileChange struct {
	Path       string
	OrigPath   string
	Index      byte
	Worktree   byte
	Untracked  bool
	Conflicted bool
}

func (f FileChange) Staged() bool {
	return !f.Untracked && !f.Conflicted && f.Index != 0 && f.Index != '.'
}

func (f FileChange) Unstaged() bool {
	return !f.Untracked && !f.Conflicted && f.Worktree != 0 && f.Worktree != '.'
}

func (f FileChange) Modified() bool {
	return f.Index == 'M' || f.Worktree == 'M'
}

func (f FileChange) Deleted() bool {
	return f.Index == 'D' || f.Worktree == 'D'
}

func (f FileChange) Renamed() bool {
	return f.Index == 'R' || f.Index == 'C' || f.Worktree == 'R' || f.Worktree == 'C'
}

// Status is the parsed repository status and working-tree summary.
type Status struct {
	Branch   string
	HeadOID  string
	Detached bool
	Upstream string
	Ahead    int
	Behind   int
	Files    []FileChange

	Staged     int
	Unstaged   int
	Modified   int
	Deleted    int
	Renamed    int
	Untracked  int
	Conflicted int
	Clean      bool
	Empty      bool
}

// Status invokes git status in porcelain v2 mode for stable parsing.
func (c Context) Status(ctx context.Context) (Status, error) {
	out, err := c.Run(ctx, "status", "--porcelain=v2", "--branch", "-z", "--untracked-files=all")
	if err != nil {
		return Status{}, err
	}
	return ParseStatus([]byte(out)), nil
}

// ParseStatus parses NUL-terminated git status --porcelain=v2 --branch -z
// output. It handles ordinary, renamed/copied, unmerged and untracked entries.
func ParseStatus(data []byte) Status {
	st := Status{}
	tokens := strings.Split(string(data), "\x00")
	for i := 0; i < len(tokens); i++ {
		rec := tokens[i]
		if rec == "" {
			continue
		}
		switch rec[0] {
		case '#':
			line := strings.TrimSpace(rec)
			switch {
			case strings.HasPrefix(line, "# branch.oid "):
				v := strings.TrimSpace(strings.TrimPrefix(line, "# branch.oid "))
				if v != "(initial)" {
					st.HeadOID = v
				}
			case strings.HasPrefix(line, "# branch.head "):
				v := strings.TrimSpace(strings.TrimPrefix(line, "# branch.head "))
				if v == "(detached)" {
					st.Detached = true
					st.Branch = ""
				} else {
					st.Branch = v
				}
			case strings.HasPrefix(line, "# branch.upstream "):
				st.Upstream = strings.TrimSpace(strings.TrimPrefix(line, "# branch.upstream "))
			case strings.HasPrefix(line, "# branch.ab "):
				for _, f := range strings.Fields(strings.TrimPrefix(line, "# branch.ab ")) {
					if strings.HasPrefix(f, "+") {
						st.Ahead, _ = strconv.Atoi(strings.TrimPrefix(f, "+"))
					}
					if strings.HasPrefix(f, "-") {
						st.Behind, _ = strconv.Atoi(strings.TrimPrefix(f, "-"))
					}
				}
			}
		case '1':
			fields := strings.SplitN(rec, " ", 9)
			if len(fields) < 9 {
				continue
			}
			xy := fields[1]
			fc := FileChange{Path: fields[8], Index: xy[0], Worktree: xy[1]}
			st.Files = append(st.Files, fc)
		case '2':
			fields := strings.SplitN(rec, " ", 10)
			if len(fields) < 10 {
				continue
			}
			xy := fields[1]
			fc := FileChange{Path: fields[9], Index: xy[0], Worktree: xy[1]}
			if i+1 < len(tokens) {
				i++
				fc.OrigPath = tokens[i]
			}
			st.Files = append(st.Files, fc)
		case 'u':
			fields := strings.SplitN(rec, " ", 11)
			if len(fields) < 11 {
				continue
			}
			xy := fields[1]
			fc := FileChange{Path: fields[10], Index: xy[0], Worktree: xy[1], Conflicted: true}
			st.Files = append(st.Files, fc)
		case '?':
			path := strings.TrimPrefix(rec, "? ")
			if path != "" {
				st.Files = append(st.Files, FileChange{Path: path, Untracked: true})
			}
		case '!':
			// Ignored paths are not part of the working tree summary.
		}
	}
	st.summarize()
	return st
}

func (s *Status) summarize() {
	for _, f := range s.Files {
		if f.Untracked {
			s.Untracked++
			continue
		}
		if f.Conflicted {
			s.Conflicted++
			continue
		}
		if f.Staged() {
			s.Staged++
		}
		if f.Unstaged() {
			s.Unstaged++
		}
		if f.Modified() {
			s.Modified++
		}
		if f.Deleted() {
			s.Deleted++
		}
		if f.Renamed() {
			s.Renamed++
		}
	}
	s.Clean = len(s.Files) == 0
	s.Empty = s.HeadOID == ""
}

// StatusCode renders porcelain index/worktree letters for display.
func (f FileChange) StatusCode() string {
	if f.Untracked {
		return "??"
	}
	idx, wt := f.Index, f.Worktree
	if idx == 0 {
		idx = '.'
	}
	if wt == 0 {
		wt = '.'
	}
	return fmt.Sprintf("%c%c", idx, wt)
}

// StageFlags returns a compact staged/unstaged marker for a changed path.
func (f FileChange) StageFlags() string {
	switch {
	case f.Conflicted:
		return "conflict"
	case f.Untracked:
		return "untracked"
	case f.Staged() && f.Unstaged():
		return "staged+unstaged"
	case f.Staged():
		return "staged"
	case f.Unstaged():
		return "unstaged"
	default:
		return "clean"
	}
}
