# Factory Console pilot with an installed CLI

On 2026-12-21, a local OpenCode reviewer timed out and a second invocation
completed while the Console was closed. The installed CLI recorded both.
After restart, **Usage** counted the timeout as one unsuccessful run and
the retry as one same-role repeat. Both attempts used the reviewer role
in session `pilot` on task `limit-review`.
The two manual project checks stayed on the board and added no agent usage.

## Setup

This was a fresh local-source install of
[f28b241](https://github.com/anoop2811/software-factory-template/commit/f28b241b7c54286006147699c6ae3a8b95ac809b)
on macOS 26.6.2 arm64. A disposable Git project contained a Go function that
rejected a value equal to its inclusive limit. The installer ran with
`init . --local --source <clean-checkout> --pack none` and reported
`selftest: 14 shipped gates proved, 0 failed`.

The project allowed two attempts per task and one concurrent invocation.
OpenCode ran as reviewer with a local Ollama model (`deepseek-r1:32b`).
The project check was `go test -count=1 ./internal/limit`.

## What happened on the local build

The installed project's `.factory/installation.current` recorded revision
`f28b241b7c54286006147699c6ae3a8b95ac809b` and target `darwin/arm64`
for the observations below. This was a development build.

| Action | Evidence |
| --- | --- |
| Start a budgeted review of the boundary condition as `limit-review`. | **Recorded active** showed the reviewer. A plan for a concurrent task reported `checkout concurrency limit reached`. |
| Let the first invocation reach its 150-second deadline. | **Needs you** showed a timeout after 150.01 seconds. The attempt had unknown cost and token counts. |
| Run the project check in manual mode as `limit-check`. | The check exited 1. The board showed a test failure and the check duration. A private marker from the assertion was absent from the displayed diagnostic. |
| Correct the comparison locally from `<` to `<=`. | Resuming the old checkpoint stopped with exit 2. A fresh manual task, `limit-fixed`, passed with check exit 0. The original failed task remained visible. See [resume rules](LOOPS.md). |
| Stop the Console and retry `limit-review` with a 360-second allowance. | The second invocation completed in 98.74 seconds. SQLite already held two distinct runs before restart. Planning a third attempt on `limit-review` reported `task attempt limit reached`. |
| Reopen the Console. | **Attempts** retained both outcomes. **Current ledger** and **Daily history** agreed on two ended runs, one unsuccessful, and 4m 8s of agent time. |

SQLite recorded 150.012179666 and 98.744118958 seconds. The Console
displayed their sum of 248.756298624 seconds as 4m 8s because it drops
fractional seconds when showing minutes.

Only **1 of 2 ended agent runs** reported usage. The retry reported 2,482
input tokens, 296 output tokens and a $0 client estimate. The timeout had
no estimate, so the session cost remained unknown. The tester made the code
change manually.

## History and browser checks

These history tests used separate disposable copies of the project state.

- With the budget ledger absent, the daily view retained both SQLite records.
- With `ui --no-history` and just the ledgers, the live view retained both
  invocations and no database appeared.
- With an invalid file at the database path, the board remained readable and
  warned that daily history was unavailable. The tester moved the file aside
  and compared it with the original 18-byte marker using `cmp`. The contents
  matched. Background sync rebuilt two distinct rows from the intact ledger.
  SQLite `PRAGMA quick_check` returned `ok`. This tested
  reimport only. History absent from the ledger cannot be rebuilt this way.

Chrome checks covered a 1,360-pixel light viewport and a 390-pixel dark
viewport. The inspected pages had no horizontal overflow or off-origin
browser requests. Requests without the private URL token returned 404,
requests with a foreign Origin returned 403 and POST returned 405.

The measurements above are local observations. Raw logs, private listener
URLs and the project database are excluded from this report.

This pilot covers [Console behavior](../specs/004-factory-console.md) in one
local installation. It did not exercise a release download, upgrade, Homebrew,
live Codex or Claude Code sessions, or an automated repair loop. It measured
recording and recovery, without grading the reviewer's answer.
