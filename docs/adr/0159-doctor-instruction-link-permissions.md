# ADR-0159: Compare the instruction link independently of the shell mask

Status: Accepted for implementation

## Context

Doctor copies adapters into an isolated directory and runs native sync there.
On macOS, recreating a symlink can give it different permission bits when
the current umask differs from the mask at clone time. During signed v0.4.2
qualification, an unchanged clone alternated between agreement and drift
when only the invoking shell's umask changed.

## Decision

For Doctor's comparison only, disregard the nine permission bits on the
exact `CLAUDE.md` symlink to `AGENTS.md`. Keep the file type, literal link
target, all regular file and directory modes, and the unsafe-link checks.
Do not follow the link, change the process umask, chmod the checkout or
change how sync publishes files. Release admission is unchanged.

## Evidence

Run the compiled command under opposing child-process masks for both
directions. Require agreement without touching the live link. An unrelated
target must still produce an unsafe-snapshot warning. Keep the existing
regular-file replacement and edited-adapter drift cases.
