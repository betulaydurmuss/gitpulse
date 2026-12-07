// Package demo invents the history of a fictional web service so the
// panel can be shown without a real repository. The people are made up
// and their addresses use example.com.
package demo

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/gitlog"
)

type person struct {
	name, email string
	from, to    float64 // active span as fractions of the history
	areas       map[string]float64
	hourFrom    int
	hourTo      int
}

type file struct {
	path   string
	base   int     // lines when created
	heat   float64 // how often it changes
	area   string
	born   float64 // when it appears, as a fraction of the history
	partOf []string
}

var people = []person{
	{"Mara Okafor", "mara@example.com", 0, 1, map[string]float64{"api": 5, "store": 2, "web": 1}, 9, 18},
	{"Tomas Reyes", "tomas@example.com", 0, 1, map[string]float64{"store": 5, "queue": 3, "api": 1}, 10, 20},
	{"Ines Varga", "ines@example.com", 0.15, 1, map[string]float64{"web": 6, "api": 1}, 8, 17},
	{"Lena Brandt", "lena@example.com", 0, 0.62, map[string]float64{"auth": 8, "billing": 3}, 7, 15},
	{"Kenji Arai", "kenji@example.com", 0.05, 1, map[string]float64{"billing": 5, "ops": 3, "api": 1}, 11, 23},
	{"Ravi Menon", "ravi@example.com", 0.72, 1, map[string]float64{"web": 3, "api": 2, "docs": 2}, 9, 19},
}

