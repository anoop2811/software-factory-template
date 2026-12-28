package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/anoop2811/software-factory-template/internal/output"
	"github.com/anoop2811/software-factory-template/internal/readiness"
)

// The parent Cobra command owns dispatch. Admit only documented arguments,
// including on completion/debug paths. specs/006-project-readiness.md:100
func runAssess(ctx context.Context, args []string, out, diagnostic io.Writer) int {
	const usage = "Usage: factory assess [--help]\n"
	switch {
	case len(args) == 1 && (args[0] == "--help" || args[0] == "-h"):
		if output.WriteEvent(ctx, out, []byte(usage+"Inspect a Git root before setup without writing files, running tests or calling a model.\n")) != nil {
			return 1
		}
		return 0
	case len(args) != 0:
		_ = output.WriteEvent(ctx, diagnostic, []byte(usage))
		return 2
	}
	report, err := readiness.Inspect(ctx)
	if err == nil {
		err = output.WriteEvent(ctx, out, assessmentText(report))
	}
	if err != nil {
		notice, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = output.WriteEvent(notice, diagnostic, []byte(fmt.Sprintf("factory assess: %v\n", err)))
		return 1
	}
	return 0
}

func assessmentText(r readiness.Report) []byte {
	var text bytes.Buffer
	fmt.Fprintf(&text, "Project evidence\n%s\n\n", r.Scope)
	for _, f := range r.Findings {
		result := "unknown (" + f.Reason + ")"
		switch f.Status {
		case readiness.Present:
			result = "found"
		case readiness.Absent:
			result = "none found in scope"
		}
		fmt.Fprintf(&text, "  %s — %s\n", f.Label, result)
	}
	fmt.Fprintln(&text, "\nNo tests or workflows were run. Results and other CI systems are unknown.")
	fmt.Fprintf(&text, "\nNext step\n%s\n", r.Next.Description)
	fmt.Fprintln(&text, "No project edits, code execution or model calls needed for this step.")
	fmt.Fprintf(&text, "https://softwareaifactory.sh/docs/%s\n", r.Next.Guide)
	return text.Bytes()
}
