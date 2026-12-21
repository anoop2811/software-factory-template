# Trace a skipped review with three commit IDs

When diagnosing a skipped review, compare the workflow's trusted commit,
the PR's comparison base and its head. A difference between the first two
alone can be legitimate. Replay the resolver with distinct values before
changing checkout or granting more access.

Observed 2026-12-21 via GitHub REST reads of an open PR and its target
branch. See [Decision 213](../../docs/DECISION_LOG.md#decision-213-2026-12-21-utc--start-repository-reviews-from-trusted-template-ci-requests)
for the observed values and checkout policy.
