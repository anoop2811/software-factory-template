package loop

import (
	"context"
	"regexp"
)

// EvidenceReport is an allowlist, never a serialized checkpoint.
// specs/008-verification-evidence.md:44
type EvidenceReport struct {
	Version    int      `json:"version"`
	Mode       string   `json:"mode"`
	Harness    string   `json:"harness"`
	Status     string   `json:"status"`
	Uncertain  bool     `json:"uncertain"`
	Outcome    string   `json:"outcome"`
	ExitCode   *int     `json:"exit_code"`
	Diagnostic string   `json:"diagnostic"`
	Head       string   `json:"head"`
	Source     string   `json:"source_sha256"`
	SinceStart string   `json:"since_start"`
	Unknowns   []string `json:"unknowns"`
	Scope      string   `json:"scope"`
	NextStep   string   `json:"next_step"`
}

// Evidence uses only the chosen record. Never run a new inspection or copy
// the run's final snapshot into the historical check.
func (s *Store) Evidence(ctx context.Context, session, task string) (EvidenceReport, error) {
	history, err := s.Read(ctx)
	if err != nil {
		return EvidenceReport{}, err
	}
	record, err := history.Lookup(ctx, session, task)
	if err != nil {
		return EvidenceReport{}, err
	}
	row := record.data
	r := EvidenceReport{
		Version: 1, Mode: row["mode"].(string), Harness: row["harness"].(string), Status: row["status"].(string),
		Uncertain: uncertainOwnership(row),
		Outcome:   "unknown", Diagnostic: "unknown", Head: "unknown", Source: "unknown", SinceStart: "unknown",
		Unknowns: []string{"requirement coverage", "file diff", "current checkout match"},
		Scope:    "Historical local checkpoint. No check was rerun. This record is editable and cannot authorize a merge.",
	}
	entries := row["evidence"].([]any)
	for i := len(entries) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return EvidenceReport{}, err
		}
		item, _ := entries[i].(map[string]any)
		switch item["kind"] {
		case "review", "invocation":
			continue
		case "check":
			r.readCheck(item, row["baseline"])
		}
		// Never promote an older success past a malformed or unfamiliar entry.
		break
	}
	r.NextStep = r.guidance()
	return r, ctx.Err()
}

var commitID = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
var sourceID = regexp.MustCompile(`^[0-9a-f]{64}$`)

func evidenceSnapshot(value any) (Fingerprint, bool) {
	snap, ok := fingerprint(value)
	return snap, ok && commitID.MatchString(snap.Head) && sourceID.MatchString(snap.Source) && sourceID.MatchString(snap.Safety)
}

func (r *EvidenceReport) readCheck(entry map[string]any, baseline any) {
	// Older entries can omit labels, but explicit conflicts cannot be
	// attributed to this run. internal/loop/manual_run.go:334
	if h, present := entry["harness"]; present && h != r.Harness {
		return
	}
	if role, present := entry["role"]; present && role != "deterministic" {
		return
	}
	if snap, ok := evidenceSnapshot(entry["snapshot"]); ok {
		if base, valid := evidenceSnapshot(baseline); valid {
			// internal/loop/manual_run.go:198
			if base.Head != snap.Head || base.Safety != snap.Safety {
				return
			}
			r.SinceStart = "changed"
			if base.Source == snap.Source {
				r.SinceStart = "unchanged"
			}
		}
		r.Head, r.Source = snap.Head, snap.Source
	}
	check, ok := recordedCheck(entry)
	if !ok {
		return
	}
	// A timeout can race a normal exit. A failed launch has no child
	// status. internal/native/execute.go:299, internal/native/execute.go:348
	if entry["exit_code"] != nil && (check.ExitCode == nil || check.Outcome == "launch_error") {
		return
	}
	if check.Outcome == "completed" || check.Outcome == "failed" {
		if check.ExitCode == nil || (check.Outcome == "completed") != (*check.ExitCode == 0) {
			return
		}
	}
	r.Outcome, r.ExitCode = check.Outcome, check.ExitCode
	if check.Diagnostic != "" {
		r.Diagnostic = check.Diagnostic
	}
}

func (r EvidenceReport) guidance() string {
	switch {
	case r.Status == "active" || r.Uncertain:
		return "Inspect loop status and process ownership before starting another run."
	case r.Outcome == "unknown" || r.Head == "unknown":
		return "The check record is incomplete. Inspect local loop status before relying on it."
	case r.Outcome == "completed":
		return "Compare the change with the requirement and confirm independent checks on the revision under review."
	case r.Diagnostic == "test_failure":
		return "Inspect the failing assertion against the requirement before changing code."
	case r.Diagnostic == "deadline":
		return "Check where the command stalled before increasing its time limit."
	default:
		return "Inspect the configured check and its local failure output before retrying."
	}
}
