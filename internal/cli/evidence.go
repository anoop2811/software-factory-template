package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/anoop2811/software-factory-template/internal/budget"
	"github.com/anoop2811/software-factory-template/internal/loop"
	"github.com/anoop2811/software-factory-template/internal/output"
	"github.com/anoop2811/software-factory-template/internal/readiness"
)

// specs/008-verification-evidence.md:69
func runEvidence(ctx context.Context, args []string, out, diagnostic io.Writer) int {
	const usage = "Usage: factory evidence --session SESSION --task TASK [--compare] [--json]\n"
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		if output.WriteEvent(ctx, out, []byte(usage+"       factory evidence --help\nAt the Git root, summarize the last recorded loop check without running it. Use --compare in a trusted checkout to probe HEAD and source with Git. Exit 0 means a report was produced.\n")) != nil {
			return 1
		}
		return 0
	}
	var session, task string
	var machine, compare bool
	ok := reportArgs(args, map[string]*string{"--session": &session, "--task": &task}, map[string]*bool{"--json": &machine, "--compare": &compare})
	if !ok || !budget.ValidSessionID(session) || !budget.ValidSessionID(task) {
		_ = output.WriteEvent(ctx, diagnostic, []byte(usage))
		return 2
	}
	if err := readiness.ValidateRoot(ctx); err != nil {
		_ = output.WriteEvent(ctx, diagnostic, []byte("factory evidence: run at a Git root with a local .git directory\n"))
		return 1
	}
	r, err := loop.NewStore(".").Evidence(ctx, session, task)
	if err != nil {
		_ = output.WriteEvent(ctx, diagnostic, []byte("factory evidence: cannot read the selected checkpoint. Check the session, task and local loop storage.\n"))
		return 1
	}
	if compare {
		r.CompareCheckout(ctx, ".")
	}
	var data []byte
	if machine {
		data, err = json.Marshal(r)
		if err != nil {
			_ = output.WriteEvent(ctx, diagnostic, []byte("factory evidence: cannot encode the report\n"))
			return 1
		}
		data = append(data, '\n')
	} else {
		code := "unknown"
		if r.ExitCode != nil {
			code = strconv.Itoa(*r.ExitCode)
		}
		data = append(data, evidenceDetails(r)...)
		data = fmt.Appendf(data, `Last recorded check: %s (exit %s)
Diagnostic: %s
Loop: %s / %s / %s
Uncertain ownership: %t

Pre-check HEAD: %s
Source SHA-256: %s
Source at check vs. loop start: %s

Unknown: %s
%s
Next step: %s
`, r.Outcome, code, r.Diagnostic, r.Harness, r.Mode, r.Status, r.Uncertain, r.Head, r.Source, r.SinceStart, strings.Join(r.Unknowns, ", "), r.Scope, r.NextStep)
	}
	if output.WriteEvent(ctx, out, data) != nil {
		return 1
	}
	return 0
}

func evidenceDetails(r loop.EvidenceReport) string {
	var text strings.Builder
	if r.Requirement != "" {
		fmt.Fprintf(&text, "Requirement: %s\n", r.Requirement)
		if c := r.Changes; c != nil {
			fmt.Fprintf(&text, "Git entries at check: %d staged, %d unstaged, %d untracked\n", c.Staged, c.Unstaged, c.Untracked)
		} else {
			text.WriteString("Git entries at check: unknown\n")
		}
	}
	if r.Comparison != "" {
		fmt.Fprintf(&text, "Current HEAD and source: %s\n", r.Comparison)
	}
	return text.String()
}
