# Check hidden completion before promising a read-only CLI

Observed 2026-12-28 UTC on the first compiled assessment candidate. Even with
`cobra.NoArgs`, dispatching `assess __complete --PRIVATE=x ''` to a second
Cobra root printed the flag text and created a relative log when
`BASH_COMP_DEBUG_FILE` was set. Checking the intended handler alone missed it.

Keep the outer command responsible for dispatch. Exercise both implicit
completion aliases with a private argument and a relative log path, and
compare the entire checkout before and after. See the test named
`rejects implicit shell completion without echoing or writing arguments` in
acceptance/project_readiness_test.go:180 and the [checkout safety criteria](../../specs/006-project-readiness.md#4-acceptance-criteria) in specs/006-project-readiness.md:49.
