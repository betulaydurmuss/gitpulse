package analyze

import (
	"testing"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/gitlog"
)

var t0 = time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC) // a Monday

func commit(day int, author string, changes ...gitlog.Change) gitlog.Commit {
	return gitlog.Commit{Hash: author + string(rune('a'+day%26)), Author: author, Email: author + "@example.com",
		When: t0.AddDate(0, 0, day), Subject: "work", Changes: changes}
}

func ch(p string, added, deleted int) gitlog.Change {
	return gitlog.Change{Path: p, Added: added, Deleted: deleted}
}

func history() []gitlog.Commit {
	var cs []gitlog.Commit
	cs = append(cs, commit(0, "ana", ch("api/handler.go", 200, 0), ch("api/routes.go", 40, 0), ch("README.md", 10, 0)))
	for d := 1; d <= 10; d++ {
		cs = append(cs, commit(d, "ana", ch("api/handler.go", 30, 10), ch("api/routes.go", 3, 1)))
	}
	cs = append(cs, commit(11, "bo", ch("store/db.go", 120, 0)))
	cs = append(cs, commit(12, "bo", ch("store/db.go", 5, 5), ch("api/handler.go", 2, 2)))
	cs = append(cs, commit(13, "cy", ch("tmp/scratch.txt", 5, 0)))
	cs = append(cs, commit(14, "cy", ch("tmp/scratch.txt", 0, 5)))
	cs = append(cs, commit(15, "bo", gitlog.Change{Path: "storage/db.go", OldPath: "store/db.go", Added: 1, Deleted: 1}))
	cs = append(cs, commit(16, "ana", ch("go.sum", 900, 0), gitlog.Change{Path: "logo.png", Binary: true}))
	cs = append(cs, commit(400, "dee", ch("docs/guide.md", 50, 0)))
	return cs
}

func byPath(r Result) map[string]File {
	m := map[string]File{}
	for _, f := range r.Files {
		m[f.Path] = f
	}
	return m
}

func TestFilesAndHotspots(t *testing.T) {
	r := Analyze(history(), Defaults())
	files := byPath(r)
	if _, ok := files["tmp/scratch.txt"]; ok {
		t.Fatal("a fully deleted file must not count")
	}
	if _, ok := files["go.sum"]; ok {
		t.Fatal("excluded lock file counted")
	}
	h := files["api/handler.go"]
	if h.Commits != 12 || h.Lines != 200+10*20 || h.Owner != "ana" || h.BusFactor != 1 || h.Dir != "api" || h.Ext != "go" {
		t.Fatalf("handler %+v", h)
	}
	if r.Files[0].Path != "api/handler.go" || r.Files[0].Hotspot != 1 {
		t.Fatalf("top hotspot %+v", r.Files[0])
	}
	db := files["storage/db.go"]
	if db.Commits != 3 || db.Lines != 120 || len(db.Renamed) != 1 || db.Renamed[0] != "store/db.go" {
		t.Fatalf("rename not followed: %+v", db)
	}
	if _, ok := files["store/db.go"]; ok {
		t.Fatal("old name still present")
	}
}

func TestCoupling(t *testing.T) {
	r := Analyze(history(), Defaults())
	if len(r.Pairs) == 0 || r.Pairs[0].A != "api/handler.go" || r.Pairs[0].B != "api/routes.go" || r.Pairs[0].Shared != 11 {
		t.Fatalf("pairs %+v", r.Pairs)
	}
	opt := Defaults()
	opt.CouplingMaxFiles = 1
	if r := Analyze(history(), opt); len(r.Pairs) != 0 {
		t.Fatal("bulk commits must be ignored")
	}
}

func TestAuthorsAndKnowledge(t *testing.T) {
	r := Analyze(history(), Defaults())
	if r.Authors[0].Name != "ana" || r.Authors[0].Commits != 12 || r.Authors[0].ActiveDays != 12 {
		t.Fatalf("authors %+v", r.Authors[0])
	}
	var ana, dee Author
	for _, a := range r.Authors {
		switch a.Name {
		case "ana":
			ana = a
		case "dee":
			dee = a
		}
	}
	if ana.Active || !dee.Active {
		t.Fatalf("activity: ana %v dee %v", ana.Active, dee.Active)
	}
	files := byPath(r)
	if !files["api/handler.go"].Orphaned || files["docs/guide.md"].Orphaned {
		t.Fatal("orphaned flags wrong")
	}
	if r.BusFactor != 1 || r.Orphaned != 4 {
		t.Fatalf("bus factor %d orphaned %d", r.BusFactor, r.Orphaned)
	}
}

func TestTimelineAndSnapshots(t *testing.T) {
	r := Analyze(history(), Defaults())
	if !r.Weeks[0].Start.Equal(time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)) || r.Weeks[0].Commits != 7 {
		t.Fatalf("first week %+v", r.Weeks[0])
	}
	total := 0
	for _, w := range r.Weeks {
		total += w.Commits
	}
	if total != len(history()) {
		t.Fatalf("weeks hold %d commits", total)
	}
	if len(r.Calendar) != 371 {
		t.Fatalf("calendar days %d", len(r.Calendar))
	}
	snap := r.SnapLines["api/handler.go"]
	if len(snap) != 24 || snap[len(snap)-1] != 400 || snap[0] == 0 {
		t.Fatalf("snapshots %v", snap)
	}
	if guide := r.SnapLines["docs/guide.md"]; guide[0] != 0 || guide[23] != 50 {
		t.Fatalf("late file snapshots %v", guide)
	}
	if r.Languages[0].Name != "Go" {
		t.Fatalf("languages %+v", r.Languages)
	}
	if len(r.Recent) != len(history()) || r.Recent[0].Author != "dee" {
		t.Fatal("recent commits newest first")
	}
}

func TestEmpty(t *testing.T) {
	r := Analyze(nil, Defaults())
	if r.Commits != 0 || r.Files != nil || r.BusFactor != 0 {
		t.Fatalf("%+v", r)
	}
}
