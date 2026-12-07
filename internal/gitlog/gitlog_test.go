package gitlog

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sample = "\x1eaaa111\x1fMara Okafor\x1fMara@Example.com\x1f2026-11-02T10:15:00+03:00\x1fAdd handler\n" +
	"\n" +
	"12\t3\tinternal/api/handler.go\n" +
	"-\t-\tweb/logo.png\n" +
	"\x1ebbb222\x1fTomas Reyes\x1ftomas@example.com\x1f2026-11-01T09:00:00Z\x1fMove store\n" +
	"\n" +
	"0\t0\tinternal/{db => store}/store.go\n" +
	"4\t1\told.txt => docs/new.txt\n" +
	"2\t2\tsrc/{ => pkg}/util.go\n"

func TestParse(t *testing.T) {
	cs, err := Parse(strings.NewReader(sample))
	if err != nil || len(cs) != 2 {
		t.Fatalf("%v %v", cs, err)
	}
	a := cs[0]
	if a.Hash != "aaa111" || a.Author != "Mara Okafor" || a.Email != "mara@example.com" || a.Subject != "Add handler" {
		t.Fatalf("header %+v", a)
	}
	if len(a.Changes) != 2 || a.Changes[0].Added != 12 || !a.Changes[1].Binary || a.Churn() != 15 {
		t.Fatalf("changes %+v", a.Changes)
	}
	b := cs[1].Changes
	if b[0].Path != "internal/store/store.go" || b[0].OldPath != "internal/db/store.go" {
		t.Fatalf("brace rename %+v", b[0])
	}
	if b[1].Path != "docs/new.txt" || b[1].OldPath != "old.txt" {
		t.Fatalf("plain rename %+v", b[1])
	}
	if b[2].Path != "src/pkg/util.go" || b[2].OldPath != "src/util.go" {
		t.Fatalf("empty-side rename %+v", b[2])
	}
	if !cs[0].When.Equal(time.Date(2026, 11, 2, 7, 15, 0, 0, time.UTC)) {
		t.Fatalf("time %v", cs[0].When)
	}
}

func TestParseRejectsBadHeader(t *testing.T) {
	if _, err := Parse(strings.NewReader("\x1eonly\x1ftwo\n")); err == nil {
		t.Fatal("short header accepted")
	}
	if _, err := Parse(strings.NewReader("\x1ea\x1fb\x1fc\x1fnot-a-date\x1fs\n")); err == nil {
		t.Fatal("bad date accepted")
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Ana Lima", "GIT_AUTHOR_EMAIL=ana@example.com",
		"GIT_COMMITTER_NAME=Ana Lima", "GIT_COMMITTER_EMAIL=ana@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestReadRealRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	write := func(name, body string) {
		p := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o750)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "one\ntwo\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "first")
	write("a.txt", "one\nthree\nfour\n")
	write("dir/b.txt", "b\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "second")

	cs, err := Read(context.Background(), dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 2 || cs[0].Subject != "first" || cs[1].Subject != "second" {
		t.Fatalf("order %+v", cs)
	}
	if cs[1].Author != "Ana Lima" || len(cs[1].Changes) != 2 {
		t.Fatalf("second %+v", cs[1])
	}
	head, err := Head(context.Background(), dir)
	if err != nil || len(head) != 40 || head != cs[1].Hash {
		t.Fatalf("head %q %v", head, err)
	}
	if cs, err := Read(context.Background(), dir, Options{MaxCount: 1}); err != nil || len(cs) != 1 {
		t.Fatalf("max count %d %v", len(cs), err)
	}
	if _, err := Read(context.Background(), t.TempDir(), Options{}); err == nil {
		t.Fatal("a directory that is not a repository must fail")
	}
}
