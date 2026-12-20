# eval/

Two evals live under this name. One proves the factory's wiring; the other scores
agents against tasks. Both are real — the second ships with a deterministic mock
runner and a reference task so it self-tests, but real scoring needs your tasks
and a runner for your harness. Being clear about which is which matters more to
us than looking finished.

## Structural harness eval — real, runs in CI

`make eval` runs `scripts/harness-structural-eval.sh` once per harness
(opencode, Claude Code, Codex). For each one it proves two things:

1. the generated adapter actually delegates to the shared deny script
   (asserted against the adapter files, not assumed), and
2. the deny script blocks an implementer edit and allows a spec-writer edit
   when fed that harness's documented payload shape.

It uses its own temporary config, so it passes or fails on wiring — not on
whatever your `factory.yaml` happens to arm. What it deliberately does not
claim: live in-harness behavior. That's a separate, manual observation.

In a project with the Go factory, run `./factory eval structural --harness=codex`,
substituting `claude` or `opencode` to check another adapter. The public script
delegates to the same command.
A source checkout uses its Go launcher; an installed project uses the packaged
binary. The command reads wiring and gates from the caller's project. Existing
shared validation gates keep their own prerequisites; this evaluation calls no
model and needs no harness credentials.

## Golden tasks — real scoring; the tasks are yours

`scripts/golden-task-eval.sh` runs each task under `eval/golden-tasks/<name>/`
through a **runner** and **scores it for real**: the pass rate over N runs, where
a run passes only if the task's oracle (`verify.sh`) exits 0 **and** the runner
did not tamper with it. Scores are diffed against a saved baseline
(`--save-baseline` to update deliberately); a **drop** in any task's pass rate is
a regression and exits non-zero.

```sh
./factory eval golden --harness mock --runs 1        # local scoring example
./factory eval golden --harness claude               # opt-in model run
./factory eval golden --harness opencode --runs 5 --save-baseline
```

Naming a harness selects its runner: `--harness claude` uses
`eval/runners/claude.sh`. The factory ships runners for Claude Code, Codex and OpenCode. `--runner` still overrides, for a harness the factory
does not configure.

Real runs cost tokens and need your credentials, which is why `mock` remains the
default: it calls no model, so the scorer stays provable in CI. The mock runner solves the shipped reference-answer task. A custom oracle can
fail it. The metrics report labels mock results separately from real-agent scores.

To see how the scorer measures the same task with and without an approved
context excerpt, try the [offline refund experiment in the factory source checkout](https://github.com/anoop2811/software-factory-template/tree/main/eval/experiments/context-pair).

### A task

A directory `eval/golden-tasks/<name>/` with:

- `task.md` — the spec the runner must satisfy. A real task is a **red acceptance
  spec** (Ginkgo, pytest, JUnit) the implementer must make pass without editing
  the tests — the same loop the factory enforces.
- `verify.sh` — the oracle. Exit 0 = solved. Language-agnostic: for a Go task it
  runs `go test`; the shipped `reference-answer` task keeps it in pure shell so
  the harness self-tests anywhere. The eval fails a run if the runner changes
  this file (you cannot cheat the oracle).

### A runner

`runner <workdir>` — reads `<workdir>/task.md` and writes an implementation into
`<workdir>`. An ordinary completed run is scored by `verify.sh`; a timeout,
cancellation or changed oracle cannot pass. The
shipped `eval/runners/mock.sh` calls **no model** — it exercises the scorer both
ways so the harness is provable in CI without credentials (the self-test uses
it). `claude.sh`, `codex.sh` and `opencode.sh` are **real**: they drive their
harness headlessly with your keys and budget, so they are opt-in but not yours
to write. These five public script paths delegate to `factory eval run NAME`.
The source checkout uses its Go launcher; an installed project uses its packaged
binary. `example-harness.sh` deliberately refuses execution and calls no model.

The native runners return 2 for missing operands or an unwired harness and 1 for
an invalid work directory, unreadable task or unavailable CLI. This replaces
legacy cases that could report mock success after a failed directory change or
invoke a real CLI after failing to read its task. A real CLI's ordinary nonzero
exit still leaves scoring to the oracle. Logs remain `<harness>-runner.log` in
the task directory; `FACTORY_EVAL_MODEL` selects an optional model.
Evaluation allows a bounded graceful shutdown so a runner can stop its own
children. If shutdown cannot be confirmed, evaluation returns an error without
publishing a score; killing only the outer runner is insufficient evidence.
The error identifies a retained private task directory when process ownership is
uncertain. Inspect it only after stopping the outstanding work; confirmed cleanup
still removes temporary task directories automatically.

For another harness, create your own executable runner and select it explicitly:

```sh
./scripts/golden-task-eval.sh --harness my-harness --runner ./tools/my-runner.sh
```

Your runner receives the work directory as its first argument. Read `task.md`,
invoke the harness in that directory using its documented headless mode, and
write the implementation there without changing `verify.sh`. Keep prompts and
model arguments literal. Configure the harness's implementer permissions before
running it. The shipped adapters are delegation points; customization belongs
in your explicitly selected runner.

**Headless permissions bite first.** A non-interactive run has nobody to approve
anything, and `ask` permissions do not fail cleanly: the primary session
auto-*rejects* them, so the task fails as though the model were incapable — while
a subagent can *hang*, its request joining a queue nothing will service. Grant
what the task needs as explicit `allow` in your harness config before evaluating,
or you are scoring your permission settings rather than the agent. Every run is
capped (`--timeout`, default 300s) so a hang scores 0 instead of wedging the
suite; a run that hits the cap usually means permissions, not model quality.

### A baseline can go stale

A saved score only means something against the inputs it was measured on. So each
result records a fingerprint of those inputs — per task, its `task.md` and
`verify.sh` oracle; globally, the runner, `AGENTS.md` and the cost profile and model-tier
entries in `factory.yaml` and the legacy `factory.config` when present. When a fingerprint differs, the eval reports **stale** and exits
non-zero with the reason:

```
golden-task-eval: BASELINE STALE — cannot claim 'no regression'
  reference-answer: its task.md or verify.sh oracle changed
```

This matters because the failure is silent otherwise. Edit an oracle and the pass
rate can stay 1.00 while measuring something entirely different — the old code
would have printed "no regression" and been *wrong*. Stale is not a regression and
not a pass; it means this run cannot know, which is the Verification Contract
applied to time (`factory doctor` classifies gates the same way). Re-run with
`--save-baseline` to re-measure deliberately.

A baseline saved before fingerprinting still compares, with a warning that
staleness is unchecked — re-baseline once to arm it.

Why this shape: the scorer is deterministic and free to run; the expensive,
non-deterministic part (a live agent) is a pluggable runner behind a one-line
contract. That is what lets the *factory itself* stay break/fix-proven while the
*agent-quality* measurement runs where the credentials and tasks live. It is also
the foundation for eval-gated model choices (docs/COST_AND_TOKENS.md, Phase 4):
a role's tier drops only when the eval shows the cheaper model still passes.

`eval/results/` holds baselines (committed) and current runs (ignored);
`mock-*.json` are self-test artifacts and are ignored too.
