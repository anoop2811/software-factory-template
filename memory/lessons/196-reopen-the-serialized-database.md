# Reopen a persisted database before trusting an import

The first console snapshot showed correct totals even though the next
launch rejected its database. The memory VFS created 8192-byte pages
while the reader expected 4096. Set the page size before creating the
table and exercise a second process against the exact published file.

Observed 2026-12-20 with the compiled console restart test and
`od -Ax -t x1 -N 32 .factory/telemetry.sqlite` in a disposable checkout.
Header bytes 16 and 17 were `20 00`. See the [connection settings](../../internal/telemetry/history.go#L119)
and [restart regression](../../acceptance/ui_test.go#L241).

Test upgrades with empty tables as well. On 2026-12-21 UTC, running the
[empty upgrade regression](../../internal/telemetry/history_test.go#L62)
before the correction showed zero of the two new columns on disk. A schema
change can leave the row-change count at zero. Track schema publication
explicitly and check that the second sync leaves the same file in place.
