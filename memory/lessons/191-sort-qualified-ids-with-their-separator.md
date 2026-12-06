# Include the separator when sorting qualified catalog IDs

Bytewise order puts `team-one:audit` before `team:run` because a dash sorts
before a colon. Sorting bare namespaces first reverses those entries. Comparing
the shared namespace prefix including its colon, then the local ID, preserves
the visible order without building every expanded ID in memory.

Observed 2026-12-05 by listing both catalogs in both argument orders in
[the CLI acceptance case](../../acceptance/context_catalog_inspection_test.go).
The [listing implementation](../../internal/contextcmd/inspection.go) keeps one prefix per catalog.
