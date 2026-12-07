package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/analyze"
	"github.com/betulaydurmuss/gitpulse/internal/demo"
)

func result() analyze.Result {
	cs := demo.New(1).History(time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC), 365*24*time.Hour)
	return analyze.Analyze(cs, analyze.Defaults())
}

func TestFormats(t *testing.T) {
	r := result()
	for _, f := range Formats {
		var buf bytes.Buffer
		if err := Render(&buf, r, Options{Format: f}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), "internal/api/handlers.go") {
			t.Errorf("%s lacks the top hotspot", f)
		}
	}
}

func TestSections(t *testing.T) {
	r := result()
	var buf bytes.Buffer
	if err := Render(&buf, r, Options{Format: "table", Section: "coupling", Top: 3}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "HOTSPOT") || !strings.Contains(buf.String(), "<->") {
		t.Fatalf("coupling section:\n%s", buf.String())
	}
	buf.Reset()
	if err := Render(&buf, r, Options{Format: "json", Section: "hotspots", Top: 2}); err != nil {
		t.Fatal(err)
	}
	var back struct {
		Hotspots []analyze.File `json:"hotspots"`
		Authors  []any          `json:"authors"`
	}
	if json.Unmarshal(buf.Bytes(), &back) != nil || len(back.Hotspots) != 2 || back.Authors != nil {
		t.Fatalf("json section: %s", buf.String())
	}
	if Render(&buf, r, Options{Section: "nope"}) == nil || Render(&buf, r, Options{Format: "xml"}) == nil {
		t.Fatal("bad options accepted")
	}
}