var catalog = []file{
	{"cmd/harbor/main.go", 90, 0.5, "api", 0, nil},
	{"internal/api/handlers.go", 260, 6, "api", 0, []string{"internal/api/routes.go", "web/src/api/client.ts"}},
	{"internal/api/routes.go", 80, 2.5, "api", 0, nil},
	{"internal/api/middleware.go", 120, 1.2, "api", 0.05, nil},
	{"internal/api/errors.go", 60, 0.6, "api", 0.1, nil},
	{"internal/api/handlers_test.go", 200, 3, "api", 0.08, []string{"internal/api/handlers.go"}},
	{"internal/store/postgres.go", 300, 4.5, "store", 0, []string{"internal/store/migrations.go"}},
	{"internal/store/migrations.go", 140, 2.5, "store", 0.02, nil},
	{"internal/store/cache.go", 110, 1.4, "store", 0.3, nil},
	{"internal/store/postgres_test.go", 180, 1.8, "store", 0.1, []string{"internal/store/postgres.go"}},
	{"internal/auth/token.go", 150, 2.2, "auth", 0, nil},
	{"internal/auth/session.go", 130, 1.6, "auth", 0.05, []string{"internal/auth/token.go"}},
	{"internal/auth/oauth.go", 210, 1.4, "auth", 0.25, nil},
	{"internal/billing/invoice.go", 190, 2, "billing", 0.2, []string{"internal/billing/tax.go"}},
	{"internal/billing/charge.go", 160, 1.6, "billing", 0.22, nil},
	{"internal/billing/tax.go", 120, 1.2, "billing", 0.24, nil},
	{"internal/queue/worker.go", 170, 1.8, "queue", 0.12, []string{"internal/queue/retry.go"}},
	{"internal/queue/retry.go", 90, 1, "queue", 0.14, nil},
	{"internal/config/config.go", 100, 1.1, "ops", 0, nil},
	{"internal/legacy/xmlexport.go", 240, 0.8, "billing", 0, nil},
	{"web/src/app.tsx", 120, 1.5, "web", 0.15, nil},
	{"web/src/pages/Dashboard.tsx", 280, 4.2, "web", 0.18, []string{"web/src/components/Chart.tsx"}},
	{"web/src/pages/Settings.tsx", 190, 1.4, "web", 0.25, nil},
	{"web/src/components/Table.tsx", 160, 2, "web", 0.18, nil},
	{"web/src/components/Chart.tsx", 210, 2.2, "web", 0.2, nil},
	{"web/src/components/Nav.tsx", 80, 0.9, "web", 0.16, nil},
	{"web/src/api/client.ts", 140, 2.4, "web", 0.16, nil},
	{"web/src/styles/main.css", 220, 1.6, "web", 0.16, nil},
	{"deploy/helm/values.yaml", 70, 0.9, "ops", 0.1, nil},
	{".github/workflows/ci.yml", 50, 0.7, "ops", 0.05, nil},
	{"scripts/seed.sh", 40, 0.4, "ops", 0.3, nil},
	{"docs/architecture.md", 160, 0.8, "docs", 0.1, nil},
	{"README.md", 60, 0.9, "docs", 0, nil},
	{"internal/api/search.go", 180, 1.6, "api", 0.3, []string{"internal/store/postgres.go"}},
	{"internal/api/admin.go", 150, 1.1, "api", 0.4, nil},
	{"internal/api/webhooks.go", 130, 0.9, "api", 0.5, nil},
	{"internal/api/ratelimit.go", 90, 0.6, "api", 0.35, nil},
	{"internal/store/queries.go", 260, 2.2, "store", 0.15, []string{"internal/store/postgres.go"}},
	{"internal/store/models.go", 170, 1.5, "store", 0.05, nil},
	{"internal/store/cache_test.go", 120, 0.7, "store", 0.32, nil},
	{"internal/auth/password.go", 110, 0.7, "auth", 0.1, nil},
	{"internal/auth/roles.go", 140, 1, "auth", 0.3, nil},
	{"internal/auth/token_test.go", 160, 1, "auth", 0.08, []string{"internal/auth/token.go"}},
	{"internal/billing/plans.go", 130, 1.2, "billing", 0.21, nil},
	{"internal/billing/refund.go", 100, 0.8, "billing", 0.45, nil},
	{"internal/billing/invoice_test.go", 150, 1, "billing", 0.22, []string{"internal/billing/invoice.go"}},
	{"internal/queue/scheduler.go", 140, 1.1, "queue", 0.3, nil},
	{"internal/queue/jobs.go", 200, 1.5, "queue", 0.13, []string{"internal/queue/worker.go"}},
	{"internal/notify/email.go", 150, 1.1, "billing", 0.26, nil},
	{"internal/notify/templates.go", 220, 0.9, "web", 0.27, nil},
	{"internal/notify/slack.go", 80, 0.5, "ops", 0.5, nil},
	{"internal/metrics/metrics.go", 120, 0.8, "ops", 0.2, nil},
	{"internal/metrics/tracing.go", 90, 0.5, "ops", 0.4, nil},
	{"web/src/pages/Login.tsx", 140, 1, "web", 0.17, nil},
	{"web/src/pages/Billing.tsx", 230, 1.8, "web", 0.3, []string{"web/src/api/client.ts"}},
	{"web/src/pages/Reports.tsx", 260, 1.4, "web", 0.55, []string{"web/src/components/Chart.tsx"}},
	{"web/src/pages/Admin.tsx", 170, 0.9, "web", 0.45, nil},
	{"web/src/components/Modal.tsx", 90, 0.8, "web", 0.2, nil},
	{"web/src/components/Form.tsx", 180, 1.3, "web", 0.22, nil},
	{"web/src/components/Toast.tsx", 60, 0.5, "web", 0.35, nil},
	{"web/src/hooks/useQuery.ts", 110, 1.1, "web", 0.25, []string{"web/src/api/client.ts"}},
	{"web/src/hooks/useAuth.ts", 80, 0.8, "web", 0.2, nil},
	{"web/src/styles/tokens.css", 120, 0.7, "web", 0.4, nil},
	{"deploy/helm/templates/deployment.yaml", 90, 0.6, "ops", 0.1, nil},
	{"deploy/terraform/main.tf", 160, 0.7, "ops", 0.3, nil},
	{"migrations/0001_init.sql", 120, 0.2, "store", 0, nil},
	{"migrations/0007_billing.sql", 80, 0.2, "store", 0.25, nil},
	{"migrations/0012_search.sql", 60, 0.2, "store", 0.45, nil},
	{"docs/api.md", 220, 0.7, "docs", 0.2, nil},
	{"docs/runbook.md", 140, 0.5, "ops", 0.4, nil},
}

