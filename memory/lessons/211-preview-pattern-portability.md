# A compiled expression can still disagree with the hook

Before predicting a hook decision, compare representative settings with the
actual host matcher. Accepting an expression in Go establishes little about
how system grep will interpret it. Keep ambiguous cases visible as unknown.

Observed 2026-12-30 UTC on macOS with `printf 'a\n' | LC_ALL=C /usr/bin/grep -qE 'foo|'`
(exit 2, empty subexpression) and the same probe with `[[.a.]]` (exit 0).
See scripts/hooks/test-edit-denial.sh:86 and internal/policy/policy.go:150.
