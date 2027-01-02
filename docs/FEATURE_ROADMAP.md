# Developer capability roadmap

**All three v0.5.0 features are implemented in development builds.** The
[assessment and action inbox](../specs/006-project-readiness.md) target v0.5.0.
The [policy explorer](../specs/007-policy-explorer.md) is complete in development builds. The [guide](https://softwareaifactory.sh/docs/#roadmap)
separates released features from upcoming work.

## Delivery order

Read down the tables. Each row is one developer outcome. Its UX items ship
with it. Use small PRs, resolve review and CI, and merge the current change
before starting the next. Release numbers are planning targets. Later groups
have no assigned version. Preserve these IDs when reporting progress.

**Status.** Unmarked items are planned. Draft means a proposal is under review.
Partial means some behavior exists but the listed outcome is incomplete.
No new item earns completion credit until its acceptance checks pass.
[Existing capabilities](#existing-capabilities-and-research) retain their
original scope and completion percentages.

### P0 · Understand your project and act on evidence

| Order | Target | Feature | User experience | First useful result |
|---|---|---|---|---|
| 1 | v0.5.0 | F16 Engineering readiness assessment | UX1 Project health overview · UX2 Prioritized action inbox | **[100% · 4 of 4 milestones](../specs/006-project-readiness.md#12-success-metrics) · unreleased.** [CLI preview](CLI.md#inspect-a-project-before-setup-unreleased) reports project, test, workflow, Factory and client files with ordered guidance in text or JSON. The [private Console overview](CLI.md#explore-project-evidence-in-the-console) shows up to three prioritized actions with impact, supporting evidence and keyboard navigation. |
| 2 | v0.5.0 | F1 Policy inspection and simulation | UX3 Interactive policy explorer | **[100% · 2 of 2 milestones](../specs/007-policy-explorer.md#12-success-metrics) · unreleased.** [Preview a test edit](CLI.md#preview-a-test-edit-unreleased) by client, role, action and path. [Compare two predictions in the Console](CLI.md#compare-two-edits-in-the-console) without running a client or recording history. |
| 3 | v0.5.0 | F7 Verification evidence bundle | UX4 Inline failure investigation · UX5 Visual change comparison | **[100% · 3 of 3 milestones](../specs/008-verification-evidence.md#12-success-metrics) · unreleased.** [Inspect the last check](CLI.md#inspect-the-last-recorded-check-unreleased), [link a requirement and check for later edits](CLI.md#link-a-requirement-and-check-for-later-edits). [Investigate a failure and compare two recorded checks](CLI.md#compare-recorded-checks-in-the-console) in the private Console. |
| 4 | v0.6.0 | F2 Human approval gates | UX6 Approval center · UX15 Local notification center | Pause before a consequential action. Show impact, request a decision and invalidate approval when the proposed change differs. |
| 5 | v0.6.0 | F9 Reusable factory playbooks | UX7 Guided task creation | Choose a bug fix, feature or review. Preview required inputs, permissions and limits before starting. |
| 6 | v0.6.0 | F11 Workflow outcome analytics | UX10 Budget and usage inspector | Compare retries, duration, reported usage and outcomes by workflow version. Show sample counts and missing data. |

### P1 · Direct the work

| Order | Target | Feature | User experience | First useful result |
|---|---|---|---|---|
| 7 | v0.7.0 | F6 Work-order execution | UX8 Live agent swimlanes · UX13 Context inspector | Inspect what each role receives, follow one [approved work order](#work-order-pilot) and prepare review evidence. |
| 8 | v0.7.0 | F4 Isolated task workspaces | Separate worktrees | Keep concurrent edits apart. Identify shared resources and disclose that worktrees do not sandbox processes. |
| 9 | v0.7.0 | F8 Workflow versioning and replay | UX9 Execution timeline | Inspect a failed step, compare inputs and preview what a retry would rerun and cost. |
| 10 | v0.8.0 | F3 Independent acceptance scenarios | Customer outcome checks | Validate behavior against scenarios maintained separately from the implementation. |
| 11 | v0.8.0 | F5 Controlled output publication | Publication preview | Review the destination, revision, content and permission before authorizing a separate publisher. |
| 12 | v0.8.0 | F21 Visual workflow designer | UX12 Visual workflow editor | Edit a versioned recipe, validate it and inspect the proposed change before saving. |

### P2 · Learn from repeated work

| Order | Target | Feature | User experience | First useful result |
|---|---|---|---|---|
| 13 | v0.9.0 | F10 Continuous improvement recommendations | UX11 Project improvement recommendations | Turn a recurring failure into a suggested check or lesson. Show supporting runs and require human acceptance. |
| 14 | v0.9.0 | F18 Monorepo-aware execution | Affected component preview | Explain which modules, language packs and checks apply. Use broader checks when impact is uncertain. |
| 15 | v0.9.0 | F14 Sampled quality evaluation | UX14 Agent comparison | Compare like tasks with declared sampling, coverage and cost limits. Leave model judging off by default. |
| 16 | Later | F13 Task reconciliation and duplicate prevention | Task status and cancellation | Detect duplicate and obsolete work before spending another attempt. |
| 17 | Later | F15 Parallel task orchestration | Bounded concurrent work | Preview independent tasks and shared limits. Start serially unless parallel work is explicitly selected. |
| 18 | Later | F12 Event-driven execution | Trigger preview | Match an approved event, explain why it matched and refuse duplicate launches. Triggers start disabled. |

### P3 · Extend to teams and services

| Order | Feature | First useful result |
|---|---|---|
| 19 | F17 Shared organizational policy packs | Inspect a pinned policy update and its local consequences before adoption. |
| 20 | F19 Multi-repository campaigns | Pilot a migration in one repository before expanding in reviewable batches. |
| 21 | F20 Simulated external dependencies | Exercise an integration against an opt-in local simulation with explicit differences from production. |

### P4 · Harden enforcement

Start the E series immediately after F20. This order never authorizes a
sensitive feature to ship without its safeguards. Keep unprotected actions
unavailable and disclose unsupported client capabilities.

| Order | Feature | Remaining work |
|---|---|---|
| 22 | E1 Edit-tool enforcement coverage | **Partial.** Exercise supported edit, write and patch paths in each client, including changes spanning several files. |
| 23 | E2 Protect enforcement files | **Partial.** Protect policy, hooks and adapters independently of test patterns. Keep an authorized maintenance path. |
| 24 | E3 Post-execution integrity | **Partial.** Extend [bounded loop safeguards](LOOPS.md#integrity-checkpoints-and-evidence) to other execution paths and CI. Preserve legitimate test-first changes. |
| 25 | E4 MCP defaults | Pin Playwright MCP, make unnecessary integrations opt-in and preserve existing explicit choices. |
| 26 | E5 Role guarantees | **Partial.** Distinguish instructions from enforceable restrictions. Report when reviewer independence is unknown. |
| 27 | E6 Client compatibility | **Partial.** Publish the tested capability matrix for Codex, Claude Code and OpenCode, including OpenCode 2. |

### P5 · Adoption, evidence and governance

| Order | Feature | Remaining work |
|---|---|---|
| 28 | A1 Configurable Go test policy | Support existing standard Go tests while retaining an explicit Ginkgo-only option. |
| 29 | A2 Language-aware roles | **Partial.** Match role instructions and diagnostics to the chosen packs. |
| 30 | A3 Shorter onboarding | **Partial.** Shorten the README and quick start, move long upgrade notes and explain how to handle oversized context. |
| 31 | A4 Secure installation without sign-in | **Partial.** Investigate public setup without GitHub authentication while preserving release provenance checks. |
| 32 | A5 Real-agent demonstration | **Partial.** Show an actual denied edit, an allowed edit and the limits of that client's coverage. |
| 33 | O1 Event provenance | Separate self-tests, manual probes and real agent interventions. Preserve unknown origins. |
| 34 | O2 Self-hosting evidence | **Partial.** Publish reproducible outcomes with denominators, date ranges and limitations. |
| 35 | O3 Team metrics export | Preview and explicitly share a redacted summary without sending raw task history. |
| 36 | G1 Governance | **Partial.** Document maintenance continuity, decision ownership and a proportionate contribution path. |

## How each feature ships

- Share the same Go logic across CLI and Console where both apply. Support
  Codex, Claude Code and OpenCode explicitly. Expose missing or untested capabilities.
- Make inspection local and free of model calls. Keep paid work, new external
  services and remote writes opt-in. Show scope and limits before launch.
- Give each actionable result a reason, evidence and a safe next step. Test
  keyboard access, narrow layouts and light and dark themes for UI changes.
- Update this roadmap, the relevant [CLI documentation](CLI.md) or
  [user guide](index.html), and the [website](../index.html) with each feature.
  Include a reproducible example and its limits. Keep unreleased work labeled
  as planned or available on main until the published version supports it.
- At merge, report the accepted scope and checks separately from release status.
  At release, check the published guide and site against the installed artifact.

## Existing capabilities and research

The original capability names and scope date to the September 6, 2026 roadmap.
[Decision 227](DECISION_LOG.md#decision-227-2026-12-27-utc--prioritize-developer-tasks-and-their-user-experience)
sets the delivery order above. The following table tracks the original acceptance
boundaries. Percentages track completed scope. Useful foundations
may exist at 0%. A new proposal does not reopen a completed milestone.

| Concept | Scope | User-selectable options | Cost-conscious default | Original scope completed |
|---|---|---|---|---|
| Go runtime conversion | Original source conversion inventory | Packaged CLI and project launcher | Prebuilt binaries | 100% — [original conversion scope](../specs/001-go-runtime-conversion.md) |
| Budgeting and observability | Run plan, enforced invocation limits, truthful usage metadata and reports | Task/session limits; estimate warning or stop; JSON export | No model calls for reporting; unknown usage stays unknown | 100% — shipped in v0.2.0, deterministic acceptance (Decision 46) |
| Loop engineering | Bounded implement/test/review/repair, progress detection and checkpoints | Manual, bounded repair, explicitly unattended | Manual first; limited opt-in attempts | 100% — shipped in v0.2.0, deterministic acceptance (Decision 47) |
| Context engineering and Skills | [Task-specific context and on-demand procedures](../specs/003-task-context-and-skills.md) | Explicit files, local retrieval, optional summaries | Local selection and bounded context | 100% — [shipped in v0.3.0](https://github.com/anoop2811/software-factory-template/releases/tag/v0.3.0), including [installed adopter checks](DECISION_LOG.md#decision-203-2026-12-18-utc-exercise-task-context-from-installed-adopter-projects), a [three-harness handoff](../examples/context/multi-team/README.md) and the [offline paired evaluation](../eval/experiments/context-pair/README.md). Live comparison unmeasured. |
| Factory Console | Read-only task board, diagnostics and daily history | Session or harness view, local history controls | Local board and usage data | 100% — [shipped scope](releases/v0.4.0.md) |
| Memory engineering | Scoped records, provenance, freshness, supersession and handoffs using [Spec 003 for retrieval](../specs/003-task-context-and-skills.md#memory-handoff) | Off, session, project, explicitly shared team | Local files and lexical search | 0% |
| Harness engineering | Capability probes, isolation and evidence tied to tested code | Existing gates, isolated execution, stricter boundaries | Shared scripts and native controls | 0% |
| Graph engineering | Executable resumable recipes, typed handoffs and deterministic aggregation. [First proposed pilot](#work-order-pilot) | Serial, bounded parallel, task-specific graphs | One active role; preserve role separation | 0% |
| RAG / repository retrieval | Cited fresh code, specs, ADRs and approved external documents | Keyword/symbol, hybrid embeddings, external sources | Local search; incremental optional indexing | 0% |
| MCP and tool engineering | Integration catalog, permissions, capabilities and bounded outputs. [Planned tool integrations](#mcp-and-tool-follow-ups) | Off, selected read-only, permitted writes | Selected tools and supported lazy discovery | 0% |
| Eval-driven model and harness selection | Compare quality, retries, latency and reported cost on realistic tasks | Manual, configuration-triggered, scheduled | Small manual suites; reviewed recommendations | 0% |
| Continuous agentic maintenance | Issue reproduction, docs/dependencies and release preparation | Manual, weekly, selected events | Off; bounded runs and duplicate suppression | 0% |
| Knowledge graphs / GraphRAG | Cross-service and cross-document relationship retrieval | Off, deterministic dependency graph, GraphRAG | Off until measured retrieval value justifies cost | 0% |

The [Go runtime conversion](../specs/001-go-runtime-conversion.md) shipped in
v0.2.0. Completion of that source inventory is separate from the acceptance of
future features. Budget and model choices must preserve the same quality gates.

For budgeting and observability, the five deliverables and acceptance boundary are in [BUDGETS.md](BUDGETS.md).
The [Factory Console](CLI.md#factory-console)
extends observability in v0.4.0 with a read-only board, check
diagnostics and local daily history. The [OpenCode pilot](CONSOLE_PILOT.md)
covers one macOS installation. See the [release guide](releases/v0.4.0.md) for upgrade steps and scope.

[Developer setup](releases/v0.4.1.md) adds runtime restoration for cloned
projects in v0.4.1. [v0.4.2](releases/v0.4.2.md) preserves owner-only checkout
permissions. Setup is separate from initialization and CI preparation.

For loop engineering, bounded mode is explicit unattended execution with finite
limits; terminal runs hand off rather than automatically restart. Fresh manual
checks may resume. See [LOOPS.md](LOOPS.md) for completion scope and evidence.

### MCP and tool follow-ups

The following items build on [Spec 003](../specs/003-task-context-and-skills.md#12-success-metrics) and are pending, in order.

1. Generate local MCP server settings for Codex, Claude Code and OpenCode from one
   declaration. Exercise sync with a second server and with that server disabled.
   Keep existing Playwright setups compatible. These checks need no paid model.
2. Pilot an opt-in, team-provided [agentgateway endpoint](https://agentgateway.dev/docs/standalone/latest/documentation/configuration/security/mcp-authz/).
   Bind allowed tools to an authenticated role. Use a local issue-tracker fixture
   and check each client can read an issue as a reviewer. An attempted update must
   be denied before the tracker receives it. Report where the policy was enforced.
   A developer can continue using local tools without running a gateway.
3. When a team has a Kubernetes use case, try a [kagent deployment example](https://kagent.dev/docs/kagent/latest/skills-and-mcp/about-tools/).
   Give a read-only diagnostic agent a small tool list and hand its findings to a
   factory developer for human review. Confirm effective permissions on the chosen
   harness. Keep cluster setup and operating costs opt-in.

### Work-order pilot

Proposed first use case for graph engineering. A developer runs one command with an approved
local work order to prepare a PR for human review. Use [Spec 003's role-specific context](../specs/003-task-context-and-skills.md#work-order-evidence)
and the [bounded loop](LOOPS.md#acceptance-contract). The plan shows the outcome, roles, budget
and approval points with zero model calls. If the order declares several independent outcomes,
return it for a scope decision before launching an agent. One observable behavior fits one PR.

A local ticket export can supply that work order. For example, a Jira Story can carry its linked
Aha! product requirement, and a Linear Issue can carry its Project scope and Initiative objective. Follow the team's
[work-item mapping](../specs/003-task-context-and-skills.md#work-item-mappings). The assigned ticket
sets the scope. A reviewer can trace its criteria to the exported record and revision.

For a behavior change, have the spec-writer establish an independent test and record its expected
failure before handing it to the implementer. Reuse the loop for implementation, checks, review
and bounded repair. For a docs-only change, use the relevant document checks. Select extra roles
only when the work calls for them. Apply the same contract to Codex, Claude Code and OpenCode.

Prepare the PR description locally by default. Tie each acceptance criterion to the applicable
test evidence, the checked source snapshot and the review verdict. A stale snapshot or exhausted
budget yields a handoff with the reason. Publishing a draft PR requires explicit opt-in.
Report remote CI for the published revision separately, and preserve required human approvals.

Pilot one real factory issue against the current manual handoff process. Record manual handoffs,
model calls and whether a reviewer could decide from the evidence without requesting missing proof.

### Optional BMAD follow-ups

1. During the work-order pilot, try BMAD's [initiative slicing exercise](https://docs.bmad-method.org/plan/write-and-slice-the-initiative/)
   on one real issue. Ask what behavior a developer can verify when the PR lands. If there are
   two independent outcomes, split them before implementation. Record whether the reviewer
   could accept each PR independently and how many planning turns it took.
2. After the Aha!–Jira and Linear examples, try a read-only handoff from one approved local
   [BMAD story](https://docs.bmad-method.org/reference/map-your-tracker/). Export its original
   requirement ID, acceptance criterion and source revision through the v1 schemas. Check that
   preview includes all three, excludes sibling stories and uses zero model calls. Keep BMAD
   optional and use the factory's existing budget, role controls and review for execution.
