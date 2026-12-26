# Native Go initialization

The Go CLI's ordinary `init` selects an authenticated packaged Go initializer.
The current source checkout's tracked launcher builds the Go CLI with the
provisioned local toolchain/module cache. Direct `scripts/factory-init.sh` forwards
to that same `init` owner. From the factory source checkout, select the released initializer explicitly:

```sh
./factory init /path/to/project --ref v0.4.2 --pack go,typescript
```

Keep the tracked `factory` file intact. Ordinary Go initialization authenticates
the selected release's complete assets, then runs that exact initializer. It
does not copy the caller's source templates. Packaged installation requires no
Go compiler or Python; the source launcher itself requires Go. Git, GitHub CLI authentication/attestation support and
the tools required by retained gates and project setup are still needed.

Selection order is `--ref TAG`, nonempty `FACTORY_REF`, the admitted installed
release version, then the prepared source default `v0.4.2`. Explicit and environment
refs must be exact stable Go tags at or after v0.2.0; `main`, old Bash tags and
implicit prereleases refuse. An installed official prerelease can reuse its own
version. A local installation must explicitly choose local source or an official
release. For a published prerelease, use `--go-candidate TAG` instead:

```sh
./factory init ../new-project --go-candidate TAG --pack go
./factory init --help
```

A failed release verification leaves the target unchanged. `--help` performs
no acquisition or target writes. Put a target beginning with an option name after
`--`; it stays literal through version selection and authenticated handoff.
Explicit candidate and local selectors take precedence over ambient defaults.
See [ADR 0118](../adr/0118-default-packaged-go-initialization.md).

