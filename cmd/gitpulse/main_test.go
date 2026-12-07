package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUsageAndVersion(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 2 || !strings.Contains(errb.String(), "analyze") {
		t.Fatalf("usage %d %q", code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"nope"}, &out, &errb); code != 2 {
		t.Fatal("unknown command")
	}
	if code := run([]string{"version"}, &out, &errb); code != 0 || !strings.HasPrefix(out.String(), "gitpulse ") {
		t.Fatalf("version %q", out.String())
	}
}

func TestAnalyzeRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	gitc := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Ana Lima", "GIT_AUTHOR_EMAIL=ana@example.com",
			"GIT_COMMITTER_NAME=Ana Lima", "GIT_COMMITTER_EMAIL=ana@example.com")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
	}
	gitc("init", "-q")
	for i := range 3 {
		body := strings.Repeat("line\n", i+2)
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		gitc("add", ".")
		gitc("commit", "-q", "-m", "step")
	}
	var out, errb bytes.Buffer
	if code := run([]string{"analyze", "-format", "markdown", dir}, &out, &errb); code != 0 {
		t.Fatalf("analyze %d %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "`main.go`") || !strings.Contains(out.String(), "3 commits") {
		t.Fatalf("report:\n%s", out.String())
	}
	errb.Reset()
	if code := run([]string{"analyze", t.TempDir()}, &out, &errb); code != 1 {
		t.Fatalf("non-repository must fail, got %d", code)
	}
}

func TestParseSince(t *testing.T) {
	now := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	cases := map[string]time.Time{
		"2026-01-31": time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC),
		"10d":        now.AddDate(0, 0, -10),
		"2w":         now.AddDate(0, 0, -14),
		"6m":         now.AddDate(0, -6, 0),
		"1y":         now.AddDate(-1, 0, 0),
	}
	for in, want := range cases {
		if got, err := parseSince(in, now); err != nil || !got.Equal(want) {
			t.Errorf("%s: %v %v", in, got, err)
		}
	}
	for _, bad := range []string{"soon", "0d", "5x", "d"} {
		if _, err := parseSince(bad, now); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestPanelChecks(t *testing.T) {
	for addr, ok := range map[string]bool{"127.0.0.1:1": true, "localhost:1": true, "[::1]:1": true, "0.0.0.0:1": false, "192.0.2.4:1": false, "bad": false} {
		if err := checkPanel(addr, false); (err == nil) != ok {
			t.Errorf("%s: %v", addr, err)
		}
	}
	if checkPanel("0.0.0.0:1", true) != nil {
		t.Error("listen-any ignored")
	}
	var out, errb bytes.Buffer
	if code := run([]string{"serve", "-addr", "0.0.0.0:0", "-listen-any", "-demo"}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "-token") {
		t.Fatalf("listen-any without token: %d %s", code, errb.String())
	}
	if got := panelURL("127.0.0.1:8745", "a b"); got != "http://127.0.0.1:8745/?token=a+b" {
		t.Fatal(got)
	}
	if got := strings.Join(splitList(" a, ,b "), "|"); got != "a|b" {
		t.Fatal(got)
	}
}
