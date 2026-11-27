// Command slidekick runs the Slidekick server.
//
//	slidekick serve   HTTP server: web app, live sync, MCP at /mcp (default)
//	slidekick stdio   MCP over stdin/stdout for local agents, plus the web app
//	slidekick admin   create or reset an admin account (recovery): slidekick admin <username>
//	slidekick version
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/SecOps-7/slidekick/internal/about"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SecOps-7/slidekick"
	"github.com/SecOps-7/slidekick/internal/ai"
	"github.com/SecOps-7/slidekick/internal/cast"
	"github.com/SecOps-7/slidekick/internal/deck"
	"github.com/SecOps-7/slidekick/internal/export"
	"github.com/SecOps-7/slidekick/internal/hub"
	"github.com/SecOps-7/slidekick/internal/localtls"
	"github.com/SecOps-7/slidekick/internal/mcpserver"
	"github.com/SecOps-7/slidekick/internal/narration"
	"github.com/SecOps-7/slidekick/internal/presenting"
	"github.com/SecOps-7/slidekick/internal/recording"
	"github.com/SecOps-7/slidekick/internal/render"
	"github.com/SecOps-7/slidekick/internal/server"
	"github.com/SecOps-7/slidekick/internal/service"
	"github.com/SecOps-7/slidekick/internal/store"
)

var (
	version = "0.1.0-dev"
	// commit and built are stamped by the image build (-ldflags -X); empty in a local build.
	commit, built string
	started       = time.Now()
)

// recordingsCap is SLIDEKICK_RECORDINGS_MAX_GB in bytes: the space all
// recordings may take together (default 20 GB; 0 means no limit).
func recordingsCap(log *slog.Logger) int64 {
	v := env("SLIDEKICK_RECORDINGS_MAX_GB", "20")
	gb, err := strconv.ParseFloat(v, 64)
	if err != nil || gb < 0 {
		log.Warn("SLIDEKICK_RECORDINGS_MAX_GB is not a number of gigabytes; using 20", "value", v)
		gb = 20
	}
	return int64(gb * (1 << 30))
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func defaultDataDir() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "slidekick")
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".local", "share", "slidekick")
	}
	return "./data"
}

