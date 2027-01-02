# Factory CLI reference

## Which command should I use?

The [v0.4.2 release](https://github.com/anoop2811/software-factory-template/releases/tag/v0.4.2) has two ways to invoke the same CLI.

- **Before project setup**, use the machine-wide `factory` command. Run `factory context preview --file README.md` from a Git project to inspect a file without adding Factory files or calling a model. Choose a non-ignored text file that exists.
- **After project setup**, use `./factory` from the repository root. It selects the installed project runtime. Run `./factory doctor` to see what is active before relying on a check.

If you want a record of test runs without adding workflows, see [personal checks](https://softwareaifactory.sh/docs/#personal). If you need the full setup outside your working repository, use a [separate clone](https://softwareaifactory.sh/docs/#private). The `--local` flag selects a source build. It has no effect on Git visibility.

The v0.4.2 scaffold includes the updated README. An existing project keeps its own README during an upgrade. If yours still describes v0.2.0 as pending, use this reference and the [upgrade guide](UPGRADING.md).

## Inspect a project before setup (unreleased)

**Development builds only.** The v0.4.2 CLI does not have this command.
From the root of an ordinary Git checkout, use a trusted development binary
on your PATH. You can do this immediately after `git init`, before a commit.

```sh
factory assess
```

- **Starting from scratch?** Pick one behavior and write down the input and
  expected result. For example, a $50 order should qualify for free shipping.
- **Found tests and a workflow?** Pick a test and look for the command that
  runs it in CI. Reuse that command when you [adopt Factory](https://softwareaifactory.sh/docs/#adopt).
  A matching filename says nothing about whether a test runs or passes.
- **Joining a team?** When the launcher, version pin and configuration are
  present, look for the local installation record. If the record is absent
  in a fresh clone, [review the setup instructions](#restore-a-cloned-project).
  If present, read the [doctor guide](https://softwareaifactory.sh/docs/#safeguards)
  before running project checks in a trusted checkout. Review partial or legacy
  setups with your team before initializing or upgrading.
- **Unknown?** Check the reported reason before adding files. “None found in
  scope” means the search completed for those names. Other layouts and CI
  providers may still be in use.

The report looks for root `go.mod`, `package.json`, `tsconfig.json` and
`pom.xml`, conventional test names and direct YAML files in `.github/workflows`.
It checks `factory`, `.factory-version`, `factory.yaml`, `factory.config` and
`.factory/installation.current` independently. It also looks for project
settings at `.codex/config.toml`, `.claude/settings.json` and `opencode.json`.
These names cannot establish that a runtime works, that an agent loaded its
hooks or that the checkout is trustworthy. Global settings are outside the scan.

The scan uses metadata, including names of untracked and ignored entries, without
printing private paths or reading file contents. It runs no project commands,
writes no history and makes no model or network calls.

The scan skips dependencies, generated directories and nested Git checkouts.
Once the Git root is confirmed, the search covers up to 20,000 test-search
entries, 12 directory levels and 512 entries inside the workflows directory.
It checks a shared two-second budget between filesystem operations.
Factory checks whether you have permission to read a matching file. It never
opens that file to check the contents.
See the [exact patterns, exclusions and 1 MiB limit](../specs/006-project-readiness.md#inspection-scope-and-limits).
Linked worktrees and Git roots without a local `.git` directory are unsupported.
Exit 0 includes incomplete observations. Exit 1 means assessment failed or
was interrupted. Exit 2 means incorrect usage.

### Explore project evidence in the Console

With the same trusted development binary, run `factory ui --assess` from the
Git root and open the private URL it prints on this machine. Keep the URL
to yourself. Anyone who can reach the local listener with it can see the report.

The **Action inbox** shows up to three suggestions in the same order as
`factory assess`. The first opens automatically. Opening another suggestion
collapses the previous one. For example, if a scan
finds tests, a partial Factory setup and unreadable client settings, start
by checking the unreadable settings. Then review the setup with your team
and find the command that runs an existing test.

1. Select a numbered suggestion or use Tab and Enter. Read what you can
   inspect safely and what a later step could change. For example, restoring
   a runtime downloads files. Opening the suggestion only shows advice.
2. Select **Show evidence** to see the findings behind that suggestion.
   Expand a row to see its scope. **Back to inbox** or Escape from the
   evidence returns you to the same action and restores your previous filter.
3. **Copy guide link** copies the documentation address for that action.
   If clipboard access is unavailable, select the address shown. The
   Console never visits the link or performs the suggested action.
4. Use **Rescan** after changes. Each scan checks the Git root again. A failed
   refresh leaves the previous report labeled with its scan time. Restore
   the checkout and rescan. Stop with Ctrl+C.

All findings remain available through **All**, **Found**, **Not found** and
**Unknown**. A missing match is limited to the scan. For example, CI can run
without GitHub Actions. No inbox state is saved. This mode never reads the
activity ledger or SQLite history and cannot be combined with either history
flag. Use the regular [Console board](#factory-console) to inspect managed runs.

### Read the report from a script

Run `factory assess --json` for a single schema version 1 object on stdout.
Diagnostics go to stderr. Check `coverage` before acting on a missing file.
For example, with jq installed, list the checks the scanner could not finish.

```sh
report=$(factory assess --json) &&
  printf '%s\n' "$report" | jq '.findings[] | select(.status == "unknown") | {id, reason}'
```

- `schema_version` is 1. `scope` describes the search. `coverage` is `partial`
  when any observation is unknown. `complete` applies only to this search.
- Each entry in `findings` has a stable `id`, `category`, `label`, safe `evidence`
  reference, `status` (`present`, `absent` or `unknown`) and `reason`.
- `actions[0]` is the first suggested step. Each action supplies an `id`,
  `description`, `impact`, `guide` URL and `finding_ids`. Match those IDs to
  `findings[].id` to see the supporting evidence. Review unknown observations before
  setup questions, then look for existing tests or workflows to reuse.
  The command never performs these actions.

## Preview a test edit (unreleased)

**Development builds only.** Before handing off a fix, check which files
the implementer should leave alone. Use a trusted development binary at a
Git root with a local `.git` directory. Try two paths with the Go pack.

```sh
factory policy --harness codex --role implementer --action edit --path shipping_test.go
factory policy --harness codex --role implementer --action edit --path shipping.go
```

| Prediction | What to do |
|---|---|
| `would_deny` | The first path matches the Go test pattern. Keep that test intact and confirm the client actually invokes the hook. |
| `no_denial` | The second path falls outside that pattern. If you expected protection, check the role and `test_file_patterns`. Other controls may still apply. |
| `not_covered` | Review the diff. The shipped test-edit adapters miss shell changes, and only the Codex matcher includes `apply_patch`. |
| `unknown` | Read the reason. A Codex patch needs the actual payload. Missing or unsafe settings and unsupported patterns also prevent a prediction. |

Choose `codex`, `claude` or `opencode`. Compare `edit` and `write` with
`apply_patch` and `shell`. Only `implementer` triggers this rule. Try
`spec-writer`, `refactorer`, `reviewer`, `wiki-maintainer` or `unset` to
compare. The explicit role overrides any ambient role for this preview.

Supply each flag once. Use a clean relative path up to 4096 bytes without
a leading dash, backslashes or control characters. The command uses this
spelling as data. The file need not exist. The path is visible in your
command line and may appear in shell history.

The preview checks the action first, then the role. Only implementer edits
and writes depend on settings. For those actions, it reads the first flat
`test_file_patterns` in root `factory.yaml`. An absent or empty key disables
the rule. A nonempty `FACTORY_CONFIG` override, linked settings or files
over 1 MiB give `unknown`.
The preview accepts a subset of POSIX extended expressions, including the
shipped packs, up to 32 patterns of 256 bytes each and 8192 bytes total.
Shell filename expansion, locale and the actual client payload can change
the outcome. [Probe the installed hook](https://softwareaifactory.sh/docs/#rules)
in a trusted checkout and check client wiring separately.

Add `--json` for schema 1 with `prediction`, `reason`, `next_step`, `scope`
and `observed: false`. The preview runs no project tools or models and writes
no history. Exit 0 means a report was produced, including for `unknown`.
Exit 2 means invalid arguments and exit 1 means an operational failure.
Never use this as an authorization gate.

### Compare two edits in the Console

With the same development build, run `factory ui --policy` by itself at
the Git root. Open the private local URL. The first prediction uses the
example `shipping_test.go` and your checkout’s settings.

1. Choose **Keep for comparison**. The path is selected for editing.
2. Type `shipping.go` and press Enter or choose **Preview edit**.
   With the Go pack, compare the two reasons for the same role and client.
3. Try **Shell** or switch to **spec-writer** with **Edit**. Read the next
   step before drawing conclusions about what the client actually did.

Changing any field clears the current prediction. The kept result stays
as it was, even if the project settings change. Use **Replace comparison**
to keep the new result or **Remove comparison** to clear it. Refreshing
the page also clears the comparison. The results show boundary spaces and
invisible formatting marks as Unicode escapes. The rule uses the original path.

The explorer sends the inputs to the loopback server in a request body.
The path stays out of URLs and returned reports. Anyone looking at your
screen can see the path. This mode never opens SQLite or run history.
Use Ctrl+C in the terminal to stop the server.

## Inspect the last recorded check (unreleased)

A teammate asks which version of the shipping rule you tested. You already
ran the [shipping example](https://softwareaifactory.sh/docs/#lab) and have
since edited the code. From the same Git root, use a development build
to read the two local records. This command is unavailable in v0.4.2.

```sh
factory evidence --session shipping --task before
factory evidence --session shipping --task after --json
```

Use your own session and task names for another manual or bounded loop.
Each report looks back at the last recorded check for that pair. Run
`factory evidence --help` on its own for usage.

- **Start with the result.** Read the command outcome and exit code separately
  from the loop status. A manual loop can be `stopped` after its command
  `completed` with exit 0. A label such as `test_failure` is a clue from
  the output. Inspect the assertion to find the cause.
- **Identify the code.** The HEAD and source fingerprint were captured just
  before the check. Two checks can share a commit and have different source
  fingerprints. `since_start` compares each check with its own loop baseline.
  An `unchanged` result says nothing about edits since the check.
- **Complete the handoff.** Include the requirement, review the actual diff
  and confirm the current revision in CI. The report leaves all three open.
  If the loop is active or ownership is uncertain, inspect `factory loop status`
  for that session and task before retrying.

By default the command reads the editable local checkpoint without running Git, a
project command or a model. It omits the selectors, command and raw output.
Review the revision and source hashes before sharing. The report cannot
authenticate a run or approve a change.

`--json` returns schema 1. Missing facts are `unknown` or `null` for a
missing exit code. Exit 0 means the report was produced, even for a failed
check. Exit 1 means a read or output error and exit 2 means invalid arguments.

### Link a requirement and check for later edits

After fixing the [shipping example](https://softwareaifactory.sh/docs/#lab),
you want to show that `SHIP-50` was the rule you had in mind. Give the new
check its own task name. In a trusted checkout with a development build,
run the following commands.

```sh
factory loop run --harness codex --session shipping --task review --requirement SHIP-50
factory evidence --session shipping --task review --compare
```

The first command **runs your configured check**. The second reads the
result and uses Git to compare HEAD and the loop’s source fingerprint.
If the lab fix is your only edit, expect one unstaged entry and `match`.
Edit `shipping.sh` again and repeat **only the second command**. Expect
`drift` even if the commit stayed the same. The original result and counts
stay put. Review the diff and run the check under a new task for fresh evidence.

| Comparison | What you can conclude |
|---|---|
| `match` | HEAD and the fingerprinted source agree. A failed check is still a failure. |
| `drift` | The commit, source or both differ from the recorded check. |
| `unavailable` | The historical identity or a stable current reading is missing. Check Git and the worktree before trying again. |

The fingerprint includes tracked and non-ignored untracked working files
outside `.factory`. Staging alone can leave it unchanged. A match cannot
establish the state of the index, ignored files, external inputs or CI.
Only use `--compare` with a trusted Git installation and repository.
Omit it to read history without running Git.

Supply `--requirement` once on a new manual or bounded run. Use a shareable
ID of 1–64 ASCII letters, digits, underscores or hyphens, starting with a
letter or digit. Factory records the ID locally with each check. It never
fetches the ticket or adds the ID to a model prompt. Manual resume retains
the ID. Existing records cannot be labeled retroactively. An interrupted
run with no recorded manual result cannot be resumed. Inspect ownership
and the stop reason before starting a new task.

In JSON, `requirement` identifies the intended rule. `changes` counts
pre-check Git status entries outside `.factory`. A path may be both staged
and unstaged. Renames count as deletion and addition. These counts include
pre-existing changes and don’t attribute edits to an agent. Capture uses
the same Git environment as the loop. If you selected an alternate index
or worktree, the counts reflect that selection. Comparison ignores Git
overrides and inspects the ordinary checkout. Clear overrides before
starting a run if you intend both to use that checkout.

If status is unavailable or times out with confirmed cleanup, the counts
are omitted. The loop stops if process cleanup is uncertain. Without a usable
pre-check identity, the report withholds the reference and counts.
`comparison` appears only with `--compare`. Review the ID and hashes before
sharing the report.

### Compare recorded checks in the Console

**Unreleased in v0.4.2.** Did a retry pass against different code?
After the [shipping exercise](https://softwareaifactory.sh/docs/#lab),
run `factory ui --no-history` in the same checkout with the development
binary. Open the private URL on this machine.

1. On **Board**, choose **shipping / before**. Read the selected check's
   result, exit code or signal, timing and suggested next step. A diagnostic
   is a clue from the output. For exact lines, consult your own logs.
2. Choose **Keep for comparison**, then select **shipping / after**.
   Within one task, use **Recorded check** to pick another of the five
   most recent observations. Each task opens on its latest check when you
   switch tasks. The kept side stays in place. Use Tab to reach the
   **Recorded check** dropdown, arrow keys to choose a check and Enter
   to activate a focused button. An unreadable entry still uses one of
   the five slots, so an older result can fall out of view even when the
   newest result is **Unknown**.
3. Look at **Kept** and **Selected**. If you edited the script without
   committing, expect **Same commit · different source**. Review the diff
   to see whether the implementation changed or the test got easier.
   Two matching fingerprints cannot tell you whether the checks were identical.

For counts and a reference, use [`--requirement`](#link-a-requirement-and-check-for-later-edits)
when starting each new task. **Unknown** means the data is missing or
unusable. A zero is a recorded count. The board compares complete hashes
from two local observations. It never runs Git or checks today's code.
Use `factory evidence --compare` with both selectors for a live comparison.

**Clear comparison** or reload the tab to forget the selection. Automatic
refresh clears it if either check window changes or disappears.
No comparison is written to SQLite. The private URL exposes session and
task names, recorded references, counts and source identities to its holder.

## Which runtime am I using?

A v0.4.2 installation runs a packaged Go binary. Read the `version` field in `.factory/installation.current` at the project root. A v0.1.6 installation still runs Bash until you preview and confirm a migration. Follow the [upgrade guide](UPGRADING.md) from that project. Contributors running the source checkout use the same `./factory` entrypoint with a local Go toolchain and module cache.

A fresh Git clone can contain the launcher without the ignored runtime it calls.
The global CLI does not populate that runtime simply by being installed.
Run [`factory setup`](#restore-a-cloned-project) to restore the project runtime.
Use [global preview](https://softwareaifactory.sh/docs/#try) for a first look.
Reserve [ephemeral preparation](migration/CI_PREPARATION.md) for disposable CI checkouts.

Choose a [setup path](ADAPTING.md), [plan a feature](https://softwareaifactory.sh/docs/#context),
[reproduce a failure](https://softwareaifactory.sh/docs/#check) or
[review a PR](https://softwareaifactory.sh/docs/#review). Session and task IDs
are labels you choose. For example, `--session work --task issue-42` groups
runs without importing an issue from a tracker.

The [command map](#command-map) describes the released v0.4.2 CLI. **Go only**
identifies commands absent from the v0.1.6 dispatcher. See the [Factory Console](#factory-console) for a read-only view of local work.

## Restore a cloned project

Use a trusted global **v0.4.2** CLI installed outside the clone. Run `factory help`
and look for `setup`. It first shipped in v0.4.1. If you installed via
Homebrew, check the [tap](https://github.com/anoop2811/homebrew-tap) for
v0.4.2 before running `brew upgrade anoop2811/tap/factory`.
Check `factory init --help` for `Default: v0.4.2`. If the tap is behind,
wait or [restore without Homebrew](#restore-without-homebrew).
Run the global command from the root of the initialized project.

```sh
gh auth status
factory setup
```

Setup uses Git and the GitHub CLI to authenticate the exact release in
`.factory-version`, even if your global CLI defaults to a different release.
It checks the tracked launcher and shared assets, then restores only ignored
runtime files. Repeating the command rechecks the release online and leaves
a healthy installation alone. Your code, staged edits, CI and hook settings stay put.

When you trust the checkout, run `./factory doctor` to exercise the gates.
Setup checks runtime integrity without executing the project's commands.
Keep using `./factory` for project work.

- **Different platforms.** New portable launchers support a different developer
  OS or CPU. Setup authenticates both release images and runs only native code.
  A v0.4.0 project needs the original OS and CPU until the team upgrades its launcher.
- **Private clones.** The v0.4.2 CLI preserves stricter checkout permissions
  such as `umask 077`. The v0.4.1 global CLI requires the original file modes.
  If that CLI rejects an owner-only clone, keep its permissions and update only
  your global CLI to v0.4.2. The project can stay pinned. Group-writable
  paths, missing owner permissions and changed scripts still fail setup.
- **Team upgrades.** Upgrade from the platform that owns the tracked files.
  Use a checkout with the original release permissions for that upgrade.
  If a pull changes the pinned version, keep your existing work and use setup
  in a fresh clone. Setup never replaces a different or partial installation.
- **Setup stopped.** Preserve existing files and any recovery evidence. Review
  edits to shared Factory files with the team. For interrupted publication,
  use a separate fresh clone. Keep `ci prepare --ephemeral` for disposable CI.

### Restore without Homebrew

If the tap is behind, you can use the [signed bootstrap executable](https://github.com/anoop2811/software-factory-template/releases/tag/v0.4.2)
once, outside the checkout. The website installer sets up projects and does
not install a global CLI. From the clone root, use an authenticated GitHub
CLI with attestation support. This example checks the release tag, source
commit and signing workflow before granting execute permission.

```sh
(
  set -eu
  umask 077
  repo=anoop2811/software-factory-template
  tag=v0.4.2
  case "$(uname -s)-$(uname -m)" in
    Darwin-arm64) target=darwin-arm64 ;;
    Darwin-x86_64) target=darwin-amd64 ;;
    Linux-aarch64|Linux-arm64) target=linux-arm64 ;;
    Linux-x86_64) target=linux-amd64 ;;
    *) echo 'Unsupported platform' >&2; exit 1 ;;
  esac
  scratch=$(mktemp -d) || exit 1
  trap 'rm -rf -- "$scratch"' EXIT
  asset="factory-bootstrap-$tag-$target"
  revision=$(gh api "repos/$repo/commits/refs/tags/$tag" --jq .sha) || exit 1
  [ "${#revision}" = 40 ] || exit 1
  gh release download "$tag" -R "$repo" --pattern "$asset" --dir "$scratch" || exit 1
  gh attestation verify "$scratch/$asset" -R "$repo" \
    --source-ref "refs/tags/$tag" --source-digest "$revision" \
    --signer-workflow "$repo/.github/workflows/runtime-release.yml" \
    --deny-self-hosted-runners || exit 1
  chmod 700 "$scratch/$asset"
  "$scratch/$asset" setup
)
```

If any step fails, stop and inspect the error. Keep the existing checkout
and its permissions intact. The downloaded executable is temporary.

<a id="preview-project-context-in-a-development-build"></a>

## Preview project context

With v0.4.2 installed, run `./factory context preview --file docs/refunds.md`
at the project root. From a direct subdirectory such as `tests/`, run
`../factory context preview --file docs/refunds.md`. Both commands select the same
project file. From any depth, use `"$(git rev-parse --show-toplevel)/factory"` as
the launcher. You can repeat `--file` to preview several files with budgets disabled
and no catalog. For a project on v0.2.1, [preview the upgrade](UPGRADING.md#ordinary-go-upgrades) first.

```sh
./factory context preview --file docs/refunds.md --file tests/refunds.feature
./factory context preview --file docs/refunds.md --max-bytes 8192 --json
./factory context preview --request tasks/refund.json --json
```

Every path starts at the worktree root, even when you run the command from a subdirectory. Preview
reads whole files from the working copy, including explicitly selected, non-ignored untracked files.
The output identifies each excerpt, its line range and SHA-256, and the canonical payload size.
The digest covers the payload, the ordered request, its effective byte cap and the selected
catalog declarations, including their allowed roles. Changing the cap changes the digest
even when the excerpts are identical. Items with the same path, range and kind share
their text. Two skills pointing to one procedure retain both citations. Selecting that
file as source evidence produces a separate item. Select regular UTF-8 text files with a single hard link.
Preview refuses symlinks anywhere in the selected path, special files and files containing NUL bytes.
The command reserves the path components `.git` and `.factory` case-insensitively on every filesystem.
Inspect the evidence before pasting it into a client. Preview makes zero model calls and creates no factory state.

Save a selection to repeat it from any directory in the worktree. For example,
`tasks/refund.json` can select two lines of a design note and a complete test file:

```json
{
  "version": 1,
  "select": [
    {"file": "docs/refunds.md", "lines": [3, 4]},
    {"file": "tests/refunds.feature"}
  ],
  "role": "reviewer",
  "max_bytes": 8192
}
```

Both the request path and its file paths start at the worktree root. Lines start at 1
and include both ends of the range. The excerpt preserves original line endings and
its citation hashes the whole file. An optional role identifies the intended reader
in the digest. For a saved request, set the allowance in the document and supply
`--request` alone or with `--json`. A document listing the same whole files in the
same order and using the same cap produces identical output to `--file` when it
omits `role` and `lines` and its `catalogs` list is empty or omitted.

The default payload allowance is 32 KiB. Set `--max-bytes` to a value from 1 byte to 1 MiB.
Up to 128 selections may name at most 1 MiB per file and 4 MiB of distinct source bytes in total.
The request document has its own 1 MiB limit and uses the same file eligibility rules.
If the excerpts alone exceed the payload cap, the diagnostic lists excerpt sizes before
JSON framing. Otherwise an over-cap diagnostic reports the canonical payload size.
A blocked selection exits 2 with a diagnostic of at most 1 KiB and emits no partial preview.
An operational read failure exits 1. If Git warns while checking file eligibility, preview stops.
Check that the repository index and Git ignore files are readable. See [Spec 003](../specs/003-task-context-and-skills.md#8-api-contract)
for the JSON fields and managed-delivery milestones.

### Validate a context export before using it

Teams can generate a v1 request and catalog in any language. In a factory
source checkout, use the [request schema](../schemas/context/v1/request.schema.json)
for a task and the [catalog schema](../schemas/context/v1/catalog.schema.json)
for its source and skill declarations. Each Draft 2020-12 schema is a
standalone file. Configure your editor or validator with the local schema
path. The factory rejects unknown fields in the exported data, including
instance-level `$schema` annotations.

For example, with the optional `jv` validator installed, run these commands
from the checkout root:

```sh
jv schemas/context/v1/catalog.schema.json schemas/context/v1/examples/valid/catalog-payments.json
jv schemas/context/v1/request.schema.json schemas/context/v1/examples/valid/request-review.json
```

Both checks run offline. Substitute your export for the second argument.
The [rejected examples](../schemas/context/v1/examples/invalid) show a selector
that combines two kinds and a range pin that omits the line numbers.

Next, run the factory against the worktree that contains the declared paths.
From the v0.4.2 factory source checkout, try the schema example:

```sh
./factory context validate --catalog schemas/context/v1/examples/valid/catalog-payments.json
./factory context preview --request schemas/context/v1/examples/valid/request-review.json
```

The preview shows the refund threshold as source evidence and the review
procedure as a skill for the reviewer role. The CLI checks that entry IDs are
unique within each catalog and namespaces are unique across loaded catalogs.
It checks files, range order, optional pins, role compatibility and the payload
cap. Each request or catalog document has a 1 MiB input limit measured in
bytes, including its JSON syntax. Paths use `/` as the separator on supported
Linux and macOS hosts. A backslash is part of a filename on those hosts.

Emit integer fields as plain JSON integers. A schema validator sees
parsed values and may accept equivalent number spellings or miss duplicate
object keys rejected by the CLI. Search requires at least one Unicode letter
or digit. A named source selection can request a producer-supplied summary
with `use_summary: true`. [Select a source-bound summary](#select-a-source-bound-summary)

The [offline tracker examples](../examples/context/tracker-export/README.md) build a request
for one assigned ticket from a local snapshot. For Aha!–Jira, choose the Epic profile when a product
Feature spans several stories. Choose the Story profile when a product Feature corresponds
directly to the assigned ticket. For Linear, the assigned Issue supplies its acceptance criterion.
Its Project and Initiative supply context when linked. A standalone Issue produces a one-item
request. All three profiles include native labels and upstream revisions.

### Include a procedure for a particular role

A catalog names procedures that already live in your repository. For example,
save the following as `team/checkout.json` and put the procedure in
`handbook/review.md`. Paths start at the worktree root. The `path` field names
a file. Optional `scope` describes a directory, so `.` and a trailing slash are
valid there. Preview records the declared scope in the digest.

```json
{
  "version": 1,
  "namespace": "checkout",
  "entries": [
    {"id": "release", "kind": "skill", "description": "Review a checkout release",
     "path": "handbook/review.md", "roles": ["reviewer"]}
  ]
}
```

Inspect a catalog with the project-local CLI:

```sh
./factory context skills --catalog team/checkout.json
./factory context validate --catalog team/checkout.json
```

Use `--catalog` again to inspect another team's catalog in the same command.
`skills` lists qualified IDs, descriptions, scopes, body paths and allowed roles.
It reads only the declarations, so you can discover a procedure before opening
its instructions. The default scope is the worktree root and the default audience
is all roles. The printable listing has a 4 MiB limit. A catalog set with zero
skills prints `No skills declared.` and exits successfully.

Use `validate` after editing a catalog or updating a source export. It checks
declarations and namespace uniqueness, reads each distinct source file once,
checks line ranges, and compares each `range_sha256` with the exact excerpt
bytes, including line endings. A stale pin names the affected ID and exits 2.
Source files share a 4 MiB allowance across all catalogs. To check the contents
or range of a skill, select it in a preview with an eligible role.

Save a request such as `tasks/review.json`:

```json
{
  "version": 1,
  "catalogs": ["team/checkout.json"],
  "role": "reviewer",
  "select": [{"file": "docs/refunds.md"}, {"skill": "checkout:release"}]
}
```

Run `./factory context preview --request tasks/review.json`. The preview labels
the design note as source evidence and the runbook as a skill procedure. A
restricted procedure requires a matching role. Omit `roles` on a skill to allow
any role. The factory reads selected procedure bodies as text, including front
matter. Links and commands inside the text have no effect during preview.

To hand this to **Codex, Claude Code or OpenCode**, read the preview in your
terminal and paste the excerpts you approve into the client's chat as quoted
text. Keep each label, citation and hash with the excerpt. Give the client
your task separately and review any mentions it interprets. A manual paste
leaves the client in control of its role and permissions. The preview digest
identifies the selection you inspected; it does not confirm delivery.

A request can name up to 128 local catalogs containing 1,024 entries in total.
Each catalog has a 1 MiB limit and together they can use up to 4 MiB. The
existing source and payload limits also apply.

### Select an excerpt by its catalog ID

A team can export a ticket once and refer to it by name in multiple tasks.
For example, put the ticket title on line 1 of `exports/refund.txt` and its
acceptance criterion on line 2. Save this catalog as `team/jira.json`:

```json
{"version":1,"namespace":"jira","entries":[
  {"id":"PAY-42","kind":"source","description":"Refund acceptance criterion",
   "path":"exports/refund.txt","lines":[2,2],
   "origin":{"ref":"acme-jira:PAY-42","revision":"r18"}}
]}
```

Save the following as `tasks/refund-source.json` and run
`./factory context preview --request tasks/refund-source.json`:

```json
{"version":1,"catalogs":["team/jira.json"],"select":[{"source":"jira:PAY-42"}]}
```

The preview shows line 2 as source evidence, with its qualified ID, local path,
line range, whole-file hash and the revision declared by the exporter. It reads
the export locally. To detect an edit that silently moves the criterion, add
`range_sha256` to the declaration with the SHA-256 of the exact line bytes,
including the original line ending. A stale pin blocks preview and managed
delivery. To use changed material, inspect it and approve the new digest.

Multiple selectors for the same source range preserve each distinct citation
in request order and include the text once. Each citation counts toward the
payload cap.

### Select a source-bound summary

A team can provide a shorter account of
a named source. Write it against the original excerpt you reviewed and save it
as a worktree file, for example `exports/refund-brief.md`. With the single
source request above, this command prints the `summary` field to add to the
`PAY-42` catalog entry. The optional `jq` command copies the original citation
and supplies `null` for an absent upstream origin.

```sh
./factory context preview --request tasks/refund-source.json --json |
  jq '.payload.items[0].citations[0] | {summary: {path: "exports/refund-brief.md", for: {id, path, lines, sha256, origin}}}'
```

Save a second request, for example `tasks/refund-brief.json`, and run
`./factory context preview --request tasks/refund-brief.json`.

```json
{"version":1,"catalogs":["team/jira.json"],"select":[{"source":"jira:PAY-42","use_summary":true}]}
```

The preview contains the summary text, a citation for the original excerpt,
and a citation for the whole summary file. Both citations count toward the
payload cap. Plain source requests and search use the original text. A search
match for an explicitly summarized ID keeps the selected summary.

If the original file changes, even outside the cited lines, or the upstream
revision changes, review the source again before updating the summary and its
binding. Editing the summary alone changes the preview digest. For a managed
run, use the digest from the new preview. Summary selection runs locally and
makes zero model calls. [Managed delivery](#managed-context-delivery)

### Find relevant context in a monorepo

Add `search` to a saved request. For
example, the payments team can require a shared policy file and use the rest
of its 8 KiB allowance for matching catalog entries:

```json
{
  "version": 1,
  "catalogs": ["team/payments.json"],
  "select": [{"file": "shared/policy.md"}],
  "search": {"query": "refund approval", "scope": "services/payments"},
  "max_bytes": 8192
}
```

Save this as `tasks/refund.json` and run `./factory context preview --request
tasks/refund.json --json`. A catalog entry's `scope` identifies the directory
that consumes it. A payments rule can point to a file under `shared/`. The
query includes entries scoped to `services/payments` or its descendants.
Entries scoped to `.` are outside that subtree. Select a shared entry by ID
to require it from any scope. Omit the request scope to search the entire
worktree. Omit `select` for a search-only request.

The factory matches whole words in qualified source IDs, descriptions and
tags using Unicode simple case folding. A word in the namespace can match
every source in that catalog. More distinct matching words rank higher. Ties
use ascending qualified ID. Search reads tracked working-copy
sources, so edits are visible before commit. Required selections can also
include eligible untracked files. Skill procedures require explicit selection.

Each `included` record lists the citations admitted for its reason and the
`item_index` of the excerpt. Read `payload.items[item_index].citations` for
the complete set. Required items come first. A required `source` ID that
also matches the query keeps its explicit record. A required `file` has no
catalog ID. A matched entry for that same excerpt can add its own citation
if its file is tracked and the citation fits the cap. The text appears once.

Ranks start at 1 and count all matches before packing. An explicit ID match
occupies a position, so subsequent search ranks can have gaps. The `omitted`
array identifies each skipped match by ID and rank. The reasons are
`byte_limit` (the whole excerpt or added
citation would exceed the payload cap), `read_limit` (the remaining source-read
allowance is too small), `stale_range` (the pinned excerpt changed) and
`ineligible` (for example, an untracked file). A smaller, lower-ranked match
can still fit.

Narrow queries that match more than 64 sources or whose qualified result IDs
exceed 4 MiB combined. Required and optional source reads share a separate
4 MiB allowance across distinct paths. Search makes zero model calls. With no
matches, JSON preview returns `search_status: "no_matches"`. If every match is
omitted, it returns `"no_admitted_matches"` with the omission records. A
matching catalog ID already selected via `source` counts as admitted.
A managed run requires
at least one payload item. Changing the query, its effective scope or the
ordered selections changes the digest, even if the excerpts stay the same.

### Generate a source catalog from existing Markdown

Use the Markdown generator to make sections of a handbook, decision
log or set of design notes available to context requests. From the factory
repository root, this example indexes level-2 headings in the decision log.
It preserves an existing catalog if generation fails.

```sh
(
  set -e
  tmp=$(mktemp ./decisions.json.XXXXXX)
  trap 'rm -f "$tmp"' EXIT
  ./factory context catalog markdown --namespace decisions --level 2 -- docs/DECISION_LOG.md > "$tmp"
  ./factory context validate --catalog "$tmp"
  mv "$tmp" decisions.json
)
```

For several files, pass their paths after `--`. For example, use
`./factory context catalog markdown --namespace lessons --level 1 -- memory/lessons/*.md`
to print one catalog covering the factory's lesson files. Each entry describes a
section by its original heading. In a saved request, include the generated catalog
in `catalogs` and select `{"source":"decisions:h-…"}` using the full `id` from the
entry. The generator, validator and preview run locally without model calls.

Choose an ATX heading level from 1 (`#`) to 6 (`######`). A section includes
subheadings, ending at the next top-level heading of equal or higher rank.
Headings inside code blocks, quotes and list items do not create entries.
Each selected title must be nonempty and unique within its file. Moving a
section within the file preserves its ID. Renaming the file or title changes
the ID. Regenerate after edits to refresh line numbers and excerpt hashes.
If two headings must keep the same title, write a catalog by hand and assign
each section its own ID. Use LF or CRLF for heading boundaries. A bare CR
inside a section is preserved, but a heading after a bare CR can start midway
through a catalog line. The generator reports that boundary so you can convert
the file's line endings.

One invocation accepts up to 1,024 distinct paths, 1 MiB per file, 4 MiB of
source text in total, and produces up to 1,024 entries in a 1 MiB catalog.
Use separate namespaces for catalogs you want to load together. Files without
matching headings contribute no entries.

<a id="deliver-an-approved-preview-to-codex"></a>
<a id="deliver-an-approved-preview-to-claude-code-or-codex"></a>
<a id="managed-context-delivery"></a>

### Deliver an approved preview to a managed coding agent

Enable `budget_enabled: true` in the project's
`factory.yaml`. Run `./factory context preview --request tasks/review.json`, read
the excerpts, and copy the 64-character digest from that preview. Put the work
you want the reviewer to do in `task.md`. From the same worktree, replace the
placeholder with the digest you inspected. Choose `--harness claude`,
`--harness codex` or `--harness opencode`.

```sh
digest='PASTE_YOUR_REVIEWED_DIGEST_HERE'
./factory budget run --harness claude --role reviewer --session checkout --task release \
  --prompt-file task.md --context-request tasks/review.json --expect-context "$digest"
./factory budget report --session checkout --json
```

A request with a `role` requires that exact budget role. A file-only request
can omit `role` and be used by any budget role. A restricted skill always
requires an eligible role in the request. A changed selection or incompatible
role stops the launch before it uses an attempt. A successful reservation follows the usual budget limits and
may consume paid usage. The adapters write your task, guidance on interpreting
the material, and the approved payload to standard input. Claude Code selects
its configured role with `--agent`. Codex includes its role instructions in the input.

OpenCode selects its role with `--agent`. Before reserving an attempt, the
factory checks for a stable 1.x CLI and confirms that `opencode debug agent <role>`
returns the requested name with mode `primary` or `all` under the launch configuration.
OpenCode 2.x uses a separate service with a different lifetime. For 2.x, use
the manual preview handoff described above. [OpenCode compatibility](BUDGETS.md#compatibility-evidence)

Find the run ID in the report. `context_digest` identifies the preview,
`context_payload_bytes` counts its canonical JSON bytes, and
`context_delivery: written` means the factory wrote the complete framed input
to the child's pipe. An incomplete or unobserved write stays `unconfirmed`,
including when the process exits successfully. Model use of the material is
unobserved. The [multi-team example](../examples/context/multi-team/README.md)
shows how to reuse one reviewer request across all three harnesses.

<a id="factory-console-in-development-builds"></a>

## Factory Console

From the root of a v0.4.2 project, start the [Console](../specs/004-factory-console.md).
If your project still runs v0.3.0, [upgrade the local CLI](UPGRADING.md#ordinary-go-upgrades)
first. Updating Homebrew alone leaves that copy unchanged.

```sh
./factory ui --no-history
```

Open the printed URL on the same machine. Keep it private. Anyone who can
reach the listener with the URL can read task metadata. This first run
skips SQLite and shows this checkout's board. A new project can be empty.
Stop with Ctrl+C and run `./factory ui` to include [local history](#local-daily-history).
Stop the Console before upgrading.

To explore an example without running a check, see the [local macOS pilot](CONSOLE_PILOT.md).
It shows why a completed review and a failed manual check can appear together.

Start with **Needs you**. Select a task to see why it needs attention.
The task panel shows up to five recent project checks, newest first, with
recorded outcome, exit code or terminating signal, and duration when available.
Missing timing does not hide the result. A supervisor timeout shows a deadline
even if the check produced no output. New failed checks
can include one signal. When several match, the first category in this
list wins regardless of output order — missing command, permission denied,
build failure, test failure, deadline. Matching is case-sensitive. A test
that prints a TypeScript compiler error can therefore show a build failure
even when the assertion failed. Treat the signal as a clue. Raw output is
discarded. Unrecognized messages and older checkpoints may have no diagnostic.
**View status command** reveals a read-only CLI summary. The task panel
shows **Overview**, **Attempts** and **Context**.
On a narrow screen, use **Back to board** to return to the selected card.
A receipt records delivery, never whether the
model followed the instructions. Unknown costs remain unknown.

| Column | What to do |
| --- | --- |
| Needs you | Inspect the failure, handoff or missing history. Confirm prior work has stopped before retrying. |
| Recorded active | Check the owning terminal if progress stalls. An active record can outlive its process. |
| Finished locally | Review the changes, test coverage and independent CI. A passing manual check covers only its configured command. |

Use **Session** to separate tasks with identical names. Switch to **Harness**
to group by the active or latest recorded agent, or the loop when no agent
invocation is available. Earlier roles remain under **Attempts**. The page
follows system appearance at startup and offers a light/dark toggle.

Open **Usage** to compare all recorded agent runs in this checkout. Sort
**Tasks to inspect** by agent time, unsuccessful runs or repeated work, then
select a row to open its attempts. A repeat means another invocation of the
same role for the same session and task. An implementer handing off to a
reviewer counts as two runs and zero repeats. Unsuccessful runs include
interruptions and timeouts. They do not measure test failures.

Agent time sums elapsed seconds for ended invocations. Parallel work can
overlap. Loop time and manual checks are excluded. The cost figure adds
available client estimates and shows how many ended runs reported a value.
Input and output tokens have independent coverage. Harnesses can count
cached and reasoning tokens differently. These figures describe recorded
usage and cannot establish a bill, productivity or time saved.

The console reads local [budget history](BUDGETS.md) and [loop checkpoints](LOOPS.md)
independently every five seconds while visible. Ordinary interactive chats and
unmanaged terminal activity do not appear. A missing or unreadable source can
limit what the board shows. The page cannot run, retry or approve work.

For an empty board, open another terminal in the same checkout and preview
the configured command with `./factory loop plan --harness codex --session local --task first-check`.
If you trust the command, run `./factory loop run --mode manual --harness codex --session local --task first-check`.
This executes the project check and records a checkpoint without launching
an agent. The plan alone leaves the board empty.

### Local daily history

Run `./factory ui` and open **Usage → Daily history**. No separate database,
model call, account or background service is required. Budget runs and bounded
loops attempt to save usage after returning a record, even with the UI closed.
An interrupted command, busy lock or unavailable database can delay recording.
The console opens the live board while it reconciles the ledger in the
background. It repeats the sync every 30 seconds and labels unavailable or
stale snapshots.
Refreshing the page never writes history.

Each day shows invocations, unsuccessful outcomes, elapsed agent time,
reported input and output tokens and estimated USD. Each counter has its own
coverage. A missing estimate is unknown. Dates use the UTC start of each run.
A successful sync keeps today and the previous 89 dates by default, skips
undated and future dates, and counts each run ID once. Manual checks appear
only on the board. **Current ledger** shows individual attempts and can cover
a different period. Runs removed from the ledger before capture are lost.

| Setting | Effect |
| --- | --- |
| `./factory ui --no-history` | Ignore SQLite for this console session. Other commands keep their own settings. |
| `export FACTORY_HISTORY_DAYS=30` | Keep 30 UTC dates on the next successful sync. Choose 1–365. Use a consistent setting across terminals. |
| `export FACTORY_HISTORY_DAYS=0` | Disable SQLite reads and writes for commands started in this shell. An invalid nonempty value also disables history. |
| `unset FACTORY_HISTORY_DAYS` | Restore the default 90 days for new commands. |

**Shortening retention deletes older SQLite records at the next successful sync.**
Every writer shares the same database. Changes from one terminal affect all
others in this checkout. Records no longer in the ledger cannot be restored
by increasing retention again.

Disabling history preserves the database and the operational JSON ledger.
Re-enabling it can import eligible entries from that ledger, including runs
made while recording was off. Set the variable in every relevant shell or
runner and restart open consoles. The earlier `--history` flag still works
and respects the environment setting.

The private, unencrypted `.factory/telemetry.sqlite` stores a run ID hash,
UTC day, harness, outcome, elapsed seconds, reported input and output counts
and estimated cost when available. It omits prompts, responses, task and
session names, commands and model names. Keep `.factory/` out of Git.
The JSON ledger and checkpoints remain authoritative. Neither the CLI nor
the browser sends this history to a service.

The console reports a failed sync independently of the live board.
The database is limited to 32 MiB. To reset, stop all consoles, budget runs
and loops, then move or remove only `.factory/telemetry.sqlite`. A later
sync rebuilds from eligible ledger entries. Cleanup happens only during sync.

## Command map

| Command | When to use it | Example and effects |
|---|---|---|
| `help` | Discover the public commands | `./factory help` prints the selected runtime's command list. No model call. |
| `init` | Set up a new project | Go `./factory init ../new-project --pack go,typescript` uses the selected installed release, or v0.4.2 from this source revision. To choose another release, pass `--ref TAG` for a stable tag or `--go-candidate TAG` for a prerelease. `--local --source /path/to/clean-factory` builds committed local source. Prompts for settings and consent, installs the selected runtime and proves gates. Fresh setup installs the OpenCode hook without npm. No model call. See [initialization](migration/INIT.md). |
| `setup` **Go only** | [Restore a cloned project](#restore-a-cloned-project) | Use the global CLI at the clone root. Run `factory setup` to authenticate and restore the project’s pinned private runtime. |
| `ui` **Go only** | Inspect local agent activity | `./factory ui` starts the read-only [Factory Console](#factory-console). Keep the printed URL private. Use `--no-history` to skip SQLite for this session. No model call. |
| `doctor` | Diagnose installed factory health | `./factory doctor` reports armed, inert and stale gates and runs isolated break/fix probes. It does not repair configuration. No model call. |
| `upgrade` | Update the factory installation | Go `./factory upgrade --dry-run --json` previews the stable release declared by the running controller (v0.4.2 in this release). Override with an exact stable `--ref TAG` or `FACTORY_REF`; use `--go-candidate TAG` for an explicit candidate. `upgrade --local --source DIR` builds committed source and needs `--before-source DIR` for Go predecessors. Apply with `--confirm PROPOSAL_DIGEST --quiescent` after reviewing a fresh preview. See [ordinary Go upgrades](UPGRADING.md#ordinary-go-upgrades). The direct source upgrade adapter uses this same Go controller. |
| `ci prepare` **Go only** | Prepare a disposable checkout's missing private runtime | Invoke a separately trusted native binary: `/path/to/trusted/factory ci prepare --go-candidate TAG --origin-target darwin/arm64 --ephemeral`, or use the [authenticated installer entrypoint](migration/CI_PREPARATION.md#bootstrap-without-an-existing-native-executable). Authenticates exact origin/host release images and reprojects clean tracked factory assets for this job. No model call. This is not an upgrade or repair command. |
| `ci review-client` **Go only** | Acquire a standalone review executable in disposable scratch | `/path/to/trusted/factory ci review-client --go-candidate TAG --expected-revision COMMIT --output /absolute/new/client-directory`. Requires an exact release and matching full source commit; writes one private executable and emits a JSON identity receipt. The trusted installer exposes the same operation. No project mutation, compiler, Python or model call. See [bootstrap scope and prerequisites](migration/CI_PREPARATION.md#standalone-review-client). |
| `ci workflow` **Go only** | Render a workflow for an installed factory | `./factory ci workflow --go-candidate TAG --origin-target darwin/arm64 --installer-revision COMMIT` prints GitHub Actions YAML. All selectors are explicit; `COMMIT` is a reviewed lowercase forty-character installer commit SHA. No project inspection, acquisition, file publication or model call. Review application setup and existing workflows before installation; see [workflow generation](migration/CI_PREPARATION.md#render-a-workflow-for-review). |
| `sync` **Go only** | Regenerate harness adapters after canonical role/model changes | `./factory sync all`, or select `opencode`, `claude` or `codex`. Writes derived harness files; inspect their diff. Script equivalent: `make sync-harnesses`. See [orchestration](migration/ORCHESTRATION.md). |
| `prereq` **Go only** | Find missing tools before setup/checks | `./factory prereq` checks tools and the configured product Go minimum. `FACTORY_HARNESS=codex ./factory prereq` selects Codex discovery. Executes tool discovery/version probes. Script equivalent: `make prereq-check`. |
| `check` | Run the pre-push checks | `./factory check` runs the configured gate/build/test stages. These execute project commands and may generate their normal outputs. Local Git activation is opt-in; see [full pre-push setup](HOOKS.md#full-pre-push-checks). |
| `selftest` | Watch deterministic enforcement reject broken fixtures | `./factory selftest`, `scripts/selftest/run.sh` and `make selftest` run fourteen core gate violation/healthy-control pairs in private fixtures, using source assets beside the invocation or the selected installation. The native proof engine uses no compiler, Python or model; source invocation first builds the CLI. Factory contributors run `scripts/selftest/development.sh` separately for the broader current and historical regression suite, also selected by this repository's configured check. See [orchestration](migration/ORCHESTRATION.md). |
| `eval` **Go only** | Inspect harness wiring or evaluate agent quality | `./factory eval structural --harness=codex` checks wiring locally. `./factory eval golden --harness mock --runs 1` uses the local mock runner and writes results. Explicit real runners can call paid models. See [evaluation](../eval/README.md). |
| `review` **Go only** | Ask the configured adversarial provider to inspect a saved diff | `./factory review change.diff` sends the diff to the configured provider and can incur charges. It is advisory and does not replace tests or human review. Script path: `scripts/adversarial-review.sh`. |
| `review-batch` **Go only** | Review complete exact-revision diffs in bounded batches | `./factory review-batch --diff change.diff --files files.json --base BASE_SHA --head HEAD_SHA --repository OWNER/REPO --output NEW_DIRECTORY --plan` plans locally and writes reports. Normal execution can call a paid model; GitHub mode also publishes review results. See the boundaries below. |
| `review-lane` | Manage advisory PR review | `./factory review-lane status`, `enable`, `disable`, `pending` or `secret-name`. Enable/disable changes configuration/workflow files; later review jobs consume provider usage. See [review lane](REVIEW_LANE.md). |
| `metrics` | Inspect local repository activity and enforcement | `./factory metrics --json`, `./factory metrics --days 7`, or `./factory metrics --html --no-open`. HTML writes a local page; without `--no-open` it opens your browser. No model calls or upload. See [metrics](METRICS.md). |
| `report` | Read gate/block history and a labelled cost estimate | `./factory report` reports locally; `./factory report --clear` resets the block log. This is distinct from actual invocation accounting in `budget report`. |
| `context` **Go only** | Preview cited files or a saved request, list skills, validate a catalog or generate one from Markdown headings. | `./factory context preview --file README.md --json`. Local preview makes zero model calls. [Context walkthrough](#preview-project-context) |
| `budget` **Go only** | Plan, bound or report factory-managed model invocations | `./factory budget plan --harness codex --session work --task issue-1`, `run ... --prompt-file task.md`, or `report --session work --json`. Only explicit `run` invokes a model, with `budget_enabled: true`. See [budgets](BUDGETS.md). |
| `loop` **Go only** | Run a manual check or a bounded implementation/review/repair loop | `./factory loop plan --harness codex --session work --task issue-1`; actions are `plan`, `run`, `resume` and `status`. Manual mode runs the configured check once; bounded mode requires explicit enablement and shares budget accounting. See [loops](LOOPS.md). |
| `migrate-config` | Convert old flat configuration safely | `./factory migrate-config --dry-run` previews conversion of `factory.config` to `factory.yaml`. Remove `--dry-run` only after reviewing; conversion preserves an adjacent backup and refuses conflicting state. It does not activate a Go installation. See [configuration migration](migration/CONFIG_MIGRATION.md). |

The three `ci` subcommands use the flag name `--go-candidate` for both stable and prerelease tags. Use `v0.4.2` for `TAG` to select this release. Generated workflows pin the installer revision and record the installation’s actual origin target.

**Go-pack prerequisite check.** The initializer can write a two-part `go_min_version` such as `1.26`. The released `prereq` command requires a three-part minimum and reports “cannot be compared” even for a newer installed Go. Set `go_min_version` in `factory.yaml` to the full minimum patch your project supports, then run `./factory prereq` again.

## Everyday workflow

From an initialized project with a Git commit and a configured check command:

```sh
./factory help
./factory doctor
./factory budget plan --harness codex --session maintenance --task issue-1
./factory budget report --session maintenance --json
./factory loop plan --harness codex --session maintenance --task issue-1
./factory metrics --json
```

Plans/reports do not launch models. A budget plan can return exit 2 with a disabled
or exhausted-budget explanation; that is not an instruction to enable spending.
Use `--harness claude` or `--harness opencode` for those adapters. `doctor` executes
gate probes, and `check`/manual loops execute your configured project commands;
review those commands as you would any build/test tooling.

Authenticated v0.4.2 initialization also writes
`.github/workflows/factory.yml` with installed-runtime preparation and the selected
language-pack setup. Its ordinary PR evaluation is mock-only. Existing application
workflows are preserved; an occupied `factory.yml` refuses initialization before
publication. Local-source init cannot generate a downloadable release workflow.
See [initialized CI](migration/CI_PREPARATION.md#ci-created-by-current-initialization)
and [the opt-in review lane](REVIEW_LANE.md#runner-runtime) for authenticated
runtime preparation and workflow migration. The [stable release record](migration/GO_RELEASE_READINESS.md#stable-v020) lists the qualified targets and migration exercises.

## Explicit model execution

`budget run`, bounded `loop run`, live evaluation, `review` and non-plan
`review-batch` can consume paid usage. Budget/loop limits cover factory-managed
invocations, not unrelated interactive work or every model turn inside a harness.
Review batching has its own request/token/input/time allowances; it does not debit
the budget/loop ledger. Reported client costs are estimates, not billing ceilings.

For a bounded loop, set both `budget_enabled: true` and `loop_enabled: true`,
review limits in [BUDGETS.md](BUDGETS.md) and [LOOPS.md](LOOPS.md), then deliberately run:

```sh
./factory loop run --mode bounded --harness codex --session feature-work --task issue-1 --prompt-file task.md
```

A separate reviewer consumes attempts too. Read `loop status` and its next action
after an interruption; bounded `resume` does not restart model calls automatically.

## Batched review and CI

Local/offline mode takes a complete Git diff, GitHub-format files manifest, exact
base/head commit IDs, repository and new output directory under real, nonsymlinked
parents. Supply `--diff`,
`--files`, `--base`, `--head`, `--repository`, `--output`, plus optional `--plan`
and `--cache`. Only this mode supports `--plan`: it reads your supplied files and
writes reports without contacting a provider. Removing `--plan` enables configured
OpenRouter review and requires the review API key.

`./factory review-batch github --pr NUMBER --repository OWNER/REPO --output NEW_DIRECTORY`
is the CI integration. It requires `GITHUB_TOKEN` with the necessary repository,
comment and check permissions, fetches same-repository PR data, calls the configured
review engine and publishes its coverage/review result to GitHub. It does not
support `--plan`; do not use it as an offline preview. Explicit `--expected-base`
and `--expected-head` selectors pin review to the intended full commit SHAs.
See [the batching contract](adr/0100-batched-review.md).

Completion reports measure file/fragment coverage; they are not approval. A failed
or incomplete review remains incomplete. The lane executes its trusted base
client; PR content is untrusted review data, never executable setup.

## Maintainer tools and compatibility adapters

Contributors can use `./factory` directly with the provisioned Go toolchain and
module cache. It builds offline, preserves caller input and publishes one ignored
developer output. Provision the locked modules with `go mod download` first. A failed source build preserves the previous developer output and exits before invoking it.
Concurrent commands retain separate private executables until each returns;
normal completion removes only its own private file. They can also build the
native command explicitly:

```sh
go build -o factory-go ./cmd/factory
./factory-go help
./factory-go sync --help
./factory-go budget --help
./factory-go loop --help
```

Keep the tracked `factory` launcher intact. Ordinary source-built Go init selects
an authenticated release rather than copying the checkout's scaffold. The default is v0.4.2. Use `--ref TAG` to pin a stable release,
`--go-candidate TAG` to select a prerelease, or `--local` to build committed source. Other
source commands can still require assets beside the invoked executable. A detached
development binary does not acquire installed identity.

`cmd/factory-stage` and `cmd/factory-package` are maintainer build/qualification
utilities. They stage verified artifacts and construct release packages; regular
users do not need to learn or install them. Internal bridge protocols and
`--installation` image operands support adapters/maintainer recovery and are not
another daily CLI. Retained direct/sourceable script paths route to the declared
implementation in a selected Go installation. See [orchestration](migration/ORCHESTRATION.md)
and [the installation contract](adr/0098-whole-installation-upgrade-and-rollback.md).
