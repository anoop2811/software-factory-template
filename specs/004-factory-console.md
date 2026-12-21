# Inspect work in the Factory Console

**Spec 004 · Read-only console and local history approved · Codex · 2026-12-20 · Tier 1**

## 1. Overview

Inspect managed activity in the current checkout across Codex, Claude Code and OpenCode.
Start with the task that needs attention. Keep context delivery separate from verification.

## 2. Problem

A developer currently correlates per-task checkpoint queries with a separate invocation ledger.
A stopped loop may need intervention even when its last model invocation exited successfully.

## 3. User Stories

- As a developer I can locate a task across sessions and see the recorded harness and role.
- As a reviewer I can tell an interrupted handoff from a finished invocation and inspect context metadata.
- As a maintainer I can use an offline checkout without enabling a model provider.

## 4. Acceptance Criteria

1. Given an empty checkout, opening and refreshing the default console leaves storage absent.
2. Given overlapping task IDs, selecting a session shows only its own attempts and checkpoint.
3. Given a stopped or uncertain checkpoint, show the recorded state and a safe inspection step.
4. Given invalid storage, warn about the source and retain the independent source's task states and inspection commands.
5. Given an unrelated web origin, missing capability or write request, disclose no records.
6. Given interruption, stop serving and exit without starting or canceling any work.

## 5. Functional Requirements

Group by session and task. Distinguish budget activity from loop progress. Expose the latest
recorded phase, outcomes, attempts, elapsed time and available cost estimates. Mark unreported
cost unknown. Show context delivery status, payload size and digest when present. Permit
inspection of earlier invocations without changing the current selection on refresh.

Lead with the reason for attention, the next step and a copyable read-only
command. Use swimlanes by session or harness and distinct columns for attention,
recorded activity and local completion. Follow system appearance initially and
offer explicit light and dark modes. Hide commands for filtered-out tasks. Never execute commands from the page.

## 6. Non-Functional Requirements

Read through the existing non-creating owners. Render text safely. Exclude prompts, responses,
commands, PIDs, arbitrary extensions and private paths. Bind IPv4 loopback only. Use a new
capability on each launch, strict host validation, no cross-origin reads and no caching.
Use local assets. Pause automatic polling in hidden tabs. Bound simultaneous snapshot reads.

## 7. Data Model

Project schema 1 budget records and loop checkpoints separately. Each is a snapshot with
independent availability. They can change between reads. An active record cannot establish
process liveness. A local pass establishes neither current source freshness nor merge readiness.

## 8. API Contract

`factory ui` prints a local URL and serves until interrupted. `--help` starts nothing.
Reject operands and unknown flags with exit 2. Startup failure exits 1. The browser reads
a private, version-local projection. Existing automation should keep using documented CLI JSON.

Show task guidance and evidence alongside the board. A local usage view must
distinguish attempts within a role from role handoffs, count unsuccessful
invocations separately and link back to the task. Sum elapsed time for ended
invocations only. Expose only the input and output token counters as exact
decimal strings when present. Label estimate and token coverage. No billing,
productivity or time-saved claims.

### Local history and diagnostics

Import completed budget invocations by default after a budget run or bounded
loop publishes a result, and at console startup and every 30 seconds. Use
bounded best-effort work outside admission and checkpoint ownership. Keep
the current UTC date and 89 prior dates by start time. FACTORY_HISTORY_DAYS
accepts 1–365 dates. Zero or invalid settings disable SQLite for that process.
The --no-history flag disables it for the console alone. Empty checkouts stay
empty. Reconcile eligible ledger rows when re-enabled and after missed writes.
Deduplicate corrections, omit undated and future days and preserve rotated
records. Exclude active runs and manual checks from daily invocation counts.

Store only a run ID digest, UTC day, harness, outcome, elapsed time, nullable
estimated USD and optional exact input and output counters in the private
.factory/telemetry.sqlite database. Report daily totals with independent
coverage. Preserve prior images without token fields. Reject corruption or
foreign schemas. A failed sync leaves live data and exit codes intact.
Browser GETs never write. Stop all recorders before removing the database.

Show up to five recent check outcomes. Keep outcomes with missing durations
and show available exit codes or signals. A supervisor timeout establishes a
deadline. Allow only known diagnostic categories from bounded check output.
Never expose arbitrary diagnostics, paths, commands or unrecognized extensions.
Distinguish missing evidence from a passing check. Preserve older checkpoints.
Use the first matching category in priority order (missing command, permission
denied, build failure, test failure, deadline). A signal cannot prove causality.

## 9. Out of Scope

No agent execution, approvals, raw logs, generic terminal observation, tracker synchronization, CI
queries, automatic merging or persistent service. The existing metrics report remains separate.

## 10. Open Questions

Which harnesses can emit reliable activity events beyond managed run boundaries?
Which independent observers can establish check results on a particular revision?

## 11. Decision Record

Decision 207. Adapt the handoff and trust boundaries in the maintainer-supplied verified-changes
proposal. Defer its new work-order schema, proof engine and coordinator. See [budgets](../docs/BUDGETS.md),
[loops](../docs/LOOPS.md) and [role-specific context](003-task-context-and-skills.md).

Decision 209 revises Decision 208 to default local history and inline check evidence. Test re-import, retention, rotation
and failed sync independently from the live view.

## 12. Success Metrics

Require all six scenarios on the compiled command and test the UI with a populated and an
empty checkout. Track installed qualification separately. No developer productivity claim.
