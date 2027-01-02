# Preview a test edit before handing off work

**Spec 007 · Approved for implementation · Codex · 2026-12-30 · Tier 1 (permanent human review)**

## 1. Overview

Explain how the project's test-edit rule applies to one proposed action.
Give the developer a safe next step. Share one evaluator across the CLI
and the private Console view. Target v0.5.0.

## 2. Problem

A developer can see a test pattern in configuration and still have no idea
if a tool will deliver a particular edit to the hook. A matching path alone
cannot establish that a client blocked anything.

## 3. User Stories

- Before assigning a change, I can compare a test path with a source path.
- When I switch clients or roles, I can see which assumptions change.
- When evidence is missing, I know what to check in a trusted checkout.

## 4. Acceptance Criteria

1. For a matching Go, Java or TypeScript test, an implementer edit or write
   predicts denial. Changing just the role or path explains a different result.
2. Shell actions fall outside this rule. Codex patch delivery has an uncertain
   target. Claude Code and OpenCode patch actions fall outside the shipped matchers.
3. For implementer edits and writes, distinguish missing, disabled and invalid settings.
   A path need not exist. No checkout change, hook, model or history is required.
4. Text and JSON identify a preview, explain the reason and offer a next step.
   Invalid requests fail without reflecting paths or configuration.
5. In the Console, a keyboard user can change any input, compare predictions
   and distinguish them from live observations. A stale answer cannot appear
   to describe new inputs.

## 5. Functional Requirements

Use the selected role, never an ambient role. Model the shipped adapters and
the explicit target path as supplied. For edit and write, only the implementer
can trigger this denial. Only then read the first flat `test_file_patterns` setting in
root `factory.yaml`. Use bounded POSIX expressions, without shell expansion.
For these settings, report uncertainty for unsupported patterns or an active override.
Always explain that the client, its installation and its payload are unobserved.

## 6. Non-Functional Requirements

Use the ordinary Git root admission from assessment. Read at most 1 MiB from
a single regular settings file with one link. Never use the input path to open a file, load
project code, start processes, call a network service or persist input.
Keep Console inputs out of URLs and logs. Preserve private local access.

## 7. Data Model

A scenario has a harness, role, action and project-relative path. Schema 1
returns `version`, `harness`, `role`, `action`, `prediction`, `reason`,
`next_step`, `scope` and `observed` (always false). Predictions are
`would_deny`, `no_denial`, `not_covered` and `unknown`. None grants permission.

## 8. API Contract

`factory policy --harness codex --role implementer --action edit --path shipping_test.go [--json]`

Require each named input once. Accept the three managed harness names, five
Factory roles or `unset`, and `edit`, `write`, `apply_patch` or `shell`.
Exit 0 for a report, 2 for invalid arguments and 1 on an operational failure.

Run `factory ui --policy` alone at the Git root. As with the overview,
help is independent of checkout state. Never open the activity stores.
The private URL serves only explorer assets. POST the four unique fields
`harness`, `role`, `action` and `path` to its relative `preview` route
as form data, with the exact loopback origin. Limit the body to 16 KiB.
Return the same report as CLI JSON. Reject malformed input without echoing
it. Keep one comparison in page memory only. Editing any input invalidates
the current result and any pending response.

## 9. Out of Scope

Live probes, arbitrary hook execution, policy edits, patch parsing, enforcement
changes, CI authorization and a general policy language.

## 10. Open Questions

Which additional controls can be modeled without executing project code?

## 11. Decision Record

Decision 234 separates the adapter prediction from live evidence.
Decision 235 isolates the interactive preview.
See docs/FEATURE_ROADMAP.md:26 and scripts/hooks/test-edit-denial.sh:85.

## 12. Success Metrics

Count two equally weighted acceptance milestones independently of approval
and release. The CLI and shared evaluator cover criteria 1–4 (50%). The
interactive Console reuses those cases and adds criterion 5 (100%).

Browser check for criterion 5. Keep a prediction with the keyboard, change
the path and press Enter. Replace and remove the comparison. Delay a reply,
change the role and check that the earlier reply stays hidden. Check the
preview POST sends the exact loopback origin and no private path in the
referrer, then reload and check that the kept prediction is gone.
