// Package server hosts the panel: a JSON API, a server-sent event stream
// and the embedded single-page UI.
package server

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/analyze"
	"github.com/betulaydurmuss/gitpulse/internal/gitlog"
	"github.com/betulaydurmuss/gitpulse/internal/store"
)

// Meta describes the running instance to the panel.
type Meta struct {
	Version  string        `json:"version"`
	Started  time.Time     `json:"started"`
	Mode     string        `json:"mode"`
	Repo     string        `json:"repo"`
	Name     string        `json:"name"`
	Interval time.Duration `json:"interval"`
}

// Options configure New.
type Options struct {
	Store *store.Store
	Log   *slog.Logger
	// Token, when set, must accompany every API request as a bearer token
	// or a token query parameter.
	Token     string
	Meta      Meta
	Heartbeat time.Duration
}

// Server is an http.Handler.
type Server struct {
	opt Options
	mux *http.ServeMux
}

// CityLimit bounds how many buildings the city draws.
const CityLimit = 1500

// New wires the routes.
func New(opt Options) *Server {
	if opt.Heartbeat <= 0 {
		opt.Heartbeat = 15 * time.Second
	}
	s := &Server{opt: opt, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	s.mux.Handle("GET /api/meta", s.guard(func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, s.opt.Meta) }))
	s.mux.Handle("GET /api/summary", s.guard(s.summary))
	s.mux.Handle("GET /api/city", s.guard(s.city))
	s.mux.Handle("GET /api/files", s.guard(s.files))
	s.mux.Handle("GET /api/file", s.guard(s.file))
	s.mux.Handle("GET /api/coupling", s.guard(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, nonNil(s.opt.Store.Result().Pairs))
	}))
	s.mux.Handle("GET /api/authors", s.guard(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, nonNil(s.opt.Store.Result().Authors))
	}))
	s.mux.Handle("GET /api/author", s.guard(s.author))
	s.mux.Handle("GET /api/timeline", s.guard(s.timeline))
	s.mux.Handle("GET /api/stream", s.guard(s.stream))
	s.mux.Handle("GET /", uiHandler())
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	start := time.Now()
	s.mux.ServeHTTP(w, r)
	if s.opt.Log != nil && r.URL.Path != "/api/stream" {
		s.opt.Log.Debug("http", "method", r.Method, "path", r.URL.Path, "took", time.Since(start))
	}
}

func (s *Server) guard(h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.opt.Token != "" {
			got := r.URL.Query().Get("token")
			if v, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
				got = v
			}
			if subtle.ConstantTimeCompare([]byte(got), []byte(s.opt.Token)) != 1 {
				w.Header().Set("WWW-Authenticate", `Bearer realm="gitpulse"`)
				writeError(w, http.StatusUnauthorized, "missing or wrong token")
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	})
}

// Summary is the overview sheet's data.
type Summary struct {
	Head      string           `json:"head"`
	Updated   time.Time        `json:"updated"`
	Commits   int              `json:"commits"`
	Authors   int              `json:"authors"`
	Active    int              `json:"active_authors"`
	Files     int              `json:"files"`
	Lines     int              `json:"lines"`
	Churn     int              `json:"churn"`
	BusFactor int              `json:"bus_factor"`
	Orphaned  int              `json:"orphaned"`
	First     time.Time        `json:"first"`
	Last      time.Time        `json:"last"`
	Languages []analyze.Count  `json:"languages"`
	Hotspots  []analyze.File   `json:"hotspots"`
	Pairs     []analyze.Pair   `json:"pairs"`
	Recent    []gitlog.Commit  `json:"recent"`
	Weeks     []analyze.Week   `json:"weeks"`
	People    []analyze.Author `json:"people"`
}

func (s *Server) summary(w http.ResponseWriter, _ *http.Request) {
	r := s.opt.Store.Result()
	head, at := s.opt.Store.Head()
	sum := Summary{Head: head, Updated: at, Commits: r.Commits, Authors: len(r.Authors), Files: len(r.Files), Lines: r.Lines,
		Churn: r.Churn, BusFactor: r.BusFactor, Orphaned: r.Orphaned, First: r.First, Last: r.Last,
		Languages: nonNil(r.Languages), Hotspots: nonNil(r.Files[:min(len(r.Files), 10)]), Pairs: nonNil(r.Pairs[:min(len(r.Pairs), 10)]),
		Recent: nonNil(r.Recent[:min(len(r.Recent), 12)]), Weeks: nonNil(r.Weeks), People: nonNil(r.Authors)}
	for _, a := range r.Authors {
		if a.Active {
			sum.Active++
		}
	}
	writeJSON(w, http.StatusOK, sum)
}

// Building is one file in the city.
type Building struct {
	Path     string    `json:"path"`
	Lines    int       `json:"lines"`
	Commits  int       `json:"commits"`
	Churn    int       `json:"churn"`
	Hotspot  float64   `json:"hotspot"`
	Owner    string    `json:"owner"`
	Last     time.Time `json:"last"`
	Orphaned bool      `json:"orphaned,omitempty"`
	Snap     []int     `json:"snap"`
}

