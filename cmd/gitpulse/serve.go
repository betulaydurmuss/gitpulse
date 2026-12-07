package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/betulaydurmuss/gitpulse/internal/demo"
	"github.com/betulaydurmuss/gitpulse/internal/gitlog"
	"github.com/betulaydurmuss/gitpulse/internal/logging"
	"github.com/betulaydurmuss/gitpulse/internal/server"
	"github.com/betulaydurmuss/gitpulse/internal/store"
)

func init() {
	register(command{"serve", "analyse a repository and host the panel", serve})
}

func serve(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("serve", stderr, "[repository]")
	h := addHistoryFlags(fs)
	addr := fs.String("addr", "127.0.0.1:8745", "panel listen address")
	listenAny := fs.Bool("listen-any", false, "permit a panel address other than loopback")
	token := fs.String("token", os.Getenv("GITPULSE_TOKEN"), "API token (default $GITPULSE_TOKEN)")
	interval := fs.Duration("interval", 10*time.Second, "how often to check whether HEAD moved")
	demoMode := fs.Bool("demo", false, "invent the history of a fictional service and keep adding commits")
	every := fs.Duration("demo-every", 6*time.Second, "average gap between demo commits")
	logFormat := fs.String("log-format", "text", "log format: text or json")
	logLevel := fs.String("log-level", "info", "log level")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		fs.Usage()
		return errUsage
	}
	if err := checkPanel(*addr, *listenAny); err != nil {
		return err
	}
	if *listenAny && *token == "" {
		return errors.New("-listen-any needs -token (or $GITPULSE_TOKEN): history exposes names and addresses")
	}
	log, err := logging.New(stderr, *logFormat, *logLevel)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st := store.New(h.options())
	meta := server.Meta{Version: version, Started: time.Now().UTC(), Interval: *interval}
	if *demoMode {
		meta.Mode, meta.Name, meta.Repo = "demo", "harbor", "demo://harbor"
		g := demo.New(uint64(time.Now().UnixNano())) //nolint:gosec // seed only
		cs := g.History(time.Now(), 2*365*24*time.Hour)
		st.Set(cs, cs[len(cs)-1].Hash)
		go runDemo(ctx, st, g, *every)
	} else {
		dir := "."
		if fs.NArg() == 1 {
			dir = fs.Arg(0)
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		gopt, err := h.read(time.Now())
		if err != nil {
			return err
		}
		meta.Mode, meta.Name, meta.Repo = "live", filepath.Base(abs), abs
		headFn := func(ctx context.Context) (string, error) { return gitlog.Head(ctx, abs) }
		read := func(ctx context.Context) ([]gitlog.Commit, error) { return gitlog.Read(ctx, abs, gopt) }
		start := time.Now()
		if _, err := st.Refresh(ctx, headFn, read); err != nil {
			return err
		}
		r := st.Result()
		log.Info("history read", "repo", abs, "commits", r.Commits, "files", len(r.Files), "took", time.Since(start).Round(time.Millisecond))
		go st.Watch(ctx, *interval, headFn, read, func(err error) { log.Warn("refresh failed", "err", err) })
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(server.Options{Store: st, Log: log, Token: *token, Meta: meta}),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	link := panelURL(ln.Addr().String(), *token)
	log.Info("panel", "url", link, "mode", meta.Mode)
	fmt.Fprintf(stdout, "panel: %s\n", link)
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// runDemo appends an invented commit at irregular intervals.
func runDemo(ctx context.Context, st *store.Store, g *demo.Generator, every time.Duration) {
	for {
		wait := every/2 + time.Duration(time.Now().UnixNano()%int64(every))
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
			st.Append(g.Next(time.Now()))
		}
	}
}

// checkPanel refuses a panel address outside loopback unless allowed.
func checkPanel(addr string, any bool) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("listen address %q: %w", addr, err)
	}
	if any || strings.EqualFold(host, "localhost") {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("refusing to serve the panel on %q: use a loopback address or pass -listen-any with -token", addr)
}

func panelURL(addr, token string) string {
	u := url.URL{Scheme: "http", Host: addr, Path: "/"}
	if token != "" {
		u.RawQuery = url.Values{"token": {token}}.Encode()
	}
	return u.String()
}
