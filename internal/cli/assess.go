package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/anoop2811/software-factory-template/internal/output"
	"github.com/anoop2811/software-factory-template/internal/readiness"
)

// The parent Cobra command owns dispatch. Admit only documented arguments,
// including on completion/debug paths. specs/006-project-readiness.md:100
func runAssess(ctx context.Context, args []string, out, diagnostic io.Writer) int {
	const usage = "Usage: factory assess [--json] | factory assess --help\n"
	machine := len(args) == 1 && args[0] == "--json"
	switch {
	case len(args) == 1 && (args[0] == "--help" || args[0] == "-h"):
		if output.WriteEvent(ctx, out, []byte(usage+"Inspect a Git root before setup without writing files, running tests or calling a model.\n  --json  Print the same findings and suggested steps as schema version 1 JSON.\n")) != nil {
			return 1
		}
		return 0
	case len(args) != 0 && !machine:
		_ = output.WriteEvent(ctx, diagnostic, []byte(usage))
		return 2
	}
	report, err := readiness.Inspect(ctx)
	if err == nil {
		var data []byte
		if machine {
			data, err = json.Marshal(report)
			data = append(data, '\n')
		} else {
			data = assessmentText(report)
		}
		if err == nil {
			err = output.WriteEvent(ctx, out, data)
		}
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
	fmt.Fprintf(&text, "Project evidence (schema %d)\n%s\nCoverage: %s\n\n", r.Version, r.Scope, r.Coverage)
	for _, f := range r.Findings {
		result := "unknown (" + f.Reason + ")"
		switch f.Status {
		case readiness.Present:
			result = "found"
		case readiness.Absent:
			result = "none found in scope"
		}
		fmt.Fprintf(&text, "  %s — %s", f.Label, result)
		if f.Label != f.Evidence {
			fmt.Fprintf(&text, " [%s]", f.Evidence)
		}
		fmt.Fprintln(&text)
	}
	fmt.Fprintln(&text, "\nNo tests or workflows were run. Results and other CI systems are unknown.")
	fmt.Fprintln(&text, "Settings and installation files do not prove a working runtime or active hooks.")
	for i, a := range r.Actions {
		heading := "Also worth checking"
		if i == 0 {
			heading = "Next step"
		}
		fmt.Fprintf(&text, "\n%s\n%s\n%s\n%s\n", heading, a.Description, a.Impact, a.Guide)
	}
	return text.Bytes()
}
