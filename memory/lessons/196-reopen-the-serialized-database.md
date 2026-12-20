# Reopen a persisted database before trusting an import

The first console snapshot showed correct totals even though the next
launch rejected its database. The memory VFS created 8192-byte pages
while the reader expected 4096. Set the page size before creating the
table and exercise a second process against the exact published file.

Observed 2026-12-20 with the compiled console restart test and
`od -Ax -t x1 -N 32 .factory/telemetry.sqlite` in a disposable checkout.
Header bytes 16 and 17 were `20 00`. See the [connection settings](../../internal/telemetry/history.go#L93)
and [restart regression](../../acceptance/ui_test.go#L238-L252).
