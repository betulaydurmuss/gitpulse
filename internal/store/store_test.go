package store

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/analyze"
	"github.com/betulaydurmuss/gitpulse/internal/gitlog"
)

var t0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func commit(i int) gitlog.Commit {
	return gitlog.Commit{Hash: string(rune('a' + i)), Author: "Ana Lima", When: t0.Add(time.Duration(i) * time.Hour),
		Changes: []gitlog.Change{{Path: "main.go", Added: 10, Deleted: 1}}}
}

func TestSetAppendAndSubscribe(t *testing.T) {
	s := New(analyze.Defaults())
	ch, cancel := s.Subscribe()
	defer cancel()
	s.Set([]gitlog.Commit{commit(0), commit(1)}, "b")
	if u := <-ch; u.Commits != 2 || u.Head != "b" || u.Latest.Hash != "b" {
		t.Fatalf("set update %+v", u)
	}
	s.Append(commit(2))
	if u := <-ch; u.Commits != 3 || u.Head != "c" {
		t.Fatalf("append update %+v", u)
	}
	if r := s.Result(); r.Commits != 3 || r.Files[0].Lines != 27 {
		t.Fatalf("result %+v", r.Files)
	}
	if head, at := s.Head(); head != "c" || at.IsZero() || len(s.Commits()) != 3 {
		t.Fatal("head")
	}
}

func TestRefreshOnlyWhenHeadMoves(t *testing.T) {
	s := New(analyze.Defaults())
	head := "x"
	var reads atomic.Int32
	headFn := func(context.Context) (string, error) { return head, nil }
	read := func(context.Context) ([]gitlog.Commit, error) {
		reads.Add(1)
		return []gitlog.Commit{commit(0)}, nil
	}
	if changed, err := s.Refresh(context.Background(), headFn, read); !changed || err != nil {
		t.Fatalf("first refresh %v %v", changed, err)
	}
	if changed, _ := s.Refresh(context.Background(), headFn, read); changed || reads.Load() != 1 {
		t.Fatal("unchanged HEAD must not re-read")
	}
	head = "y"
	if changed, _ := s.Refresh(context.Background(), headFn, read); !changed || reads.Load() != 2 {
		t.Fatal("moved HEAD must re-read")
	}
	boom := func(context.Context) (string, error) { return "", errors.New("no repo") }
	if _, err := s.Refresh(context.Background(), boom, read); err == nil {
		t.Fatal("head error must surface")
	}
}

func TestWatch(t *testing.T) {
	s := New(analyze.Defaults())
	var n atomic.Int32
	headFn := func(context.Context) (string, error) { return fmt.Sprint(n.Add(1)), nil }
	read := func(context.Context) ([]gitlog.Commit, error) { return []gitlog.Commit{commit(0)}, nil }
	ch, cancel := s.Subscribe()
	defer cancel()
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go s.Watch(ctx, 5*time.Millisecond, headFn, read, nil)
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("watch never refreshed")
	}
}
