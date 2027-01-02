package loop

import (
	"bytes"
	"encoding/json"
)

// CheckEvidence is the safe subset of an extensible checkpoint entry.
// specs/004-factory-console.md:87
type CheckEvidence struct {
	Head        string        `json:"head,omitempty"`
	Source      string        `json:"source,omitempty"`
	Requirement string        `json:"requirement,omitempty"`
	Changes     *ChangeCounts `json:"changes,omitempty"`
	Outcome     string        `json:"outcome"`
	Seconds     json.Number   `json:"seconds,omitempty"`
	ExitCode    *int          `json:"exitCode,omitempty"`
	Diagnostic  string        `json:"diagnostic,omitempty"`
}

// Retain only a fixed signal, never a line of untrusted command output.
// The same allowlist applies when reading an editable checkpoint.
var checkSignals = []struct {
	label   string
	markers []string
}{
	{"command_missing", []string{": command not found", ": executable file not found"}},
	{"permission_denied", []string{": permission denied", ": Permission denied"}},
	{"build_failure", []string{"[build failed]", "error TS", "BUILD FAILURE"}},
	{"test_failure", []string{"--- FAIL:", "Summarizing 1 Failure:", "Test Suite Failed", "AssertionError:", "FAILURES!!!"}},
	{"deadline", []string{"context deadline exceeded", "panic: test timed out"}},
}

func checkSignal(output []byte) string {
	for _, signal := range checkSignals {
		for _, marker := range signal.markers {
			if bytes.Contains(output, []byte(marker)) {
				return signal.label
			}
		}
	}
	return ""
}

// Keep an unknown slot for an unreadable observation. Never move an older
// pass into its place. specs/008-verification-evidence.md:39
func recentChecks(row map[string]any, harness string) ([]CheckEvidence, int) {
	entries, _ := row["evidence"].([]any)
	var checks []CheckEvidence
	position := 0
	for i := len(entries) - 1; i >= 0 && len(checks) < 5; i-- {
		entry, _ := entries[i].(map[string]any)
		r := EvidenceReport{Harness: harness, Outcome: "unknown"}
		switch entry["kind"] {
		case "review", "invocation":
			continue
		case "check":
			r.readCheck(entry, row)
		}
		// Identical observations can shift a full window without changing its values.
		if position == 0 {
			position = i + 1
		}
		check := CheckEvidence{
			Outcome: r.Outcome, ExitCode: r.ExitCode, Diagnostic: r.Diagnostic,
			Head: r.Head, Source: r.Source, Requirement: r.Requirement, Changes: r.Changes,
		}
		if seconds, ok := entry["duration_seconds"].(json.Number); ok && r.Outcome != "unknown" && nonnegative(seconds, false) {
			check.Seconds = seconds
		}
		checks = append(checks, check)
	}
	return checks, position
}

func recordedCheck(e map[string]any) (CheckEvidence, bool) {
	var check CheckEvidence
	switch outcome, _ := e["outcome"].(string); outcome {
	case "completed", "failed", "timeout", "interrupted", "launch_error", "output_limit":
		check.Outcome = outcome
	default:
		return CheckEvidence{}, false
	}
	// The supervisor stores a negative signal number on termination.
	// internal/native/execute.go:349. Linux supports signals through 64.
	if n, ok := e["exit_code"].(json.Number); ok {
		if code, err := n.Int64(); err == nil && code >= -64 && code <= 255 {
			value := int(code)
			check.ExitCode = &value
		}
	}
	if check.Outcome == "timeout" {
		check.Diagnostic = "deadline"
	} else if check.Outcome == "failed" {
		for _, signal := range checkSignals {
			if e["diagnostic"] == signal.label {
				check.Diagnostic = signal.label
				break
			}
		}
	}
	return check, true
}
