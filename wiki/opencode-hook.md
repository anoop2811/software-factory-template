# OpenCode hook checks

For the dependency boundary, see docs/DECISION_LOG.md:9833. The following
evidence applies to `.opencode/plugin/factory-hooks.ts` at Git blob
`db4855be18f95b6550100c097a897ad97fe23744`.

Observed 2026-12-21 by calling the exported hook from Node in an isolated
checkout with a compiled Factory executable and no OpenCode package files.
The implementer was denied writes and edits to `a_test.go`, allowed edits to
`a.go`, and the reviewer could edit the test. Formatting and the idle reminder
also ran. Separately, TypeScript accepted the adapter as an OpenCode 1.18.23
plugin. Live OpenCode session parity remains unobserved.

A cold source checkout missed a denial. A warmed rerun passed. The adapter
treats timeouts and launch failures as allowed at
`.opencode/plugin/factory-hooks.ts:68`. The first run did not establish the
cause of the miss. Do not infer reliable enforcement from a type check.