func (s *Server) city(w http.ResponseWriter, _ *http.Request) {
	r := s.opt.Store.Result()
	files := append([]analyze.File(nil), r.Files...)
	sort.Slice(files, func(i, j int) bool { return files[i].Lines > files[j].Lines })
	files = files[:min(len(files), CityLimit)]
	out := make([]Building, 0, len(files))
	for _, f := range files {
		out = append(out, Building{Path: f.Path, Lines: f.Lines, Commits: f.Commits, Churn: f.Churn, Hotspot: f.Hotspot,
			Owner: f.Owner, Last: f.Last, Orphaned: f.Orphaned, Snap: r.SnapLines[f.Path]})
	}
	writeJSON(w, http.StatusOK, struct {
		Times     []time.Time `json:"times"`
		Buildings []Building  `json:"buildings"`
		Total     int         `json:"total"`
	}{nonNil(r.SnapTimes), out, len(r.Files)})
}

func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	files := append([]analyze.File(nil), s.opt.Store.Result().Files...)
	needle := strings.ToLower(q.Get("q"))
	if needle != "" {
		kept := files[:0]
		for _, f := range files {
			if strings.Contains(strings.ToLower(f.Path+" "+f.Owner), needle) {
				kept = append(kept, f)
			}
		}
		files = kept
	}
	key := q.Get("sort")
	less := map[string]func(a, b analyze.File) bool{
		"hotspot": func(a, b analyze.File) bool { return a.Hotspot > b.Hotspot },
		"churn":   func(a, b analyze.File) bool { return a.Churn > b.Churn },
		"lines":   func(a, b analyze.File) bool { return a.Lines > b.Lines },
		"commits": func(a, b analyze.File) bool { return a.Commits > b.Commits },
		"age":     func(a, b analyze.File) bool { return a.Last.Before(b.Last) },
		"path":    func(a, b analyze.File) bool { return a.Path < b.Path },
	}[key]
	if less != nil {
		sort.SliceStable(files, func(i, j int) bool { return less(files[i], files[j]) })
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 5000 {
		limit = 500
	}
	writeJSON(w, http.StatusOK, nonNil(files[:min(len(files), limit)]))
}

// Touch is one commit's change to a file.
type Touch struct {
	Hash    string    `json:"hash"`
	Author  string    `json:"author"`
	When    time.Time `json:"when"`
	Subject string    `json:"subject"`
	Added   int       `json:"added"`
	Deleted int       `json:"deleted"`
}

func (s *Server) file(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	res := s.opt.Store.Result()
	var f *analyze.File
	for i := range res.Files {
		if res.Files[i].Path == p {
			f = &res.Files[i]
			break
		}
	}
	if f == nil {
		writeError(w, http.StatusNotFound, "no such file in the history")
		return
	}
	names := append([]string{f.Path}, f.Renamed...)
	commits := s.opt.Store.Commits()
	touches := []Touch{}
	for i := len(commits) - 1; i >= 0 && len(touches) < 300; i-- {
		c := commits[i]
		for _, ch := range c.Changes {
			if contains(names, ch.Path) {
				touches = append(touches, Touch{c.Hash, c.Author, c.When, c.Subject, ch.Added, ch.Deleted})
				break
			}
		}
	}
	coupled := []analyze.Pair{}
	for _, pr := range res.Pairs {
		if pr.A == p || pr.B == p {
			coupled = append(coupled, pr)
		}
	}
	writeJSON(w, http.StatusOK, struct {
		analyze.File
		Touches []Touch        `json:"touches"`
		Coupled []analyze.Pair `json:"coupled"`
		Snap    []int          `json:"snap"`
		Times   []time.Time    `json:"times"`
	}{*f, touches, coupled, res.SnapLines[p], res.SnapTimes})
}

func (s *Server) author(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	res := s.opt.Store.Result()
	var a *analyze.Author
	for i := range res.Authors {
		if res.Authors[i].Name == name {
			a = &res.Authors[i]
		}
	}
	if a == nil {
		writeError(w, http.StatusNotFound, "no such author")
		return
	}
	owned, touched := []analyze.File{}, []analyze.File{}
	for _, f := range res.Files {
		if f.Owner == name {
			owned = append(owned, f)
		}
		for _, sh := range f.Authors {
			if sh.Name == name && f.Owner != name && sh.Share >= 0.1 {
				touched = append(touched, f)
			}
		}
	}
	weeks := make([]int, len(res.Weeks))
	for i, wk := range res.Weeks {
		weeks[i] = wk.ByAuthor[name]
	}
	writeJSON(w, http.StatusOK, struct {
		analyze.Author
		Owns   []analyze.File `json:"owns"`
		Knows  []analyze.File `json:"knows"`
		Weekly []int          `json:"weekly"`
	}{*a, owned[:min(len(owned), 60)], touched[:min(len(touched), 40)], weeks})
}

func (s *Server) timeline(w http.ResponseWriter, _ *http.Request) {
	r := s.opt.Store.Result()
	writeJSON(w, http.StatusOK, struct {
		Weeks    []analyze.Week `json:"weeks"`
		Calendar []analyze.Day  `json:"calendar"`
	}{nonNil(r.Weeks), nonNil(r.Calendar)})
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	updates, cancel := s.opt.Store.Subscribe()
	defer cancel()
	head, _ := s.opt.Store.Head()
	if err := sse(w, "hello", map[string]string{"head": head}); err != nil {
		return
	}
	fl.Flush()
	beat := time.NewTicker(s.opt.Heartbeat)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-beat.C:
			if _, err := fmt.Fprint(w, ": beat\n\n"); err != nil {
				return
			}
		case u, ok := <-updates:
			if !ok {
				return
			}
			if err := sse(w, "commit", u); err != nil {
				return
			}
		}
		fl.Flush()
	}
}

func sse(w http.ResponseWriter, event string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	return err
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func nonNil[T any](xs []T) []T {
	if xs == nil {
		return []T{}
	}
	return xs
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
