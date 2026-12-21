# OpenCode hook checks

The evidence here applies to `.opencode/plugin/factory-hooks.ts` at Git blob
`663d7e169e0b87d9a5acf3bf78eb5f3e656274c4`. See docs/DECISION_LOG.md:9833
for setup and docs/DECISION_LOG.md:9867 for the timeout correction.

Observed 2026-12-21 by calling the exported hook from Node in an isolated
checkout with a compiled Factory executable and no installed SDK. The
implementer was denied writes and edits to `a_test.go`, allowed edits to
`a.go`, and the reviewer could edit the test. Formatting and the idle reminder
also ran. Separately, TypeScript accepted the adapter as an OpenCode 1.18.23
plugin. Live OpenCode session parity remains unobserved.

The previous adapter allowed an edit when the shared script timed out
after printing a denial. Reproduce a delayed exit and the other failure
modes with `node --experimental-strip-types scripts/selftest/opencode-hook.mjs`.
Observed 2026-12-21 with the adapter above:

```text
OpenCode hook: policy, role separation and inconclusive checks passed
```
