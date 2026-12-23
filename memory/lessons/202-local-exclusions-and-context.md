# Test context eligibility separately from Git visibility

A clone-local exclusion can keep new files out of ordinary Git status and
also make them ineligible for context preview. When validating a private
workflow, exercise both the status check and the actual context request.
Keep selectable private evidence in a separate, unshared checkout if needed.

Observed 2026-12-23 UTC with the published v0.4.0 macOS arm64 CLI.
After adding `/factory-notes/` to the trial clone's info/exclude,
`factory context preview --file factory-notes/context/scope.md --json`
reported an ignored or ineligible file. See the
[eligibility check](../../internal/contextcmd/files.go#L350-L358).
