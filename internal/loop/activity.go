package loop

import (
	"encoding/json"
	"time"
)

// Activity omits free text, prompts, evidence commands and process identifiers.
// specs/004-factory-console.md:44.
type Activity struct {
	CheckPosition int             `json:"checkPosition,omitempty"`
	Checks        []CheckEvidence `json:"checks,omitempty"`
	Session       string          `json:"session"`
	Task          string          `json:"task"`
	Harness       string          `json:"harness"`
	Mode          string          `json:"mode"`
	Status        string          `json:"status"`
	Phase         string          `json:"phase"`
	Outcome       string          `json:"outcome"`
	Started       string          `json:"started"`
	Attempts      string          `json:"attempts"`
	Seconds       json.Number     `json:"seconds"`
	Uncertain     bool            `json:"uncertain"`
}

// An active run normally has a child. A retained PID after it ends is uncertain.
func uncertainOwnership(row map[string]any) bool {
	return row["uncertain"] == true || (row["status"] != "active" && row["process_pid"] != nil)
}

// Activity includes only recognized phase and outcome labels from validated
// checkpoints. Unknown free-form strings cannot become instructions in the UI.
func (h History) Activity() []Activity {
	runs, _ := h.data["runs"].([]any)
	result := make([]Activity, 0, len(runs))
	for _, entry := range runs {
		r := entry.(map[string]any)
		a := Activity{
			Session: r["session"].(string), Task: r["task"].(string), Harness: r["harness"].(string),
			Status: r["status"].(string), Mode: r["mode"].(string), Uncertain: uncertainOwnership(r),
			Seconds: r["elapsed_seconds"].(json.Number), Attempts: r["attempts"].(json.Number).String(),
			Phase: "unknown", Outcome: "unknown",
		}
		a.Checks, a.CheckPosition = recentChecks(r, a.Harness)
		if start, err := time.Parse(time.RFC3339, r["started_at"].(string)); err == nil {
			a.Started = start.UTC().Format(time.RFC3339)
		}
		switch phase := r["phase"].(string); phase {
		case "starting", "implementer", "reviewer", "check", "finished":
			a.Phase = phase
		}
		switch outcome := r["outcome"].(string); outcome {
		case "running", "approved", "manual_failed", "manual_passed", "handoff", "interrupted", "attempt_limit", "no_progress", "repeated_failure":
			a.Outcome = outcome
		}
		result = append(result, a)
	}
	return result
}
