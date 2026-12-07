// Package analyze turns commit history into what a team needs to know
// about its code: where change concentrates, who knows what, which files
// move together and how the codebase grew.
package analyze

import (
	"math"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/gitlog"
)

// Options tune the analysis.
type Options struct {
	// CouplingMin is how many shared commits make two files coupled.
	CouplingMin int
	// CouplingMaxFiles skips commits touching more files than this; bulk
	// reformatting says nothing about design.
	CouplingMaxFiles int
	// KnowledgeShare is the share of a file's churn that its knowers must
	// cover; the number of people needed is the file's bus factor.
	KnowledgeShare float64
	// Stale is how long an owner may be silent before their files count
	// as orphaned.
	Stale time.Duration
	// Exclude lists path prefixes and suffixes to ignore.
	Exclude []string
	// Snapshots is how many points the growth history keeps.
	Snapshots int
}

// Defaults are reasonable for most repositories.
func Defaults() Options {
	return Options{
		CouplingMin:      3,
		CouplingMaxFiles: 30,
		KnowledgeShare:   0.8,
		Stale:            120 * 24 * time.Hour,
		Exclude:          []string{"vendor/", "node_modules/", "third_party/", "go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "Cargo.lock", ".min.js", ".map"},
		Snapshots:        24,
	}
}

// Share is one author's part of a file.
type Share struct {
	Name  string  `json:"name"`
	Churn int     `json:"churn"`
	Share float64 `json:"share"`
}

// File is one path that still exists at the end of the history.
type File struct {
	Path       string    `json:"path"`
	Dir        string    `json:"dir"`
	Ext        string    `json:"ext"`
	Lines      int       `json:"lines"`
	Commits    int       `json:"commits"`
	Added      int       `json:"added"`
	Deleted    int       `json:"deleted"`
	Churn      int       `json:"churn"`
	Authors    []Share   `json:"authors"`
	Owner      string    `json:"owner"`
	OwnerShare float64   `json:"owner_share"`
	BusFactor  int       `json:"bus_factor"`
	First      time.Time `json:"first"`
	Last       time.Time `json:"last"`
	Hotspot    float64   `json:"hotspot"`
	Orphaned   bool      `json:"orphaned,omitempty"`
	Renamed    []string  `json:"renamed,omitempty"`
}

// Author summarises one person.
type Author struct {
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Commits    int       `json:"commits"`
	Added      int       `json:"added"`
	Deleted    int       `json:"deleted"`
	Files      int       `json:"files"`
	Owned      int       `json:"owned"`
	First      time.Time `json:"first"`
	Last       time.Time `json:"last"`
	ActiveDays int       `json:"active_days"`
	Hours      [24]int   `json:"hours"`
	Weekdays   [7]int    `json:"weekdays"`
	Active     bool      `json:"active"`
}

// Pair is two files that tend to change together.
type Pair struct {
	A      string  `json:"a"`
	B      string  `json:"b"`
	Shared int     `json:"shared"`
	Degree float64 `json:"degree"`
}

// Week is one week of activity, Monday first.
type Week struct {
	Start    time.Time      `json:"start"`
	Commits  int            `json:"commits"`
	Added    int            `json:"added"`
	Deleted  int            `json:"deleted"`
	ByAuthor map[string]int `json:"by_author"`
}

// Day counts commits on one calendar day.
type Day struct {
	Date    string `json:"date"`
	Commits int    `json:"commits"`
}

// Count is a name with a number.
type Count struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// Result is a whole analysis.
type Result struct {
	Commits   int         `json:"commits"`
	First     time.Time   `json:"first"`
	Last      time.Time   `json:"last"`
	Files     []File      `json:"files"`
	Authors   []Author    `json:"authors"`
	Pairs     []Pair      `json:"pairs"`
	Weeks     []Week      `json:"weeks"`
	Calendar  []Day       `json:"calendar"`
	Languages []Count     `json:"languages"`
	BusFactor int         `json:"bus_factor"`
	Lines     int         `json:"lines"`
	Churn     int         `json:"churn"`
	Orphaned  int         `json:"orphaned"`
	SnapTimes []time.Time `json:"snap_times"`
	// SnapLines holds each file's estimated size at every snapshot.
	SnapLines map[string][]int `json:"snap_lines"`
	Recent    []gitlog.Commit  `json:"recent"`
}

type fileAcc struct {
	path    string
	lines   int
	commits int
	added   int
	deleted int
	authors map[string]int
	first   time.Time
	last    time.Time
	gone    bool
	renamed []string
}

// Analyze processes commits, which must be in chronological order.
func Analyze(commits []gitlog.Commit, opt Options) Result {
	res := Result{Commits: len(commits), SnapLines: map[string][]int{}}
	if len(commits) == 0 {
		return res
	}
	res.First, res.Last = commits[0].When, commits[len(commits)-1].When

	files := map[string]*fileAcc{}
	authors := map[string]*Author{}
	days := map[string]map[string]bool{}
	pairCount := map[[2]string]int{}
	weeks := map[time.Time]*Week{}
	calendar := map[string]int{}

	snaps := opt.Snapshots
	if snaps < 2 {
		snaps = 2
	}
	span := res.Last.Sub(res.First)
	for i := range snaps {
		res.SnapTimes = append(res.SnapTimes, res.First.Add(time.Duration(float64(span)*float64(i+1)/float64(snaps))))
	}
	snapIdx := 0
	var snapshots []map[string]int
	takeSnap := func() {
		m := map[string]int{}
		for p, f := range files {
			if !f.gone && f.lines > 0 {
				m[p] = f.lines
			}
		}
		snapshots = append(snapshots, m)
	}

	for _, c := range commits {
		for snapIdx < snaps-1 && c.When.After(res.SnapTimes[snapIdx]) {
			takeSnap()
			snapIdx++
		}
		name := c.Author
		a := authors[name]
		if a == nil {
			a = &Author{Name: name, Email: c.Email, First: c.When}
			authors[name] = a
			days[name] = map[string]bool{}
		}
		a.Commits++
		a.Last = c.When
		a.Hours[c.When.Hour()]++
		a.Weekdays[(int(c.When.Weekday())+6)%7]++
		day := c.When.Format("2006-01-02")
		days[name][day] = true
		calendar[day]++

		wk := weekStart(c.When)
		w := weeks[wk]
		if w == nil {
			w = &Week{Start: wk, ByAuthor: map[string]int{}}
			weeks[wk] = w
		}
		w.Commits++
		w.ByAuthor[name]++

		var touched []string
		for _, ch := range c.Changes {
			if ch.Binary || excluded(ch.Path, opt.Exclude) {
				continue
			}
			if ch.OldPath != "" && ch.OldPath != ch.Path {
				if old, ok := files[ch.OldPath]; ok {
					delete(files, ch.OldPath)
					old.renamed = append(old.renamed, ch.OldPath)
					old.path = ch.Path
					if cur, ok := files[ch.Path]; ok && !cur.gone {
						merge(old, cur)
					}
					files[ch.Path] = old
				}
			}
			f := files[ch.Path]
			if f == nil || f.gone {
				f = &fileAcc{path: ch.Path, authors: map[string]int{}, first: c.When}
				files[ch.Path] = f
			}
			f.commits++
			f.added += ch.Added
			f.deleted += ch.Deleted
			f.lines += ch.Added - ch.Deleted
			if f.lines < 0 {
				f.lines = 0
			}
			f.authors[name] += ch.Added + ch.Deleted
			f.last = c.When
			// A change that deletes everything and adds nothing removes the file.
			if ch.Added == 0 && ch.Deleted > 0 && f.lines == 0 {
				f.gone = true
			}
			a.Added += ch.Added
			a.Deleted += ch.Deleted
			w.Added += ch.Added
			w.Deleted += ch.Deleted
			res.Churn += ch.Added + ch.Deleted
			touched = append(touched, ch.Path)
		}
		if n := len(touched); n >= 2 && n <= opt.CouplingMaxFiles {
			sort.Strings(touched)
			for i := 0; i < n; i++ {
				for j := i + 1; j < n; j++ {
					if touched[i] != touched[j] {
						pairCount[[2]string{touched[i], touched[j]}]++
					}
				}
			}
		}
	}
	for len(snapshots) < snaps {
		takeSnap()
	}

	// Files that still exist.
	maxCommits, maxLines := 1, 1
	for _, f := range files {
		if f.gone || f.lines == 0 {
			continue
		}
		maxCommits = max(maxCommits, f.commits)
		maxLines = max(maxLines, f.lines)
	}
	cutoff := res.Last.Add(-opt.Stale)
	owned := map[string]int{}
	touchedBy := map[string]map[string]bool{}
	for _, f := range files {
		if f.gone || f.lines == 0 {
			continue
		}
		out := File{
			Path: f.path, Dir: dirOf(f.path), Ext: extOf(f.path), Lines: f.lines, Commits: f.commits,
			Added: f.added, Deleted: f.deleted, Churn: f.added + f.deleted, First: f.first, Last: f.last, Renamed: f.renamed,
		}
		total := 0
		for _, v := range f.authors {
			total += v
		}
		for n, v := range f.authors {
			share := 0.0
			if total > 0 {
				share = float64(v) / float64(total)
			}
			out.Authors = append(out.Authors, Share{Name: n, Churn: v, Share: round(share)})
			if touchedBy[n] == nil {
				touchedBy[n] = map[string]bool{}
			}
			touchedBy[n][f.path] = true
		}
		sort.Slice(out.Authors, func(i, j int) bool {
			if out.Authors[i].Churn != out.Authors[j].Churn {
				return out.Authors[i].Churn > out.Authors[j].Churn
			}
			return out.Authors[i].Name < out.Authors[j].Name
		})
		if len(out.Authors) > 0 {
			out.Owner, out.OwnerShare = out.Authors[0].Name, out.Authors[0].Share
			owned[out.Owner]++
		}
		cum := 0.0
		for _, s := range out.Authors {
			out.BusFactor++
			cum += s.Share
			if cum >= opt.KnowledgeShare {
				break
			}
		}
		out.Hotspot = round((float64(f.commits) / float64(maxCommits)) * math.Sqrt(float64(f.lines)/float64(maxLines)))
		if a := authors[out.Owner]; a != nil && a.Last.Before(cutoff) {
			out.Orphaned = true
			res.Orphaned++
		}
		res.Lines += f.lines
		res.Files = append(res.Files, out)
	}
	sort.Slice(res.Files, func(i, j int) bool {
		if res.Files[i].Hotspot != res.Files[j].Hotspot {
			return res.Files[i].Hotspot > res.Files[j].Hotspot
		}
		return res.Files[i].Path < res.Files[j].Path
	})

	// Authors.
	for name, a := range authors {
		a.Files = len(touchedBy[name])
		a.Owned = owned[name]
		a.ActiveDays = len(days[name])
		a.Active = !a.Last.Before(cutoff)
		res.Authors = append(res.Authors, *a)
	}
	sort.Slice(res.Authors, func(i, j int) bool {
		if res.Authors[i].Commits != res.Authors[j].Commits {
			return res.Authors[i].Commits > res.Authors[j].Commits
		}
		return res.Authors[i].Name < res.Authors[j].Name
	})
	res.BusFactor = busFactor(res.Files)

	// Coupling between files that still exist.
	commitsOf := map[string]int{}
	for _, f := range res.Files {
		commitsOf[f.Path] = f.Commits
	}
	for k, n := range pairCount {
		ca, okA := commitsOf[k[0]]
		cb, okB := commitsOf[k[1]]
		if !okA || !okB || n < opt.CouplingMin {
			continue
		}
		deg := float64(n) / (float64(ca+cb) / 2)
		if deg < 0.3 {
			continue
		}
		res.Pairs = append(res.Pairs, Pair{A: k[0], B: k[1], Shared: n, Degree: round(deg)})
	}
	sort.Slice(res.Pairs, func(i, j int) bool {
		if res.Pairs[i].Shared != res.Pairs[j].Shared {
			return res.Pairs[i].Shared > res.Pairs[j].Shared
		}
		return res.Pairs[i].A+res.Pairs[i].B < res.Pairs[j].A+res.Pairs[j].B
	})
	res.Pairs = res.Pairs[:min(len(res.Pairs), 200)]

	// Weeks, filled so gaps show.
	for wk := weekStart(res.First); !wk.After(res.Last); wk = wk.AddDate(0, 0, 7) {
		if w, ok := weeks[wk]; ok {
			res.Weeks = append(res.Weeks, *w)
		} else {
			res.Weeks = append(res.Weeks, Week{Start: wk, ByAuthor: map[string]int{}})
		}
	}
	for d := res.Last.AddDate(0, 0, -370); !d.After(res.Last); d = d.AddDate(0, 0, 1) {
		k := d.Format("2006-01-02")
		res.Calendar = append(res.Calendar, Day{Date: k, Commits: calendar[k]})
	}

	langs := map[string]int{}
	for _, f := range res.Files {
		langs[language(f.Ext)] += f.Lines
	}
	for k, v := range langs {
		res.Languages = append(res.Languages, Count{k, v})
	}
	sort.Slice(res.Languages, func(i, j int) bool { return res.Languages[i].Value > res.Languages[j].Value })

	keep := map[string]bool{}
	for _, f := range res.Files {
		keep[f.Path] = true
	}
	for i, m := range snapshots {
		for p, v := range m {
			if !keep[p] {
				continue
			}
			s := res.SnapLines[p]
			if s == nil {
				s = make([]int, snaps)
				res.SnapLines[p] = s
			}
			s[i] = v
		}
	}

	for i := len(commits) - 1; i >= 0 && len(res.Recent) < 50; i-- {
		res.Recent = append(res.Recent, commits[i])
	}
	return res
}

// busFactor is how many top owners together own half of the files.
func busFactor(files []File) int {
	if len(files) == 0 {
		return 0
	}
	owned := map[string]int{}
	for _, f := range files {
		owned[f.Owner]++
	}
	counts := make([]int, 0, len(owned))
	for _, v := range owned {
		counts = append(counts, v)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(counts)))
	sum, need := 0, (len(files)+1)/2
	for i, v := range counts {
		sum += v
		if sum >= need {
			return i + 1
		}
	}
	return len(counts)
}

