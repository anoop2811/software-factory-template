# ADR-0158: Keep restrictive checkout permissions during developer setup

Status: Accepted for implementation

## Context

During v0.4.1 qualification, Git cloned the same files as 0644 and 0755
with umask 022, but 0600 and 0700 with umask 077. The latter checkout
failed before setup could restore the pinned runtime. Git stores the
executable distinction, not the full permission mask.

## Decision

For developer setup only, allow a public file to lack group or other read
and execute bits present in its authenticated origin. Require all owner
permissions and identical contents. Never accept an added bit, a special
file, a link or an unsafe writable path. Never chmod shared files.

Project the observed public modes into the local installation descriptor.
That lets the original pinned runtime enforce exact mode and digest checks
on every launch. Repeat setup must reproduce the descriptor. The version
marker is checked separately, as before. Private assets and disposable CI
retain their canonical release permissions. Upgrade and rollback ownership
rules stay exact. Team upgrades still require a canonical installation.

## Evidence

Exercise a real Git clone under umask 077, restore twice, run the pinned
launcher, and reject permission drift and unsafe inputs. Keep umask changes
inside a child process to avoid changing concurrent tests.
