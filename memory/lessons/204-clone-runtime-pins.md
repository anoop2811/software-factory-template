# Test the committed launcher from a second checkout

An initializer's working directory already has the ignored runtime. Clone the
Git-visible project elsewhere, keep staged and unstaged edits, and compare the
index and private files before and after setup. Include an origin from another
platform. Public adapters can embed a binary digest even when the version and
source revision match.

Observed 2026-12-23 UTC with the published v0.4.0 macOS arm64 assets. The
clone's launcher failed before setup. After restoring private files, doctor
reported 14 gates proved and zero failures. A second setup preserved the
private file identities and modification times. See docs/DECISION_LOG.md:10172.
