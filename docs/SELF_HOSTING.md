# Using the factory to develop the factory

This repository is both the factory implementation and the source of adopter
scaffolds. Its own factory.yaml selects checks and enforcement values. Shared
hooks, role separation, native adapter generation, self-tests and Go acceptance
run against changes to the factory itself. ADR-0052 records the CI review setup
and local-hook activation in docs/adr/0052-self-hosted-adversarial-review.md:51.

## The development loop

Write the decision/spec, establish an independent failing test, implement, run
the factory checks, and submit a human-reviewed PR. The factory's own entrypoints
provide the evidence:

```sh
./factory doctor
make check
make eval
./scripts/pre-push-check.sh
```

`make check` includes core, budget, loop and fake-HTTP review fixtures, Go race
acceptance and quality tools, plus shared policy hooks. `make eval` checks wiring
for OpenCode, Claude and Codex without model calls. The full pre-push command
also checks generated-adapter drift, commit messages and decision references.

Enable the tracked local Git hook once per checkout installation:

```sh
git config --local core.hooksPath .githooks
```

This tracked hook blocks direct pushes to main; it does not run the whole
pre-push suite. The full command above and CI provide the broader checks.
Client hooks can be disabled, so they do not replace GitHub branch protection.

## Source qualification toolchains

Build current factory sources and release artifacts with Go 1.27.5 first on `PATH`.
Two acceptance partitions also rebuild genuine predecessor sources. Give each fixture
the absolute path to its original native compiler. CI provisions the extra compilers only
for the partitions that use them.

```sh
export FACTORY_HISTORICAL_GO=/absolute/path/to/go1.27.3/bin/go
make go-runtime-source-check GO_RUNTIME_TEST_GROUP=historical-recipe

export FACTORY_REVIEW_PREDECESSOR_GO=/absolute/path/to/go1.27.4/bin/go
make go-runtime-source-check GO_RUNTIME_TEST_GROUP=ci-migration
```

The CI migration partition uses both exported paths. The fixture checks each compiler's
version and reads the resulting binary's build information with automatic switching
disabled. Installed users consume the authenticated binary.
See [Decision 195](adr/0157-go-compiler-security-patch.md).

## Qualification workers

The factory source checks select Ginkgo workers from runner CPU and memory
budgets, capped at four by default. Selection is logged, and JSON/JUnit artifacts
retain the actual worker count and per-criterion timing. Installation stays
serial; release handoff uses at most two workers. Initialized CI has its own
partition and uses one worker for initialization and migration-preview criteria.
The private selection helper is not another installed factory command.

```sh
# Automatic selection with the default cap.
make go-runtime-source-check GO_RUNTIME_TEST_GROUP=base
# Reproducible worker count for a controlled comparison.
make go-runtime-source-check GO_RUNTIME_TEST_GROUP=base GO_RUNTIME_TEST_PROCS=3
# Permit a higher automatic cap on a suitably provisioned machine.
make go-runtime-source-check GO_RUNTIME_TEST_GROUP=base GO_RUNTIME_TEST_MAX_PROCS=6
# Run initialized-project CI qualification independently.
make go-runtime-source-check GO_RUNTIME_TEST_GROUP=initialized-ci
```

Both settings accept canonical positive integers through 32; explicit worker
counts must fit the cap. `GO_RUNTIME_TEST_PROCS=auto` is the default. Explicit
counts override the automatic CPU/memory budgets, so increase them deliberately.
In GitHub Actions, repository variable `GO_RUNTIME_TEST_MAX_PROCS` changes the cap
without editing the workflow. Empty local settings and malformed values fail;
unknown resources select one worker. More workers are not a measured speedup
until the complete qualification run demonstrates it. See
[ADR 0104](adr/0104-adaptive-qualification-workers.md) for budgets and probe limits.

## Adversarial CI review

The source repository opts into the same `factory review-lane` capability
available to adopters. factory.yaml records GLM 5.3 Flash
(`z-ai/glm-5.3-flash`), DeepInfra routing, and the
`OPENROUTER_API_KEY` secret name. The shared review
runner defaults to OpenRouter; no native harness model setting is needed.

Add the key through GitHub Settings > Secrets and variables > Actions. Never
commit it. This repository starts review when GitHub first requests **Template
CI** for a pull request. It runs alongside the tests. A read-only job looks
up one open PR on the same repository and checks its branch and commit against
the request. The PR must target the default branch. Its comparison base
can lag the trusted checkout, so the workflow records both PR commits
separately from the commit used to build the reviewer. Forks, other
targets, stale requests and CI reruns do not start model calls. Only the
review job can write checks and comments. It builds the client from the
trusted default branch and reads the PR diff as data.

