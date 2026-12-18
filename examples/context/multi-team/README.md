# Hand one reviewed selection to three coding harnesses

Payments and Storefront both own a requirement named `refund`. Payments specifies
the API settlement date in Gherkin. Storefront describes the pending state in
Markdown. Their catalogs give those requirements distinct names. In
[`review.json`](project/review.json), a reviewer selects `payments:refund`,
the shared response schema and the Payments review procedure. Selecting
`storefront:refund` instead retrieves the UI requirement.

## Try the preview

From the factory source checkout, use a development build after v0.2.1. These
commands create a disposable Git project and run the preview without starting a harness.

```sh
src=$(pwd -P)
demo=$(mktemp -d)
go build -o "$demo/factory" ./cmd/factory
git init -q "$demo/project"
cp -R "$src/examples/context/multi-team/project/." "$demo/project/"
cd "$demo/project"
"$demo/factory" context validate --catalog payments/catalog.json --catalog storefront/catalog.json
"$demo/factory" context preview --request review.json --json > "$demo/approval.json"
cat "$demo/approval.json"
```

Inspect the three items and their citations. The examples are independent files,
so the teams can keep their own formats. The factory setup here adds two catalog
files and one selection request. The separate task prompt supplies the reviewer's
instructions.

## Reproduce the recorded handoff without a provider account

From the factory source checkout, run the acceptance rehearsal. It configures a
temporary project, enables a three-attempt budget for the task and provides
recording substitutes for all three native commands.

```sh
cd "$src"
go test -count=1 -v ./acceptance -ginkgo.focus='Disposable multi-team context rehearsal' -ginkgo.fail-on-empty
```

The operator sequence below shows what the rehearsal exercises. It assumes a
configured reviewer in each harness and an enabled budget with room for three
runs of the same task. The preview-only project above contains just the sample
files. The acceptance command supplies the harness setup and uses only fixtures.
On a project connected to real providers, the launch commands can incur charges.

```sh
cd "$demo/project"
digest=$(jq -er '.digest' "$demo/approval.json")  # after inspecting the preview
run_review() {
  "$demo/factory" budget run --harness "$1" --role reviewer \
    --session team-handoff --task refund --prompt-file prompt.txt \
    --context-request review.json --expect-context "$digest" --json
}
run_review codex
run_review claude
run_review opencode
"$demo/factory" budget report --session team-handoff --json
```

After the Codex run, switching to Claude Code took **one additional launch
command**. Switching to the local OpenCode 1.x recording fixture took one more.
Both reused the same role, task, request and approved digest. The count starts
after setup and approval and excludes the optional report command. The four
team-owned source files required **zero edits**. Each recording received the
same 1,082-byte context payload once; each run had its own receipt.
[Revisions and observed results](../../../docs/DECISION_LOG.md#decision-204-2026-12-18-utc-rehearse-a-shared-context-selection-across-teams-and-harnesses)