The initializer collects project settings, waits for confirmation, installs the
selected packs and factory assets, synchronizes OpenCode, Claude Code and Codex,
and requires the installed gate selftests to pass. It does not invoke a model.
Fresh v0.4.2 setup installs the OpenCode hook without invoking npm.
[OpenCode itself can still install dependencies](../UPGRADING.md#opencode-dependencies). A failed initialization is not a completed installation;
once publication starts, preserve its pending barrier and backups for recovery.
No automatic initializer rollback is claimed. Existing installation upgrades,
migration recovery, rollback and retention remain separate commands.

Current authenticated initialization also creates
`.github/workflows/factory.yml` for the exact selected release and chosen language
packs. It preserves existing application workflows and refuses an occupied
`factory.yml` before publication. It omits newly copied source-development and
separate pack jobs. See [generated ordinary CI](CI_PREPARATION.md#ci-created-by-current-initialization)
for application setup, mock-only evaluation and how the optional review lane
participates in an upgrade. Earlier published candidates retain their own
initialization behavior.
Authenticated explicit candidates with noncanonical tags, such as `candidate-r4`,
retain their initialization support but receive an explanation that ordinary CI
requires a full canonical release version. No unusable workflow is generated.

## Initialize from committed local source

The explicit developer interface builds and installs a native Go image:

```sh
./factory init ../new-project --local --pack go,typescript

# Select another clean checkout, including from an installed Go caller:
./factory init ../new-project --local --source /path/to/clean-factory --pack go
```

Commit source changes first. Tracked modifications and untracked files are
refused. An omitted source means the invoked developer checkout; an installed
caller must supply `--source DIR`. The host's provisioned Go toolchain and module
cache are required. Packaging runs offline and does not download a toolchain,
contact GitHub or call a model. The initializer may still install project
dependencies through its declared setup operations.

The exact built executable performs initialization and installs a
`local-FULL_REVISION` runtime for the native host target. This is an explicit
local build, with no publisher authentication claim. The native `--local --help`
owner explains the selector without inspecting or packaging source; a source
launcher still builds its CLI first. For updating an existing
installation, use the separate [local upgrade interface](../UPGRADING.md).

Current local initialization emits no active ordinary factory CI workflow because
its local build has no authenticated release to download on a hosted runner. It
preserves application workflows and explains that an official release is needed
for that generated job. It does not copy source-development CI as a substitute.

Before publication, build or validation failures preserve the source and target.
Once publication begins, an incomplete installation keeps the pending barrier
and initializer backups for recovery; automatic rollback is not promised.
Successful initialization removes its private build/staging inputs. User-owned
caches are never adopted or deleted. See [ADR 0116](../adr/0116-explicit-go-local-initialization.md).

## Private data in a new qualified Go installation

Qualified initialization still plans from the complete, privately staged source
image and produces the project scaffold, harness adapters and chosen language
packs. Its persistent `.factory/assets/scaffold/` cache now contains only the
two data files consumed by installed commands:

- `templates/metrics.html` for `factory metrics --html`.
- `packs/review-lane/review-pr.yml` for review-lane setup.

These are two cached data files, not the entire installed factory. The reviewed
v0.2.0 inventory has 141 rows covering 55 active selections and 86 retirements. The retirements comprise 83 unused cache files and the legacy controllers `scripts/lib/budget.py`, `scripts/lib/budget_adapters.py` and `scripts/lib/loop.py`. The separate four-module source-conversion inventory also includes `scripts/lib/runtime_transition.py`; its historical role does not add another retirement row to this initializer inventory. See [the retirement inventory](../adr/0123-owned-obsolete-initializer-cache-retirement.md).
The installed descriptor lists 53 assets because `.factory-version` and the
descriptor itself are separate controls. Project-facing scaffold files remain
available outside this private cache.

Older Go releases are reconstructed with their original inventories. Where a
qualified predecessor selected all 85 cache files, a stable upgrade can retire
the 83 unused files after confirming their ownership and original contents.
A predecessor with the 58-row inventory selected only the two consumed files.
Additional files there remain outside automatic retirement. The upgrade preview
reports conflicts and preservation reasons. See [the retirement rules](../adr/0123-owned-obsolete-initializer-cache-retirement.md).

The intended compatibility boundaries preserve user README content and unmanaged
Makefile/ignore rules. Unsafe source or destination paths and unrepresentable flat
configuration inputs must fail before installation writes. Reinitialization backups
are distinct from the migration recovery manifests; they do not establish authority
to restore or prune an installation.

## Historical initializer component evidence

The following observations qualify the original native initializer component.
They do not establish current authenticated default selection. Its historical
prompt, data, pack and publication cases remain explicit component qualification;
current packaged delivery has separate public CLI acceptance scenarios.

Independent outside-in tests first observed three failures: the compiled command
still executed a poisoned legacy initializer. The corrected command does not
require that script. Additional regressions covered generated workflow syntax,
Git worktree redirection, literal JSON data, exported prompt values and temporary
file identity before their corrections.

The final targeted command used both a race-instrumented CLI and race-instrumented
acceptance process:

```sh
FACTORY_CLI_TEST_RACE=1 go test -race ./acceptance -count=1 -v \
  -ginkgo.focus='Native Go init (core|preservation|input and child ownership|blocked prompt cancellation|terminal input|interactive review choice|review secret representation|exported prompt compatibility)' \
  -ginkgo.no-color
```

Observed: `15 Passed | 0 Failed`, package `24.897s`, with no selected cases skipped.
The earlier 79-case instrumented CLI run passed before the final publication and
interactive-review changes; it is not evidence for a final 82-case instrumented run.
An independent final `go test -race ./acceptance -ginkgo.focus='Native Go init'`
passed in `192.450s`; that run instrumented the outer test process only.

```sh
go test -race ./internal/initcmd -count=1 -v \
  -ginkgo.focus='Native init prepared-file ownership' -ginkgo.no-color
```

Observed: `2 Passed | 0 Failed`, package `1.329s`. The security verifier additionally
ran the seven generated-workflow/Git-root compiled cases with CLI and outer race
instrumentation: `7 Passed | 0 Failed`, package `5.205s`.

`FACTORY_AGENT_ROLE=reviewer ./scripts/selftest/run.sh` returned
`selftest: 217 passed, 0 failed, 0 skipped`. Independent correctness and security
reviews found no remaining actionable findings. These results do not qualify
installed Go activation or migration backup retention.