var subjects = map[string][]string{
	"api":     {"Handle empty filters in list endpoint", "Return 409 on duplicate slug", "Paginate search results", "Validate request bodies", "Add request id to error responses", "Split admin routes"},
	"store":   {"Add index for lookups by owner", "Retry serialization failures", "Batch inserts for imports", "Migrate settings to jsonb", "Cache hot reads"},
	"auth":    {"Rotate refresh tokens", "Shorten session lifetime", "Support PKCE in OAuth flow", "Lock account after repeated failures"},
	"billing": {"Prorate plan changes", "Round tax per line item", "Email invoice on payment", "Handle partial refunds"},
	"queue":   {"Back off exponentially on retry", "Dead-letter poison jobs", "Graceful worker shutdown"},
	"web":     {"Dashboard: show weekly trend", "Table: sticky header", "Settings: dark mode toggle", "Chart: tooltips on hover", "Fix layout shift on load"},
	"ops":     {"Bump base image", "Cache modules in CI", "Tune liveness probe", "Add staging values"},
	"docs":    {"Document deployment", "Explain data model", "Fix README typos"},
}

// Generator builds the history and, afterwards, live commits.
type Generator struct {
	rng   *rand.Rand
	start time.Time
	end   time.Time
	live  bool
	n     int
	alive map[string]bool
	lines map[string]int
	files []file
}

// New returns a generator; the same seed gives the same history.
func New(seed uint64) *Generator {
	return &Generator{rng: rand.New(rand.NewPCG(seed, seed^0xa0761d6478bd642f)), alive: map[string]bool{}, lines: map[string]int{}, files: append([]file(nil), catalog...)} // #nosec G404 -- synthetic demo data
}

// History invents commits spanning the given duration before end, in
// chronological order.
func (g *Generator) History(end time.Time, span time.Duration) []gitlog.Commit {
	g.end = end.UTC()
	g.start = g.end.Add(-span).Truncate(24 * time.Hour)
	var out []gitlog.Commit
	renamed, removed := false, false
	for day := g.start; day.Before(g.end); day = day.AddDate(0, 0, 1) {
		frac := float64(day.Sub(g.start)) / float64(span)
		wd := day.Weekday()
		n := g.rng.IntN(5)
		if wd == time.Saturday || wd == time.Sunday {
			n = g.rng.IntN(2) * g.rng.IntN(2)
		}
		// A release crunch every few months.
		if int(frac*100)%17 < 2 {
			n += 3
		}
		for range n {
			p := g.author(frac)
			if p == nil {
				continue
			}
			at := day.Add(time.Duration(p.hourFrom+g.rng.IntN(max(1, p.hourTo-p.hourFrom)))*time.Hour + time.Duration(g.rng.IntN(60))*time.Minute)
			if at.After(g.end) {
				continue
			}
			out = append(out, g.commit(p, at, frac))
		}
		if !renamed && frac > 0.55 {
			renamed = true
			out = append(out, gitlog.Commit{Hash: g.hash(), Author: "Kenji Arai", Email: "kenji@example.com", When: day.Add(14 * time.Hour),
				Subject: "Rename charge to gateway", Changes: []gitlog.Change{{Path: "internal/billing/gateway.go", OldPath: "internal/billing/charge.go", Added: 6, Deleted: 4}}})
			for i := range g.files {
				if g.files[i].path == "internal/billing/charge.go" {
					g.files[i].path = "internal/billing/gateway.go"
				}
			}
			g.alive["internal/billing/gateway.go"] = g.alive["internal/billing/charge.go"]
			g.lines["internal/billing/gateway.go"] = g.lines["internal/billing/charge.go"] + 2
			delete(g.alive, "internal/billing/charge.go")
		}
		if !removed && frac > 0.48 {
			removed = true
			if g.alive["internal/legacy/xmlexport.go"] {
				out = append(out, gitlog.Commit{Hash: g.hash(), Author: "Tomas Reyes", Email: "tomas@example.com", When: day.Add(16 * time.Hour),
					Subject: "Drop XML export", Changes: []gitlog.Change{{Path: "internal/legacy/xmlexport.go", Deleted: g.lines["internal/legacy/xmlexport.go"]}}})
				delete(g.alive, "internal/legacy/xmlexport.go")
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].When.Before(out[j].When) })
	g.live = true
	return out
}

