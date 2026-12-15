# Check which process receives managed input

A CLI can keep its command flags and JSON events across a major release while
moving execution into a separate service. Check which process receives the
approved input and which process the factory can stop before extending an adapter.

Observed with OpenCode 1.18.23 in a disposable Git repository: a managed reviewer
run sent the selected excerpt to a loopback provider and recorded the preview
digest. The 2.5.1 service starts a separate session even in standalone mode.
[Decision 201 and tagged upstream sources](../../docs/DECISION_LOG.md#decision-201-2026-12-14-utc-deliver-approved-task-context-through-opencode)
