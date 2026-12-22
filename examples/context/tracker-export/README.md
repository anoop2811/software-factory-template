# Preview context for an assigned Jira or Linear issue

Choose the profile that matches how your team tracks work. Each starts
with the assigned ticket, exports one named field per record and produces a factory v1
request you can inspect before giving an agent any context.

| Team mapping | Profile and snapshot | Selection order |
|---|---|---|
| Jira Epic | [Epic profile](aha-jira-epic.json) and [snapshot](snapshot.json) | Story → Jira Epic → Aha! Feature → Initiative |
| Jira Story (custom type `Delivery Slice`) | [Story profile](aha-jira-story.json) and [snapshot](story-snapshot.json) | Delivery Slice → its Aha! Feature → the slice’s parent Jira Epic → the Epic’s Aha! Master Feature |
| Linear Issue | [Linear profile](linear.json) and [snapshot](linear-snapshot.json) | Issue → its Project → the Project’s Initiative, when linked |

Run the following from the factory source checkout using the Go toolchain specified in
`go.mod`. The example exporter uses only the Go standard library. Building the v0.4.0
factory CLI from source requires the repository's Go dependencies. The export and preview require no
tracker account, network connection or model calls.

```sh
example="$PWD/examples/context/tracker-export"
demo="$(mktemp -d)"
go build -o "$demo/factory" ./cmd/factory
go build -o "$demo/tracker-export" "$example/main.go"

preview_ticket() (
  worktree="$(mktemp -d "$demo/worktree.XXXXXX")" || exit 1
  cd "$worktree" || exit 1
  git init -q &&
    "$demo/tracker-export" "$example/$1" "$example/$2" "$3" &&
    "$demo/factory" context preview --request exports/request.json --json
)

# Run any example. Each invocation uses a fresh Git worktree.
preview_ticket aha-jira-epic.json snapshot.json PAY-142
preview_ticket aha-jira-story.json story-snapshot.json PAY-142
preview_ticket linear.json linear-snapshot.json ENG-8
preview_ticket linear.json linear-snapshot.json ENG-9
```

In the story-level preview, `jira:PAY-142` supplies the acceptance criterion and
`aha:REF-12` its directly linked product requirement. Then `jira:PAY-100` supplies
the parent Epic’s scope and `aha:MF-7` its product goal. The Epic-level mapping
instead ends at the Initiative `aha:INIT-3`. Each citation carries the tracker instance, record ID, snapshot
revision and pinned local lines. Four sibling tickets, an unlinked feature with the same
title, a private note and a signed attachment URL stay out of the export.

The Linear preview for `ENG-8` contains `linear:ENG-8` (acceptance criterion),
`linear:PROJECT-2` (scope) and `linear:INIT-5` (objective), in that order.
The `ENG-9` invocation previews a standalone Issue. The Project and Initiative
are still in the snapshot, but only the assigned Issue appears. You can also
validate the exported catalog from its worktree with `"$demo/factory" context
validate --catalog exports/linear.json`. For Jira use
`--catalog exports/jira.json --catalog exports/aha.json`.

## Adapt the mapping

Use a trusted, locally prepared snapshot in the shape of [snapshot.json](snapshot.json).
Each record has an instance, ID, native type label, upstream revision, fields and optional
named links. Supply the immutable revision provided by the upstream export. Use portable
letters, digits, dots, underscores and hyphens for instance, record ID, type ID and revision tokens,
beginning with a letter or digit. Choose exactly one type selector for each step.
`type` matches the snapshot label exactly, including spaces and capitalization.
`type_id` matches a stable identifier. Every selected record needs a nonblank native
label for its excerpt, including records matched by identifier. For example,
the story profile checks type `10042` on the assigned ticket in the configured Jira
instance. If the team renames it, the exported text
uses the new display label. Choose lowercase catalog namespace slugs and reserve
`request` for the saved request. Each step after the assignment names one
link in `via`. By default it follows the preceding mapping step. Set `from_step` to the
one-based number of any earlier step, including the immediately preceding one. In the
story profile step 3 uses `"from_step": 1` to follow the assigned ticket’s
`parent` link. Resolve targets by instance and ID, even when two titles match.
A record can supply links to several steps. Selecting the same instance and record
ID twice is an error, including when the steps use different catalog namespaces.

Links are required by default. Add `"optional": true` to a link step when a
ticket can stand alone. An absent link name or an empty array skips that step
and any steps that depend on it, including required steps whose source was
skipped. A required link on a selected source must resolve. A later step may still follow a different link
from an earlier record using `from_step`. A present link must identify exactly
one eligible record. A dangling reference, multiple targets or a literal
`null` fails the export. The assignment itself is always required.

Choose fields approved for sharing. The exporter includes the selected text verbatim alongside
its native label and ID. Review the preview if a selected field might itself contain sensitive
text. Use a fresh worktree root for each export. An existing `exports/` directory is preserved,
and an invalid mapping produces no new request. A disk-write failure can leave private
partial files. A completed export is identified by `exports/request.json`, which is published
last. Retry in a fresh worktree. All three example mappings are described in
[Spec 003](../../../specs/003-task-context-and-skills.md#work-item-mappings).
