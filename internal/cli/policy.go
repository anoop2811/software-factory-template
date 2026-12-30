package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/anoop2811/software-factory-template/internal/output"
	"github.com/anoop2811/software-factory-template/internal/policy"
)

// The parent Cobra command owns dispatch. specs/007-policy-explorer.md:60
func runPolicy(ctx context.Context, args []string, out, diagnostic io.Writer) int {
	const usage = `Usage: factory policy --harness CLIENT --role ROLE --action ACTION --path RELATIVE_PATH [--json]
  CLIENT  codex, claude, opencode
  ROLE    implementer, spec-writer, refactorer, reviewer, wiki-maintainer, unset
  ACTION  edit, write, apply_patch, shell
`
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		if output.WriteEvent(ctx, out, []byte(usage+"Preview a test edit at the Git root. Predictions never authorize edits.\n")) != nil {
			return 1
		}
		return 0
	}
	scenario, machine := policyArgs(args)
	if !scenario.Valid() {
		_ = output.WriteEvent(ctx, diagnostic, []byte("factory policy: invalid arguments. Supply each required flag once with a listed value and a clean relative path.\n"+usage))
		return 2
	}
	r, err := policy.Preview(ctx, scenario)
	if err != nil {
		_ = output.WriteEvent(ctx, diagnostic, []byte("factory policy: run from a Git root with a local .git directory\n"))
		return 1
	}
	var data []byte
	if machine {
		data, err = json.Marshal(r)
		if err != nil {
			return 1
		}
		data = append(data, '\n')
	} else {
		data = fmt.Appendf(nil, "Test edit preview (%s / %s / %s)\nPrediction: %s\n%s\nNext step: %s\nScope: %s\n", r.Harness, r.Role, r.Action, r.Prediction, r.Reason, r.NextStep, r.Scope)
	}
	if output.WriteEvent(ctx, out, data) != nil {
		return 1
	}
	return 0
}

func policyArgs(args []string) (policy.Scenario, bool) {
	var s policy.Scenario
	fields := map[string]*string{"--harness": &s.Harness, "--role": &s.Role, "--action": &s.Action, "--path": &s.Path}
	machine := false
	for len(args) > 0 {
		if args[0] == "--json" && !machine {
			machine = true
			args = args[1:]
			continue
		}
		dest, ok := fields[args[0]]
		if !ok || len(args) < 2 {
			return policy.Scenario{}, false
		}
		*dest = args[1]
		delete(fields, args[0])
		args = args[2:]
	}
	return s, machine
}
