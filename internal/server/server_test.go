package server

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/analyze"
	"github.com/betulaydurmuss/gitpulse/internal/demo"
	"github.com/betulaydurmuss/gitpulse/internal/store"
)

var end = time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)

func setup(t *testing.T, token string) (*httptest.Server, *store.Store, *demo.Generator) {
	t.Helper()
	st := store.New(analyze.Defaults())
	g := demo.New(5)
	cs := g.History(end, 365*24*time.Hour)
	st.Set(cs, cs[len(cs)-1].Hash)
	ts := httptest.NewServer(New(Options{Store: st, Token: token, Heartbeat: 20 * time.Millisecond, Meta: Meta{Version: "test", Name: "harbor"}}))
	t.Cleanup(ts.Close)
	return ts, st, g
}

func get(t *testing.T, u string, v any) *http.Response {
	t.Helper()
	res, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if v != nil && res.StatusCode == http.StatusOK {
		if err := json.NewDecoder(res.Body).Decode(v); err != nil {
			t.Fatal(err)
		}
	}
	return res
}

func TestAPI(t *testing.T) {
	ts, _, _ := setup(t, "")
	var sum Summary
	res := get(t, ts.URL+"/api/summary", &sum)
	if res.StatusCode != 200 || sum.Commits == 0 || len(sum.Hotspots) != 10 || sum.Authors == 0 || sum.Head == "" {
		t.Fatalf("summary %+v", sum)
	}
	if !strings.Contains(res.Header.Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatal("csp")
	}
	var city struct {
		Times     []time.Time `json:"times"`
		Buildings []Building  `json:"buildings"`
	}
	get(t, ts.URL+"/api/city", &city)
	if len(city.Times) != 24 || len(city.Buildings) == 0 || len(city.Buildings[0].Snap) != 24 || city.Buildings[0].Lines < city.Buildings[len(city.Buildings)-1].Lines {
		t.Fatalf("city %d buildings", len(city.Buildings))
	}
	var files []analyze.File
	get(t, ts.URL+"/api/files?sort=churn&limit=3", &files)
	if len(files) != 3 || files[0].Churn < files[1].Churn {
		t.Fatalf("files %+v", files)
	}
	var f struct {
		Path    string  `json:"path"`
		Touches []Touch `json:"touches"`
		Coupled []any   `json:"coupled"`
	}
	get(t, ts.URL+"/api/file?path="+url.QueryEscape("internal/api/handlers.go"), &f)
	if f.Path != "internal/api/handlers.go" || len(f.Touches) == 0 || len(f.Coupled) == 0 {
		t.Fatalf("file %+v", f)
	}
	var a struct {
		Name   string `json:"name"`
		Owns   []any  `json:"owns"`
		Weekly []int  `json:"weekly"`
	}
	get(t, ts.URL+"/api/author?name="+url.QueryEscape("Mara Okafor"), &a)
	if a.Name != "Mara Okafor" || len(a.Owns) == 0 || len(a.Weekly) == 0 {
		t.Fatalf("author %+v", a)
	}
	for path, code := range map[string]int{"/api/file?path=nope": 404, "/api/author?name=nobody": 404} {
		if res := get(t, ts.URL+path, nil); res.StatusCode != code {
			t.Errorf("%s: %d", path, res.StatusCode)
		}
	}
	for _, p := range []string{"/api/coupling", "/api/authors", "/api/timeline", "/", "/app.js", "/viz.js", "/styles.css", "/favicon.svg"} {
		if res := get(t, ts.URL+p, nil); res.StatusCode != 200 {
			t.Errorf("%s: %d", p, res.StatusCode)
		}
	}
}

func TestTokenGuard(t *testing.T) {
	ts, _, _ := setup(t, "s3cret")
	if res := get(t, ts.URL+"/api/summary", nil); res.StatusCode != 401 {
		t.Fatal("no token")
	}
	if res := get(t, ts.URL+"/api/summary?token=s3cret", nil); res.StatusCode != 200 {
		t.Fatal("query token")
	}
	if res := get(t, ts.URL+"/healthz", nil); res.StatusCode != 200 {
		t.Fatal("healthz")
	}
}

func TestStream(t *testing.T) {
	ts, st, g := setup(t, "")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/stream", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	sc := bufio.NewScanner(res.Body)
	want := []string{"event: hello", "event: commit"}
	for sc.Scan() && len(want) > 0 {
		if sc.Text() == want[0] {
			if want[0] == "event: hello" {
				st.Append(g.Next(end.Add(time.Minute)))
			}
			want = want[1:]
		}
	}
	if len(want) > 0 {
		t.Fatalf("missing %v", want)
	}
}
