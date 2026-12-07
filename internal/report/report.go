// Package report renders an analysis as a table, JSON or Markdown.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/analyze"
)

// Formats lists the output formats Render accepts.
var Formats = []string{"table", "json", "markdown"}

// Sections lists the parts Render can limit itself to.
var Sections = []string{"all", "hotspots", "coupling", "owners", "authors"}

// Options choose what to print.
type Options struct {
	Format  string
	Section string
	Top     int
}

// Render writes the analysis.
func Render(w io.Writer, r analyze.Result, opt Options) error {
	if opt.Top <= 0 {
		opt.Top = 15
	}
	if opt.Section == "" {
		opt.Section = "all"
	}
	if !contains(Sections, opt.Section) {
		return fmt.Errorf("unknown section %q (want %s)", opt.Section, strings.Join(Sections, ", "))
	}
	switch opt.Format {
	case "table", "":
		return table(w, r, opt)
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(trim(r, opt))
	case "markdown", "md":
		return markdown(w, r, opt)
	default:
		return fmt.Errorf("unknown format %q (want %s)", opt.Format, strings.Join(Formats, ", "))
	}
}

// trim keeps JSON output to what the section asks for.
func trim(r analyze.Result, opt Options) any {
	type out struct {
		Commits   int              `json:"commits"`
		First     time.Time        `json:"first"`
		Last      time.Time        `json:"last"`
		Lines     int              `json:"lines"`
		BusFactor int              `json:"bus_factor"`
		Orphaned  int              `json:"orphaned"`
		Hotspots  []analyze.File   `json:"hotspots,omitempty"`
		Coupling  []analyze.Pair   `json:"coupling,omitempty"`
		Authors   []analyze.Author `json:"authors,omitempty"`
		Orphans   []analyze.File   `json:"orphans,omitempty"`
	}
	o := out{Commits: r.Commits, First: r.First, Last: r.Last, Lines: r.Lines, BusFactor: r.BusFactor, Orphaned: r.Orphaned}
	all := opt.Section == "all"
	if all || opt.Section == "hotspots" {
		o.Hotspots = r.Files[:min(len(r.Files), opt.Top)]
	}
	if all || opt.Section == "coupling" {
		o.Coupling = r.Pairs[:min(len(r.Pairs), opt.Top)]
	}
	if all || opt.Section == "authors" {
		o.Authors = r.Authors
	}
	if all || opt.Section == "owners" {
		o.Orphans = orphans(r, opt.Top)
	}
	return o
}

func orphans(r analyze.Result, n int) []analyze.File {
	var out []analyze.File
	for _, f := range r.Files {
		if f.Orphaned {
			out = append(out, f)
		}
	}
	return out[:min(len(out), n)]
}

func table(w io.Writer, r analyze.Result, opt Options) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "gitpulse: %d commits by %d authors, %s to %s\n", r.Commits, len(r.Authors), day(r.First), day(r.Last))
	fmt.Fprintf(tw, "%d files, ~%d lines, bus factor %d, %d files owned by people who have gone quiet\n\n", len(r.Files), r.Lines, r.BusFactor, r.Orphaned)
	all := opt.Section == "all"
	if all || opt.Section == "hotspots" {
		fmt.Fprintln(tw, "HOTSPOT\tFILE\tCOMMITS\tLINES\tOWNER\tKNOWERS")
		for _, f := range r.Files[:min(len(r.Files), opt.Top)] {
			fmt.Fprintf(tw, "%.2f\t%s\t%d\t%d\t%s %.0f%%\t%d\n", f.Hotspot, f.Path, f.Commits, f.Lines, f.Owner, f.OwnerShare*100, f.BusFactor)
		}
		fmt.Fprintln(tw)
	}
	if all || opt.Section == "coupling" {
		fmt.Fprintln(tw, "SHARED\tDEGREE\tCHANGES WITH")
		for _, p := range r.Pairs[:min(len(r.Pairs), opt.Top)] {
			fmt.Fprintf(tw, "%d\t%.0f%%\t%s <-> %s\n", p.Shared, p.Degree*100, p.A, p.B)
		}
		fmt.Fprintln(tw)
	}
	if all || opt.Section == "owners" {
		fmt.Fprintln(tw, "ORPHANED FILE\tOWNER\tLAST TOUCHED")
		for _, f := range orphans(r, opt.Top) {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", f.Path, f.Owner, day(f.Last))
		}
		fmt.Fprintln(tw)
	}
	if all || opt.Section == "authors" {
		fmt.Fprintln(tw, "AUTHOR\tCOMMITS\tADDED\tDELETED\tOWNS\tACTIVE DAYS\tLAST")
		for _, a := range r.Authors {
			fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t%d\t%s\n", a.Name, a.Commits, a.Added, a.Deleted, a.Owned, a.ActiveDays, day(a.Last))
		}
	}
	return tw.Flush()
}

func markdown(w io.Writer, r analyze.Result, opt Options) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# gitpulse report\n\n%d commits by %d authors between %s and %s. Bus factor **%d**; %d files are owned by people who have gone quiet.\n\n",
		r.Commits, len(r.Authors), day(r.First), day(r.Last), r.BusFactor, r.Orphaned)
	all := opt.Section == "all"
	if all || opt.Section == "hotspots" {
		b.WriteString("## Hotspots\n\n| Score | File | Commits | Lines | Owner | Knowers |\n|---:|---|---:|---:|---|---:|\n")
		for _, f := range r.Files[:min(len(r.Files), opt.Top)] {
			fmt.Fprintf(&b, "| %.2f | `%s` | %d | %d | %s (%.0f%%) | %d |\n", f.Hotspot, f.Path, f.Commits, f.Lines, f.Owner, f.OwnerShare*100, f.BusFactor)
		}
		b.WriteString("\n")
	}
	if all || opt.Section == "coupling" {
		b.WriteString("## Change coupling\n\n| Shared commits | Degree | Files |\n|---:|---:|---|\n")
		for _, p := range r.Pairs[:min(len(r.Pairs), opt.Top)] {
			fmt.Fprintf(&b, "| %d | %.0f%% | `%s` and `%s` |\n", p.Shared, p.Degree*100, p.A, p.B)
		}
		b.WriteString("\n")
	}
	if all || opt.Section == "owners" {
		b.WriteString("## Orphaned files\n\n| File | Owner | Last touched |\n|---|---|---|\n")
		for _, f := range orphans(r, opt.Top) {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", f.Path, f.Owner, day(f.Last))
		}
		b.WriteString("\n")
	}
	if all || opt.Section == "authors" {
		b.WriteString("## Authors\n\n| Author | Commits | Owns | Last |\n|---|---:|---:|---|\n")
		for _, a := range r.Authors {
			fmt.Fprintf(&b, "| %s | %d | %d | %s |\n", a.Name, a.Commits, a.Owned, day(a.Last))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func day(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02")
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
