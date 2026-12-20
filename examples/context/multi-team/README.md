# Hand one reviewed selection to three coding harnesses

Payments and Storefront both own a requirement named `refund`. Payments specifies
the API settlement date in Gherkin. Storefront describes the pending state in
Markdown. Their catalogs give those requirements distinct names. In
[`review.json`](project/review.json), a reviewer selects `payments:refund`,
the shared response schema and the Payments review procedure. Selecting
`storefront:refund` instead retrieves the UI requirement.

## Try the preview

From the v0.3.0 factory source checkout, build the CLI for this example. These
commands create a disposable Git project and run the preview without starting a harness.

```sh
demo=$(mktemp -d)
go build -o "$demo/factory" ./cmd/factory
git init -q "$demo/project"
cp -R examples/context/multi-team/project/. "$demo/project/"
(
  cd "$demo/project" || exit 1
  "$demo/factory" context validate --catalog payments/catalog.json --catalog storefront/catalog.json &&
    "$demo/factory" context preview --request review.json --json > "$demo/approval.json"
)
cat "$demo/approval.json"
```

Inspect the three items and their citations. Each team's catalog points to its
existing source format. The reviewer owns the request that selects across the
two catalogs. A separate task prompt supplies the reviewer's instructions.

## Reproduce the recorded handoff without a provider account

Run this command from the factory source checkout, including in a fresh shell.
It configures a temporary project, enables a three-attempt budget for the task and provides
recording substitutes for all three native commands.

```sh
go test -count=1 -v ./acceptance -ginkgo.focus='Disposable multi-team context rehearsal' -ginkgo.fail-on-empty
```

## What the recordings captured

The following transcript describes the internal run. `DIGEST` stands for the
approved preview digest. The three launch commands can incur charges when used
with live providers. The acceptance test above supplies recording clients.

```text
factory budget run --harness codex --role reviewer --session team-handoff --task refund --prompt-file prompt.txt --context-request review.json --expect-context DIGEST --json
factory budget run --harness claude --role reviewer --session team-handoff --task refund --prompt-file prompt.txt --context-request review.json --expect-context DIGEST --json
factory budget run --harness opencode --role reviewer --session team-handoff --task refund --prompt-file prompt.txt --context-request review.json --expect-context DIGEST --json
factory budget report --session team-handoff --json
```

After the Codex run, switching to Claude Code took **one additional launch
command**. Switching to the local OpenCode 1.x recording fixture took one more.
Both reused the same role, task, request and approved digest. The count starts
after setup and approval and excludes the optional report command. The four
source files required **zero edits**. Each recording received one copy of the
approved payload and each run had its own receipt.
[Revisions and observed results](../../../docs/DECISION_LOG.md#decision-204-2026-12-18-utc-rehearse-a-shared-context-selection-across-teams-and-harnesses)
