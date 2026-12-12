# Preview one Jira story with its Aha! requirement

This offline example starts with an assigned Jira story. It follows that story's parent
Epic, the Epic's explicit link to an Aha! Feature and the Feature's Initiative. Each step
exports one named field. The result is an ordinary factory v1 request that a developer can
inspect before giving an agent any context.

Run the following from the factory source checkout using the Go toolchain specified in
`go.mod`. The example exporter uses only the Go standard library. Building the development
factory CLI requires the repository's Go dependencies. The export and preview require no
tracker account, network connection or model calls.

```sh
example="$PWD/examples/context/tracker-export"
demo="$(mktemp -d)"
go build -o "$demo/factory" ./cmd/factory
go build -o "$demo/tracker-export" "$example/main.go"
(
  cd "$demo" || exit 1
  git init -q
  ./tracker-export "$example/aha-jira-epic.json" "$example/snapshot.json" PAY-142 &&
  ./factory context validate --catalog exports/jira.json --catalog exports/aha.json &&
  ./factory context preview --request exports/request.json --json
)
```

The four items appear in order. `jira:PAY-142` supplies the acceptance criterion,
`jira:PAY-100` the epic scope, `aha:REF-12` the product requirement and `aha:INIT-3`
the customer objective. Each citation carries the tracker instance, record ID, snapshot
revision and pinned local lines. Four sibling tickets, an unlinked feature with the same
title, a private note and a signed attachment URL stay out of the export.

## Adapt the mapping

Use a trusted, locally prepared snapshot in the shape of [snapshot.json](snapshot.json).
Each record has an instance, ID, native type label, upstream revision, fields and optional
named links. Supply the immutable revision provided by the upstream export. Use portable
letters, digits, dots, underscores and hyphens for instance, ID and revision tokens,
beginning with a letter or digit. Adapt [the profile](aha-jira-epic.json) to your field names,
type labels and link names. Choose lowercase catalog namespace slugs and reserve
`request` for the saved request. Each step after the first names exactly one link on the preceding
record. Targets are identified by instance and ID. All three links in this profile must resolve, even when another record has the same title.

Choose fields approved for sharing. The exporter includes the selected text verbatim alongside
its native label and ID. Review the preview if a selected field might itself contain sensitive
text. Use a fresh worktree root for each export. An existing `exports/` directory is preserved,
and an invalid mapping produces no new request. A disk-write failure can leave private
partial files. A completed export is identified by `exports/request.json`, which is published
last. Retry in a fresh worktree. This source example demonstrates the
[Feature-to-Epic profile](../../../specs/003-task-context-and-skills.md#work-item-mappings).
