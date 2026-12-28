# Assess a project before adopting Factory

**Spec 006 · Approved for implementation · F16, UX1 and UX2 · Codex · 2026-12-27 · Tier 1 (permanent human review)**

## 1. Overview

Let a developer inspect a Git checkout with the global CLI before running
`init`. Show the evidence for existing practices and the first safe action.
The CLI and a dedicated read-only Console view share the same assessment.
These interfaces are proposed for v0.5.0. They are unavailable in v0.4.2.

## 2. Problem

A developer with working tests and CI wants to know what Factory could add
before changing shared files. A new project may have no tests yet. A private
experiment must leave no trace in the checkout. The installed `doctor`
diagnoses Factory configuration. The current Console inspects managed runs.
Neither is a pre-adoption inventory.

## 3. User Stories

- Starting from an empty Git repository, I want one practical first step.
- Joining an established team, I want to reuse its tests and CI.
- Evaluating privately, I want to see which actions would write files or
  use a model before deciding whether to take them.
- Using a team installation, I want to find the existing health checks
  without replacing configuration or assuming a client loaded its hooks.

## 4. Acceptance Criteria

Exercise these behaviors outside-in with Ginkgo and Gomega against a compiled CLI.

1. An empty Git root without a commit yields a valid report and suggests
   defining one observable behavior. No setup prompt, agent or file is created.
2. Exercise root Go (`go.mod`), Node (`package.json`), TypeScript (`tsconfig.json`)
   and Java (`pom.xml`) indicators separately and together, with and without
   tests and a GitHub Actions workflow. Assert each observation independently.
   Suggest inspecting existing tests where present. A manifest alone cannot
   establish a framework, a passing suite, a CI run or an active client.
3. A checkout with matching Factory markers suggests the installed-project path.
   A partial installation prompts inspection before setup. Test Codex, Claude
   Code and OpenCode configurations independently, including mixed presence.
4. An unreadable, linked, oversized or unexamined input yields an explicit
   unknown for the affected check. Preserve independent findings and show
   the reason before recommending changes. Never display fixture secrets.
5. The overview and CLI agree on the evidence, highest priority action and
   ordering. A developer can expand a finding with the keyboard, see why it
   matters and return to the same item. Test narrow, light and dark layouts.
6. On a dirty repository, repeated CLI inspection and Console refresh preserve
   staged, unstaged, ignored and untracked files, index, refs and timestamps of
   last modification. Both paths reject project code execution and leave no
   new files or Factory state. Fail on any network attempt by the assessment
   service or CLI. Only the UI transport may listen and serve its own browser
   on loopback. No external requests are permitted.
7. Start, refresh and stop `factory ui --assess` with and without prior usage
   history. Never start the history writer, open the SQLite store, create
   sidecars or modify existing records. Check the board still behaves normally
   on a separate, ordinary `factory ui` launch.
8. Exercise help, bad flags, a non-repository, interruption and partial reports.
   Compare schema version, findings and ordered actions across JSON, text and UI.
   Confirm the existing Console's access protections also apply in this mode.

## 5. Functional Requirements

Use bounded static inspection. Start with root Go, Node/TypeScript and Java
manifest indicators, conventional test paths, GitHub Actions workflow paths,
Factory markers and the three clients' configuration paths. Reuse existing
safe readers and pack metadata where appropriate. Report the inspection scope.
A package manifest alone cannot establish a framework or a working test command.
Unsupported layouts and providers remain unknown.

UX1 groups evidence by project, tests, CI and agent setup. UX2 shows up to
three next actions with all remaining findings accessible. Prioritize incomplete
inspection or conflicting setup, then opportunities to reuse existing checks,
then optional adoption. Break ties by stable finding ID. Each action explains
the observation, its consequence, how to inspect it, and whether following the
suggestion would change shared files, run code or incur model costs. Absence
of Factory is never itself a failure. Do not assign a readiness percentage.

## 6. Non-Functional Requirements

