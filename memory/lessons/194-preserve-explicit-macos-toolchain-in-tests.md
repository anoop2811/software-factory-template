# Preserve an explicit macOS toolchain in isolated Make tests

On a Mac with both Xcode and Command Line Tools installed, a test that clears
the environment can change which toolchain runs the adopter's Makefile. The
ordinary adopter rehearsal passes an explicit `DEVELOPER_DIR` to that checkout.

Observed 2026-12-18 on darwin/arm64. `env -i PATH=/usr/bin:/bin /usr/bin/make --version`
exited 69 with an Xcode license diagnostic. Adding
`DEVELOPER_DIR=/Library/Developer/CommandLineTools` to the same environment
exited 0 and printed `GNU Make 3.81`.
[Rehearsal](../../acceptance/integrated_adopter_rehearsal_test.go)
