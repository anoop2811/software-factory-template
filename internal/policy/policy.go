// Package policy previews the test-edit rule without executing project code.
// specs/007-policy-explorer.md:39
package policy

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"

	"github.com/anoop2811/software-factory-template/internal/budget"
	"github.com/anoop2811/software-factory-template/internal/config"
	"github.com/anoop2811/software-factory-template/internal/fileinput"
	"github.com/anoop2811/software-factory-template/internal/readiness"
)

type Scenario struct {
	Harness, Role, Action, Path string
}

func (s Scenario) Valid() bool {
	switch s.Action {
	case "edit", "write", "apply_patch", "shell":
	default:
		return false
	}
	return budget.ValidHarness(s.Harness) && (budget.ValidRole(s.Role) || s.Role == "unset") &&
		len(s.Path) <= 4096 && fs.ValidPath(s.Path) && s.Path != "." &&
		!strings.HasPrefix(s.Path, "-") && !strings.Contains(s.Path, `\`) &&
		strings.IndexFunc(s.Path, unicode.IsControl) < 0
}

type Report struct {
	Version    int    `json:"version"`
	Harness    string `json:"harness"`
	Role       string `json:"role"`
	Action     string `json:"action"`
	Prediction string `json:"prediction"`
	Reason     string `json:"reason"`
	NextStep   string `json:"next_step"`
	Scope      string `json:"scope"`
	Observed   bool   `json:"observed"`
}

// Preview models the shipped matchers, never local adapter installation.
// .codex/agents/implementer.toml:28, .claude/agents/implementer.md:8,
// .opencode/plugin/factory-hooks.ts:47 and scripts/hooks/test-edit-denial.sh:85.
func Preview(ctx context.Context, s Scenario) (Report, error) {
	if !s.Valid() {
		return Report{}, fs.ErrInvalid
	}
	if err := readiness.ValidateRoot(ctx); err != nil {
		return Report{}, err
	}
	r := Report{Version: 1, Harness: s.Harness, Role: s.Role, Action: s.Action,
		Scope: "Shipped adapters and the exact supplied role and path. No client or hook was run. The installation and payload are unobserved. Shell expansion and locale differences are outside this preview."}
	r.Prediction, r.Reason, r.NextStep = predict(ctx, s)
	return r, ctx.Err()
}

func predict(ctx context.Context, s Scenario) (string, string, string) {
	switch {
	case s.Action == "apply_patch" && s.Harness == "codex":
		return "unknown", "The Codex matcher includes apply_patch, but a path alone cannot establish the patch payload.", "Inspect the client event and review every changed file."
	case s.Action == "shell" || s.Action == "apply_patch":
		return "not_covered", "The shipped test-edit adapter does not cover this action.", "Review the diff for changes to tests."
	case s.Role != "implementer":
		return "no_denial", "Only the explicit implementer role triggers this rule. Settings were skipped.", "Confirm the role supplied by the client."
	case os.Getenv("FACTORY_CONFIG") != "":
		return "unknown", "FACTORY_CONFIG overrides the checkout settings.", "Clear the override to preview the root factory.yaml."
	}
	value, ok := settings(ctx)
	if !ok {
		return "unknown", "Root factory.yaml is missing or cannot be read safely.", "Check the file type, size and permissions."
	}
	if strings.Trim(value, " \t") == "" {
		return "no_denial", "factory.yaml has no active test_file_patterns.", "Set test_file_patterns to cover your test names."
	}
	matched, ok := matches(value, s.Path)
	if !ok {
		return "unknown", "test_file_patterns exceeds the preview limits or uses an unsupported expression.", "Inspect the patterns and try the installed hook in a trusted checkout."
	}
	if matched {
		return "would_deny", "This path matches factory.yaml test_file_patterns for the implementer.", "Keep the test intact. Check the client loaded the hook before relying on it."
	}
	return "no_denial", "This path matches none of the configured test_file_patterns.", "If this is a test, check the path spelling and patterns."
}

func settings(ctx context.Context) (string, bool) {
	const name = "factory.yaml"
	before, err := os.Lstat(name)
	if err != nil || !singleFile(before) {
		return "", false
	}
	f, err := os.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", false
	}
	defer func() { _ = f.Close() }()
	opened, err := f.Stat()
	if err != nil || !singleFile(opened) || !os.SameFile(before, opened) {
		return "", false
	}
	data, err := fileinput.ReadFile(ctx, f, 1<<20)
	if err != nil || bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return "", false
	}
	after, err := os.Lstat(name)
	if err != nil || !singleFile(after) || !os.SameFile(opened, after) {
		return "", false
	}
	value, err := config.GetBytes(ctx, data, "test_file_patterns", "")
	return value, err == nil
}

func singleFile(info fs.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && info.Mode().IsRegular() && info.Mode().Perm()&0444 != 0 && stat.Nlink == 1
}

// Keep the preview bounded and reject ambiguous escapes and counted repeats.
// Interpret the pack expressions directly without invoking grep or a shell.
func matches(value, path string) (bool, bool) {
	if len(value) > 8192 || strings.IndexFunc(value, func(r rune) bool { return r != '\t' && (r < ' ' || r > '~') }) >= 0 {
		return false, false
	}
	patterns := strings.Fields(value)
	if len(patterns) > 32 {
		return false, false
	}
	found := false
	for _, p := range patterns {
		if !supported(p) {
			return false, false
		}
		re, err := regexp.CompilePOSIX(p)
		if err != nil {
			return false, false
		}
		found = found || re.MatchString(path)
	}
	return found, true
}

// The host grep can reject patterns that Go accepts. Keep the pack subset
// and decline ambiguous alternatives, repeats, collations and extensions.
var portableClass = regexp.MustCompile(`\[:(alnum|alpha|blank|cntrl|digit|graph|lower|print|punct|space|upper|xdigit):\]`)
var ambiguous = regexp.MustCompile(`(^|[|(])([|)]|$)|[?*+]{2}|\[[:=]|\[\[\.`)

func supported(p string) bool {
	if len(p) > 256 || strings.HasPrefix(p, "-") || strings.ContainsAny(p, "{}") {
		return false
	}
	plain := strings.ReplaceAll(p, `\.`, "A")
	plain = portableClass.ReplaceAllString(plain, "A")
	return !strings.Contains(plain, `\`) && !ambiguous.MatchString(plain)
}