func main() {
	cmd := "serve"
	args := os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	// Logs go to stderr: stdout belongs to the MCP stdio transport.
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	fl := flag.NewFlagSet(cmd, flag.ExitOnError)
	defAddr := ":7410"
	if cmd == "stdio" {
		defAddr = "127.0.0.1:7410"
	}
	addr := fl.String("addr", env("SLIDEKICK_ADDR", defAddr), "HTTP listen address")
	data := fl.String("data", env("SLIDEKICK_DATA", defaultDataDir()), "data directory (SQLite database)")
	baseURL := fl.String("base-url", env("SLIDEKICK_BASE_URL", ""), "public base URL used in share links (default http://localhost:<port>)")
	fl.Parse(args)

	switch cmd {
	case "version":
		fmt.Println("slidekick", version)
		return
	case "health":
		// Used by the container HEALTHCHECK (the image has no curl).
		_, port, _ := net.SplitHostPort(*addr)
		c := http.Client{Timeout: 2 * time.Second}
		r, err := c.Get("http://127.0.0.1:" + port + "/healthz")
		if err != nil || r.StatusCode != 200 {
			os.Exit(1)
		}
		return
	case "admin":
		if err := adminCommand(*data, fl.Args()); err != nil {
			fmt.Fprintln(os.Stderr, "slidekick admin:", err)
			os.Exit(1)
		}
		return
	case "serve", "stdio":
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q (want serve, stdio, admin or version)\n", cmd)
		os.Exit(2)
	}

	if *baseURL == "" {
		_, port, _ := net.SplitHostPort(*addr)
		*baseURL = "http://localhost:" + port
	}
	token := os.Getenv("SLIDEKICK_TOKEN")
	if token != "" && len(token) < 24 {
		fmt.Fprintln(os.Stderr, "SLIDEKICK_TOKEN is too short: use at least 24 random characters, e.g. `openssl rand -hex 24`")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, cmd, *addr, *data, *baseURL, token, log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd, addr, data, baseURL, token string, log *slog.Logger) error {
	cat, err := deck.LoadCatalog(slidekick.Schema)
	if err != nil {
		return err
	}
	themes, err := deck.LoadThemes(slidekick.Themes)
	if err != nil {
		return err
	}
	v, err := deck.NewValidator(slidekick.Schema, cat, themes)
	if err != nil {
		return err
	}
	st, err := store.Open(data)
	if err != nil {
		return err
	}
	defer st.Close()

	svc := service.New(st, v, cat, themes, hub.New(), baseURL)
	httpsAddr := env("SLIDEKICK_HTTPS_ADDR", ":7443")
	svc.CastBaseURL = castBase(baseURL, addr, httpsAddr)
	svc.FilesDir = filepath.Join(data, "files")
	if svc.Blobs, err = openBlobs(ctx, data, log); err != nil {
		return err
	}

	svc.CastDiscovery = castDiscoveryConfig(ctx, baseURL, log)
	svc.StartCastDiscovery(ctx)

	acc, err := openAccounts(ctx, cmd, st, data, token, log)
	if err != nil {
		return err
	}
	trusted, err := server.ParseTrustedProxies(os.Getenv("SLIDEKICK_TRUSTED_PROXIES"))
	if err != nil {
		return fmt.Errorf("SLIDEKICK_TRUSTED_PROXIES: %w", err)
	}
	if len(trusted) > 0 {
		log.Info("trusting forwarded headers", "from", os.Getenv("SLIDEKICK_TRUSTED_PROXIES"))
	}

	exp := &export.Exporter{Web: slidekick.Web(), Cat: cat, Themes: themes,
		Assets: func(ctx context.Context, name string) (string, []byte, error) {
			a, b, err := svc.ReadAsset(ctx, name)
			if err != nil {
				return "", nil, err
			}
			return a.MIME, b, nil
		}}
	_, port, _ := net.SplitHostPort(addr)
	rnd := render.New("http://127.0.0.1:"+port, log)
	rnd.ViewKey = svc.ViewKey
	defer rnd.Close()
	log.Info("slide rendering", "available", rnd.Available())

	voices := &narration.Service{Store: st, Box: acc.Box}
	aiSvc := &ai.Service{Store: st, Box: acc.Box, Accounts: acc, MCPURL: "http://127.0.0.1:" + port + "/mcp"}
	// The presenter writes each slide's narration with the instance's AI model.
	presenter := &presenting.Manager{Deps: presenting.SvcDeps{Svc: svc}, Voice: voices, Writer: &presenting.Scripter{AI: aiSvc}}
	mcpSrv := mcpserver.New(svc, slidekick.Schema, version, mcpserver.Options{Renderer: rnd, Exporter: exp, Presenter: presenter,
		Files: func(ctx context.Context, d *deck.Deck, format string) (*store.Asset, error) {
			return export.MakeFile(ctx, rnd, d, format, svc.SaveGenerated)
		}, Policy: acc.Policy()})
	files := func(ctx context.Context, deckID, format string) (*store.Asset, error) {
		d, _, _, err := svc.Get(ctx, deckID)
		if err != nil {
			return nil, err
		}
		return export.MakeFile(ctx, rnd, d, format, svc.SaveGenerated)
	}
	// Recordings of AI-voiced presentations: video files under the data
	// directory, made by a headless browser (so only where Chromium is).
	recs := &recording.Service{Store: st, Dir: filepath.Join(data, "recordings"), MaxBytes: recordingsCap(log), Log: log}
	if rnd.Available() {
		recs.Launcher = rnd
	}
	if err := recs.Recover(ctx); err != nil {
		log.Warn("recordings: mark interrupted recordings", "err", err)
	}
	localTLS := &localtls.Manager{Store: st, Box: acc.Box, Addr: httpsAddr, Log: log}
	handler := server.New(svc, mcpSrv, server.Options{Token: token, BaseURL: baseURL, About: about.Build{Version: version, Commit: commit, Built: built, Changelog: slidekick.Changelog, Licence: slidekick.License, Started: started}, Accounts: acc, TrustedProxies: trusted,
		AI:  aiSvc,
		TTS: voices, Presenter: presenter, Recordings: recs, SchemaFS: slidekick.Schema, Web: slidekick.Web(), Log: log, Exporter: exp, Files: files, LocalTLS: localTLS})
	// Local HTTPS (Settings > General, off by default) serves the same handler
	// next to plain HTTP, which always stays up for proxies and cast TVs.
	localTLS.Handler = handler
	go localTLS.Run(ctx)
	defer localTLS.Close()

	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute}
	httpErr := make(chan error, 1)
	go func() {
		log.Info("slidekick listening", "addr", addr, "url", baseURL, "data", data, "server_token", token != "")
		if token == "" && acc.SetupNeeded(ctx) && !isLoopback(addr) {
			log.Warn("no accounts and no SLIDEKICK_TOKEN yet: the server is open to anyone who can reach this port until the first admin is created at /setup")
		}
		err := srv.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		httpErr <- err
	}()

	if cmd == "stdio" {
		// The web viewer is a convenience in stdio mode: if the port is busy
		// (another slidekick already serving), keep MCP working without it.
		go func() {
			if err := <-httpErr; err != nil {
				log.Warn("web viewer unavailable; MCP over stdio continues", "err", err)
			}
		}()
		err := mcpSrv.Run(ctx, &mcp.StdioTransport{})
		shutdown(srv)
		return err
	}

	select {
	case <-ctx.Done():
		shutdown(srv)
		return nil
	case err := <-httpErr:
		return err
	}
}

