package loop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/anoop2811/software-factory-template/internal/budget"
)

// specs/008-verification-evidence.md:78
const requirementKey = "factory_requirement_v1"

// ChangeCounts are individual Git status columns. A tracked path can be
// staged and unstaged at once. No path leaves the probe.
type ChangeCounts struct {
	Staged    int `json:"staged"`
	Unstaged  int `json:"unstaged"`
	Untracked int `json:"untracked"`
}

func (m *manualInvocation) checkSnapshot(ctx context.Context) (Fingerprint, string, map[string]any, error) {
	id, _ := m.row[requirementKey].(string)
	if !budget.ValidSessionID(id) {
		before, err := m.fresh(ctx, nil)
		return before, "", nil, err
	}
	// Bracket the observation with the normal two stable reads. Missing
	// counts must not suppress a check or be confused with a clean tree.
	var changes map[string]any
	i := inspector{betweenSnapshots: func(ctx context.Context) error {
		var err error
		changes, err = observeChanges(ctx, m.controller.root, m.request.Environment, 10*time.Second)
		return err
	}}
	before, err := m.freshUsing(ctx, nil, i.stableSnapshot)
	return before, id, changes, err
}

func observeChanges(ctx context.Context, root string, environment map[string]string, allowance time.Duration) (map[string]any, error) {
	raw, code, err := probe(ctx, environment, allowance, []string{"git", "-C", root, "--no-optional-locks", "-c", "core.fsmonitor=false", "status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all", "--ignore-submodules=all"}, nil)
	// A cleanly exited Git command may report unsupported status.
	// A supervision failure must stop the loop. docs/adr/0093-runtime-transition-guard.md:119
	if errors.Is(err, errProbeTimeout) {
		return nil, ctx.Err()
	}
	if err != nil || code != 0 {
		return nil, err
	}
	counts, ok := statusCounts(raw)
	if !ok {
		return nil, nil
	}
	return map[string]any{"staged": json.Number(strconv.Itoa(counts.Staged)), "unstaged": json.Number(strconv.Itoa(counts.Unstaged)), "untracked": json.Number(strconv.Itoa(counts.Untracked))}, nil
}

// Git porcelain v1 -z with rename detection disabled. Reject unmerged,
// malformed and unknown entries rather than claiming a partial count.
func statusCounts(raw []byte) (ChangeCounts, bool) {
	var counts ChangeCounts
	for len(raw) > 0 {
		end := bytes.IndexByte(raw, 0)
		if end < 4 || raw[2] != ' ' {
			return ChangeCounts{}, false
		}
		xy, path := string(raw[:2]), string(raw[3:end])
		raw = raw[end+1:]
		if path == ".factory" || strings.HasPrefix(path, ".factory/") {
			continue
		}
		switch xy {
		case "??":
			counts.Untracked++
		case "M ", "T ", "A ", "D ":
			counts.Staged++
		case " M", " T", " D", " A":
			counts.Unstaged++
		case "MM", "MT", "MD", "TM", "TT", "TD", "AM", "AT", "AD":
			counts.Staged++
			counts.Unstaged++
		default:
			return ChangeCounts{}, false
		}
	}
	return counts, true
}

func (r *EvidenceReport) readBinding(entry map[string]any, requirement any) {
	id, _ := requirement.(string)
	if !budget.ValidSessionID(id) || entry[requirementKey] != id || r.Head == "unknown" {
		return
	}
	r.Requirement = id
	raw, _ := entry["changes"].(map[string]any)
	if len(raw) != 3 {
		return
	}
	var counts ChangeCounts
	for name, dest := range map[string]*int{"staged": &counts.Staged, "unstaged": &counts.Unstaged, "untracked": &counts.Untracked} {
		n, ok := raw[name].(json.Number)
		if !ok {
			return
		}
		// Staged deletions can exceed the number of paths left in the tree.
		v, err := strconv.ParseUint(n.String(), 10, 31)
		if err != nil {
			return
		}
		*dest = int(v)
	}
	r.Changes = &counts
}

// Check under the loop lock before making a stopped record active. A
// row-level extension alone cannot opt an old run into status capture.
func consistentRequirement(row map[string]any) bool {
	value, bound := row[requirementKey]
	id, ok := value.(string)
	if bound && (!ok || !budget.ValidSessionID(id)) {
		return false
	}
	found := false
	entries, ok := row["evidence"].([]any)
	if !ok {
		return false
	}
	for _, raw := range entries {
		entry, _ := raw.(map[string]any)
		if entry["kind"] != "check" {
			continue
		}
		found = true
		ref, present := entry[requirementKey]
		if present != bound || (present && ref != id) {
			return false
		}
	}
	return !bound || found
}
