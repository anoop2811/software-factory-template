# Read checkpoint status before interpreting a previous outcome

A manual resume changes the checkpoint to active before it replaces the
previous outcome. An observer can see an active check with an old pass.
Show the active state until the controller records the new result.

Source: [manual resume and checkpoint write](../../internal/loop/manual_run.go#L128-L144).
Observed 2026-12-20 by serving an active manual checkpoint with an earlier
`manual_passed` outcome through `factory ui` in a disposable checkout.