func merge(into, from *fileAcc) {
	into.commits += from.commits
	into.added += from.added
	into.deleted += from.deleted
	into.lines += from.lines
	for k, v := range from.authors {
		into.authors[k] += v
	}
	if from.first.Before(into.first) {
		into.first = from.first
	}
}

func weekStart(t time.Time) time.Time {
	t = t.UTC()
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}

func excluded(p string, rules []string) bool {
	for _, r := range rules {
		if strings.HasPrefix(p, r) || strings.HasSuffix(p, r) || strings.Contains(p, "/"+r) {
			return true
		}
	}
	return false
}

func dirOf(p string) string {
	d := path.Dir(p)
	if d == "." {
		return ""
	}
	return d
}

func extOf(p string) string {
	e := strings.TrimPrefix(path.Ext(p), ".")
	if e == "" {
		return path.Base(p)
	}
	return strings.ToLower(e)
}

var langs = map[string]string{
	"go": "Go", "js": "JavaScript", "jsx": "JavaScript", "mjs": "JavaScript", "ts": "TypeScript", "tsx": "TypeScript",
	"py": "Python", "rb": "Ruby", "rs": "Rust", "java": "Java", "kt": "Kotlin", "c": "C", "h": "C", "cpp": "C++", "cc": "C++",
	"cs": "C#", "php": "PHP", "swift": "Swift", "css": "CSS", "scss": "CSS", "html": "HTML", "md": "Markdown", "sql": "SQL",
	"sh": "Shell", "yml": "YAML", "yaml": "YAML", "json": "JSON", "toml": "TOML", "proto": "Protobuf", "vue": "Vue", "svelte": "Svelte",
}

func language(ext string) string {
	if l, ok := langs[ext]; ok {
		return l
	}
	return "Other"
}

func round(v float64) float64 { return math.Round(v*1000) / 1000 }
