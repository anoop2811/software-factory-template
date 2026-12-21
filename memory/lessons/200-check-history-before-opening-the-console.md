# Inspect history before reopening the Console

When testing whether a completed run reached SQLite while the UI was closed,
count distinct run IDs with a read-only query **before** starting the UI.
Startup can import the ledger and hide a missed write. Check reporting coverage
separately from the run count.

Observed 2026-12-21 via a read-only SQLite query after the second OpenCode
invocation in the [installed Console pilot](../../docs/CONSOLE_PILOT.md).
