// Package store holds the current analysis, refreshes it when the
// repository moves and tells subscribers.
package store

import (
	"context"
	"sync"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/analyze"
	"github.com/betulaydurmuss/gitpulse/internal/gitlog"
)

// Update is pushed after the analysis changes.
type Update struct {
	Head    string         `json:"head"`
	Commits int            `json:"commits"`
	Latest  *gitlog.Commit `json:"latest,omitempty"`
	At      time.Time      `json:"at"`
}

// Source produces the history; gitlog.Read in practice, a stub in tests.
type Source func(ctx context.Context) ([]gitlog.Commit, error)

// HeadFunc reports the repository's current HEAD.
type HeadFunc func(ctx context.Context) (string, error)

// Store is safe for concurrent use.
type Store struct {
	mu      sync.RWMutex
	opt     analyze.Options
	commits []gitlog.Commit
	res     analyze.Result
	head    string
	updated time.Time
	subs    map[chan Update]struct{}
}

// New returns an empty store.
func New(opt analyze.Options) *Store {
	return &Store{opt: opt, subs: map[chan Update]struct{}{}}
}

// Set replaces the history and re-analyses it.
func (s *Store) Set(commits []gitlog.Commit, head string) {
	s.mu.Lock()
	s.commits = commits
	s.head = head
	s.reanalyze()
	u := s.update()
	s.mu.Unlock()
	s.broadcast(u)
}

// Append adds one commit, as the demo does, and re-analyses.
func (s *Store) Append(c gitlog.Commit) {
	s.mu.Lock()
	s.commits = append(s.commits, c)
	s.head = c.Hash
	s.reanalyze()
	u := s.update()
	s.mu.Unlock()
	s.broadcast(u)
}

// Refresh re-reads the history when HEAD has moved and reports whether it
// did.
func (s *Store) Refresh(ctx context.Context, head HeadFunc, read Source) (bool, error) {
	h, err := head(ctx)
	if err != nil {
		return false, err
	}
	s.mu.RLock()
	same := h == s.head && s.res.Commits > 0
	s.mu.RUnlock()
	if same {
		return false, nil
	}
	cs, err := read(ctx)
	if err != nil {
		return false, err
	}
	s.Set(cs, h)
	return true, nil
}

// Watch refreshes every interval until ctx ends.
func (s *Store) Watch(ctx context.Context, every time.Duration, head HeadFunc, read Source, onErr func(error)) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := s.Refresh(ctx, head, read); err != nil && onErr != nil && ctx.Err() == nil {
				onErr(err)
			}
		}
	}
}

// Result returns the current analysis.
func (s *Store) Result() analyze.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.res
}

// Commits returns the history, oldest first.
func (s *Store) Commits() []gitlog.Commit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.commits
}

// Head returns the analysed HEAD and when the analysis was made.
func (s *Store) Head() (string, time.Time) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.head, s.updated
}

// Subscribe returns a channel of updates and a function that ends it.
func (s *Store) Subscribe() (<-chan Update, func()) {
	ch := make(chan Update, 16)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.subs, ch)
			s.mu.Unlock()
			close(ch)
		})
	}
}

// reanalyze must run with the write lock held.
func (s *Store) reanalyze() {
	s.res = analyze.Analyze(s.commits, s.opt)
	s.updated = time.Now().UTC()
}

func (s *Store) update() Update {
	u := Update{Head: s.head, Commits: len(s.commits), At: s.updated}
	if n := len(s.commits); n > 0 {
		c := s.commits[n-1]
		c.Changes = append([]gitlog.Change(nil), c.Changes...)
		u.Latest = &c
	}
	return u
}

func (s *Store) broadcast(u Update) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.subs {
		select {
		case ch <- u:
		default: // a slow client misses an update; the next one carries the latest state
		}
	}
}