The [listener](../.github/workflows/adversarial-review.yml) must be on the
default branch. Keep its workflow name filter and path check in sync with
[Template CI](../.github/workflows/ci.yml). If GitHub does not request that
workflow, for example on a merge conflict, there is no automatic review.
To recover, use **Actions → Adversarial review → Run workflow** on the
default branch and enter the PR number. Check that the report names the
current head and has complete coverage. If lookup ran but found no eligible
match, the Actions job summary says **Review skipped**. An API error or
timeout instead fails the **resolve** job. Inspect its log and start a
new manual dispatch once the error clears. A skipped job or green tests
alone do not establish that the review ran. See [GitHub's workflow_run reference](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run).

Duplicate requests for the same PR, base and head share a cancellation
group. A delayed request for an older commit cannot cancel a newer review.
If another commit arrives during a model call, the two reviews can overlap
and both can incur charges. The client rechecks the current commits before
calling the provider and before posting findings.

### Budgeted batch review

[ADR 0100](adr/0100-batched-review.md) documents the shared
`factory review-batch github` command, offline `--plan`, authenticated cache,
limits and opt-in routing. Coverage succeeds only for complete current-head work;
findings stay advisory. Use a new manual dispatch to repeat a review.
Generated adopter workflows use single-request review by default when the lane is enabled. To opt into batched review, supply a trusted absolute `REVIEW_GO_CLIENT`.

### Single-diff compatibility runner

The compatibility workflow permits one HTTP request per run, a 200000-byte diff, a 1200-second
total request deadline (with a separate 15-second connection limit) and a configured 32768-token OpenRouter output cap for this repository.
The shared runner defaults to 8192 when no cap is configured. Set
`review_max_tokens` in `factory.yaml` or `REVIEW_MAX_TOKENS` in the environment
to a decimal value from 1024 through 32768; the caller value wins. An explicitly
empty `REVIEW_MAX_TOKENS` overrides YAML and uses the shared 8192-token default.
Leave the environment variable unset to use the configured YAML cap. Oversized diffs are
skipped explicitly; truncated responses and failures are reported as unperformed
or incomplete reviews. Compatibility skips/failures exit nonzero; findings stay advisory.
OpenRouter's routing and billing remain provider-owned;
these controls are not a strict dollar ceiling. Local fixtures never call a model.

Set the GitHub Actions repository **variable** `REVIEW_TIMEOUT_SECONDS` to a
whole number from 1 through 1200 to override the deadline. It is a variable, not
a secret. An empty/unset Actions variable selects the workflow's 1080-second
deadline; direct local invocation retains its 1200-second default. Locally, set
the same environment variable. This repository allocates one minute to PR
lookup and 19 minutes to the review job, including setup and reporting.
Generated workflows have a single 20-minute job. Queue time is separate.
A larger explicit deadline remains subject to the job ceiling. This transport
setting is intentionally not a factory.yaml key.
Generated review-lane workflows carry the same variable binding. Older installed
workflows need their normal upgrade before that binding is available.

The deadline controls waiting time, not the model's token allowance. The native
single-request command reports sanitized failure categories and never publishes
partial findings; raw provider errors and request bodies remain private.
They do not prove the provider performed no work or incurred no cost. There is
no automatic retry in this fixed-HTTP path and no automatic provider fallback.
The PR #87 failure hit the old hard-coded
180-second curl deadline; its discarded partial response cannot establish why
the provider took longer. See [ADR-0065](adr/0065-adversarial-review-transport-deadline.md);
[Decision 65](DECISION_LOG.md#decision-65-2026-09-08-utc-allow-bounded-long-review-completion)
supersedes its original 480-second ceiling after the observed PR #92 timeout.

OpenRouter reasoning effort is selectable with `review_reasoning_effort` in
factory.yaml or `REVIEW_REASONING_EFFORT` in the environment (caller wins).
No effective value means provider defaults; an explicitly empty caller value
also overrides configured effort. The gateway values are
`none`, `minimal`, `low`, `medium`, `high`, `xhigh`, and `max`; choose only values
supported by your model. This repository selects `low`, the lowest supported
GLM 5.3 Flash API effort; thinking cannot be disabled for this model. Reasoning
tokens share this repository's 32768-token output allowance with the final review. Low effort
does not guarantee a complete or accurate review. See
[Decision 62](DECISION_LOG.md#decision-62-2026-09-08-utc-use-supported-glm-review-reasoning)
for the correction to Decision 61's reasoning setting,
[Decision 63](DECISION_LOG.md#decision-63-2026-09-08-utc-bound-the-glm-review-output-allowance)
for the repository cap increase after an observed truncated review, and the
[model's reasoning requirements](https://docs.z.ai/guides/capabilities/thinking).

OpenRouter hosting is selectable with `review_openrouter_provider` in factory.yaml
or `REVIEW_OPENROUTER_PROVIDER` in the environment. Caller values, including an
explicit empty value, override YAML and legacy factory.config. Empty means omit
the routing override. Use a lowercase provider slug such as `deepinfra`, or an
endpoint slug such as `deepinfra/fp8`. A nonempty selection sends one provider in
`order`, with `allow_fallbacks: false` and `require_parameters: true`. This keeps
requests on that provider and requires support for the supplied parameters.
If no eligible endpoint is available, the review fails visibly; it does not
fall back to another provider. The repository's `deepinfra` selection permits
DeepInfra endpoint variants. Anthropic/OpenAI requests and native harness role
tiers are unchanged. The provider-routing contract remains in
[ADR-0055](adr/0055-pin-deepseek-review-provider.md); its historical DeepSeek model
selection is superseded by [Decision 61](DECISION_LOG.md#decision-61-2026-09-08-utc-select-glm-53-flash-for-adversarial-review).

The workflow checks out the trusted default branch commit. A PR changing these settings
therefore runs with the previous configuration; the new selection takes effect
after merge and a subsequent eligible PR event. Fake-HTTP fixtures establish the
request shape, not live DeepInfra completion or review quality.

## Streaming review client

The repository workflow selects the Go OpenRouter client described in
[ADR-0067](adr/0067-streaming-adversarial-review-client.md). It builds the existing
pinned module from the trusted default branch commit before supplying the review secret.
The PR diff remains data; PR-head code is never built in the privileged job.
The retained shell entry point delegates to `factory review`; it does not need
a Codex, Claude Code or OpenCode CLI to make provider HTTP requests.

The client reads streamed events and publishes findings only after a complete,
successfully terminated response. Heartbeats, reasoning and HTTP 200 alone are
not a review. Safe counts and timings appear in Actions logs; prompts, reasoning
text and raw provider errors do not. A failed stream does not publish partial
findings and is not retried. Streaming improves cancellation handling; client
tests cannot establish a provider's actual billing or availability.

| Setting | Repository workflow | Adopter default | Meaning |
| --- | --- | --- | --- |
| `REVIEW_GO_CLIENT` | Trusted-base compiled binary | Empty (single-request compatibility mode) | Absolute path to a trusted compatible factory Go binary |
| `REVIEW_HTTP_RETRIES` | `1` | `0` | At most one retry for an initial HTTP 429/503; `0` disables |
| `REVIEW_TIMEOUT_SECONDS` | `1080` | `1080` in generated workflows | One total deadline including backoff and retry, range 1..1200. The review job allows 19 minutes here and 20 minutes for adopters. |
| `REVIEW_PARALLELISM` | Explicit repository variable `4` | `1` | Concurrent requests, range 1..4, sharing the same run-wide budgets |
| `REVIEW_BATCH_TIMEOUT_SECONDS` | Explicit repository variable `600` | `240` | Per-batch deadline including retry/backoff; the remaining total deadline also applies |

Set the retries Actions variable to `0` for the cheapest single-attempt policy.
The retry honors a valid Retry-After up to 60 seconds; absent headers use a
2..5-second jittered delay. Longer or malformed Retry-After values stop instead
of retrying early. Retrying can add prompt-processing charges even without
content. The model, provider pin and token allowance remain unchanged. There is
no silent switch to another model/provider or replay after an ambiguous failure.

Generated adopter workflows expose the client path and retry variables without
requiring an application Go module. To opt in, provision a trusted compatible
binary on the runner and set REVIEW_GO_CLIENT to its absolute path. The script
does not build, download or silently fall back after selecting that client.
An empty client setting retains single-request behavior. In current source and
Go installations that request is handled by `factory review` using native HTTP;
older unupgraded scripts retain curl. REVIEW_HTTP_RETRIES does not add retries
to native fixed-HTTP compatibility mode.

For a canonical factory source checkout, the generated workflow prepares the
Go version declared in go.mod and its locked modules, then exercises the source
launcher before exposing review credentials. It does not build an adopter's
application module. Since v0.2.0, an installed project's generated review workflow
authenticates the selected release's standalone client for the runner. It reads
the committed launcher and version marker without executing project code. See
[review client acquisition](migration/CI_PREPARATION.md#standalone-review-client).

The parallel client keeps all existing request, input-byte and token caps. A
failed batch stops new paid requests; already admitted siblings finish within
their deadlines and retain only completed, authenticated results. Reports stay
in plan order. Batch progress records include status and elapsed time, without
findings, reasoning or provider error text. Direct CLI use stays serial unless
`REVIEW_PARALLELISM` is explicitly selected.

The dedicated trusted-base review job requests cache write access so automatic
PR reviews can retain completed batches. Other workflow jobs gain no cache
permission from that setting. Restored data never executes and its HMAC must
match the complete policy/context identity. GLM 5.3 Flash requires reasoning;
the selected `low` setting remains in place. A cached replay demonstrates
resumption; only an observed full uncached run establishes first-run timing.
See [ADR 0112](adr/0112-bounded-parallel-review.md) for the latency contract.

## Source templates and remaining boundaries

Run adoption/install/upgrade exercises in temporary adopter repositories. Running
factory-init over this source tree would substitute canonical placeholders with
one repository's identity and model selections. The existing self-tests exercise
those real adopter entrypoints in isolated fixtures.

Keep global native-harness settings unset unless deliberately changing how the
source scaffold is represented. In particular, setting model_provider while
leaving model tiers blank makes sync-opencode remove source model placeholders
(internal/synccmd/command.go:159). The CI review configuration avoids that signal.

The source .github/CODEOWNERS still contains adopter placeholders; it is not
proof of owner coverage for this repository. Full server-side human-review
protection needs its own concrete configuration and validation. Structural
adapter tests exercise harness wiring. The [stable release record](migration/GO_RELEASE_READINESS.md#stable-v020)
identifies the upgrade and recovery paths exercised with published assets.
Optional budgeted model runs and bounded loops remain opt-in.

## Historical self-hosting evidence from September 2026

At that point `./factory doctor` ran 217 self-tests: `217 passed, 0 failed, 0 skipped`.
It exposed the unset local hooks path, missing review secret and an adapter-drift
warning. After local hook activation, `hookspath_status` reported `armed` for
this worktree's tracked .githooks/pre-push. `make check-drift` exited 0 after the
review provider was kept separate from native template configuration.

The review request fixtures ran before implementation with
`adversarial-review: 12 passed, 2 failed` (missing cap and accepted truncated
response), then after implementation with `adversarial-review: 14 passed, 0 failed`.
Command: `./scripts/selftest/adversarial-review.sh`. Additional workflow/config
regressions now pass with `adversarial-review: 17 passed, 0 failed`. A copied-tree
negative control weakening only the generated workflow guard returned
`adversarial-review: 16 passed, 1 failed` and identified that generated file.
These are structural workflow assertions and fake-HTTP behavior, not live GitHub
permission or model evidence. At that point live OpenRouter CI was pending
secret setup, workflow merge and a subsequent PR event.

After PR #76 merged and the secret was added, updating PR #77 triggered
[the first live run](https://github.com/anoop2811/software-factory-template/actions/runs/34084339301)
on 2026-09-07 UTC. The authenticated response ended with `finish_reason=length`;
the lane posted an incomplete-review notice. A successful workflow status did
not establish a completed model review. Explicit reasoning-effort configuration
was added afterward. That historical run does not establish completion with
the currently selected model and provider.

The initial doctor drift warning was traced to an empty .claude/hooks directory:
sync-claude creates it, Git does not store it, and the doctor's directory snapshot
comparison sees it as a change in a fresh checkout. A later doctor run after
sync reported no adapter drift. The fresh-checkout false positive remains a
separate doctor issue; this iteration does not claim to fix it.

GitHub branch protection was read on 2026-09-06 via
`gh api repos/anoop2811/software-factory-template/branches/main/protection`:
strict `selftest` status checks and admin enforcement are enabled, while
`required_approving_review_count` is 0 and `require_code_owner_reviews` is false.
Those settings were inspected, not changed by this iteration.
