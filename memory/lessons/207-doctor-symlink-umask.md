# Check clone and process masks before acting on adapter drift

Observed 2026-12-26 UTC on macOS arm64 during signed v0.4.2 qualification.
Two real clones of the same commit used masks 022 and 077. In each clone,
`./factory doctor` reported no adapter drift under its original mask and
reported drift under the other mask. All 14 gate proofs passed in all four
runs. The same adapter contents and permissions were present before and
after each check. Sync on a disposable copy produced no adapter diff.

The `CLAUDE.md` link to `AGENTS.md` had mode 0755 in the ordinary clone
and 0700 in the owner-only clone. In v0.4.2 the snapshot records the link mode,
recreates the link under the process mask and compares the complete entry.
See v0.4.2 at internal/doctorcmd/files.go:80, internal/doctorcmd/files.go:152 and
internal/doctorcmd/boundaries.go:212. Inspect actual differences before
regenerating files. Do not broaden a clone's permissions to silence a warning.
