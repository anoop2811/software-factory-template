// Package uicmd serves the read-only Factory Console. specs/004-factory-console.md:57.
package uicmd

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/anoop2811/software-factory-template/internal/budget"
	"github.com/anoop2811/software-factory-template/internal/loop"
	"github.com/anoop2811/software-factory-template/internal/output"
	"github.com/anoop2811/software-factory-template/internal/readiness"
	"github.com/anoop2811/software-factory-template/internal/telemetry"
	"github.com/spf13/cobra"
)

//go:embed web/index.html
var index []byte

//go:embed web/console.css
var stylesheet []byte

//go:embed web/console.js
var script []byte

//go:embed web/checks.js
var checksScript []byte

//go:embed web/NOTICE.txt
var notices []byte

//go:embed web/overview.html
var overview []byte

//go:embed web/overview.js
var overviewScript []byte

//go:embed web/overview.css
var overviewStyles []byte

//go:embed web/theme.js
var themeScript []byte

type view string

const (
	boardView      view = "board"
	assessmentView view = "project overview"
	policyView     view = "policy explorer"
)

//go:embed web/policy.html
var explorer []byte

//go:embed web/policy.css
var explorerStyles []byte

//go:embed web/policy.js
var explorerScript []byte

// Each session exposes only the assets for its view.
type asset struct {
	kind string
	data []byte
}

const (
	htmlType = "text/html; charset=utf-8"
	cssType  = "text/css; charset=utf-8"
	jsType   = "text/javascript; charset=utf-8"
)

var assets = map[view]map[string]asset{
	boardView: {
		"":            {htmlType, index},
		"console.css": {cssType, stylesheet},
		"console.js":  {jsType, script},
		"checks.js":   {jsType, checksScript},
		"NOTICE.txt":  {"text/plain; charset=utf-8", notices},
	},
	assessmentView: {
		"":             {htmlType, overview},
		"console.css":  {cssType, stylesheet},
		"theme.js":     {jsType, themeScript},
		"overview.css": {cssType, overviewStyles},
		"overview.js":  {jsType, overviewScript},
		"NOTICE.txt":   {"text/plain; charset=utf-8", notices},
	},
	policyView: {
		"":            {htmlType, explorer},
		"console.css": {cssType, stylesheet},
		"theme.js":    {jsType, themeScript},
		"policy.css":  {cssType, explorerStyles},
		"policy.js":   {jsType, explorerScript},
	},
}

// Run accepts no address or checkout overrides.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	status := 2
	// Guard before Cobra can handle hidden completion or accept --assess=false
	// and accidentally launch the history writer. docs/DECISION_LOG.md:10355
	for _, arg := range args {
		if arg == "__complete" || arg == "__completeNoDesc" {
			_ = output.WriteEvent(ctx, stderr, []byte("factory ui: shell completion is unavailable for this command\n"))
			return status
		}
		if strings.HasPrefix(arg, "--policy") && !standalone(args, "--policy") {
			_ = output.WriteEvent(ctx, stderr, []byte("factory ui: use factory ui --policy alone for the policy explorer\n"))
			return status
		}
		if strings.HasPrefix(arg, "--assess") && !standalone(args, "--assess") {
			_ = output.WriteEvent(ctx, stderr, []byte("factory ui: use factory ui --assess alone for the project overview\n"))
			return status
		}
	}
	var history, noHistory, assess, explore bool
	cmd := &cobra.Command{Use: "factory ui", Short: "Inspect managed activity, project setup or the test-edit rule on a private loopback URL until Ctrl+C.",
		Args: cobra.NoArgs, SilenceUsage: true, SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			status = 1
			if assess || explore {
				if err := readiness.ValidateRoot(cmd.Context()); err != nil {
					return err
				}
				selected := assessmentView
				if explore {
					selected = policyView
				}
				return serve(cmd.Context(), stdout, 0, selected)
			}
			days := telemetry.Retention(os.Getenv("FACTORY_HISTORY_DAYS"))
			if noHistory || !history {
				days = 0
			}
			return serve(cmd.Context(), stdout, days, boardView)
		},
	}
	cmd.Flags().BoolVar(&explore, "policy", false, "Compare test edit predictions at a Git root without running hooks or using history")
	cmd.Flags().BoolVar(&assess, "assess", false, "Show project files and the first suggested step at a Git root, without reading or recording history")
	cmd.Flags().BoolVar(&history, "history", true, "Synchronize local usage history (FACTORY_HISTORY_DAYS defaults to 90, zero or invalid values disable it)")
	cmd.Flags().BoolVar(&noHistory, "no-history", false, "Ignore SQLite for this console session")
	cmd.MarkFlagsMutuallyExclusive("history", "no-history")
	cmd.SetArgs(args)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	if err := cmd.ExecuteContext(ctx); err != nil {
		_ = output.WriteEvent(ctx, stderr, []byte(fmt.Sprintf("factory ui: %v\n", err)))
		return status
	}
	return 0
}

