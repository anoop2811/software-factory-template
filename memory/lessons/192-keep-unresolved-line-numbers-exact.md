# Check numeric precision before binding deferred metadata

An original-source preview includes a selected entry's summary declaration in
its consent digest. The summary file can still be absent. Checking actual
source offsets therefore cannot catch a line number that rounds during JSON
canonicalization.

Observed 2026-12-06 via `factory context preview --request range-request.json --json`
in a disposable Git worktree. Changing only the summary's last line from
9007199254740992 to 9007199254740993 produced the same digest before the
range check. The [public CLI regression](../../acceptance/context_named_source_test.go)
exercises the safe upper endpoint and rejects both larger numbers.
[Integer precision guidance](https://www.rfc-editor.org/rfc/rfc7493#section-2.2)