Require no credentials, external service, provider, runtime installation in the
checkout or SQLite writes. Never invoke repository code, hooks, dependency
managers, tests or model clients. Do not follow links or traverse submodules.
Bound file counts, sizes and elapsed time. Document and test limits, exclusions
and cancellation. Keep raw file bodies, environment values, private paths and
arbitrary commands out of reports. Treat displayed text as untrusted.

## 7. Data Model

Use a versioned, in-memory report containing scope, coverage, findings and
ordered action IDs. Each finding has a stable ID, category, observation
(present, absent within inspected scope, unknown), reason, safe evidence
reference and optional action. Use only approved repository-relative evidence
labels. An action has an explanation, impact and guide destination. Persist
neither the report nor a task record by default.

## 8. API Contract

Proposed Cobra entry points are `factory assess [--json]` and
`factory ui --assess` at a Git root. Help reads no project data. Exit 0 for
a completed report including partial observations or a clean UI shutdown,
2 for invalid arguments and 1 for startup or assessment failure, including
a missing Git root. JSON uses schema version 1 and keeps diagnostics
on stderr. The CLI and UI use one Go service. Use a separate read-only
Console mode to avoid starting the normal history writer. Preserve the
loopback, capability, host, caching and origin protections of Spec 004.
Existing `ui`, `doctor`, `init`, CI and their defaults stay unchanged.

## 9. Out of Scope

No automatic setup, repair, remote CI lookup, policy simulation, scored
maturity ranking, command execution, team export or per-module check selection.
F1 owns simulation and F18 owns monorepo execution. The inbox offers guidance
only. A later write action needs a separate authorization design.

## 10. Open Questions

### Inspection scope and limits

The first CLI slice accepts ordinary Git roots with a local `.git` directory,
regular `HEAD` and local `objects` and `refs` directories. Linked worktrees
and other Git layouts need separate support. Use metadata only. Inspect the
four root names in criterion 2 and direct `.github/workflows/*.yml` or
`*.yaml` entries. Search for `*_test.go`, `*.test.*` or `*.spec.*` with
js/jsx/ts/tsx extensions, and Java names ending in Test, Tests, IT or ITCase
before `.java`. Skip nested Git checkouts and directories named `.git`,
`.factory`, `node_modules`, `vendor`, `target`, `build`, `dist` or `coverage`.

Allow 512 direct entries inside the workflows directory. Count all names,
including non-YAML files. Allow 20,000 entries across the test search down
to 12 directory levels. Stop each search on the first confirmed match.
After validating the Git root, share a two-second budget across all searches.
Check it between filesystem operations. A link, special file, directory or
metadata error, missing read permission, exhausted limit or matching file
over 1 MiB makes an inconclusive search unknown. Keep confirmed matches.
A deadline or entry limit that stops the search takes priority over individual
path errors. Caller cancellation aborts either stage. See Decision 228.

## 11. Decision Record

- [Decision 227](../docs/DECISION_LOG.md#decision-227-2026-12-27-utc--prioritize-developer-tasks-and-their-user-experience)
  and the [delivery order](../docs/FEATURE_ROADMAP.md#delivery-order) establish
  scope and ordering. See docs/DECISION_LOG.md:10243 and docs/FEATURE_ROADMAP.md:25.
- The existing Console contract in specs/004-factory-console.md:42 and
  specs/004-factory-console.md:57 governs privacy and access.

## 12. Success Metrics

Track four equal, independently accepted slices. Start at 0% implementation.
Drafting or approving this spec earns no implementation credit.

| Cumulative | Acceptance boundary |
|---|---|
| 25% | Empty and established checkouts, Go, Node, TypeScript and Java indicators, tests, CI and CLI safety fixtures |
| 50% | Installed and mixed-client cases, incomplete evidence, stable ordering and JSON parity |
| 75% | UX1 project health overview with the same evidence and private read-only access |
| 100% | UX2 action inbox, accessible navigation, end-to-end parity, user guide and website examples |

Safety checks apply to each slice. Demonstrate that a developer can find the
next step without repository changes or model calls. Record released availability
separately from implementation progress.
