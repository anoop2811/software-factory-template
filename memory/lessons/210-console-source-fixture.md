# Console assets also belong in the source compiler fixture

A successful build from the repository can miss a broken build from the
private source fixture. That fixture overlays current Go files on an older
checkout. When changing embedded assets, run the source-entrypoints
acceptance group as well as the Console specs. The fixture now copies the
Console's regular web files by type. Keep the HTTP routes explicit.

Observed 2026-12-29 UTC in the [Linux source build](https://github.com/anoop2811/software-factory-template/actions/runs/52468263023/job/162316821062).
See docs/DECISION_LOG.md:10386 and acceptance/source_entrypoints_test.go:56.
