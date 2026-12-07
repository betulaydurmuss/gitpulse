// Package gitlog reads a repository's history through the git command
// line: one record per commit with the lines it added and removed in
// each file.
package gitlog

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Change is one file touched by a commit.
type Change struct {
	Path    string `json:"path"`
	OldPath string `json:"old_path,omitempty"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	Binary  bool   `json:"binary,omitempty"`
}

// Commit is one non-merge commit.
type Commit struct {
	Hash    string    `json:"hash"`
	Author  string    `json:"author"`
	Email   string    `json:"email"`
	When    time.Time `json:"when"`
	Subject string    `json:"subject"`
	Changes []Change  `json:"changes"`
}

// Churn is lines added plus lines deleted.
func (c Commit) Churn() int {
	n := 0
	for _, ch := range c.Changes {
		n += ch.Added + ch.Deleted
	}
	return n
}

const (
	recordSep = "\x1e"
	fieldSep  = "\x1f"
)

// Format is the --format string Parse expects.
const Format = "--format=" + "%x1e%H%x1f%an%x1f%ae%x1f%aI%x1f%s"

// Options narrow what Read asks git for.
type Options struct {
	Since    time.Time
	MaxCount int
	Paths    []string
}

// Read runs git log in dir and parses the result, oldest commit first.
func Read(ctx context.Context, dir string, opt Options) ([]Commit, error) {
	args := []string{"-C", dir, "log", "--no-merges", "--numstat", "-M", "--no-color", "--date=iso-strict", Format}
	if !opt.Since.IsZero() {
		args = append(args, "--since="+opt.Since.Format(time.RFC3339))
	}
	if opt.MaxCount > 0 {
		args = append(args, "--max-count="+strconv.Itoa(opt.MaxCount))
	}
	if len(opt.Paths) > 0 {
		args = append(append(args, "--"), opt.Paths...)
	}
	cmd := exec.CommandContext(ctx, "git", args...) // #nosec G204 -- fixed binary, arguments are not shell-parsed
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("git is not installed or not on PATH")
		}
		return nil, err
	}
	commits, perr := Parse(out)
	werr := cmd.Wait()
	if werr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = werr.Error()
		}
		return nil, fmt.Errorf("git log in %s: %s", dir, msg)
	}
	if perr != nil {
		return nil, perr
	}
	reverse(commits)
	return commits, nil
}

// Head returns the current HEAD hash of the repository in dir.
func Head(ctx context.Context, dir string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "HEAD").Output() // #nosec G204 -- fixed binary and arguments
	if err != nil {
		return "", fmt.Errorf("git rev-parse in %s: %w", dir, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Parse reads `git log --numstat` output produced with Format. Commits
// come back in the order git printed them (newest first by default).
func Parse(r io.Reader) ([]Commit, error) {
	var (
		out []Commit
		cur *Commit
	)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, recordSep) {
			f := strings.SplitN(strings.TrimPrefix(line, recordSep), fieldSep, 5)
			if len(f) < 5 {
				return nil, fmt.Errorf("malformed commit header %q", line)
			}
			when, err := time.Parse(time.RFC3339, f[3])
			if err != nil {
				return nil, fmt.Errorf("commit %s: %w", f[0], err)
			}
			out = append(out, Commit{Hash: f[0], Author: f[1], Email: strings.ToLower(f[2]), When: when, Subject: f[4]})
			cur = &out[len(out)-1]
			continue
		}
		if cur == nil || strings.TrimSpace(line) == "" {
			continue
		}
		ch, ok := parseNumstat(line)
		if ok {
			cur.Changes = append(cur.Changes, ch)
		}
	}
	return out, sc.Err()
}

func parseNumstat(line string) (Change, bool) {
	parts := strings.SplitN(line, "\t", 3)
	if len(parts) != 3 {
		return Change{}, false
	}
	var ch Change
	if parts[0] == "-" && parts[1] == "-" {
		ch.Binary = true
	} else {
		a, err1 := strconv.Atoi(parts[0])
		d, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return Change{}, false
		}
		ch.Added, ch.Deleted = a, d
	}
	ch.Path, ch.OldPath = renamed(parts[2])
	return ch, true
}

// renamed resolves numstat rename notation: "a/{old => new}/b" or
// "old => new". It returns the new path and, for renames, the old one.
func renamed(p string) (string, string) {
	if !strings.Contains(p, " => ") {
		return p, ""
	}
	if i := strings.Index(p, "{"); i >= 0 {
		if j := strings.Index(p[i:], "}"); j > 0 {
			inner := p[i+1 : i+j]
			oldPart, newPart, _ := strings.Cut(inner, " => ")
			prefix, suffix := p[:i], p[i+j+1:]
			join := func(mid string) string {
				s := prefix + mid + suffix
				return strings.ReplaceAll(s, "//", "/")
			}
			return join(newPart), join(oldPart)
		}
	}
	oldPath, newPath, _ := strings.Cut(p, " => ")
	return newPath, oldPath
}

func reverse(cs []Commit) {
	for i, j := 0, len(cs)-1; i < j; i, j = i+1, j-1 {
		cs[i], cs[j] = cs[j], cs[i]
	}
}
