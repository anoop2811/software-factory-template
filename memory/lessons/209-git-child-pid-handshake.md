# A Git child needs a complete PID before the test can signal it

The metrics fixture wrote directly to its readiness path. The reader could
open the empty file before the shell wrote the PID. The report fixture
already used a complete sibling file and a rename. Use the shared
`blockingGitFixture` for both paths so their synchronization stays identical.

Observed 2026-12-28 in the [macOS SIGINT failure](https://github.com/anoop2811/software-factory-template/actions/runs/52343424808/job/161897960682).
See docs/DECISION_LOG.md:10346 and docs/adr/0148-transactional-installed-ci-migration.md:376.
