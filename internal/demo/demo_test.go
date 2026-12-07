package demo

import (
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/analyze"
)

var end = time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)

func TestHistoryShapesTheStory(t *testing.T) {
	cs := New(7).History(end, 2*365*24*time.Hour)
	if len(cs) < 800 {
		t.Fatalf("only %d commits", len(cs))
	}
	for i := 1; i < len(cs); i++ {
		if cs[i].When.Before(cs[i-1].When) {
			t.Fatal("history must be chronological")
		}
		if cs[i].When.After(end) {
			t.Fatal("commit after end")
		}
	}
	for _, c := range cs {
		if !strings.HasSuffix(c.Email, "@example.com") {
			t.Fatalf("real-looking address %s", c.Email)
		}
	}
	r := analyze.Analyze(cs, analyze.Defaults())
	top := map[string]bool{}
	for _, f := range r.Files[:5] {
		top[f.Path] = true
	}
	if !top["internal/api/handlers.go"] {
		t.Errorf("handlers.go should be a top hotspot, top five: %v", top)
	}
	paths := map[string]analyze.File{}
	for _, f := range r.Files {
		paths[f.Path] = f
	}
	if _, ok := paths["internal/legacy/xmlexport.go"]; ok {
		t.Error("removed legacy file still present")
	}
	if g, ok := paths["internal/billing/gateway.go"]; !ok || len(g.Renamed) == 0 {
		t.Error("rename not visible")
	}
	if !paths["internal/auth/oauth.go"].Orphaned {
		t.Error("auth was owned by someone who left; it should be orphaned")
	}
	coupled := false
	for _, p := range r.Pairs {
		coupled = coupled || (p.A == "internal/store/migrations.go" && p.B == "internal/store/postgres.go")
	}
	if !coupled {
		t.Error("postgres and migrations should be coupled")
	}
	if len(r.Authors) != 6 {
		t.Errorf("authors %d", len(r.Authors))
	}
}

func TestDeterministicAndLive(t *testing.T) {
	a := New(3).History(end, 365*24*time.Hour)
	b := New(3).History(end, 365*24*time.Hour)
	if len(a) != len(b) || a[len(a)-1].Hash != b[len(b)-1].Hash {
		t.Fatal("same seed must give the same history")
	}
	g := New(3)
	g.History(end, 365*24*time.Hour)
	c := g.Next(end.Add(time.Minute))
	if len(c.Changes) == 0 || !c.When.Equal(end.Add(time.Minute)) || c.Hash == "" {
		t.Fatalf("live commit %+v", c)
	}
	for _, ch := range c.Changes {
		if ch.Added == 0 && ch.Deleted == 0 {
			t.Fatalf("empty change %+v", ch)
		}
	}
}