// castBase is the base URL a cast TV opens when it can't use baseURL: when
// baseURL points at the local HTTPS port, whose certificate a Chromecast can't
// be told to trust, the TV opens the same host over plain HTTP instead. A
// reverse proxy with a publicly trusted certificate (any other port) is used
// as is. "" means baseURL.
func castBase(baseURL, httpAddr, httpsAddr string) string {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme != "https" {
		return ""
	}
	_, tlsPort, _ := net.SplitHostPort(httpsAddr)
	_, httpPort, _ := net.SplitHostPort(httpAddr)
	if tlsPort == "" || httpPort == "" || u.Port() != tlsPort {
		return ""
	}
	return "http://" + net.JoinHostPort(u.Hostname(), httpPort)
}

func shutdown(srv *http.Server) {
	c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(c)
}

func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

// castDiscoveryConfig reads SLIDEKICK_CAST_DISCOVERY (off disables it) and
// SLIDEKICK_CAST_SUBNETS (CIDRs to scan; default: the /24 of the base URL's
// LAN address and of the machine's own LAN interfaces).
func castDiscoveryConfig(ctx context.Context, baseURL string, log *slog.Logger) service.CastDiscoveryConfig {
	cfg := service.CastDiscoveryConfig{Log: log}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SLIDEKICK_CAST_DISCOVERY"))) {
	case "off", "0", "false", "no":
		cfg.Off = true
	}
	subnets, notes, err := cast.PlanSubnets(ctx, os.Getenv("SLIDEKICK_CAST_SUBNETS"), baseURL, cast.LocalInterfaces(), cast.InContainer())
	if err != nil {
		log.Warn("SLIDEKICK_CAST_SUBNETS ignored", "err", err)
		notes = append(notes, "SLIDEKICK_CAST_SUBNETS ignored: "+err.Error())
	}
	cfg.Subnets, cfg.Notes = subnets, notes
	for _, n := range notes {
		log.Info("cast discovery", "note", n)
	}
	return cfg
}
