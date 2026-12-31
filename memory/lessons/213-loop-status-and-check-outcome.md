# A stopped loop can have a passing check

When summarizing a run, read the individual check outcome and its own
pre-check snapshot. A manual check can exit successfully while the loop
stops without implementation or review. The same commit may also have
different working tree fingerprints across two checks.

Sources: internal/loop/manual_run.go:229, internal/loop/manual_run.go:282
and internal/loop/manual_run.go:347. Observed 2026-12-30 UTC by running
two manual checks with different uncommitted check scripts at the same HEAD,
then inspecting both with `factory evidence` after another commit.
