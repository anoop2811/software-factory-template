# Preserve file modes in upgrade rehearsals

Use a private parent directory and `cp -pR` when rehearsing an upgrade on a
disposable macOS copy. A restrictive umask can change the copy's permissions.
If a preview unexpectedly reports missing baseline ownership, compare the
original and copied modes before investigating content differences. The
[workflow check](../../internal/installation/ci_preview.go#L148-L154)
compares permissions as well as bytes. Keep real project changes intact.

Observed 2026-12-23 UTC during a signed v0.3.0 to v0.4.0 upgrade rehearsal.
The first copy changed 0644 to 0600 and 0755 to 0700. The preview reported
50 blockers. A copy preserving the original modes produced zero blockers
and matching proposal digests from the installed CLI and website installer.
