package main

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/analyze"
	"github.com/betulaydurmuss/gitpulse/internal/gitlog"
	"github.com/betulaydurmuss/gitpulse/internal/report"
)

func init() {
	register(command{"analyze", "print hotspots, coupling and ownership for a repository", analyzeCmd})
}

// historyFlags are shared by analyze and serve.
type historyFlags struct {
	since    *string
	max      *int
	exclude  *string
	paths    *string
	stale    *time.Duration
	coupling *int
}

func addHistoryFlags(fs interface {
	String(string, string, string) *string
	Int(string, int, string) *int
	Duration(string, time.Duration, string) *time.Duration
}) historyFlags {
	d := analyze.Defaults()
	return historyFlags{
		since:    fs.String("since", "", "only commits after this date (2006-01-02) or age (90d, 12w)"),
		max:      fs.Int("max-commits", 0, "read at most this many recent commits (0 = all)"),
		exclude:  fs.String("exclude", "", "extra comma-separated path prefixes or suffixes to ignore"),
		paths:    fs.String("paths", "", "comma-separated pathspecs to limit the history to"),
		stale:    fs.Duration("stale", d.Stale, "how long an owner may be silent before their files count as orphaned"),
		coupling: fs.Int("coupling-min", d.CouplingMin, "shared commits needed before two files count as coupled"),
	}
}

func (h historyFlags) options() analyze.Options {
	opt := analyze.Defaults()
	opt.Stale = *h.stale
	opt.CouplingMin = *h.coupling
	opt.Exclude = append(opt.Exclude, splitList(*h.exclude)...)
	return opt
}

func (h historyFlags) read(now time.Time) (gitlog.Options, error) {
	opt := gitlog.Options{MaxCount: *h.max, Paths: splitList(*h.paths)}
	if *h.since != "" {
		t, err := parseSince(*h.since, now)
		if err != nil {
			return opt, err
		}
		opt.Since = t
	}
	return opt, nil
}

func analyzeCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("analyze", stderr, "[repository]")
	h := addHistoryFlags(fs)
	format := fs.String("format", "table", "output format: "+strings.Join(report.Formats, ", "))
	section := fs.String("section", "all", "limit output to one of: "+strings.Join(report.Sections, ", "))
	top := fs.Int("top", 15, "rows per section")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		fs.Usage()
		return errUsage
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}
	gopt, err := h.read(time.Now())
	if err != nil {
		return err
	}
	commits, err := gitlog.Read(context.Background(), dir, gopt)
	if err != nil {
		return err
	}
	if len(commits) == 0 {
		return fmt.Errorf("no commits found in %s", dir)
	}
	return report.Render(stdout, analyze.Analyze(commits, h.options()), report.Options{Format: *format, Section: *section, Top: *top})
}

// parseSince accepts a date or an age such as 90d or 12w.
func parseSince(s string, now time.Time) (time.Time, error) {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	if len(s) >= 2 {
		var n int
		if _, err := fmt.Sscanf(s[:len(s)-1], "%d", &n); err == nil && n > 0 {
			switch s[len(s)-1] {
			case 'd':
				return now.AddDate(0, 0, -n), nil
			case 'w':
				return now.AddDate(0, 0, -7*n), nil
			case 'm':
				return now.AddDate(0, -n, 0), nil
			case 'y':
				return now.AddDate(-n, 0, 0), nil
			}
		}
	}
	return time.Time{}, fmt.Errorf("-since %q: want a date like 2026-01-31 or an age like 90d, 12w, 6m, 1y", s)
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
