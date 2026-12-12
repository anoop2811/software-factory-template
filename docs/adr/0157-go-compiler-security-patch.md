# ADR 0157 — build current factory artifacts with Go 1.27.5

Decision 195. On 2026-12-12 the [Linux and macOS vulnerability checks on main](https://github.com/anoop2811/software-factory-template/actions/runs/48988168329)
reported four reachable standard-library advisories in Go 1.27.4.
The [Go release history](https://go.dev/doc/devel/release#go1.27.5) records the security
release on 2026-12-08. Use the patched compiler for new factory artifacts, CI,
and review builds. Scope prepared-suite and quality-tool caches to the new compiler.

Preserve genuine predecessor provenance under [ADR 0149](0149-compiler-provenance-and-security-patches.md).
Keep the existing 1.27.3 historical compiler. Provision Go 1.27.4 specifically for
the installed review predecessor in CI migration qualification. Verify each fixture
compiler and the resulting executable before using it in an upgrade rehearsal.
Installed users continue to consume authenticated binaries.

A second scan using the patched compiler still reached the affected IDNA conversion
through the review client's proxy configuration. Update the runtime dependency
`golang.org/x/net` to v0.64.0, the first fixed version in the
[Go advisory](https://pkg.go.dev/vuln/GO-2026-7051). Keep the vulnerability check enabled.
The x/net module requires x/sys v0.50.0 and x/text v0.44.0. The x/text module
in turn requires x/mod v0.42.0, x/sync v0.25.0 and x/tools v0.52.0. Those
minimums account for the other five upgrades in the factory module graph.
