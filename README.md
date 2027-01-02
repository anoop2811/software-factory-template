# Why use a software factory?

A coding agent can take a request all the way to a pull request. It can also make a failing test pass by changing the expected answer. How does the next person know the customer’s problem was solved?

A **software factory** gives the team a repeatable way to answer that question. Agree on the result, run the same checks before and after the change, and give a reviewer the evidence.

[Stripe’s engineers](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2) combine agent work with scripted checks and human review. [A team at OpenAI](https://openai.com/index/harness-engineering/) turned architectural rules into automated checks. [Start with your own tests and review process](https://softwareaifactory.sh/docs/#principles) before deciding what else to automate.

## Where Software AI Factory fits

Software AI Factory is an open-source CLI that sets up shared roles and checks for Codex, Claude Code and OpenCode in a Git project. You can keep your tests and CI, limit managed retries and record what ran.

Already using test-driven development (TDD) or BMAD? Keep your tests. If you want the agent fixing a bug to leave those tests alone, [set up and try the test-edit rule](https://softwareaifactory.sh/docs/#rules). An active hook can refuse a matching edit by the implementer. Shell edits can bypass it, so still review the diff.

- [Decide whether Factory fits](https://softwareaifactory.sh/docs/#compare) alongside your coding tool, instructions and CI.
- [Walk through a first change](https://softwareaifactory.sh/docs/#practice) from a customer complaint to a reviewable fix.
- [Try a hands-on exercise](https://softwareaifactory.sh/docs/#lab) in a temporary repository without an agent or API key.

**Try it without changing your project.** With the [global CLI](#install-with-homebrew) installed, run this in a Git repository that has a README. Substitute any small, non-ignored text file.

```sh
factory context preview --file README.md
```

Read the selected text and its line references before sharing it with an agent. This preview writes no Factory files and makes no model call. [Try a complete example](https://softwareaifactory.sh/docs/#try) even if you have no repository yet.

| What do you want to do? | Start here |
|---|---|
| Build a new project | [Set up language checks, roles and CI](https://softwareaifactory.sh/docs/#setup) |
| Use the tests and pipeline you already have | [Try one check before adopting shared files](https://softwareaifactory.sh/docs/#adopt) |
| Keep Factory out of commits | [Record checks with local exclusions](https://softwareaifactory.sh/docs/#personal) or [keep the entire installation in a separate clone](https://softwareaifactory.sh/docs/#private) |
| Change a feature or fix a bug | [Follow one change](https://softwareaifactory.sh/docs/#context) from the requirement through optional agent limits, checks and review |
| Delegate part of a change | [Choose an agent role](https://softwareaifactory.sh/docs/#harnesses) — spec-writer, implementer, refactorer, reviewer or wiki-maintainer |
| Investigate a failed check or retry | [Open the Factory Console](https://softwareaifactory.sh/docs/#console) with `./factory ui` and compare recorded attempts |
| Check what protects the team | [See which hooks and CI checks run](https://softwareaifactory.sh/docs/#safeguards) or [inspect repeated failures and evals](https://softwareaifactory.sh/docs/#measure) |
| Maintain an installed project | [Troubleshoot](https://softwareaifactory.sh/docs/#trouble), [preview an upgrade](#updating-the-cli-and-your-project) or [find a command](https://softwareaifactory.sh/docs/#commands) |

**New in v0.4.2** · [Restore a cloned project](https://softwareaifactory.sh/docs/#clone) with `factory setup` even when Git makes files accessible only to you. Keep your team’s pinned version, file permissions, hooks and CI. [Release guide](https://github.com/anoop2811/software-factory-template/blob/v0.4.2/docs/releases/v0.4.2.md)

## Quick start

Both setup methods use Git and an authenticated GitHub CLI (`gh`). The packaged CLI needs no Go compiler or Python. Fresh v0.4.2 setup installs the OpenCode hook without running npm.

### Install with Homebrew

Install the prebuilt CLI once per machine. v0.4.2 supports macOS 15+ and Ubuntu 24.04+ on arm64 and amd64.
Review the [formula](https://github.com/anoop2811/homebrew-tap/blob/main/Formula/factory.rb) first. Homebrew executes Ruby code from this third-party tap and installs `gh` as a dependency.
Use the full name to distinguish this CLI from the [unrelated Factory.app cask](https://formulae.brew.sh/cask/factory).
If Homebrew requests [trust](https://docs.brew.sh/Tap-Trust), limit it to the formula with `brew trust --formula anoop2811/tap/factory`.

```sh
brew install anoop2811/tap/factory && factory help
```

### Restore a cloned project

If your team committed `./factory` and `.factory-version`, Git left out the
machine-specific runtime. From the project root, use a trusted global
v0.4.2 CLI. Check `factory init --help` for `Default: v0.4.2`. The command
first shipped in v0.4.1, which rejects owner-only clones. If the tap is
behind, wait or [restore without Homebrew](https://github.com/anoop2811/software-factory-template/blob/v0.4.2/docs/CLI.md#restore-without-homebrew).

```sh
gh auth status && factory setup
```

Once you trust the project, run `./factory doctor`. A v0.4.0 project needs
the original OS and CPU. See [platforms and recovery](https://github.com/anoop2811/software-factory-template/blob/v0.4.2/docs/CLI.md#restore-a-cloned-project)
if setup stops. Keep `ci prepare --ephemeral` for disposable CI.

### Set up a project

Already have an installed `./factory`? [Preview an upgrade](#updating-the-cli-and-your-project) instead of running `init` again.
For a new setup, check `gh auth status` and run `gh auth login` if needed.
The tap updates separately from GitHub releases. Check the installed default with `factory init --help`. Pin the project version explicitly even if the global CLI is older.
The first available selection wins, in this order — `--ref`, `FACTORY_REF`, then the CLI default.
Run this from the root of a [new project](https://softwareaifactory.sh/docs/#setup).
For an established project, choose [keep existing CI](https://softwareaifactory.sh/docs/#adopt)
or [keep Factory local](https://softwareaifactory.sh/docs/#private) first. Initialization
adds a workflow and can change shared files, including CODEOWNERS and Makefile.

```sh
factory init --ref v0.4.2 --pack go && ./factory doctor
```

Choose `--pack go,typescript` for both packs or `--pack none` for the core alone.
The CLI [checks GitHub attestations and SHA-256 digests](https://github.com/anoop2811/software-factory-template/blob/8f55b2738363cafa72c03e2f149203bb1b4c18f2/internal/releasecmd/acquire.go#L197-L219) for the release assets.
It asks for your settings and confirmation, then installs the project-local `./factory` and tests the gates. Use `./factory`
inside the project so everyone runs the version selected for that repository.

- **OpenCode** users should [review existing dependencies](https://github.com/anoop2811/software-factory-template/blob/main/docs/UPGRADING.md#opencode-dependencies) before running the client. Upgrades preserve the project’s hook and dependencies. OpenCode itself can still install packages.
- Pack checks start at the project root. In a **monorepo**, adapt the check command and workflow paths for nested modules or workspaces.
- **Local Git hooks are opt-in.** Follow the [activation instructions](https://github.com/anoop2811/software-factory-template/blob/main/docs/HOOKS.md#full-pre-push-checks) and preserve existing hooks. The tracked `.githooks/pre-push` only blocks direct updates to `main`. Commit-message lint runs in CI or through `make lint-commits`. Initialization does not install a local `commit-msg` hook.

### Install without Homebrew

This example uses the Go pack. For both packs, replace `--pack go` with
`--pack go,typescript` below. Use `--pack none` for the core alone.
With `gh` installed and signed in, paste this block into an interactive terminal at your project root.
It checks the downloaded installer against the SHA-256 of the v0.4.2 script.
Read the script in `less` and press `q` to return. If `less` is unavailable,
the script prints to the terminal. The temporary file is removed on exit.

- `init` authenticates the release assets and sets up the project.
- `fetch` only clones the v0.4.2 Git template or reuses the existing cache unchanged. It skips release asset verification.
- Press Enter to cancel. Only the two choices above proceed. Other input or end of input cancels with status 130.

```sh
(
  installer=$(mktemp) || exit 1
  trap 'rm -f -- "$installer"' EXIT
  curl --proto '=https' -fsSL https://raw.githubusercontent.com/anoop2811/software-factory-template/8f55b2738363cafa72c03e2f149203bb1b4c18f2/install.sh -o "$installer" || exit 1
  expected=89df06dec0be2330499f9e5e181b89f89bf63909c0bc23ccc31555ae6a1b7804
  if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum < "$installer") || exit 1
  else
    actual=$(shasum -a 256 < "$installer") || exit 1
  fi
  [ "${actual%% *}" = "$expected" ] || { echo 'Installer checksum mismatch' >&2; exit 1; }
  if command -v less >/dev/null 2>&1; then
    less "$installer" || exit 1
  else
    cat "$installer" || exit 1
  fi
  printf 'Choose init or fetch, or press Enter to cancel > '
  IFS= read -r action || action=
  case "$action" in
    init) sh "$installer" init --ref v0.4.2 --pack go && ./factory doctor ;;
    fetch) sh "$installer" --ref v0.4.2 ;;
    *) echo 'Cancelled.' >&2; exit 130 ;;
  esac
)
```

### Updating the CLI and your project

`brew upgrade anoop2811/tap/factory` updates the global CLI. Existing projects keep their own version.
The project-local `./factory` has its own default upgrade target. Use an exact stable `--ref` to select a different release.
If you installed the original `software-ai-factory` formula, follow the [Homebrew rename instructions](https://github.com/anoop2811/homebrew-tap#update-the-cli-and-projects-separately).

For a project on v0.2.x, v0.3.0, v0.4.0 or v0.4.1, preview the move to v0.4.2 from the project root.

```sh
./factory upgrade --ref v0.4.2 --dry-run --json
```

Review the proposal and follow the [Go upgrade guide](https://github.com/anoop2811/software-factory-template/blob/v0.4.2/docs/UPGRADING.md#ordinary-go-upgrades) before confirming. For v0.1.6, use the migration steps below.

## Upgrade from v0.1.6 to the Go factory

[v0.4.2](https://github.com/anoop2811/software-factory-template/releases/tag/v0.4.2) ships the Go factory for Ubuntu 24.04+ and macOS 15+ on amd64 and arm64. The installer uses the default built into its own revision. Use the exact tag for both steps so the preview and confirmation select the same release. On the original v0.1.6 installation, a bare local `./factory upgrade` defaults to `main` unless overridden. Use the authenticated installer below for this migration. Keep `--ref v0.4.2` on the preview so an older shell installer cannot select the legacy updater, which omits the preview flags.

Run all three blocks in the same shell. If you open a new shell, define
the helper again before continuing. It checks the installer's
SHA-256 against the pinned value before each invocation and removes the
temporary file on exit. The pinned installer then downloads the selected
release from GitHub and checks the bootstrap against its GitHub attestation.

```sh
factory_installer_042() (
  installer=$(mktemp) || exit 1
  trap 'rm -f -- "$installer"' EXIT
  curl --proto '=https' -fsSL https://raw.githubusercontent.com/anoop2811/software-factory-template/8f55b2738363cafa72c03e2f149203bb1b4c18f2/install.sh -o "$installer" || exit 1
  expected=89df06dec0be2330499f9e5e181b89f89bf63909c0bc23ccc31555ae6a1b7804
  if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum < "$installer") || exit 1
  else
    actual=$(shasum -a 256 < "$installer") || exit 1
  fi
  [ "${actual%% *}" = "$expected" ] || { echo 'Installer checksum mismatch' >&2; exit 1; }
  sh "$installer" "$@"
)
```

Preview from the project root.

```sh
factory_installer_042 upgrade --ref v0.4.2 --dry-run --json
```

Review the proposal, resolve blockers and stop other factory work.
Replace `PROPOSAL_DIGEST` with the complete `proposal_digest` from the preview.

```sh
factory_installer_042 upgrade --ref v0.4.2 --confirm PROPOSAL_DIGEST --quiescent
```

```sh
# After successful activation, use the same public command.
./factory doctor
```

For a published prerelease, replace `--ref v0.4.2` with `--go-candidate TAG` in
both commands, using its exact published tag. The
preview authenticates assets and reports conflicts without changing your project.
Confirmation rechecks the proposal before activation. Unchanged owned obsolete
implementations are replaced or retired; custom files are preserved. Compatible
public script paths remain thin adapters to Go. Recovery copies are inert and
Git-ignored under `.factory/backups/`; qualified later releases prune eligible
older sets while retaining the immediately preceding usable installation.

Read the [upgrade and recovery guide](https://github.com/anoop2811/software-factory-template/blob/main/docs/UPGRADING.md) for prerequisites,
configuration/history preservation, retention exceptions and interrupted upgrades.
For an earlier experimental Go installation, use the freshly downloaded installer
for both preview and confirmation: its old reader may reject metadata from a newer
compiler before handing off. The installer authenticates the new owner first;
see [earlier Go candidates](https://github.com/anoop2811/software-factory-template/blob/main/docs/UPGRADING.md#earlier-experimental-go-installations).
See the [CLI command reference](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md) for the commands available in each
runtime. Installed projects use their packaged Go CLI. The tracked source
launcher builds the CLI with the local Go toolchain and module cache.
A bare installer invocation only fetches source and prints the authenticated
initialization command to use next.
Installing the packaged Go factory requires no Go compiler or Python;
product tools and retained validation gates keep their own requirements.

Fresh v0.4.2 projects receive the updated scaffold README when the target has no README. The factory preserves a project’s existing README, including a copy created by v0.2.0 before publication. For the shipped command behavior, use the [maintained CLI reference](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md) and [upgrade guide](https://github.com/anoop2811/software-factory-template/blob/main/docs/UPGRADING.md).

## Getting started

1. Read [docs/CONCEPTS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/CONCEPTS.md) (~5 min) — why the gates exist.
2. Use the Quick start initializer in your project to install the hook files and exercise isolated gate examples. Activate local Git hooks separately.
3. Run `./factory doctor` any time to see which gates are armed, inert, or stale and exercise the 14 core gate proofs against isolated fixtures.
   - `./factory report` shows what the gates caught, enforced at 0 model tokens, plus one clearly-labeled cost estimate — no vanity "tokens saved" number.
   - `./factory metrics` shows what the factory is doing to your repo: gates armed vs inert, what they blocked, rework, reverts, whether claims carry evidence. Mostly from git history, so it works the day you install. `--json` to export, `--html` for a page. Local only — nothing is transmitted.
4. Read [docs/ADAPTING.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/ADAPTING.md) "Adopting incrementally" to arm gates one at a time.
5. Open [docs/HOOKS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/HOOKS.md) when a gate blocks you and you want to know why.

## Factory commands

The table covers the 21 top-level commands in the released v0.4.2 CLI. The three `ci` subcommands are listed individually. Use `factory help` before setup and `./factory help` once the project runtime is ready. Commands marked **Go only** were absent from the v0.1.6 dispatcher. Use an exact published release for `TAG`; the CI helpers accept `--go-candidate v0.4.2` for the stable release, too. The [CLI reference](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md) explains flags, prerequisites and side effects.

| Command | Purpose | Example |
|---|---|---|
| `help` | List the public commands. | `./factory help` |
| `init` | Initialize a project with its selected authenticated Go release. Current initialization creates ordinary installed CI for the selected language packs and preserves application workflows. Override with stable `--ref TAG`, prerelease `--go-candidate TAG` or clean committed `--local --source DIR`; see [initialization](https://github.com/anoop2811/software-factory-template/blob/main/docs/migration/INIT.md). | `./factory init ../new-project --pack go` |
| `setup` **Go only** | **Global CLI only.** Restore the pinned runtime from the clone root. [Clone guide](#restore-a-cloned-project) | `factory setup` |
| `doctor` | Diagnose armed, inert and stale gates and adapter integrity. | `./factory doctor` |
| `upgrade` | Authenticate a stable Go update and preview changes; override with `--ref TAG`, then apply with fresh confirmation. See [ordinary upgrades](https://github.com/anoop2811/software-factory-template/blob/main/docs/UPGRADING.md#ordinary-go-upgrades). | `./factory upgrade --dry-run --json` |
| `ci prepare` **Go only** | Restore the exact release's private runtime in a fresh disposable checkout using a separately trusted native executable. See [CI preparation and its integration boundary](https://github.com/anoop2811/software-factory-template/blob/main/docs/migration/CI_PREPARATION.md). | `/path/to/trusted/factory ci prepare --go-candidate TAG --origin-target darwin/arm64 --ephemeral` |
| `ci review-client` **Go only** | Acquire an authenticated standalone review executable in new disposable scratch; no project changes or model call. See [review-client bootstrap](https://github.com/anoop2811/software-factory-template/blob/main/docs/migration/CI_PREPARATION.md#standalone-review-client). | `/path/to/trusted/factory ci review-client --go-candidate TAG --expected-revision COMMIT --output /absolute/new/client-directory` |
| `ci workflow` **Go only** | Render an installed-factory GitHub workflow to stdout for review; preserves existing workflow files. See [workflow generation](https://github.com/anoop2811/software-factory-template/blob/main/docs/migration/CI_PREPARATION.md#render-a-workflow-for-review). | `./factory ci workflow --go-candidate TAG --origin-target darwin/arm64 --installer-revision COMMIT` |
| `sync` **Go only** | Regenerate adapters for `all`, `codex`, `claude` or `opencode`; inspect the resulting diff. | `./factory sync all` |
| `prereq` **Go only** | Check required tools and the configured product Go minimum. | `./factory prereq` |
| `check` | Run factory gates and your configured project checks. | `./factory check` |
| `selftest` | Run isolated break/fix proofs of factory enforcement. | `./factory selftest` |
| `eval` **Go only** | Check harness wiring or run structural/golden evaluations. Real runners can consume model usage. | `./factory eval structural --harness=codex` |
| `review` **Go only** | Send a saved diff to the configured advisory reviewer; consumes provider usage. | `./factory review change.diff` |
| `review-batch` **Go only** | Plan or execute complete reviews in bounded batches; local `--plan` makes no provider calls. | [Offline plan and GitHub examples](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md#batched-review-and-ci) |
| `review-lane` | Inspect/manage advisory PR review: `status`, `enable`, `disable`, `pending`, `secret-name`. | `./factory review-lane status` |
| `ui` **Go only** | Inspect managed tasks, attempts, check results and local daily usage in the [Factory Console](#factory-console). | `./factory ui` |
| `metrics` | Read local activity/enforcement metrics; JSON or local HTML output is available. | `./factory metrics --json` |
| `report` | Read gate/block history and a labelled estimate; `--clear` resets the block log. | `./factory report` |
| `context` **Go only** | Preview cited context, validate catalogs, list role-scoped skills or generate entries from Markdown. [Context guide](https://github.com/anoop2811/software-factory-template/blob/v0.4.2/docs/CLI.md#preview-project-context) | `./factory context preview --file README.md --json` |
| `budget` **Go only** | `plan`, `run` or `report` managed model invocations; only explicit `run` launches a model. | `./factory budget plan --harness codex --session work --task issue-1` |
| `loop` **Go only** | `plan`, `run`, `resume` or inspect `status` for manual checks or bounded agent work. | `./factory loop plan --harness codex --session work --task issue-1` |
| `migrate-config` | Preview conversion of legacy flat configuration to YAML; applying preserves a backup. | `./factory migrate-config --dry-run` |

Budgeted model runs and bounded loops require explicit enablement. Real evaluation
runners, `review`, executed `review-batch` and enabled PR review can consume model
usage; planning and local reports do not launch models. Read [budget limits](docs/BUDGETS.md)
and [loop controls](docs/LOOPS.md) before enabling agent execution.

For rollback, interrupted recovery and `upgrade --keep-backup MIGRATION_ID` /
`upgrade --prune-backup MIGRATION_ID`, follow the [upgrade and recovery guide](https://github.com/anoop2811/software-factory-template/blob/main/docs/UPGRADING.md).
The packaging/staging utilities are maintainer tools; regular users keep the one
`factory` CLI. See [maintainer tools](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md#maintainer-tools-and-compatibility-adapters).

<a id="factory-console-in-development-builds"></a>

### Factory Console

From an installed v0.4.2 project, run `./factory ui` and open its private URL on
the same machine. The board is read-only and shows factory-managed work.
Ordinary chats in other terminals stay outside this view.
Start with **Needs you** to inspect recent check results, exit codes and
recognized failure signals. Switch between session and harness swimlanes to
see who last worked on a task. **Usage → Daily history** shows agent time,
unsuccessful runs, reported tokens and estimated costs across ledger rotation.

In a development build, [compare a failure with a retry](docs/CLI.md#compare-recorded-checks-in-the-console)
to see whether the checked source changed, even within one commit.
This comparison is unreleased.

The [Console guide](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md#factory-console)
walks through a first manual check. Budget runs and bounded
loops can record local history even when the UI is closed. SQLite is built in.
The default is 90 days. A missing estimate leaves the total cost unknown.
Use `./factory ui --no-history` to skip SQLite for one console session or
`export FACTORY_HISTORY_DAYS=0` to disable it for all commands in that shell.
[Retention and privacy](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md#local-daily-history)

## The idea

A prompt that says "never edit test files" is a request an agent may or may not honor. A shell hook that exits 2 on the edit is a fact. Put the control in a hook, not in the prompt — that principle is due to Birgitte Böckeler (Thoughtworks), and this template applies it to commit discipline, push gates, role separation, and citation integrity.

The second idea is the Verification Contract: only claim what you've observed. Its three claim levels are WROTE, RAN and OBSERVED. When adding a gate, exercise a deliberate failure and a healthy control. The v0.4.2 installed self-test covers fourteen such pairs. See [docs/CONCEPTS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/CONCEPTS.md).

Workflow recipes describe which role handles each step and where findings get checked. The repository ships review and evaluation recipes. Each harness supplies its own orchestration. See [workflows](https://github.com/anoop2811/software-factory-template/blob/main/docs/WORKFLOWS.md).

## Bounded delivery

Keep each PR focused on one complete, observable function. Include its independent
tests, compatibility behavior, required cleanup and documentation in that PR.
This gives human and AI reviewers one coherent change to follow from requirement
to evidence. Independent functions can proceed on separate branches; dependent
changes merge in order after their own reviews and checks pass.

Use this planning practice with Codex, Claude Code or OpenCode. Review batching
and request budgets provide separate computational limits; the factory does not
enforce a universal PR line limit. See the [bounded delivery guide](https://github.com/anoop2811/software-factory-template/blob/main/docs/BOUNDED_DELIVERY.md)
for scope examples and the merge workflow.

## What's inside

| Piece | Where | What it does |
|---|---|---|
| Agent roles | `.opencode/agent/` | spec-writer, implementer, refactorer, reviewer, wiki-maintainer. With an explicit implementer role and configured test patterns, the test-edit hook blocks edits to matching tests. |
| Hooks | `scripts/hooks/` | Checks during supported agent edits, local pushes and CI. Local Git hooks require activation. Each one in [docs/HOOKS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/HOOKS.md). |
| Harness adapters | `factory sync` in Go; `scripts/sync-*.sh` in the script installation | opencode is canonical; the Claude Code and Codex configs are generated from it, and CI fails on drift. |
| Language packs | `packs/` | Select stack-specific checks and tool configuration, one pack or several. |
| Agent evals | `eval/` | Score agents on real tasks — a red spec plus an oracle, pass rate over N runs. Baselines record what they were measured against, so a changed oracle reports *stale* instead of a false "no regression". |
| Workflow recipes | `workflows/` | The graph in plain text: nodes are roles, edges are code, findings pass a verifier. `workflow-lint` enforces the shape; agents interpret the recipe with their own orchestration tools. |
| CLI | `./factory` | One developer entrypoint for setup, health, upgrades, budgets and loops. [Command reference](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md). |
| Metrics | `factory metrics` | What the factory is doing to your repo, computed locally and never sent anywhere. Shows the unflattering numbers — inert gates, repeat blocks, rework, stale baselines — as prominently as the wins. [docs/METRICS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/METRICS.md). |

## Pack maturity

| Pack | Stack | Maturity |
|---|---|---|
| Go | Ginkgo v2 + Gomega, golangci-lint, gosec, govulncheck, gremlins | battle-tested |
| TypeScript / React / Vue | Vitest, Biome (React/Vue-aware format + lint), tsc, Stryker, OSV-Scanner | experimental |
| Java / Spring Boot | JUnit 5 + AssertJ + Testcontainers, Spotless, Error Prone, SpotBugs + find-sec-bugs, OSV-Scanner, PIT; Gradle or Maven | beta |

Labels are evidence, not roadmap: battle-tested means a real project shipped under the pack, beta means at least one real repo adopted it, experimental means no proven adopter yet (the label tracks adoption, not completeness).

Frameworks ride on the language pack, not their own: React and Vue use the TypeScript pack (Biome auto-applies its `react`/`vue` rules), Spring Boot uses the Java pack (JUnit 5 + Testcontainers). `factory-init` detects them and points you at the right pack. Install several at once for polyglot repos — `--pack go,typescript`.

The [Go runtime conversion spec](https://github.com/anoop2811/software-factory-template/blob/main/specs/001-go-runtime-conversion.md) governs a
staged migration with backward compatibility, recovery and safe cleanup. Native Go implementations now cover setup, health, reporting, metrics, review-lane
configuration, configuration migration, budgets, loops, harness synchronization,
check orchestration, evaluation and review. Authenticated whole-installation
upgrade, rollback, interrupted recovery and backup retention are implemented.
The [command reference](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md) covers the shipped Go CLI. The [v0.2.0 release record](https://github.com/anoop2811/software-factory-template/blob/main/docs/migration/GO_RELEASE_READINESS.md#stable-v020) links the four native qualification reports and describes the v0.1.6 adopter exercise.

## Cost & models

`./factory budget plan --harness codex --session work --task issue-1` previews
limits without calling a model. The opt-in `run` command bounds factory-managed
invocations and records metadata for Codex, Claude Code, and OpenCode. Reports
distinguish reported tokens, client cost estimates, and unknown usage; they do
not claim a strict dollar cap. See [budget controls](docs/BUDGETS.md).

For manual checks or explicitly bounded implement/check/review/repair, see
[Loop engineering](docs/LOOPS.md). `factory loop plan` makes no model calls.

Keep each harness’s own model configuration by choosing `inherit` during setup, or configure model tiers in `factory.yaml`. The standard profile uses frontier and default tiers. Economy adds a third tier for selected roles. After changing the settings, run `./factory sync all` and inspect the generated diff. See [the model guide](https://github.com/anoop2811/software-factory-template/blob/main/docs/MODELS.md) and [cost profiles](https://github.com/anoop2811/software-factory-template/blob/main/docs/COST_AND_TOKENS.md).

## Documentation

- [docs/CLI.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/CLI.md) — commands, examples, runtime availability and model-cost choices
- [docs/UPGRADING.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/UPGRADING.md) — v0.1.6 to the Go factory, backups and recovery
- [docs/migration/GO_RELEASE_READINESS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/migration/GO_RELEASE_READINESS.md) — v0.2.0 qualification reports and migration evidence
- [docs/CONCEPTS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/CONCEPTS.md) — why the rules exist, including the full Verification Contract
- [docs/ADAPTING.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/ADAPTING.md) — adopting the factory in an existing project
- [docs/COST_AND_TOKENS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/COST_AND_TOKENS.md) — the cost profile and per-harness model tiers
- [docs/MODELS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/MODELS.md) — choosing a model provider; blank means inherit, so no provider is assumed
- [docs/REVIEW_LANE.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/REVIEW_LANE.md) — the opt-in adversarial PR review: what it costs, and the privilege boundary
- [docs/METRICS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/METRICS.md) — what the factory is doing to your repo; local only, no exporters, no server
- [docs/LOOPS.md](docs/LOOPS.md) — manual checks, bounded repair and checkpoint handoffs
- [docs/FEATURE_ROADMAP.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/FEATURE_ROADMAP.md) — stable feature priorities and completion tracking
- [docs/WORKFLOWS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/WORKFLOWS.md) — workflow recipes (graph engineering) and the workflow-lint gate
- [docs/BOUNDED_DELIVERY.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/BOUNDED_DELIVERY.md) — complete-function PRs, parallel branches and ordered merges
- [docs/HOOKS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/HOOKS.md) — every hook: when it fires, exit codes, what a failure looks like
- [docs/PATTERNS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/PATTERNS.md) — failure patterns we hit in practice, and the fixes
- [docs/FACTORY_RULES.md](docs/FACTORY_RULES.md) — the operational rulebook agents read
- [docs/GLOSSARY.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/GLOSSARY.md) — terms defined
- [specs/TEMPLATE.md](specs/TEMPLATE.md) — a spec template to copy
- [eval/README.md](eval/README.md) — how the template evaluates agent quality

## Contributing

Contributions are welcome. The template runs its own factory checks and
acceptance fixtures. [Self-hosting](https://github.com/anoop2811/software-factory-template/blob/main/docs/SELF_HOSTING.md) explains local hook
activation, CI review and the boundaries between source templates and adopters.

- [CONTRIBUTING.md](https://github.com/anoop2811/software-factory-template/blob/main/CONTRIBUTING.md) — the workflow, the gates, and the break/fix fixture rule
- [CODE_OF_CONDUCT.md](https://github.com/anoop2811/software-factory-template/blob/main/CODE_OF_CONDUCT.md) — the standards we hold each other to
- [SECURITY.md](https://github.com/anoop2811/software-factory-template/blob/main/SECURITY.md) — reporting vulnerabilities privately

New to the codebase? Start with [docs/GLOSSARY.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/GLOSSARY.md) and
[docs/CONCEPTS.md](https://github.com/anoop2811/software-factory-template/blob/main/docs/CONCEPTS.md). Bug reports and feature requests have issue
templates; PRs have a checklist tied to the gates above.

## License

MIT. See [LICENSE](https://github.com/anoop2811/software-factory-template/blob/main/LICENSE).
