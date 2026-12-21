# OpenCode hook checks

The evidence here applies to `.opencode/plugin/factory-hooks.ts` at Git blob
`6a8d6aad21ad752b49080cbf85a2259d2070abb3`. See docs/DECISION_LOG.md:9833
for setup and docs/DECISION_LOG.md:9867 for the timeout correction.

Observed 2026-12-21 by calling the exported hook from Node in an isolated
checkout with a compiled Factory executable and no installed SDK. The
implementer was denied writes and edits to `a_test.go`, allowed edits to
`a.go`, and the reviewer could edit the test. Formatting and the idle reminder
also ran. The CI test exercises simulated callback arguments. It does not
establish live client payloads or parity with an OpenCode session.

In a separate local check, TypeScript accepted the following assignment
against the installed 1.18.23 declarations. This is a one-time observation,
not a CI dependency. See the [upstream hook definitions](https://github.com/anomalyco/opencode/blob/v1.18.23/packages/plugin/src/index.ts#L234-L278)
checked on 2026-12-21.

```ts
import type { Plugin } from "@opencode-ai/plugin"
import factoryHooks from "./factory-hooks.ts"
const checked: Plugin = factoryHooks
```

The previous adapter allowed an edit when the shared script timed out
after printing a denial. Reproduce a delayed exit and the other failure
modes with `node --experimental-strip-types scripts/selftest/opencode-hook.mjs`.
Observed 2026-12-21 with the adapter above:

```text
OpenCode hook: policy, role separation, inconclusive checks, gofmt and idle reminder passed
```