func standalone(args []string, flag string) bool {
	enabled := func(s string) bool { return s == flag || s == flag+"=true" }
	if len(args) == 1 {
		return enabled(args[0])
	}
	if len(args) != 2 {
		return false
	}
	help := func(s string) bool { return s == "--help" || s == "-h" }
	return enabled(args[0]) && help(args[1]) || enabled(args[1]) && help(args[0])
}

func serve(ctx context.Context, out io.Writer, days int, selected view) error {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("cannot start loopback listener")
	}
	defer func() { _ = listener.Close() }()
	var token [24]byte
	rand.Read(token[:])
	c := &console{view: selected, host: listener.Addr().String(), prefix: "/" + hex.EncodeToString(token[:]) + "/", reading: make(chan struct{}, 1)}
	mode := "read-only"
	if selected != boardView {
		mode = string(selected) + " (read-only)"
	} else if days > 0 {
		mode = "local history configured (see console for status)"
		stopHistory := c.record(ctx, days)
		defer stopHistory()
	}
	server := &http.Server{Handler: c, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second,
		IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192, BaseContext: func(net.Listener) context.Context { return ctx },
		DisableGeneralOptionsHandler: true}
	address := fmt.Sprintf("Factory Console · %s · Ctrl+C to stop\nhttp://%s%s\n", mode, c.host, c.prefix)
	if err := output.WriteEvent(ctx, out, []byte(address)); err != nil {
		return errors.New("cannot print console address")
	}
	stop := context.AfterFunc(ctx, func() { _ = server.Close() })
	defer stop()
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return errors.New("console listener failed")
	}
	return nil
}

type console struct {
	host, prefix string
	view         view
	reading      chan struct{}
	history      atomic.Pointer[telemetry.Report]
}

// Recording belongs to the explicit CLI invocation. HTTP never triggers a write.
// specs/004-factory-console.md:70
func (c *console) record(parent context.Context, days int) func() {
	ctx, cancel := context.WithCancel(parent)
	update := func() {
		readCtx, stop := context.WithTimeout(ctx, 10*time.Second)
		defer stop()
		report, err := telemetry.Sync(readCtx, ".", time.Now(), days)
		if err != nil {
			report = telemetry.Report{Retention: days, Unavailable: true}
		}
		c.history.Store(&report)
	}
	// A contended history lock must not delay the live board or URL.
	c.history.Store(&telemetry.Report{Loading: true, Retention: days})
	done := make(chan struct{})
	go func() {
		defer close(done)
		update()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				update()
			}
		}
	}()
	return func() { cancel(); <-done }
}

func (c *console) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	header := w.Header()
	header.Set("Cache-Control", "no-store")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cross-Origin-Resource-Policy", "same-origin")
	header.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	origin, site := r.Header.Get("Origin"), r.Header.Get("Sec-Fetch-Site")
	if r.Host != c.host || (origin != "" && origin != "http://"+c.host) || (site != "" && site != "none" && site != "same-origin") {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	name, ok := strings.CutPrefix(r.URL.EscapedPath(), c.prefix)
	if !ok || r.URL.RawQuery != "" || r.URL.ForceQuery {
		http.NotFound(w, r)
		return
	}
	if c.view == policyView && name == "preview" {
		c.preview(w, r)
		return
	}
	if r.Method != http.MethodGet {
		header.Set("Allow", "GET")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if name == "snapshot" && c.view != policyView {
		c.snapshot(w, r)
		return
	}
	asset, ok := assets[c.view][name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	header.Set("Content-Type", asset.kind)
	_, _ = w.Write(asset.data)
}

type snapshot struct {
	Runs        []budget.Activity `json:"runs"`
	Loops       []loop.Activity   `json:"loops"`
	Unavailable []string          `json:"unavailable"`
	History     *telemetry.Report `json:"history,omitempty"`
}

// Each store validates its own snapshot. A partial read never implies zero runs.
// specs/004-factory-console.md:51.
func (c *console) snapshot(w http.ResponseWriter, r *http.Request) {
	select {
	case c.reading <- struct{}{}:
		defer func() { <-c.reading }()
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if c.view == assessmentView {
		report, err := readiness.Inspect(ctx)
		if err != nil || ctx.Err() != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(report)
		return
	}
	data := snapshot{Runs: []budget.Activity{}, Loops: []loop.Activity{}, Unavailable: []string{}}
	data.History = c.history.Load()
	// The CLI never changes cwd. Resolve both reads against the pinned
	// working directory even if its former absolute path gets reused.
	if h, err := budget.NewLedger(".").Read(ctx); err == nil {
		data.Runs = h.Activity()
	} else {
		data.Unavailable = append(data.Unavailable, "budget")
	}
	if h, err := loop.NewStore(".").Read(ctx); err == nil {
		data.Loops = h.Activity()
	} else {
		data.Unavailable = append(data.Unavailable, "loops")
	}
	if ctx.Err() != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
