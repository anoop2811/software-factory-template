# Show a reviewer what was checked

**Spec 008 · Draft for review · Codex · 2026-12-30 · Tier 1 (permanent human review)**

## 1. Overview

Give a developer one reviewable account of the requirement, changes and
observed checks for a task. Start with an existing local loop checkpoint.
Preserve gaps when a run predates richer evidence. Target v0.5.0.

## 2. Problem

A passing command alone cannot show which code it checked. An unchanged
commit can hide working tree changes. Raw loop status can contain private
commands and task identifiers. Reviewers need a narrower record and a clear
distinction between the check result and the current state of the project.

## 3. User Stories

- When handing off a fix, I can show the last recorded check and its inputs.
- When a check fails, I can identify the failure category and decide what to inspect.
- As a reviewer, I can see which requirement and changes the evidence covers
  and what I must confirm independently.

## 4. Acceptance Criteria

1. Inspect a real manual failure and success, plus a bounded run. Report
   the most recent recorded check for exactly one session and task. Retain
   its own pre-check HEAD and source digest even after a subsequent edit.
2. Show missing, malformed or contradictory evidence as unknown. Never fall
   back to an earlier success when the latest check is unusable. Distinguish
   a check from the loop lifecycle, including active or uncertain ownership.
3. Keep the same facts in text and JSON. Reject invalid selectors, unsafe
   storage and absent checkpoints without disclosing private input or
   creating state. Include a next step and the limits of the report.
4. Bind an explicit requirement reference and change summary to a recorded
   check. Distinguish a confirmed match from drift or unavailable comparison,
   including changed source with the same HEAD.
5. In the private Console, investigate a failed check inline and compare the
   changes behind two observations with keyboard access and explicit gaps.

## 5. Functional Requirements

Read the selected checkpoint using the existing validated store. Use the
check entry's snapshot, never the latest run snapshot as a substitute. Compare
the captured source digest with the run baseline. This indicates a difference
in fingerprinted contents and cannot identify a file, author or cause.
Show only recognized outcomes, exit codes, diagnostic labels and well-formed
identities. A zero exit belongs to that command alone. The report is historical,
unauthenticated and cannot grant an approval.

## 6. Non-Functional Requirements

From an ordinary Git root, the initial report reads local state without
executing Git, project code, checks or models. No writes, network, history
sync or new dependencies. Omit identifiers supplied as selectors, paths,
commands, output, prompts, free text and arbitrary extensions. Revision and
source hashes are intentional disclosures. Review them before sharing.

## 7. Data Model

Schema 1 identifies mode, harness, checkpoint status and uncertainty. Include
check outcome, nullable exit code, diagnostic, HEAD, source digest, comparison
with the baseline, next step and unknowns. Use fixed vocabulary for missing
facts. Reading old checkpoints never upgrades or repairs them.

## 8. API Contract

`factory evidence --session SESSION --task TASK [--json]`

Require both selectors exactly once. Exit 0 for a report, including a failed
check. Exit 2 for invalid arguments and 1 for unavailable evidence or output
failure. The initial report leaves requirement coverage, the file diff and
current checkout freshness unknown. Preserve existing loop status behavior.

### Bind a check and compare it with this checkout

- `factory loop run ... --requirement SHIP-50` accepts one optional public
  reference with the same grammar as task IDs. Retain it for each check
  and on resume. Never relabel an old check or add the ID to a model prompt.
- Under that opt-in, capture Git status entries between the stable snapshot
  reads. Count staged, unstaged and untracked entries outside `.factory`.
  A path can contribute to both tracked columns. Count renames as removal
  and addition. Keep the reference if the counts are unavailable. Never
  replace a missing observation with a zero or a later observation.
- The schema 1 report adds an optional `requirement` ID, `changes` counts
  and `comparison`. Only the explicitly supplied ID is for disclosure.
  A reference records intent and cannot establish requirement coverage.
- `factory evidence --session SESSION --task TASK --compare [--json]`
  in a trusted checkout compares the recorded HEAD and source fingerprint
  to a fresh stable observation. Return `match`, `drift` or `unavailable`.
  Handle same-commit changes, absent identities and failed probes. Never
  substitute live counts for historical ones or rerun a check. Comparison
  says nothing about index contents, ignored inputs or the check's validity.
  Omit the comparison when it was not requested.

### Investigate and compare in the private Console

- Select any of up to five recent observations per task, newest first.
  Show the outcome, exit or signal, elapsed time, a diagnostic clue when
  available and an inspection step. Skip review and invocation entries.
  Preserve a gap for malformed or unrecognized observations. Withhold
  attribution and counts without a usable pre-check identity.
- Keep one observation in the tab and choose another, including a different
  session or task. Make selection, comparison and clearing keyboard accessible.
  Clear a kept choice if either window changes or disappears on refresh.
- Show each side's session, task, reference and recorded counts. Compare
  complete HEAD and source identities separately. A missing value cannot
  establish equality. Distinguish a changed source under the same commit.
  Never claim a file diff, current checkout match or requirement coverage.
- Use only the existing private snapshot. No raw output, new persistent
  history, URL parameters, Git probes or additional check executions.

## 9. Out of Scope

Uploading artifacts, publishing PR comments, live CI lookups, signing,
automatic recovery, new agent calls or treating command success as proof of
business correctness.

## 10. Open Questions

None for this milestone. File-level disclosure would need a separate decision.

## 11. Decision Record

Decision 239 defines private Console comparison and its disclosure limits.
Decision 238 defines opt-in evidence capture and comparison.
Decision 236 starts with a narrow historical view. See docs/FEATURE_ROADMAP.md:27
and internal/loop/manual_run.go:347.

## 12. Success Metrics

Count three equally weighted milestones, rounded to the nearest percent,
separately from spec approval and release. The historical CLI covers criteria
1–3 (33%). Requirement and change binding adds criterion 4 (67%). Console
investigation and comparison add criterion 5 (100%).
