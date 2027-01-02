# Git status counts and source identity answer different questions

A file can have staged and unstaged edits at once. Staging the same working
bytes can change those counts without changing the loop’s source fingerprint.
Staged deletions can also outnumber the files left to fingerprint. Keep
the original counts with the check and compare source separately.

Sources: [Git status short format](https://git-scm.com/docs/git-status#_short_format)
(accessed 2026-12-31 UTC), internal/loop/snapshot.go:75 and
internal/loop/check_binding_test.go:29.