// Next invents one commit made at now.
func (g *Generator) Next(now time.Time) gitlog.Commit {
	p := g.author(1)
	if p == nil {
		p = &people[0]
	}
	return g.commit(p, now.UTC(), 1)
}

func (g *Generator) author(frac float64) *person {
	var pool []*person
	for i := range people {
		if frac >= people[i].from && frac <= people[i].to {
			pool = append(pool, &people[i])
		}
	}
	if len(pool) == 0 {
		return nil
	}
	return pool[g.rng.IntN(len(pool))]
}

func (g *Generator) commit(p *person, at time.Time, frac float64) gitlog.Commit {
	// Pick a primary file weighted by heat and the author's affinity.
	var cands []int
	var weights []float64
	total := 0.0
	for i, f := range g.files {
		if f.born > frac || f.path == "internal/legacy/xmlexport.go" && frac > 0.48 {
			continue
		}
		w := f.heat * (0.15 + p.areas[f.area])
		cands = append(cands, i)
		weights = append(weights, w)
		total += w
	}
	r := g.rng.Float64() * total
	pick := cands[len(cands)-1]
	for i, w := range weights {
		if r -= w; r <= 0 {
			pick = cands[i]
			break
		}
	}
	primary := g.files[pick]
	touched := []file{primary}
	for _, partner := range primary.partOf {
		if g.rng.Float64() < 0.8 {
			for _, f := range g.files {
				if f.path == partner && f.born <= frac {
					touched = append(touched, f)
				}
			}
		}
	}
	if g.rng.IntN(5) == 0 {
		extra := g.files[cands[g.rng.IntN(len(cands))]]
		if extra.path != primary.path {
			touched = append(touched, extra)
		}
	}
	c := gitlog.Commit{Hash: g.hash(), Author: p.name, Email: p.email, When: at}
	subj := subjects[primary.area]
	c.Subject = subj[g.rng.IntN(len(subj))]
	seen := map[string]bool{}
	for _, f := range touched {
		if seen[f.path] {
			continue
		}
		seen[f.path] = true
		var ch gitlog.Change
		ch.Path = f.path
		if !g.alive[f.path] {
			ch.Added = f.base
			g.alive[f.path] = true
			g.lines[f.path] = f.base
		} else {
			size := 4 + g.rng.IntN(36)
			ch.Added = size
			ch.Deleted = min(g.rng.IntN(size+1), g.lines[f.path]-1)
			if g.rng.IntN(25) == 0 {
				ch.Added += 60 + g.rng.IntN(120) // a feature lands
			}
			g.lines[f.path] += ch.Added - ch.Deleted
		}
		c.Changes = append(c.Changes, ch)
	}
	return c
}

func (g *Generator) hash() string {
	g.n++
	return fmt.Sprintf("%016x%016x%08x", g.rng.Uint64(), g.rng.Uint64(), uint32(g.n)) // #nosec G115 -- counter only disambiguates
}
