# Software Factory Template — Decision Log

Decisions about the template itself. One entry per decision, recorded before
the code that implements it. The template's adopters keep their own log; this
one governs only this repository.

## Decision 1 (2026-07-16): MIT license; working name "software-factory-template"

What: The template is released under the MIT license. The repository name
stays `software-factory-template` until a public name is ratified at release.

Why: A template's value is adoption; MIT removes every integration question a
prospective adopter's counsel could raise. The name is deliberately literal —
memorable branding is a release-time decision, not a build-time one.

Provenance: founder decision, 2026-07-16.

## Decision 2 (2026-07-16): Runtime configuration file replaces install-time placeholder substitution

What: Hooks and scripts read project-specific values (protected paths, test
file patterns, decision-log path, citation prefix, docs root, language packs,
check command) from a `factory.yaml` at the repository root, parsed by
`scripts/lib/config.sh`. The `__PLACEHOLDER__` sed-substitution mechanism in
`setup.sh` is removed. `factory.yaml` uses a deliberately constrained format:
flat `key: value` pairs, one per line, space-separated lists, no nesting.

Why: Substituted placeholders fork every adopter from the template at install
time — upgrades require re-substitution and diff archaeology, and the
template's own hooks cannot run (and therefore cannot be tested) in the
template repository itself. With runtime config, hook files stay byte-identical
between the template and every adopter: upgrades are file copies, and the
template can dogfood its own gates. The constrained format keeps the parser
~20 lines of POSIX shell with no yq/jq dependency for configuration.

Boundary: `factory.yaml` is configuration, not policy. A key that changes what
a hook enforces (e.g., weakening `protected_paths`) is a governance change in
the adopter's repository and should be treated as such by their review process.

Provenance: extraction review, 2026-07-16 — the placeholder mechanism was
identified as the reason the extracted template had already drifted from its
originating factory with no upgrade path.

## Decision 3 (2026-07-16): Language-agnostic core plus one blessed stack per language, with maturity labels

What: The template splits into a core (contract, roles, harness canon and
adapters, commit/decision/push gates, docs structure) that never mentions a
language, and `packs/<language>/` directories that carry opinionated stack
choices: Go (Ginkgo+Gomega, golangci-lint, gosec, govulncheck, gremlins),
TypeScript (Vitest, ESLint flat config, Stryker), Java/Spring Boot (JUnit 5 +
AssertJ, Checkstyle + ErrorProne, PIT). One blessed stack per language — no
alternatives matrix. Every pack carries a maturity label: `battle-tested`
(a real project shipped under it), `beta` (adopted by at least one real
repository), `experimental` (fixtures only). Labels change only on evidence.

Why: Opinionation is the product — a template that supports everything
enforces nothing. Maturity labels apply the Verification Contract to the
roadmap itself: claiming a pack works without a real adopter is a claim
without observation, and the label states exactly what has been observed.

Provenance: founder direction on multi-language support, 2026-07-16.

## Decision 4 (2026-07-16): Public landing page at softwareaifactory.sh, served from the repository root

What: A single self-contained `index.html` at the repository root, plus a
`CNAME` file for GitHub Pages custom-domain hosting at `softwareaifactory.sh`.
No external requests (fonts, scripts, analytics — none); the page works
offline and adds zero tracking. **Superseded in part by Decision 36**: the page
now loads Google Analytics, consent-gated and off by default. The rest of this
decision — root-level hosting, no build step, and factory-init never copying the
page into adopter repositories — still holds. factory-init does not copy `index.html` or
`CNAME` into adopter repositories.

Why: The template needs one public page that states the thesis (computational
controls, proven gates, honest claims) and routes to GitHub. Root-level Pages
hosting requires no build step, no branch, and no third-party service beyond
the repository host itself — consistent with the template's zero-dependency
stance.

Provenance: founder purchased the domain and requested the page, 2026-07-16.

## Decision 5 (2026-07-16): Install channel is a transparent, fetch-only bootstrap

What: `install.sh` at the repository root (served at `softwareaifactory.sh/install.sh`
once Pages is live) clones the template at a pinned ref into `$FACTORY_HOME`
and prints the `factory-init` command. It executes nothing it downloads,
touches nothing outside its target directory, and never uses sudo. The
landing page shows the one-liner next to a download-inspect-run alternative.
From the first tagged release, the default ref is that tag, never a moving
branch.

Why: a curl-pipe installer is the friendliest install and also the pattern a
careful engineer distrusts most. The resolution is to make the bootstrap
fetch-only, pinned, and short enough to actually read — and to say so where
the command is offered.

Provenance: founder request for a curl-based install, 2026-07-16.

## Decision 6 (2026-07-16): Existence checks verify git-tracking, not just presence

What: `hook-existence-check.sh` asserts that each required script is tracked
by git (`git ls-files --error-unmatch`), not merely that the file exists on
disk. A file present in a working tree but never committed passes every local
check and then vanishes in CI's clean clone. The tracked pre-push hook
(`.githooks/pre-push`) is enrolled in this list.

Why: an untracked-but-present enforcement script is a silent hole — the gate
it belongs to fails open in every fresh checkout while looking healthy
locally. Checking tracking closes the "works on my machine, missing in a clean
clone" failure class that this repository itself hit.

Provenance: CI failure on the first push to main, 2026-07-16.

## Decision 7 (2026-07-16): The decision-log gate skips merge commits

What: `decision-log-gate.sh` ignores commits with two or more parents. A merge
commit authors no new change; the governance change it carries is attributed
to the real commit, which the gate checks on its own.

Why: CI checks out a synthetic `refs/pull/N/merge` commit whose message is
`Merge ... into ...`. Its diff against the base includes the branch's
governance-path changes, but its message references no Decision, so the gate
failed a merge for changes it only inherited. This passed locally and in `act`
(both check out the branch head, not a merge ref) and failed only on GitHub.

Provenance: PR #1 CI failure that reproduced only under a merge ref, 2026-07-16.

## Decision 8 (2026-07-16): One-shot init, and factory-init works end-to-end

What: `install.sh init` (`curl … | sh -s -- init`) fetches the template and
then runs `factory-init` against the current directory in one step. The bare
command stays fetch-only; the `init` word is explicit consent to modify the
current repo. To make this work, `factory-init`'s prompts read from `/dev/tty`
so they survive a pipe, and the copy manifest was reconciled with the current
file layout.

Why: the one-shot flow forced the first real end-to-end run of `factory-init`,
which surfaced that it had never completed: an interactive-prompt path
incompatible with pipes, a `${VAR^^}` expansion that fails on bash 3.2, a
target-path resolver that embedded a newline on existing directories, and a
copy manifest missing `scripts/lib/config.sh` (sourced by every hook),
`scripts/selftest/run.sh` (the attestation), `scripts/pre-push-check.sh`, and
`.githooks/pre-push`, plus a stale `.golangci.yml` reference left by the
core/packs split. All fixed; a scratch-repo run now completes with the
break/fix attestation passing (selftest 17/17) inside the target.

Provenance: founder request for a one-shot installer, 2026-07-16.

## Decision 9 (2026-07-16): factory-init installs a language pack that arms the gates

What: `factory-init` takes `--pack go|typescript|java` (and prompts for one on
a tty). Selecting a pack merges its `test_file_patterns` and `check_command`
from `packs/<lang>/pack.yaml` into the generated `factory.yaml` and copies the
real files the pack ships (Go: `.golangci.yml`, `ginkgo-only-check.sh`, a CI
workflow). `install.sh init --pack <lang>` passes straight through. Pack
`check_command` values are now self-contained shell commands, not `make check`
— the value is `eval`'d by the gates, so depending on Makefile-target merging
was fragile.

Why: before this, `init` left `test_file_patterns` and `check_command` empty,
so the test-edit hook and the diff-aware check were inert until hand-editing.
A pack makes onboarding actually arm the gates for the language. Building it
surfaced a real defect: pack patterns were double-escaped (`_test\\.go`), so
`grep -E` matched nothing — the hook was silently disarmed. Fixed to single
backslash, with a selftest case per pack that fails if a pattern stops
denying its sample test file.

Honesty: only Go is battle-tested. TypeScript and Java arm their test patterns
and check command but ship no linter/CI configs yet, and say so at install.

Provenance: founder question — should install offer go/typescript/java? —
2026-07-16.

## Decision 10 (2026-07-16): Config references are project-agnostic; a glossary and onboarding depth are added

What: The docs and canon describe configuration by the `factory.yaml` key that
sets it (`protected_paths`, `docs_root`, `test_file_patterns`, `citation_prefix`)
rather than by any single project's paths, and every unsubstituted placeholder
is either a live install-time slot or removed. The spec-source directory slot is
renamed `__DOCS_ROOT__` and added to `factory-init`'s substitution list; a stale
`__CITATION_PREFIX__` example that no substitution filled is replaced with a
concrete path. A `docs/GLOSSARY.md` defines the load-bearing terms, `wiki/README.md`
explains the agent-maintained wiki, and `CONCEPTS.md`, `ADAPTING.md`, `HOOKS.md`,
and `README.md` gain a two-config-layers explanation, a full `factory.yaml`
example, a hook-authoring walkthrough, and per-hook configuration keys.

Why: a placeholder that no code substitutes ships as literal text — `__DOCS_ROOT__`
reached `opencode.json`'s permission paths verbatim, and an empty spec-source
answer would have expanded its glob to `/**`, granting the repository root. Naming
config by its `factory.yaml` key rather than an example path makes the docs read
the same for every adopter and removes the drift where a doc names a directory a
given project happens to use. The glossary and onboarding depth close the gap
between the concepts the docs assume and the ones a first-time adopter has.

Provenance: docs review, 2026-07-16 — flagged undefined terms, thin onboarding,
and config references pinned to specific paths; the dead-placeholder class was
found while resolving them.

## Decision 11 (2026-07-16): Community-health files, with conduct reports routed through GitHub's private channel

What: The repository adds the standard open-source community files —
`CODE_OF_CONDUCT.md` (Contributor Covenant 2.1), a pull-request template, and
bug-report and feature-request issue forms with a template `config.yml` that
disables blank issues and routes security reports to the private advisory flow.
The README gains a Contributing section linking all three of CONTRIBUTING,
CODE_OF_CONDUCT, and SECURITY. Code-of-conduct reports are routed through
GitHub's private "Report a vulnerability" advisory form rather than a published
email address.

Why: an inviting project states its standards and gives contributors a shaped
path in. The issue and PR templates carry the factory's own discipline into the
contribution flow — the bug form asks for a break/fix reproduction, the PR
checklist asks for the Decision reference, the sync step, and the fixture. A
published conduct-report email is a durable identity and spam surface; the
private advisory form gives reporters a confidential channel to the maintainers
with nothing new exposed. An adopter who wants a dedicated address can set one.

Provenance: founder direction, 2026-07-16 — make the repository welcoming to
contributions with the docs a strong open-source project carries.

## Decision 12 (2026-07-17): The Java/Spring Boot pack reaches Go parity on a modernized, verified stack

What: The `java` pack now ships the same class of artifacts the Go pack does —
a CI workflow (`workflows/ci.yml`), a root config the adopter applies
(`quality.gradle`), `Makefile.pack` targets, and a dialect gate
(`hooks/junit5-only-check.sh`, with a break/fix fixture in the selftest). The
blessed stack named in Decision 3 is amended to the current best-of-breed,
all open-source and verified 2026-07-17 against each tool's release page:
Spotless 8.8.0 + palantir-java-format 2.96.0 (replacing Checkstyle — auto-fix
over nagging), Error Prone 2.50.0, SpotBugs 6.5.x + find-sec-bugs 1.14.0,
OSV-Scanner (replacing OWASP Dependency-Check — the `govulncheck` analog, no
NVD API key), PIT 1.19.0 + pitest-junit5-plugin 1.2.2, and Testcontainers 2.x
added for real integration tests. `factory-init` gained a JDK-version prompt,
a generalized pack-file copy, and — fixing a latent bug that affected the Go
pack too — substitution of `__PROTECTED_PATH__` in the installed pack workflow.

Why: a pack that reads as using dated tooling undercuts the template's whole
claim. Checkstyle-for-formatting and OWASP Dependency-Check are still fine but
carry friction (manual style rules; an NVD API key and CPE false positives)
that the modern equivalents remove. Every version was resolved against the
tool's release page rather than from memory, per the project's standing rule.
The stack now lines up category-for-category with Go (format, correctness,
security, deps, mutation), so the two packs are conceptually one design.

Honesty: the `java` pack stays `experimental`. The label tracks adoption, not
completeness — the full stack and CI ship, but no real repository has adopted
it, so it cannot claim more. This refines Decision 3's gloss ("fixtures only")
which no longer fits a complete-but-unadopted pack.

Provenance: founder direction, 2026-07-17 — build the Java pack to Go parity,
and first confirm the tools are current best-of-breed and open-source, not
dated. Versions verified via each tool's release page, 2026-07-17.

## Decision 13 (2026-07-17): The TypeScript pack reaches Go/Java parity on a Biome-centered stack

What: The `typescript` pack now ships the same class of artifacts as the Go and
Java packs — a CI workflow, root config (`biome.json`, `stryker.config.json`),
`Makefile.pack`, and a dialect gate (`hooks/vitest-only-check.sh`, with a
break/fix fixture in the selftest). The blessed stack named in Decision 3 is
amended to the current best-of-breed, all open-source and verified 2026-07-17:
Biome 2.5.4 (format + lint in one fast tool, replacing ESLint + Prettier),
`tsc --noEmit` for type correctness (the adopter's own TypeScript), Vitest
4.1.10, Stryker 9.6.1 with the Vitest runner, and OSV-Scanner for dependency
CVEs (shared with the Java pack). Package manager is npm; Node.js 24 (Active
LTS). `factory-init` gained a Node-version prompt and `__NODE_VERSION__`
substitution.

Why: Biome collapses formatting and linting into one Rust tool that is 25-35x
faster than ESLint + Prettier and needs no separate formatter — the same
"auto-fix over nagging, one tool" move the Java pack made with Spotless. `tsc`
stays the type ground truth. CI pins the tools the pack introduces — Biome and
Stryker — at their `npx` call, while type-checking and tests run the adopter's
own TypeScript and Vitest from `node_modules`, so a missing binary fails fast
instead of silently downloading an unrelated package (notably, an unrelated
`tsc` package exists on npm). The pack lines up category-for-category with Go
and Java (format, types/correctness, tests, mutation, deps), making the three
packs one design.

Honesty: the `typescript` pack stays `experimental` — the full stack ships but
no real repository has adopted it, per the label semantics clarified in
Decision 12.

Provenance: founder direction, 2026-07-17 — build the TypeScript pack to
parity on the absolute-best toolchain, choosing Biome and npm. Versions
verified via each tool's release page, 2026-07-17.

## Decision 14 (2026-07-17): A pure-shell `factory` dispatcher and a `factory doctor` health command; no compiled CLI

What: A single shell entrypoint `factory` dispatches subcommands
(`factory init | doctor | check | selftest`). `factory doctor` reports the
health of an installed factory: it classifies every gate as armed / inert /
stale from `factory.yaml`, verifies each hook exists and is executable, checks
the generated adapters for drift, checks that `protected_paths` are covered by
CODEOWNERS, and runs the break/fix self-test so the adopter watches each gate
fire. `make` targets become thin aliases. There is no compiled binary.

Why: the template's value is adoption, and adoption needs trust — an adopter
has to see that the gates are live in their repo, not just installed. A Go (or
any compiled) CLI was considered and rejected: it would break three properties
that are the product's trust story — the enforcement layer is auditable plain
shell you can read, it has zero install dependency and is language-agnostic,
and the hooks must stay shell because three harnesses invoke them as shell
commands and read `factory.yaml` at runtime (Decision 2). A binary would either
ship as a supply-chain artifact the template itself warns against, or force a
Go toolchain onto Java/TypeScript adopters. A shell dispatcher gives the clean
`factory <verb>` surface without any of that cost. Revisit a binary only if a
real adopter needs Windows support or the orchestration outgrows shell — and
even then the hooks stay shell and the binary stays optional.

Provenance: founder question — do we need a Go CLI instead of Makefile
commands? — 2026-07-17.

## Decision 15 (2026-07-17): wiki-lint operationalizes the LLM-maintained wiki pattern

What: `scripts/hooks/wiki-lint.sh` enforces the "lint" operation of the
LLM-maintained wiki pattern (raw sources -> agent-written wiki -> lint). v1
requires every `wiki/` content page to carry provenance (a `file:line`
citation, a URL with a date, or `observed YYYY-MM-DD`) and every wiki-local
markdown link and `[[wikilink]]` to resolve. It reads `wiki_root` from
`factory.yaml` (default `wiki`), skips when there is no wiki, and runs in CI,
`make check`, and `factory doctor` with a break/fix fixture in the self-test.
Orphan detection and source-drift/staleness are planned v2.

Why: an agent can write a wiki quickly but cannot be trusted to keep every page
cited and every cross-reference real — so an LLM-maintained wiki is only
trustworthy if a deterministic gate makes a dishonest page fail the build. That
gate is the template's whole thesis applied to knowledge: ingest and query are
the model's job, lint is ours. Until this shipped, `wiki/README.md` claimed
pages were "lint-gated at merge" with nothing enforcing it — an overclaim this
decision removes by making it true. The pattern is Karpathy's LLM-wiki; we do
not advertise its benefit on the landing page until the lint that earns the
claim is in place.

Provenance: founder direction, 2026-07-17 — actually use the wiki pattern for
adopter projects, not just ship an empty folder and a role prompt. Pattern:
Andrej Karpathy's LLM-wiki gist (https://gist.github.com/karpathy/442a6bf555914893e9891c11519de94f,
read 2026-07-17).

## Decision 16 (2026-07-17): `factory upgrade` — framework-only, report the rest

What: `factory upgrade [--ref <tag>] [--source <dir>]` re-fetches the template
and refreshes the byte-identical framework files an adopter already has — the
hooks, `scripts/`, the `factory` dispatcher, `factory-doctor`, `.githooks`, and
installed pack dialect hooks. It never introduces new files, never touches
`factory.yaml`, the adopter's content (`wiki/` pages, `memory/lessons/`,
`specs/`, `docs/DECISION_LOG.md`), or their code, and never overwrites
identity/customizable files (`opencode.json`, agent prompts, `AGENTS.md`,
`README.md`, `CODEOWNERS`, `Makefile`) — it *reports* which of those differ from
upstream so the adopter reconciles them. It records `.factory-version`, runs
`factory doctor`, and leaves everything as an uncommitted diff for review.

Why: Decision 2 (runtime config) is what makes this safe — the hooks carry no
placeholders, so refreshing them is a byte-identical copy, and `factory.config`
holds the substitution values if a future version needs them. Framework-only is
the conservative default: it can update where behaviour lives (the gates)
without any chance of clobbering an adopter's customizations. Full
re-substitution of identity files was considered and deferred; framework-only +
report never destroys work. The copy is an atomic rename, so the upgrader can
safely upgrade itself mid-run.

Provenance: founder request — do we need a way to upgrade the template in an
existing repo? — 2026-07-17.

## Decision 17 (2026-07-17): wiki-lint v2 — reachability and opt-in freshness

What: `wiki-lint` gains the two checks deferred from Decision 15, completing
Karpathy's "lint" operation. **Reachability** (always on when an index exists):
every content page must be linked from some other wiki page, or it is an
orphan and fails. It is gated on the presence of a `README.md`/`INDEX.md` so an
index-less wiki has no false positives. **Freshness** (opt-in via
`wiki_staleness: true`, default false): a content page whose cited source file
has a newer last-commit time than the page itself is flagged stale. Both ship
with break/fix fixtures (the staleness one drives git commit timestamps), and
`factory doctor` reports the mode.

Why: an orphaned page is knowledge nothing can reach — the compounding graph
has a hole. And a page whose source moved on is the "contradiction" Karpathy's
lint is meant to catch; making it fail forces a re-review, the same discipline
the Verification Contract applies to claims. Staleness is opt-in because it is
the most aggressive check — it fires on every source change until the page is
re-touched — so a team enables it deliberately. Reachability is gated on an
index so it never punishes a wiki that has not adopted one.

Provenance: founder direction, 2026-07-17 — build the deferred wiki-lint v2
(orphan detection + source-drift/staleness).

## Decision 18 (2026-07-17): install-manifest files must be git-tracked; a hook enforces it

What: `.opencode/package.json` (which declares the opencode plugin's dependency)
and `.opencode/.gitignore` were ignored by `.opencode/.gitignore` itself, so
they lived only in the working tree and were absent from a clean clone.
factory-init copies them unconditionally, so a real `curl … | sh -s -- init`
aborted on `cp: .opencode/package.json: No such file or directory`. Both are now
tracked (the `.opencode/.gitignore` no longer ignores `package.json` or itself),
and `scripts/hooks/copy-manifest-check.sh` fails the build if any file
factory-init copies unconditionally is not tracked by git.

Why: this is Decision 6's failure class again — a file present locally but
untracked passes every local test and then vanishes in the clean clone an
adopter installs from. Decision 6 fixed it for the hooks; nothing generalized
the rule to the whole install manifest, so it recurred against `.opencode/`.
The new hook closes the class: the installer's `cp` list is now verified against
git at CI time, with a break/fix fixture.

Provenance: founder bug report, 2026-07-17 — a live `curl … | sh -s -- init
--pack go` aborted copying `.opencode/package.json`.

## Decision 19 (2026-07-17): factory-init installs multiple packs and only asks for relevant versions

What: `factory-init` accepts more than one language pack — `--pack go,typescript`
(comma-separated) or a repeated `--pack` — because real apps are polyglot (a Go
backend, a React/TypeScript frontend). Packs are selected before the version
prompts, and only the versions the selected packs need are asked (a Go-only
install no longer prompts for a JDK or Node version). Multiple packs merge
cleanly: `test_file_patterns` becomes the union, `check_command` the packs'
checks joined with `&&`, and each pack's root config, dialect hook, per-language
CI workflow, and version key install side by side. `language_packs` records the
space-separated set.

Why: the single-pack model forced a false choice on any multi-language repo and
asked for versions of languages the project doesn't use — a confusing, sloppy
first impression. The data model already allowed it (`language_packs` was always
space-separated); only the installer lagged. Merging by union/`&&` means the
test-edit hook denies test files in every selected language and the diff-aware
check runs every language's suite.

Provenance: founder question — a Go backend with a React/TS frontend still gets
asked for Java and Node versions; how do we handle polyglot? — 2026-07-17.

## Decision 20 (2026-07-17): frameworks ride on language packs — awareness, not new packs

What: Frameworks do not get their own packs. The TypeScript pack's `biome.json`
enables Biome's `react` and `vue` linter domains (Biome auto-applies a domain's
rules when it sees the framework in `package.json`), so a React or Vue app gets
framework-aware linting from the TypeScript pack. Spring Boot uses the Java pack
unchanged — its JUnit 5 + Testcontainers stack is Spring Boot's own blessed
testing approach. `factory-init` detects React, Vue, and Spring Boot (from
`package.json` / `pom.xml` / `build.gradle`) and prints a hint pointing at the
right pack.

Why: a pack arms language-level knobs (`test_file_patterns`, `check_command`)
and ships a language's stack; a framework adds libraries on top but does not
change what a test file is or what "run the checks" means. A React/Vue/Next/
Spring-Boot/Quarkus pack matrix is exactly the alternatives explosion Decision 3
avoids. Biome's domains give real React/Vue rules with no new pack and no false
positives on non-framework code (the rules only match framework patterns). A
framework-specific invariant beyond that is a custom dialect hook, the template's
standard extension point — not a pack.

Provenance: founder direction, 2026-07-17 — add React/Vue-aware rules and
framework detection hints; frameworks like Spring Boot ride on the language pack.
Biome domains verified against biomejs.dev/linter/domains, 2026-07-17.

## Decision 21 (2026-07-17): commit-message-lint matches claim words at word boundaries

What: `commit-message-lint.sh` matched `verified`/`fixed`/`works` as substrings,
so it false-flagged ordinary words — "frameworks" tripped the "works" claim
rule, "prefixed" the "fixed" rule, "workspace" the "works" rule. The match is
now word-bounded: `(^|[^[:alnum:]_])(verified|fixed|works)([^[:alnum:]_]|$)`.
BSD grep (macOS) lacks `\b`, so the boundary is expressed with non-word
neighbours and string anchors, which is portable. A break/fix fixture proves a
message containing "frameworks" passes while a bare "the retry logic works"
still fails.

Why: a gate that fires on innocent words is a false positive that erodes trust
in the whole system — contributors start reaching for awkward synonyms to dodge
the lint (which this project did, once). The claim rule should catch the claim,
not the letters. Found while a commit describing framework awareness was
rejected for the word "frameworks".

Provenance: observed 2026-07-17 — a `feat:` commit body containing "frameworks"
was rejected by commit-message-lint as an uncited "works" claim.

## Decision 22 (2026-07-17): `install.sh upgrade` upgrades the repo you're in, curl-able

What: `curl … | sh -s -- upgrade` refreshes the machine-wide template cache
(`$FACTORY_HOME`) and then applies the framework update to the current directory
— symmetric with `install.sh init`, which also acts on the current directory. It
runs `factory-upgrade.sh --source "$FACTORY_HOME"` against the repo you invoked
it from, landing a reviewable diff. `./factory upgrade` remains the equivalent
local command for a repo that is already set up.

Why: the first design made upgrading a two-step dance — curl to refresh a hidden
cache, then `cd` and run `./factory upgrade` — which felt strange, because `init`
already operates on the current directory. `upgrade` should be symmetric. The
one thing that genuinely cannot be a single machine-wide command is upgrading
*every* repo at once: each repo owns committed, governance-gated framework files,
so they are upgraded where you stand — but "the repo I'm in" is exactly one
curl away, as it should be.

Provenance: founder question — why can't `install --upgrade` upgrade the
folder I'm already in? — 2026-07-17.

## Decision 23 (2026-07-19): opt-in `economy` cost profile — a third model tier across all three harnesses

What: `factory-init` offers a `COST_PROFILE` (`standard` default, or `economy`),
recorded with a new `ECONOMY_MODEL` in `factory.config`. Under `economy`, the
low-stakes roles — `refactorer`, `wiki-maintainer`, and the opencode
`small_model` — route to a cheaper third tier; `spec-writer` and `reviewer` stay
on the frontier model and `implementer` on the default. Under `standard` the
economy-eligible roles collapse to the default model, so behaviour is unchanged.
Routing reaches all three harnesses: opencode carries the per-role model
natively; `sync-claude` already maps it onto Claude subagents; `sync-codex` now
emits a per-agent `model` for a native Codex id (a cross-provider slug or unset
placeholder is omitted, so the agent inherits — keeping the committed `.codex`
clean). A self-test fixture proves the Codex emission and its inherit fallback.
The intent and phased plan live in `docs/COST_AND_TOKENS.md`.

Why: cost is the first question adopters ask, and the two-tier model routing was
already in place — the economy tier is a third tier plus a profile switch, not a
new subsystem. Keeping it opt-in preserves the simple default; keeping the
review path (`spec-writer`, `reviewer`) on the frontier model is what makes
running a cheaper implementer safe later (Phase 4, eval-gated). Codex per-agent
`model` is supported in agent TOML files, verified against
learn.chatgpt.com/docs/agent-configuration/subagents (2026-07-19), so parity
across the three harnesses is real, not aspirational.

Provenance: founder direction — build Phase 1 of the cost plan and make it work
for opencode, Claude, and Codex — 2026-07-19. Verified this session: end-to-end
`factory-init` runs (economy + standard) routed each role as expected across
opencode.json, `.claude/agents`, and `.codex/agents`; `bash scripts/selftest/run.sh`
reported "37 passed, 0 failed"; `make check-drift` exited 0.

## Decision 24 (2026-07-19): per-harness intelligent model defaults, keyed by role tier

What: each harness carries its own per-tier models instead of one shared string
translated per harness. `factory.config` gains `CLAUDE_{FRONTIER,DEFAULT,ECONOMY}_MODEL`
and `CODEX_{FRONTIER,DEFAULT,ECONOMY}_MODEL` alongside the opencode
`{FRONTIER,DEFAULT,ECONOMY}_MODEL`; `factory-init` ships them as verified defaults
(opencode GLM 5.2 / GLM 5.2 / Qwen3-Coder; Codex gpt-5.6-sol / -terra / -luna;
Claude opus-4-8 / sonnet-4-6 / haiku-4-5), overridable. A new `scripts/lib/roles.sh`
maps role → tier (spec-writer/reviewer → frontier, refactorer/wiki-maintainer →
economy, else default); `sync-claude`/`sync-codex` read that tier's model for their
harness from `factory.config`, falling back to `inherit` when unset (so the
template repo, which has no `factory.config`, keeps clean committed adapters).
Under `standard` each harness's economy tier collapses to its default.

Why: opencode's frontier and default are the same model (GLM 5.2), so a generated
adapter cannot recover a role's tier from the substituted model string — tier has
to come from the role. And the three harnesses have distinct native namespaces
(OpenRouter, OpenAI, Anthropic), so one shared model string cannot give all three
sensible per-tier routing; per-harness defaults give Claude and Codex real
frontier/default/economy ladders out of the box, not just opencode. Every default
model was verified current against its source (OpenRouter, Codex models doc,
Anthropic) rather than assumed.

Provenance: founder direction — set intelligent per-harness model defaults
(opencode GLM 5.2 + Qwen3-Coder economy; Codex sol/terra/luna; Claude
opus/sonnet/haiku) — 2026-07-19. Models verified: OpenRouter `qwen/qwen3-coder`
($0.22/$1.80) and GLM 5.2 pricing; Codex gpt-5.6-sol/terra/luna via
learn.chatgpt.com/docs/models; Anthropic ids from the model docs. Verified this
session: end-to-end `factory-init` (economy + standard) routed every role across
all three harness configs; `bash scripts/selftest/run.sh` reported "40 passed,
0 failed"; `make check-drift` exited 0.

## Decision 25 (2026-07-20): factory.config is the single source of truth for models; reconfigure via one command

What: `factory.config` now holds the raw (uncollapsed) per-tier models for all
three harnesses (`OPENCODE_*`, `CLAUDE_*`, `CODEX_*`) plus `COST_PROFILE`, and
`make sync-harnesses` applies them to every harness — including opencode, via a
new `scripts/sync-opencode.sh` that writes `opencode.json` and the
`.opencode/agent/*.md` models. The standard/economy collapse moved from init
time to sync time: `resolve_tier` (in `scripts/lib/roles.sh`) reads `COST_PROFILE`
and collapses the economy tier to default unless the profile is `economy`. So
reconfiguring later is one edit to `factory.config` (a model, or flipping the
profile) and one `make sync-harnesses`; `factory-init` runs the same sync at the
end so a fresh repo is wired out of the box.

Why: before this, the reconfiguration story was asymmetric and had a footgun —
opencode models lived only in `opencode.json` (editing `factory.config` did
nothing for them), and `COST_PROFILE` was baked at init, so flipping it after
install had no effect. Both surprise adopters. Making sync the single apply-point
for all harnesses, with the collapse at sync time, means one config file and one
command reconfigure everything, matching the factory's usual shape.

Provenance: founder direction — make "configure later" clean rather than just
documented — 2026-07-20. Verified this session: a break/fix self-test drives an
economy config, a profile flip to standard, and a single-model change, asserting
re-routing across `opencode.json`, `.claude/agents`, and `.codex/agents`;
`bash scripts/selftest/run.sh` reported "47 passed, 0 failed"; an end-to-end
`factory-init` applied models to all three harnesses and a later `factory.config`
edit + sync re-routed them; `make check-drift` exited 0.

## Decision 26 (2026-07-20): installer pins to the release tag by default; --ref overrides it

What: `install.sh` defaults `FACTORY_REF` to the pinned release tag (`v0.1.0`)
instead of `main`, so `curl … | sh` is reproducible (Decision 5). A `--ref
<branch-or-tag>` flag overrides it — e.g. `init --ref main` for the latest — and
is extracted from the args before or after the verb, so it works with `init`,
`upgrade`, or a bare fetch, and passes nothing extra to `factory-init`.
Precedence: `--ref` beats the `FACTORY_REF` env var beats the pinned default.

Why: pinning gives adopters a known-good, reproducible install rather than
whatever is on `main` at that moment; future work reaches users when the next
tag is cut and this default is bumped. The `FACTORY_REF` env var was already an
override, but over a curl pipe it must sit on the `sh` invocation, not before
`curl` — a silent footgun. The flag is pipe-safe and discoverable, and mirrors
the `--ref` already on `./factory upgrade`.

Provenance: founder direction — pin the release and add a pipe-safe override to
install from main — 2026-07-20. Verified this session: `shellcheck -S warning
install.sh` passed; an isolated parse test covered flag-before-verb,
flag-after-verb, `--ref=` form, bare fetch, missing-value error (exit 2), env-var
fallback, and flag-beats-env precedence — each resolved the ref and passthrough
args as expected.

## Decision 27 (2026-07-20): `factory report` — an honest cost report, no vanity number

What: a `factory report` subcommand (`scripts/factory-report.sh`) prints three
separated registers — facts the factory computes itself (deterministic gates
installed at 0 model tokens, cost profile and model tiers, and gate *blocks*
recorded), one clearly-labeled review-spend estimate, and a pointer to the
harness for measured token spend. It never prints a "tokens saved" headline. The
blocks come from a new best-effort logger, `scripts/lib/events.sh`
(`factory_log_event`), which the five interactive blocking hooks (test-edit-denial,
commit-message-lint, decision-log-gate, direct-main-push-block,
pending-lessons-push-block) call right before they exit non-zero. It writes to
`$FACTORY_EVENT_LOG` or `.factory/events.log` (gitignored) at the repo root, and
never fails a hook. `factory report --clear` resets the window.

Why: adopters ask "how much does this save?" and the honest answer is not a
single per-session number — that is a counterfactual comparing the run to one
that never happened, the exact vanity metric this project refuses. The report
separates what is *measured* (blocks caught, 0-token enforcement) from what is
*estimated* (review spend avoided, with its R constant visible) from what the
factory cannot know (harness token spend). The only real "saved" figure is an
A/B eval, and the report says so. Logging must never break a hook, so the logger
swallows every error and returns 0.

Provenance: founder direction — build the honest post-session cost report (full
MVP with session-catch logging), skip the dangerous-command guard for now —
2026-07-20. Verified this session: a break/fix self-test fires a gate, asserts an
event is logged, asserts `factory report` shows the block and refuses a
tokens-saved headline, and asserts `--clear` resets the log; `bash
scripts/selftest/run.sh` reported "52 passed, 0 failed"; `make check-drift`
exited 0; a manual `factory report` showed the clean-state and populated output.

## Decision 28 (2026-07-20): factory upgrade adds missing framework files, not just refreshes existing

What: `factory-upgrade.sh` now *adds* a framework file the repo is missing (when
its parent directory exists), rather than skipping any file the repo does not
already have. The framework list gains the files introduced since the earlier
releases — `scripts/lib/roles.sh`, `scripts/lib/events.sh`, `scripts/sync-opencode.sh`,
`scripts/factory-report.sh` — and the copy helper reports each as "added" vs
"updated".

Why: a repo installed before a framework file existed did not receive it on
upgrade, yet the refreshed shipped scripts source it — e.g. `sync-codex.sh` and
the hooks now source `scripts/lib/roles.sh` / `events.sh`, so an upgraded repo
that never had those libs failed with "No such file or directory". Framework
files are byte-identical and non-optional (Decision 2), so adding a missing one
heals the repo; identity/customizable files are still handled separately and
never overwritten. Only the parent directory must pre-exist, which `init`
guarantees.

Provenance: founder report — after `factory upgrade`, `sync-codex.sh` failed on a
missing `scripts/lib/roles.sh` — 2026-07-20. Verified this session: an end-to-end
upgrade of a repo missing the new libs added `roles.sh`/`events.sh`/`sync-opencode.sh`/
`factory-report.sh` and `role_tier` then resolved; a break/fix self-test asserts
upgrade adds a missing lib; `bash scripts/selftest/run.sh` reported "53 passed,
0 failed"; `make check-drift` exited 0.

## Decision 29 (2026-07-23): golden-task eval scores real agent runs via a pluggable runner

What: `golden-task-eval.sh` replaces its scoring stub with real scoring. Each task
is a directory `eval/golden-tasks/<name>/` with `task.md` (a red acceptance spec)
and `verify.sh` (the oracle, exit 0 = solved). A **runner** — contract
`runner <workdir>`, which writes an implementation into the task working copy —
produces the code; the score is the pass rate over N runs, where a run counts only
if `verify.sh` passes *and* its checksum is unchanged (the runner cannot cheat the
oracle). Scores diff against a saved baseline; a drop in any task's pass rate exits
non-zero. A deterministic mock runner (`eval/runners/mock.sh`, no model) and a
`reference-answer` task ship so the harness self-tests in CI without credentials;
`example-harness.sh` is the template for a real runner. A break/fix fixture proves
solved→pass, unsolved→fail, oracle-tamper→fail, and regression→exit 1.

Why: every *gate* was break/fix-proven, but nothing measured whether the *agents*
produce good code under the factory — the evidence layer the whole "cheaper models
are safe because the gates catch them" argument leans on. Splitting the expensive,
non-deterministic part (a live agent) into a pluggable runner keeps the scorer
deterministic and credential-free (so the factory stays self-provable) while the
real agent-quality run happens where the keys and project-specific tasks live. It
is also the foundation for eval-gated model choices (COST_AND_TOKENS Phase 4): a
role's tier drops only when the eval shows the cheaper model still passes.

Provenance: founder direction — build the eval harness (prove the agents, not just
the gates) as the next big bet — 2026-07-23. Verified this session: the eval scored
the reference task pass (1.00) and fail (0.00), caught a runner tampering the oracle
(0.00), and flagged a regression (exit 1); a break/fix self-test asserts all four;
`bash scripts/selftest/run.sh` reported "58 passed, 0 failed"; an end-to-end
`factory-init` copied the eval files, exited 0, and the adopter's `golden-task-eval`
scored the reference task 1/1; `make check-drift` exited 0.

## Decision 30 (2026-07-23): workflow recipes + workflow-lint — the cross-harness graph substrate

What: workflow "recipes" (`workflows/<name>.md`) are a plain-text graph — each
`## <node>` block declares `- role:` (a factory role or `code`) and `- kind:`
(agent | fanout | verify | edge). `scripts/hooks/workflow-lint.sh` (a new gate, in
`make check`, CI, and hook-existence-check) enforces graph hygiene on them: real
roles, plumbing as `code` edges not agents, an `edge` is `role: code`, a `fanout`
declares `over:`, and every recipe has a `verify` node. It fires only if
`workflows/` has recipes — opt-in. Two reference recipes ship (`review-diamond`,
`eval-fanout`); `AGENTS.md` points every harness's agent at `workflows/` so each
runs the same recipe with its native orchestration.

Why: verification showed only Claude Code has a committable workflow *file*;
opencode and Codex orchestrate at runtime (subagent dispatch, `spawn_agent`). So a
per-harness generated workflow file is impossible — but the factory's canonical
model still makes graph engineering cross-harness: define the graph once (a
recipe), lint the shared definition once (harness-agnostic), and let each harness
execute it natively. Most of the graph is already the factory (roles are nodes,
gates are edges, the reviewer is the verifier, models tier by role); the recipe +
lint are the only new substrate needed, and they avoid fabricating opencode/Codex
workflow formats that do not exist. Generating a Claude `.claude/workflows/*.js`
from a recipe is left as an optional Claude-only optimization.

Provenance: founder direction — build the least-common graph-engineering substrate
so it works for Claude, opencode, and Codex — 2026-07-23; grounded on verification
that only Claude has a committable workflow artifact
(learn/adurrr opencode + codex.danielvaughan orchestration, fetched 2026-07-23).
Verified this session: `workflow-lint` passed the two reference recipes (exit 0)
and flagged an unknown role, a plumbing node run as an agent, a fanout without
`over:`, and a missing verifier (exit 1); a break/fix self-test asserts a clean
recipe passes and a plumbing-agent recipe fails; `bash scripts/selftest/run.sh`
reported "60 passed, 0 failed"; `make check-drift` exited 0.

## Decision 31 (2026-07-26): eval baselines carry input fingerprints and go stale

What: `golden-task-eval.sh` records a fingerprint of what each score was measured
against — per task, its `task.md` plus its `verify.sh` oracle; globally, the runner,
`AGENTS.md`, and the model-tier lines from `factory.config`. When a fingerprint
differs from the baseline's, the run reports `BASELINE STALE` with the specific
invalidation reason and exits non-zero, instead of comparing scores that are not
like-for-like. Stale is distinct from both pass and regression: it means this run
cannot know. A baseline written before fingerprinting still compares, with a
warning that staleness is unchecked, so existing baselines keep working.

Why: the previous compare was silently wrong in a way that mattered. Edit an
oracle or the instructions and a task's pass rate can stay identical while
measuring something entirely different — the eval would print "no regression" and
be confidently incorrect, which is exactly the class of claim the Verification
Contract exists to prevent. A passed state must carry what it passed against, or
it decays into an assertion. `factory doctor` already classifies gates as
armed/inert/stale; this extends the same honesty to saved evidence over time.

Provenance: adapted from a public critique of state-machine factories — that each
transition should carry an input/code fingerprint, verifier version, and
invalidation reason, or the system resumes from stale "passed" state after the
code, rubric, or dependency changes (x.com/swordlight_ai reply to mfishbein,
read 2026-07-26); founder direction to adopt it, same date. Verified this session:
with an unchanged setup the eval reported no regression (exit 0); with a lowered
score it reported REGRESSION (exit 1); with the oracle edited but the score
unchanged at 1.00 it reported STALE naming the oracle (exit 1) where the previous
code would have printed "no regression"; with `AGENTS.md` changed it reported
stale for all tasks; a fingerprint-less baseline still compared and warned. Four
break/fix self-test cases cover it; `bash scripts/selftest/run.sh` reported
"63 passed, 0 failed"; `make check-drift` exited 0.

## Decision 32 (2026-07-26): doctor asks Git what it will run; the eval caps a hung runner

What: two gaps closed in already-shipped code.

1. `scripts/lib/hookspath.sh` reports what Git will *actually* execute for
   pre-push — `armed` (this repo's `.githooks`), `hijacked` (`core.hooksPath`
   points elsewhere), or `absent`. `factory doctor` reports a hijacked path as an
   INERT push gate, naming the file Git will really run and the one-line fix.
2. `golden-task-eval.sh` gains a per-run wall-clock cap (`--timeout`, default
   300s, implemented by hand since macOS ships no `timeout(1)`). A run that hits
   the cap is counted and reported as failed rather than allowed to wedge the
   suite. The runner contract and `eval/README.md` now document why: headless
   `ask` permissions do not fail cleanly.

Why: both were silent failures in code that looked correct. A populated
`.githooks/pre-push` is not evidence Git will run it — an inherited global
`core.hooksPath` redirects Git and leaves an installed-looking gate completely
dead, which is exactly the inert-gate class `factory doctor` exists to surface.
And a headless agent does not merely fail: the primary session auto-rejects `ask`
permissions (so a task fails as though the model were incapable) while a subagent
*hangs* on a permission queue nothing services — an unbounded eval would wait
forever rather than score.

Provenance: adapted from the originating factory's memory lessons on
`core.hooksPath` silently disabling repository hooks (observed 2026-07-14) and on
headless permission semantics (2026-07-05); founder direction to port them,
2026-07-26. Verified this session: `hookspath_status` returned armed, hijacked,
and absent across three sandbox repos (hermetic, ignoring global config); a fresh
`factory-init` on this machine reported the push gate INERT and named the
inherited hooks path; a runner sleeping 600s was capped at 3s and scored 0.00
with a cap note, while a normal runner still scored 1.00. Four break/fix cases
cover both; `bash scripts/selftest/run.sh` reported "67 passed, 0 failed";
`make check-drift` exited 0; `copy-manifest-check` confirmed the new lib ships.

## Decision 33 (2026-07-26): no provider is assumed — a provider picker that only seeds, and blank means inherit

What: `factory-init` asks for a `MODEL_PROVIDER` once (`inherit`, `openrouter`,
`anthropic`, `openai`, or anything else) instead of prompting for individual
OpenRouter-shaped model strings. The provider only *seeds* defaults: opencode
tiers follow the chosen provider, while Claude Code and Codex tiers always use
Anthropic and OpenAI ids because those harnesses reach nothing else. `inherit`
writes no model values at all, and `sync-opencode` then *removes* every model pin
from `opencode.json` and the role frontmatter so each harness keeps its own
configuration. A provider we do not seed (ollama, bedrock, azure) leaves the
opencode tiers blank and prints where to set them. `docs/MODELS.md` documents the
shape, example strings per provider, and which credential each one needs.

Why: the mechanism was already provider-agnostic — any string works, and blank
already meant inherit for Claude and Codex — but every default, example, and
prompt was OpenRouter, and nothing in the docs mentioned providers or credentials
at all. An adopter without an OpenRouter key got defaults that silently did not
work and no hint why. Seeding from a declared provider keeps the curated tiers for
people who want them while making "I run my own models" a first-class, one-word
answer. Stripping rather than skipping on inherit matters: an unresolved
`__DEFAULT_MODEL__` placeholder left in `opencode.json` would be read as a model
name, which is worse than no pin at all.

Provenance: founder direction — not everybody has OpenRouter, they could have many
options; the user should also choose the model — 2026-07-26. opencode's
`provider/model` string format and its 75+ providers verified against
opencode.ai/docs/models and /docs/providers, 2026-07-26. Verified this session:
end-to-end `factory-init` runs for `inherit` (all tiers blank, zero model pins and
zero placeholders left in `opencode.json` or the role files), `openrouter`,
`anthropic`, and `openai` (each seeding its own opencode tiers with native
Claude/Codex tiers alongside), and `ollama` (blank opencode tiers plus a pointer);
three break/fix self-test cases cover the inherit strip path;
`bash scripts/selftest/run.sh` reported "70 passed, 0 failed"; `make check-drift`
exited 0.

## Decision 34 (2026-07-26): a hook enforces even when its optional lib is missing

What: every hook sources `scripts/lib/events.sh` defensively — if the file is
absent it defines a no-op `factory_log_event` and carries on. `factory-doctor`
sources `lib/hookspath.sh` the same way and skips only the check that lib powers.
Load-bearing libs (`config.sh`, which supplies the patterns a gate enforces) are
still sourced strictly, because a gate that cannot read its configuration must
not pretend to work.

Why: found by simulating a real upgrade. A repository installed at v0.1.0 runs
its own `factory upgrade`, which predates the add-missing-files fix (Decision 28)
— so the hooks get refreshed to versions that source `lib/events.sh` while the
lib itself is never added. Every gate then aborted on the missing source: it
failed closed rather than open, so enforcement was not silently lost, but the
repository was hard-blocked on every commit and push. Enforcement is the hook's
job; event logging is bookkeeping, and bookkeeping must never be able to break
enforcement — the same principle `events.sh` already applies internally by
swallowing its own errors.

Provenance: founder request to check for upgrade bugs, 2026-07-26. Verified this
session by building adopters from the actual v0.1.0 and v0.1.1 tags and upgrading
them to main: before the fix, a v0.1.0 repo's refreshed `commit-message-lint` and
`direct-main-push-block` both aborted with "lib/events.sh: No such file or
directory"; after it, with `events.sh` still absent, push-block denied `main`
(exit 1) and allowed a branch (exit 0), commit-lint accepted a valid message and
rejected an invalid one, and test-edit-denial denied the implementer on a test
file (exit 2) while allowing a source file and the spec-writer. The v0.1.1 path
was clean throughout: models intact, no placeholders, `hookspath.sh` and
`workflow-lint.sh` added, and its self-test reported "63 passed, 0 failed". Two
break/fix cases now cover a missing `events.sh`; `bash scripts/selftest/run.sh`
reported "72 passed, 0 failed"; `make check-drift` exited 0.

## Decision 35 (2026-07-26): repo-local hooks are registered in factory.yaml, not in a framework file

What: `hook-existence-check.sh` reads a `local_hooks` key from `factory.yaml` — a
space-separated list of hooks the adopter wrote — and checks each one for
existence and the execute bit exactly like the shipped hooks. `factory-init`
generates the key, and ADAPTING's "writing your own hooks" step now points at it.

Why: the previous instruction told adopters to register their hook by editing
`scripts/hooks/hook-existence-check.sh`. That file is a framework file, and
`factory upgrade` refreshes every hook the template ships byte-for-byte — so the
registration was silently deleted on the adopter's next upgrade, taking with it
the CI net that catches a missing or non-executable hook. Documentation asked for
something the upgrade mechanism was guaranteed to undo. Configuration is the only
place a customization survives (Decision 2), so that is where a local hook is
declared.

Provenance: found while planning how the originating factory could consume this
template rather than fork it — it has four repository-local hooks, so it would
have hit this on its first upgrade; founder direction to fix the template bug
first, 2026-07-26. Verified this session: with `local_hooks` naming a missing
hook the check failed and named it; with the hook present and tracked it reported
OK; with the key blank the hook was not checked at all; the template's own run
(no local hooks) still exits 0. Three break/fix cases cover it;
`bash scripts/selftest/run.sh` reported "75 passed, 0 failed"; `make check-drift`
exited 0.

## Decision 36 (2026-07-27, revised 2026-07-28): the landing page measures with analytics on by default; the installed factory still never phones home

What: `index.html` loads Google Analytics 4 through Consent Mode v2 with
`analytics_storage` **granted by default** and every advertising signal —
`ad_storage`, `ad_user_data`, `ad_personalization` — denied permanently. A visitor
turns analytics off from a footer link; the preference lives in `localStorage`,
not a cookie, and never leaves the browser. There is no interstitial gate: the
settings bar is a control that appears when asked for, not a wall on arrival. A
`Content-Security-Policy` meta tag restricts the page to exactly one third-party
host. Decision 4's "zero tracking" claim is annotated as superseded rather than
edited away.

Boundary, and it is the point: this covers the **website**. The installed factory
sends nothing — no telemetry in `install.sh`, the hooks, or any `factory-*`
script — and `install.sh` continues to promise it never phones home. Analytics on
a marketing page and telemetry on someone's machine are different things, and the
footer says so where a visitor can read it.

Why analytics at all, and why say so: the honest options were to keep the page
clean or to measure it and disclose it. Quietly adding a tracker while a
committed decision claimed "zero tracking" was not an option — on a project whose
whole argument is that it claims only what it has observed, that is the one
contradiction a skeptic would rightly seize on.

Revised on evidence, which is the part worth recording. This shipped first with
`analytics_storage` **denied** — cookieless pings, no storage, no ePrivacy
Article 5(3) trigger. It was the better privacy default and it did not work.
Verified on the deployed site: the tag loaded (200) and a `page_view` hit reached
`/g/collect` (204) carrying `gcs=G100`, so collection was genuinely happening —
yet nothing appeared in reports. GA4 only surfaces cookieless pings through
behavioural modelling, and modelling requires roughly 1,000 denied events per day
for seven days **and** roughly 1,000 granted daily users across seven of the
previous 28 days. A site this size meets neither, and the second is unsatisfiable
by construction when nobody grants — so the model can never train and the pings
are collected and never reported. Cookieless GA4 below that scale is the worst of
both: a third-party script that returns nothing. The choice was therefore between
no analytics and analytics that work, and the flip to granted was taken
deliberately.

Trade-off accepted, stated rather than glossed: ePrivacy Article 5(3) expects
prior consent before storage in the EU and UK, and on-by-default does not give
that. The narrow national analytics exemptions (France, Italy, Spain, the UK
statistical exception) require first-party aggregate-only data with no sharing,
which GA4 does not satisfy. Keeping every advertising signal denied and the
opt-out one click from every page view narrows the exposure; it does not remove
it. Revisit if the audience or the regulatory posture changes, or if traffic ever
reaches the modelling thresholds that would make cookieless viable.

No `integrity` hash is set on the gtag.js tag: it is served non-versioned,
updated continuously, and is not CORS-enabled for integrity checking, so a pinned
hash would break analytics rather than secure it. The CSP is the compensating
control, and it omits `frame-ancestors` deliberately — that directive is ignored
in a `<meta>` CSP, and static Pages hosting cannot set response headers. The
Measurement ID is not a secret — it ships in page source by design — so it is
committed, not injected; the Stream ID is not used by the page at all.

Provenance: founder direction — remove the no-tracking claim, be honest, and add
Google Analytics beyond what a cookieless third-party provider gives — 2026-07-27;
revised 2026-07-28 after the deployed cookieless configuration was observed
collecting hits that never reached reports, and the modelling thresholds were
verified against Google's own documentation.

## Decision 37 (2026-07-28): an opt-in adversarial review lane, advisory and never a gate

What: `./factory review-lane enable` installs a `pull_request_target` workflow
that fetches a PR's diff, has a model review it, and posts one advisory comment.
It is off unless asked for, at init and forever after. `factory-init` states both
costs before the question — tokens on every PR at the frontier tier, and a
repository secret only the adopter can add — and `factory upgrade` announces the
capability to repositories that do not have it, without ever enabling it.
`disable` deletes the workflow rather than leaving it inert. The reviewer calls
the provider's HTTP API directly (`scripts/adversarial-review.sh`), so CI needs
only curl and jq — no agent runtime — and the secret name follows `MODEL_PROVIDER`.

Why advisory and never a required check: a model's opinion is not a computational
control. The whole argument of this template is that gates block because they are
deterministic; making a stochastic reviewer a merge gate would borrow the
authority of the gates without their property. It costs a model instead of a
human's attention on the first pass, and that is all it claims.

The privilege boundary is the load-bearing part. Posting a review comment needs
write permission, which `pull_request` does not grant on a fork, so the workflow
runs as `pull_request_target` — a token worth containing. Three constraints do
that: same-repo PRs only, so a fork PR never drives a privileged job; checkout of
the base commit with `persist-credentials: false`, so a pull request cannot edit
the thing that reviews it; and the PR head treated strictly as data — the diff is
fetched through the API and passed to a model, never executed, sourced, or built.

The prompt asks the model to refute rather than assess, requires `file:line`
citations, forbids praise and restatement, and states that "No findings." is a
valid answer — because a reviewer that summarises is a reviewer that approves,
and inventing a finding to look thorough is the failure mode being designed
against.

Provenance: adapted from the originating factory's advisory review lane and its
trusted-base boundary lessons; founder direction to finish the lane with the
prompts, and earlier direction that it be opt-in with a stated cost, a chosen
model, and announcement on upgrade — 2026-07-28. Verified this session:
`factory-init` left the lane off and the workflow absent by default; `enable`
installed the workflow with the provider's secret substituted and no placeholder
left; `disable` removed the file; `factory upgrade` announced the capability to a
repository without it and enabled nothing. Five break/fix cases cover the
lifecycle and the fork boundary; `bash scripts/selftest/run.sh` reported
"81 passed, 0 failed"; `make check-drift` exited 0; `copy-manifest-check` and
`hook-existence-check` both passed.

An opt-in capability is offered exactly once, and the answer is recorded in
`factory.config`. The key's *presence* is the record — "off" is a decision that
was made, not an absence — so a repository that has answered is never asked
again in either direction, and one that has never been offered is still told.
Where there is no terminal (an upgrade piped through `curl … | sh`), or the read
fails, nothing is recorded: it prints how to enable and leaves the question open
for an interactive run, rather than banking an answer the adopter never gave.

Also fixed here: `run_with_timeout` in `golden-task-eval.sh` killed only the
runner process, leaving its children orphaned and holding the inherited pipe —
which stalled the caller for two minutes when a runner spawned a background
child. It now runs the child in its own process group and kills the tree.

## Decision 38 (2026-07-29): the review lane reaches existing repositories, and upgrade cannot recurse into itself

What: three defects that together made the review lane invisible to anyone who
already had the factory.

1. `packs/review-lane/review-pr.yml` was copied by `factory-init` but was not in
   `factory-upgrade`'s framework list, so an upgraded repository never received
   it. The capability offer is guarded on that file existing, so the offer
   silently never fired — and `factory review-lane enable` would have failed too.
   It is now shipped, and `copy_framework` creates a framework file's parent
   directory rather than skipping the file when the directory is absent.
2. `factory-init` recorded `REVIEW_LANE="on"` without installing the workflow — a
   flag governing nothing. Init now routes through `factory review-lane enable`,
   the same path the upgrade offer uses, so there is one install path instead of
   two that drift.
3. Nothing asked which model reviews. `enable` now prompts when there is a
   terminal and no model is already chosen, shows the provider's frontier
   default, and records `REVIEW_MODEL`. Both init and the upgrade offer inherit
   it by routing through `enable`.

Also fixed, and more serious than any of the above: `factory upgrade` could
**fork-bomb**. Upgrade runs `factory doctor`, doctor proves itself with the
self-test, and the self-test exercises upgrade — an unbounded cycle. It was
latent until fix (1) made `copy_framework` create parent directories, which let
the nested sandbox receive `factory-doctor.sh` and the self-test and so complete
the loop. Observed: 53 processes and climbing from a single `factory upgrade`,
which had to be killed. A re-entrancy guard (`FACTORY_UPGRADE_ACTIVE`) now makes
a nested upgrade skip the doctor proof, and the same run finishes in 18 seconds
with no processes left behind. The capability offer also moved ahead of the
doctor proof, so an adopter is asked while the upgrade is fresh rather than after
a full break/fix run.

Why it matters beyond this feature: a guard is only as good as its delivery. Two
of these three defects are the same shape as Decision 28 — a new file that init
ships and upgrade does not — which is now covered by a self-test case asserting
the framework list contains the workflow template, and another asserting the
re-entrancy guard exists.

Provenance: founder report — upgraded a repository to the latest main and was
never prompted about the adversarial review or which model to use — 2026-07-29.
Verified this session: a repository built from the v0.1.1 tag and upgraded to
main received the workflow template, was offered the capability, and when
answered interactively through a pty recorded `REVIEW_LANE="on"`,
`REVIEW_MODEL="openrouter/anthropic/claude-opus-4.8"` and
`REVIEW_API_KEY_SECRET="OPENROUTER_API_KEY"`, installed the workflow with the
secret substituted and no placeholder left, and did not ask again on the next
upgrade; the same upgrade completed in 18s leaving no stray processes. `bash
scripts/selftest/run.sh` reported "86 passed, 0 failed"; `make check-drift` and
`copy-manifest-check` exited 0.

## Decision 39 (2026-08-02): work the adopter must do is reported last, highlighted, and until it is done

What: the review lane's required repository secret is surfaced three ways instead
of one line in the middle of a run.

1. `scripts/lib/color.sh` adds emphasis that degrades correctly — colour only
   when stdout is a terminal and `NO_COLOR` is unset, so a piped log or CI
   transcript gets plain text rather than escape codes.
2. `factory init` and `factory upgrade` end with a highlighted **Action required**
   block, printed after the doctor proof so it cannot scroll away. It is
   recomputed from live state each run (`factory review-lane pending`), so it
   appears only while the work is outstanding and disappears once done.
3. `factory doctor` reports the lane as **armed** only when the secret is
   confirmed present, as a **warning** when the lane is on but the secret is
   missing or unverifiable, and **inert** when the lane is off. Where `gh` is
   available and authenticated the secret is checked for real; otherwise the
   state is reported as unverified rather than guessed.

Why: a one-time message is not a control. The instruction was already printed at
enable time, but a doctor run and an upgrade summary followed it, so the only
thing the adopter had to act on scrolled past. An enabled lane with no secret is
precisely the inert-gate class this project exists to surface — so it belongs in
the same armed/inert vocabulary as every other gate, reported on every run until
it is true.

Also fixed, and it is the same lesson twice more. `color.sh` was sourced by init
and upgrade but not added to the upgrade framework list, so under `set -u` an
upgraded repository aborted on an unbound colour variable — the third instance of
"a new file init ships and upgrade does not" (Decisions 28, 38). It is now
shipped, its variables are referenced with defaults, and `action_box` has a plain
fallback, so a missing optional lib can never be why a command fails
(Decision 34's rule). And the recursion guard from Decision 38 proved
insufficient: it cut `upgrade → doctor → selftest → upgrade`, but not the same
cycle entered from `doctor`, because the guard only helps when the *outer*
process is an upgrade. The self-test now marks the upgrades it spawns as nested,
which cuts the cycle at its source; `factory doctor` completes in 17s leaving no
processes behind.

Provenance: founder report — after upgrading, the secret instruction was present
but not prominent enough and arrived too early to act on — 2026-08-02. Verified
this session: an upgrade of a v0.1.1 repository ended with the highlighted block
as its final output with no unbound-variable error; `factory doctor` reported the
lane as a warning naming the missing secret when on, and inert when off, and
terminated in 17s with no stray processes; `pending` named the secret when the
lane was on and printed nothing when off. Four break/fix cases cover the nested
marker, the shipped colour lib, and both pending states; `bash
scripts/selftest/run.sh` reported "90 passed, 0 failed"; `make check-drift` and
`copy-manifest-check` exited 0.

## Decision 40 (2026-08-08): local metrics, no phone-home, no exporters, no server

What: `factory metrics` reports what the factory is doing to the repository —
enforcement (gates installed, armed vs inert, blocks by gate, repeat-block
friction), loop health from git (commits, merges, reverts, files reworked),
verification discipline (claims carrying evidence), and agent quality (eval pass
rate against baseline, and stale baselines). `--json` emits a versioned document
(`factory.metrics/v1`); `--html` writes a self-contained `.factory/metrics.html`
generated from `templates/metrics.html`. `.factory/events.log` is capped
(`FACTORY_EVENT_MAX_LINES`, default 5000) and trimmed to its most recent half.

Boundary, restated because the word invites confusion: this is **not telemetry**.
Nothing is transmitted. The numbers are computed locally, from the adopter's own
repository, for the adopter. `install.sh`, the hooks, and every `factory-*`
script still send nothing, and the landing page's promise that the installed
factory never phones home remains exactly true. A feature named "telemetry" would
have contradicted a published claim; the feature itself does not.

Two rules govern what appears. Every metric names the decision it informs — a
number nobody acts on is noise. And the uncomfortable numbers are first-class:
inert gates, repeat blocks, reverts and stale baselines are shown as prominently
as the wins, for the same reason `factory report` refuses a "tokens saved"
headline. A report that only shows wins is marketing.

Most metrics derive from git history rather than collected events, so the report
is meaningful the day the factory is installed rather than after months of
instrumentation. Token spend is explicitly not measured — the harness owns it —
and code quality is not claimed, because it is not honestly measurable without
judgment.

No exporters ship. Prometheus, OTel and Datadog integrations would be
dependencies most adopters carry for nothing, so the contract is the versioned
JSON document and the documentation shows the few lines needed to pipe it
anywhere.

No server, and no compiled binary. A Go service was considered and rejected: it
would reverse Decision 14 (plain shell you can read, zero install dependency,
language-agnostic core), require per-platform binaries with signing and
checksums, put a listening process on a developer machine, and — the deciding
argument — make upgrades harder rather than easier, since the upgrade model is
byte-identical file copies (Decision 2) and a binary cannot be one. The
"easier to update" goal is met instead by generating the page from an ordinary
HTML template with the data injected at a marker: the UI is edited like any web
page and ships as a framework file.

Provenance: founder direction — build factory metrics covering the factory's
impact, and consider a Go server with a UI — 2026-08-08. Verified this session:
`factory metrics` reported this repository's own state (12 gates, 2 armed and 2
inert, one commit-message-lint block, 47 commits, 58 of 117 files reworked,
2 of 2 claims cited); `--json` emitted the versioned schema; `--html` produced a
page whose data was injected with no placeholder left and no external requests,
confirmed by rendering it in a browser; all three formats also succeeded in a
bare repository with no hooks and no events. Five break/fix cases cover the
schema, the not-measured disclosure, HTML injection, self-containment, and log
trimming; `bash scripts/selftest/run.sh` reported "95 passed, 0 failed";
`make check-drift` and `copy-manifest-check` exited 0.

Also fixed while building: nine command substitutions in the metrics script died
under `set -o pipefail` when a `find` or `grep -c` legitimately matched nothing —
a bare repository could not produce a report at all. Every such pipeline is now
guarded and every counter normalised, so an empty repository reports zeros rather
than failing.

### Amendment (2026-08-08): a gate that can block must be able to say so

Found in the field, on the first adopter repo to run the report. It said 14 gates
installed and 0 blocks caught. Both numbers were accurate and the pair was
misleading: only 6 of those gates called `factory_log_event`, so 8 could stop a
push and leave nothing behind — including `vitest-only-check`, the dialect gate
most likely to fire in that repository. The report was not calm. It was deaf, and
it read as calm, which is precisely the flattery this decision's second rule was
written to prevent.

Every shipped gate with a non-zero exit path is now instrumented:
`copy-manifest-check`, `diff-aware-check`, `hook-existence-check`,
`shared-script-enforcement`, `wiki-lint`, and the three pack dialect gates
(`vitest-only-check`, `ginkgo-only-check`, `junit5-only-check`). The pack gates
resolve their script directory before their `cd`, which moves them out of their
own tree, and source the lib defensively so bookkeeping can never be the reason
enforcement fails.

`scripts/hooks/gate-instrumentation-check.sh` makes it an invariant rather than a
one-time sweep: CI fails when a gate with a blocking exit does not call
`factory_log_event`, or calls it without sourcing `scripts/lib/events.sh` — the
subtler mute, where a grep for the call succeeds but no event is ever written.

`loop-close-check` is deliberately not instrumented. Its non-zero exit writes a
reminder and stops no work, and counting nudges as blocks would inflate the
enforcement numbers in the other direction. It opts out with a
`# factory: no-block-event` marker in the file, beside the reason. Both the check
and the report read that marker, so the exemption travels with the gate rather
than sitting in a central list that drifts out of date.

The report now discloses the gap instead of assuming it away, since an adopter's
own gates may be mute: `gates_reporting` and `gates_mute` are measured per run,
and when any gate can block without recording it, the terminal, JSON and HTML
outputs all say so beside the block count rather than in a footnote.

Provenance: observed 2026-08-08 on the `tutr` adopter repository, which reported
14 gates and 0 blocks with 8 gates unable to record one. Verified this session:
each instrumented gate was driven into its blocking path in a sandbox with the
pack gates installed where adopters have them (`scripts/hooks/`), and the event
log was read back — `vitest-only-check`, `ginkgo-only-check`,
`junit5-only-check`, `wiki-lint`, `hook-existence-check`,
`shared-script-enforcement` and `copy-manifest-check` each blocked (rc=1) and
each wrote one event, 7 distinct gates in the log. `diff-aware-check` is
instrumented but was not driven, since it is a rollup that dispatches other
checks. The new gate was proven to fail before being trusted: a mute blocking
gate, a mute pack gate, and a gate calling the logger without sourcing it are all
rejected; an advisory `exit 0` script and a marker-exempt gate pass.
`bash scripts/selftest/run.sh` reported "110 passed, 0 failed" (was 103);
`make check-drift`, `copy-manifest-check` and `hook-existence-check` exited 0.

### Amendment (2026-08-08): pack dialect gates were never upgradeable

Found immediately after tagging v0.1.3, while verifying that an adopter on
v0.1.2 could actually reach the new instrumentation. They could not.

`copy_framework` derived its source as `$TEMPLATE/<destination path>`, which is
correct for everything the template stores where the adopter stores it. Pack
dialect gates are the one exception: upstream they live in
`packs/<lang>/hooks/`, and they install into `scripts/hooks/`. So the upgrade
asked for `$TEMPLATE/scripts/hooks/vitest-only-check.sh`, the guard
`[ -f "$src" ] || return 0` found nothing, and the function returned success.
No error, no skip message, nothing in the file list — an adopter kept whichever
dialect gate they first installed with, forever, and had no way to know.

This predates v0.1.3; the instrumentation work only made it visible, because
`vitest-only-check` was the gate that most obviously failed to change. The fix
gives `copy_framework` an optional explicit source and passes the real pack path
for those gates. Two break/fix cases cover it: a stale gate must lose its stale
marker after an upgrade, and the refreshed gate must contain the instrumentation
— content arriving, not merely a file being touched.

A second, milder wrinkle surfaced in the same test and is not a defect: upgrading
across a release that adds framework files takes two runs, because the upgrade
script executing the copy is the adopter's old one, carrying the old file list.
It replaces itself on the first run, so the second delivers the rest. That is
inherent to a self-upgrading shell script, and the atomic-rename comment in
`copy_framework` already anticipates it.

Provenance: observed 2026-08-08 against the published v0.1.3 tag. A repository
seeded from the v0.1.2 tree and upgraded with `--ref v0.1.3` still carried the
stale pack gate after two upgrade runs, while `scripts/factory-metrics.sh` and
`templates/metrics.html` arrived on the second. Verified after the fix by
re-running both paths against a stale gate: the released script left the stale
marker in place with zero `factory_log_event` occurrences; the fixed script
removed the marker and delivered a gate carrying the call.
`bash scripts/selftest/run.sh` reported "112 passed, 0 failed".

## Decision 41 (2026-08-08): one configuration file, not two

What: `factory.yaml` becomes the single configuration file. The keys that lived
in `factory.config` — cost profile, model provider, the nine per-harness model
tiers, and the three review-lane settings — move into it as ordinary flat keys.
`scripts/lib/config.sh` gains `factory_config_export`, which reads them into the
shell variable names the scripts already use, so consumers stop sourcing a second
file without changing how they refer to a value.

Why two files existed: `factory.yaml` is *parsed* by `factory_config_get`, and is
read by hooks that must not execute anything they read. `factory.config` was
*sourced*, which was convenient for scripts that wanted shell variables and
wanted them cheaply. That convenience is what accreted: each new setting went
wherever it was easiest to reach from, and the split stopped tracking any
principle.

The cost was not tidiness. The same fact came to live in both files under
different names — `citation_prefix` and `CITATION_PREFIX`, `protected_paths` and
`PROTECTED_PATH`, `docs_root` and `DOCS_ROOT` — and nothing kept them equal. Two
spellings of one fact is a drift bug waiting for someone to edit the one the
hooks do not read, and then wonder why the gate did not change.

That was not hypothetical, and the migration found it. `citation_prefix` in the
YAML held the answer the adopter gave at init; `CITATION_PREFIX` in the shell
file held a different value derived from the project slug. One setting, two
spellings, two values — and the second was read by nothing, so the discrepancy
had no symptom to notice. It is deleted rather than carried across; the parsed
key is the one the citation gate has always enforced.

The second cost is sharper: a sourced file is executed. `factory.config` is
ordinary project configuration that an adopter edits, a merge can conflict in,
and a pull request can touch — and every script that sourced it ran whatever it
contained. Nothing has gone wrong, and nothing needs to for this to be worth
closing: configuration should be read, not run. After this change one file is
parsed, never executed.

Compatibility, because adopters have repositories in the field: `factory.yaml`
wins, and `factory.config` is still read for any key the YAML does not define.
An existing repository keeps working with no action at all. `factory upgrade`
offers a one-time migration through the ask-once mechanism, so it is proposed
exactly once and never nags; the migration writes the missing keys into
`factory.yaml`, renames the old file to `factory.config.migrated`, and leaves it
in the working tree for review rather than deleting it. `factory doctor` reports
a repository still carrying the legacy file, since a fallback nobody notices is
how a deprecation lives forever.

Not done here: `factory.config` also recorded values used only during `init`
(project name, GitHub owner, tool versions). Those are written once and read by
nothing afterwards, so they move as plain keys without ceremony. Anything genuinely
needing more structure than `key: value` belongs in a hook, which is the rule
Decision 2 already set for this format.

Provenance: founder direction, "why is there a factory.config and factory.yaml
files? shouldnt we just have a single yaml file for configuration?" — 2026-07-26,
deferred until after the v0.1.2 release and taken up 2026-08-08.

### Amendment (2026-08-08): an upgrade asks the arriving version's questions

Raised by the founder while reviewing the migration prompt: adopters skip
versions, so someone may go from v0.1.4 straight to v0.1.6. That is the case
that decides whether an opt-in feature is ever discovered, because nobody reads
the release notes of a version they jumped over. It also decided the prompt
itself — a documented command alone would reach only the people already looking
for it.

But it exposed a hole in the prompt. The script performing an upgrade is the one
the repository already has, and everything after the file copy — which
capabilities to offer, which migrations to propose — is logic that ships *with* a
release. So an adopter was asked the questions of the version they were leaving
and never heard about the one they were arriving at. Running the upgrade twice
cured it, which is a fine explanation and a poor default: the second run is
precisely the one nobody does.

The upgrade now hands off. If the copy replaced `factory-upgrade.sh`, it execs
the new one, which asks. A single hand-off is enforced by `FACTORY_UPGRADE_REEXEC`,
deliberately a different flag from `FACTORY_UPGRADE_ACTIVE`: the latter means "an
upgrade is running", true of both halves, while the former means "the hand-off
already happened" and gates the only path that could recurse. This repository has
produced a fork bomb before (doctor → self-test → upgrade → doctor), so that
bound is load-bearing rather than defensive. Nestedness is carried across
explicitly, because a child re-deriving it from `FACTORY_UPGRADE_ACTIVE` — which
the parent always exports — would judge every hand-off nested and silently skip
the proof that the gates still fire.

One limit stands and is worth stating plainly: this cannot help the upgrade *into*
the first release that contains it, since the old script is the one running. For
that jump the discovery channel is `factory doctor`, which the upgrade runs at the
end and which by then is the new version — it reports the legacy config file and
names `./factory migrate-config`. Verified: after a single upgrade driven by the
old script, doctor emits "factory.config is still present — two config files, one
job (Decision 41)" with the command beneath it.

Provenance: founder direction, "people may go directly from 0.1.4 to 0.1.6 so I
dont think there is any extra safetly in not providing the prompt" — 2026-08-08.
Verified this session: a repository whose upgrade script differed from the
template handed off exactly once and the stale copy was replaced; a second
invocation of the now-current script did not hand off again, and no upgrade
processes were left behind. With a non-nested caller the child did not claim
nesting and did run the doctor proof; with a nested caller it reported nested
exactly once. `bash scripts/selftest/run.sh` reported "124 passed, 0 failed".

### Amendment (2026-08-08): nestedness has one source, and the handshake carries none of it

The hand-off shipped with a fork bomb, and it ran on an adopter's machine before
the first release could carry it. Reported as an upgrade that hung; it was a
`doctor -> self-test -> upgrade -> doctor` cycle forking without bound.

The mechanism was the hand-off's own handshake. The parent passed its nestedness
across as an exported variable so the child would not mistake the hand-off for
nesting. Exported variables are inherited by every descendant, not just the one
being exec'd — and the doctor proof spawns a self-test that runs upgrade fixtures
of its own with an explicit `FACTORY_UPGRADE_ACTIVE=1`. Those fixtures read the
stale handshake, concluded they were top-level, ran the doctor, and recursed. The
explicit guard was overridden by an inherited description of a different process.

The repair is to stop describing nestedness at all. It has exactly one source —
`FACTORY_UPGRADE_ACTIVE` — and before exec'ing, the hand-off restores that
variable to whatever the caller had. The child then derives its own nestedness
the same way every other invocation does. `FACTORY_UPGRADE_REEXEC` survives only
to bound the hand-off to one, is read into a plain shell variable, and is unset
immediately so nothing downstream can inherit it. A fact with one representation
cannot go stale against itself.

Two lessons worth keeping, both general. A guard that can be overridden by an
inherited environment variable is not a guard. And the second half of a fix
belongs to the environment it leaves behind, not only to the process it starts:
the earlier version was correct for the child and wrong for the grandchild.

Also fixed, found by the same run: the pack-gate fixture assumed the upgrade
source contains a `packs/` tree. This suite ships to adopters and runs inside
`factory doctor`, and an adopter has the dialect gate installed in
`scripts/hooks/` but no `packs/` directory at all — so the fixture failed in
every adopter repository and turned a healthy doctor red for a condition that was
never theirs. It is now skipped where there is no pack tree to upgrade from.

Provenance: observed 2026-08-08 on the `tutr` adopter repository, upgrading from
main; multiple concurrent `factory-doctor.sh` and `selftest/run.sh` processes
were confirmed with `pgrep` before being killed. Verified after the repair: the
fork-bomb precondition (an inherited handshake alongside an explicit nested
marker) now reports nested and starts no doctor; a nested caller with a stale
script hands off once and starts no doctor; a non-nested caller hands off once,
starts the doctor exactly once, and its self-test reported "117 passed, 0 failed"
with a healthy verdict and zero processes left behind.

### Amendment (2026-08-08): silence is not a status

The doctor's break/fix proof printed nothing between "Proof (break/fix
self-test)" and its verdict. On a repository with language packs armed that is
minutes of nothing, and an adopter reasonably read a working upgrade as hung —
having just been given a real reason to suspect one. The run completed; the
output gave no way to know that while it was happening.

A terminal now gets a live count of proven cases, read from the file the
self-test is already writing, so the progress source is the artifact rather than
a second mechanism to keep in sync. A log gets one honest line instead of a
redrawing counter, because escape sequences in a CI transcript are noise
pretending to be feedback — the same rule the colour lib already follows.

Durations are reported for the stages that take one: the template fetch, the
file copy, the proof, and the total. `scripts/lib/timing.sh` formats them the
same way everywhere, in seconds resolution — these are minute-scale operations
and a millisecond stopwatch would imply a measurement it is not. The total is
carried across the hand-off and handed over by `install.sh`, so it is wall clock
from the adopter's command rather than from whichever half of the run happens to
print it.

Also fixed, and visible in the reported run: the file count restarted at the
hand-off, so the summary said "0 file(s) updated" immediately after listing two
dozen updates. The running total now crosses the boundary while the per-stage
line reports only what that pass did.

Provenance: founder direction, "we need to show some indication when it gets to
proof state to show that things are working... put the time taken for the install
and upgrade scripts as well towards the end as a metric and for each stage" —
2026-08-08. Verified this session through a pty and through a pipe: the terminal
run showed 29 counter updates climbing to 115 cases and reported "37 file(s)
updated in 31s / of which the break/fix proof took 30s"; the piped run contained
zero carriage-return characters, one heads-up line, and the same timings.
`bash scripts/selftest/run.sh` reported "133 passed, 0 failed".

### Amendment (2026-08-08): the eval scaffold reaches existing adopters, and its advice works

Two problems, reported together by an adopter whose `factory metrics` kept saying
"no eval baselines yet — run golden-task-eval --save-baseline", and whose eval
answered "no tasks in eval/golden-tasks/" every time they did.

The advice was a dead end because the repository had no eval scaffold at all —
`eval/golden-tasks/` and `eval/runners/` did not exist. `factory init` creates
them, but `eval/` was never in the upgrade's framework list, so a repository
installed before the eval feature could not receive it. Exactly the class of bug
that hid the pack dialect gates: ships at init, unreachable by upgrade. The
scaffold is framework by every test that matters — identical for every adopter,
carrying no per-repo values — so it is in the list now, with the execute bits
restored alongside the hooks. A runner or an oracle that arrives without its
execute bit is a task that cannot be scored, which reads as a failing agent
rather than a broken install.

The message was wrong independently. Three states need three different next
steps: no scaffold, a scaffold with no tasks, and tasks with no baseline. Naming
the last one in all three cases sent an adopter to a command that could only
write an empty file, and then repeated itself after they ran it. The report now
says which state the repository is in and what actually advances it.

`golden-task-eval` also stopped writing a results file when it scored nothing.
An empty result is still a result: it makes an unconfigured repository look
instrumented, and invites a later comparison against a baseline of nothing.

Provenance: adopter report, 2026-08-08 — "I keep getting ... No eval baselines
yet ... but there is no change in the metrics report anyway". Confirmed in that
repository: `eval/results/` present with a zero-task `mock-current.json`, and no
`eval/golden-tasks/` or `eval/runners/` directory. Verified after the fix on a
repository seeded to the same shape: the upgrade added five eval files with the
oracle executable, and the three states each produced their own next step —
"factory upgrade", "no eval tasks yet", and "1 task(s), no baseline yet" — with
the baseline actually written once that last advice was followed.
`bash scripts/selftest/run.sh` reported "137 passed, 0 failed".

### Amendment (2026-08-08): a mock score is not an agent score

An adopter saved their first baseline and asked why it said "mock". The right
question. The mock runner calls no model — it writes a fixed answer so the
scorer is provable in CI without credentials — and it scores 1.00 by
construction. The report showed that as:

    Agents  getting better, or worse?
        reference-answer               baseline 1.0  current 1.0

A perfect score, under that heading, from a runner that cannot fail, with the
word "mock" nowhere on the line. That is precisely the vanity number Decision 40
was written to refuse, and this report shipped it. The failure is worth naming
plainly: the rule was applied to the metrics I was suspicious of and not to the
one that flattered.

Mock results are now labelled where they appear, and a repository whose only
results are mock is told that the scorer works and no agent has been measured,
with the step that would change it. `measured_tasks` counts non-mock results, so
the JSON carries the distinction too. `golden-task-eval` says the same thing at
the moment it saves a mock baseline, rather than leaving the reader to discover
it from a filename.

The fix also exposed why three lines of it went missing on the first attempt: the
report program is embedded in a double-quoted shell string, and a double quote
anywhere inside — including in a comment — closes that string and silently
truncates everything after. A comment quoting the section heading did exactly
that. There is now a check that the embedded program contains no double quotes,
because the failure mode is invisible: the script runs, the exit status is zero,
and only the missing output tells you.

Provenance: adopter question, 2026-08-08 — "why is it showing mock baseline?".
Verified this session against that repository's own results: the Agents section
now reads "baseline 1.0 current 1.0 (mock — not your agents)" followed by "the
scorer works — no agent measured yet", and the JSON reports measured_tasks 0 with
is_mock true. A seeded non-mock harness reports measured_tasks 1 and carries no
mock label. `bash scripts/selftest/run.sh` reported "142 passed, 0 failed".

### Amendment (2026-08-08): the factory ships runners for the harnesses it configures

An adopter, told to point `--runner` at a real harness, asked the obvious
question: "we are a harness are we not? couldn't we use what the factory
provides?" They were right. The factory treats `opencode.json` as canonical,
generates the Claude Code and Codex agent files from it, and routes each
harness's model tiers — and then asked the adopter to work out headless
invocation for the same three harnesses themselves. The template shipped an
`example-harness.sh` that exits 1.

`claude.sh`, `codex.sh` and `opencode.sh` now ship, selected by name:
`--harness claude` uses `eval/runners/claude.sh`. `--runner` still overrides, for
a harness the factory does not configure, and `example-harness.sh` remains the
skeleton for that case — now pointing at the three real ones first.

Each runner encodes the permission decision that would otherwise be discovered
the hard way. A headless run has nobody to approve anything, and an "ask"
permission does not fail cleanly: the primary session auto-rejects it, so work is
blocked and the task fails as though the model were incapable. Claude Code runs
under `acceptEdits`, which grants file edits without granting shell; Codex under
`workspace-write`, the narrowest sandbox in which the task is solvable. Neither
bypasses approvals *and* the sandbox — an eval is not a reason to hand over the
machine. opencode runs as the `implementer` role, so what is scored is the agent
the factory actually routes work to.

`mock` stays the default: it calls no model, so the scorer remains provable in CI
without credentials, and a real run costs the adopter money they have not agreed
to spend.

The same question exposed a worse bug. The eval parsed only `--harness=name`, so
`--harness claude` was silently dropped: the run used the mock, printed
"harness=mock", and an adopter reading 1.00 would believe they had measured their
agent. Both spellings are accepted now and an unrecognised argument is an error.
A flag quietly ignored is worse than one rejected — wrong answers are
recoverable, wrong answers that look right are not.

Provenance: adopter question, 2026-08-08. Verified this session by running all
three against the reference task on this machine, with the CLIs installed
(claude 2.1.220, codex-cli 0.145.0, opencode 1.18.11): each scored
"reference-answer: 1/1 passed (score 1.00)" through `golden-task-eval`, and the
Claude run's log confirmed the permission model — Bash denied, Write allowed.
`factory metrics` reported `measured_tasks 1` with `is_mock false` for a real
harness baseline, against 0 and true for the mock.
`bash scripts/selftest/run.sh` reported "149 passed, 0 failed".

### Amendment (2026-08-09): `--html` opens the page

Asking for a page is asking to look at it. `factory metrics --html` wrote the
file and printed its path, leaving the adopter to open it themselves — a step
with no purpose except that nobody had removed it.

It opens now, and the conditions are the interesting part. Launching a browser
is a visible side effect, so it happens only where a human is watching: with a
terminal on stdout, never from CI, a pipe, or a redirect. `--no-open` skips it
for the case where the file is the deliverable. `$BROWSER` is honoured first, as
Linux convention expects, then each platform's opener; none of it is fatal, since
a report that cannot open a window has still produced the report, and the path is
printed either way. The opener is backgrounded, because some hold the terminal
for as long as the browser lives and this should not be a command you remember to
background yourself.

The self-test covers the two cases that could do harm — a browser launched from
CI, or from a run whose output someone is redirecting into a file — rather than
the one that cannot be exercised without a terminal.

Provenance: founder direction, 2026-08-09 — "for factory metrics --html, we
should also open the html file instead of having the user having to open it
manually". Verified this session: a piped run and a `--no-open` run both write
the page and print the open-it-yourself line, while a run under a pty reports
"opening it" and invoked the platform opener.
`bash scripts/selftest/run.sh` reported "157 passed, 0 failed".

### Amendment (2026-08-09): no shipped CI job may require a credential nobody was asked for

An adopter declined the adversarial review lane during an upgrade, and their CI
still failed for want of `OPENROUTER_API_KEY`. Reasonable to read as a bug in the
opt-out; it was not. The language packs' CI workflow ran

    ./scripts/golden-task-eval.sh --harness=opencode

unconditionally, and a real harness needs a provider key. Two features, one
secret name, no relationship — and the shared name is precisely why declining one
looked like it should have silenced the other.

The defect is the unconditional part. `factory init` never asks for this key
unless the review lane is enabled, so every adopter of a language pack inherited
a CI job that could not pass on day one. A gate that fails for a reason the
adopter was never given a chance to fix teaches people to ignore red CI, which
costs more than the check was ever worth.

The job now scores the agents when a key is configured and the scorer when one is
not, saying which it did. Green without credentials, real with them, and never
silent about the difference — the same shape as the eval's own default, where
`mock` is chosen precisely because it calls no model.

The self-test asserts the invariant rather than the symptom: wherever a pack's CI
names a real harness, the key guard must appear too, and the unguarded form must
still be present as the fallback. An earlier attempt grepped for "an unguarded
call" and could not tell it from the guarded one two lines below — a check that
could never pass, which is its own kind of broken.

Provenance: adopter report, 2026-08-09 — "eventhough I said no to adversarial
review when I factory upgraded, the golden eval still warns of the open router
api key not being present". Verified by running the job's exact shell without the
variable set: it printed "No OPENROUTER_API_KEY configured — scoring with the
mock runner", scored the task, and exited 0.
`bash scripts/selftest/run.sh` reported "165 passed, 0 failed".

## Decision 42 (2026-09-06): preserve the final stacked PR when reconciling squash-merged ancestors

What: merge main into PR #65 without rewriting the PR commits. Retain the
final PR implementation in all eight conflicting files. This changes ancestry,
not the enforcement behavior approved by the preceding decisions.

Why: main at 3beb558 and the PR ancestor 427676a have the identical Git tree
`d4bd793b64549ae4cdbc7b6a3405686974319e9f`. PRs #63 and #64 were squash-merged,
so their commit identities differ even though their combined contents match.
The conflicts pit those earlier implementations against the later corrections
on PR #65; taking main would discard those corrections. Preserve the caller
configuration precedence, literal legacy values, diagnostic-aware commit
enumeration, comment parsing, configured test-edit boundary, private event
trimming, runner diagnostics, and corrected fixtures already present on the PR.

Provenance: observed 2026-09-06 via `git rev-parse 427676a^{tree}
origin/main^{tree}` (both returned the tree above), and
`git diff 427676a origin/main` (empty output), after fetching main.
PR requirements and review responses: https://github.com/anoop2811/software-factory-template/pull/65
(read 2026-09-06).

## Decision 43 (2026-09-06): pack dialect gates explain an unsupported shell before parsing Bash syntax

What: the Go, Java, and TypeScript dialect gates reject a non-Bash interpreter
or Bash in POSIX mode with exit 2 and an instruction to execute the script
directly or with bash. The guard uses POSIX syntax and runs before shell
options, shared libraries, or Bash-only constructs. Normal Bash invocation
retains the existing enforcement and exit statuses.

Why: invoking a Bash script through sh overrides its shebang. A BASH_VERSION
check alone misses macOS sh, which is Bash in POSIX mode. A piped enumeration
rewrite would also move the violation counter into a subshell and risk losing
failed checks. Keep the supported interpreter explicit.

Provenance: GitHub issue #67 by @vshanbha, read 2026-09-06:
https://github.com/anoop2811/software-factory-template/issues/67

## Decision 44 (2026-09-06): selftest reports optional fixture omissions and continues

What: selftest skips only fixture groups whose optional pack sources are absent,
prints the group and missing path, and reports a skip count alongside passes
and failures. Pack catalog, dialect, workflow, upgrade, and review-lane fixtures
are optional in an adopted repository. Present fixtures still run and failures
still fail the suite. Core scripts, libraries, and metrics templates remain
required; removing them is not an optional-pack skip.

Why: language pack sources are not copied into adopted repositories, while
packs/review-lane/review-pr.yml is a separate optional capability template. An
adopter removing packs must receive an honest coverage report and the rest of
the selftest, not a raw cp failure that prevents later checks. Template CI also
runs isolated copies without packs and without only the review-lane template,
and proves that a broken present gate is still rejected.

Provenance: GitHub issue #68 by @vshanbha, read 2026-09-06:
https://github.com/anoop2811/software-factory-template/issues/68

## Decision 45 (2026-09-06): native Maven adoption uses the Java pack

See [ADR-0045](adr/0045-maven-adoption.md) for build-tool detection, the Maven
asset overlay, POM preservation, quality-plugin integration, source versions,
and acceptance requirements. The Java pack is beta following Duke42's reported
real adoption with local Maven adaptations in issue #66; native Maven
generation is validated separately from that adopter report.


## Decision 46 (2026-09-06): opt-in budgets and truthful run metadata

What: Add factory budget plan/run/report, with one shared admission controller
for Codex, Claude Code and OpenCode. The acceptance contract is docs/BUDGETS.md.
The controller bounds factory CLI invocations, records local metadata, and labels
client cost estimates separately from authoritative billing. Strict USD ceilings
are refused when they cannot be guaranteed. No background model calls or retries.

Why: the highest-priority roadmap item is developer-controlled cost and visibility.
A limit written in a prompt is not an enforced budget; unknown usage is not zero.
Use existing flat configuration, role routing and generated adapters, plus
standard-library process supervision, instead of a hosted metering dependency.

Provenance: user requested the P0 budgeting/observability item, all three harnesses,
and the unchanged roadmap table with completion percentages, 2026-09-06. Native
CLI and usage sources are recorded in docs/BUDGETS.md. Claude cost reporting is
a client estimate per its official cost-tracking documentation fetched today.

Review follow-up (2026-09-06, PR #71): all post-signal process waits must be
bounded and TimeoutExpired must not skip pipe closure or signal restoration.
If a launched harness cannot be reaped, return timeout with unknown exit/cost
and retain its active reservation until documented recovery confirms exit.
A Codex probe whose cleanup cannot confirm exit must refuse launch. Match the
existing primary CI checkout major tag (v7) in budget acceptance. Python wait
semantics: https://docs.python.org/3/library/subprocess.html#subprocess.Popen.wait
(fetched 2026-09-06); review provenance:
https://github.com/anoop2811/software-factory-template/pull/71#discussion_r3945278692
https://github.com/anoop2811/software-factory-template/pull/71#discussion_r3945278713
https://github.com/anoop2811/software-factory-template/pull/71#discussion_r3945278732


## Decision 47 (2026-09-06): bounded repair loops with local verification evidence

What: implement the existing P1 Loop engineering roadmap item through factory
loop plan/run/status/resume. Default manual mode performs deterministic checks;
explicit bounded mode uses the shared budget controller for implementer and
separate reviewer invocations. All three native harness adapters remain shared.
No background activation, automatic merge, test rewriting or policy weakening.

The versioned acceptance contract is docs/LOOPS.md. Finite attempts and elapsed
time, unchanged-source/repeated-failure detection, checkpoint freshness and
protected/test/governance mutation handoffs prevent indefinite repair. Structured
local evidence identifies the tested content, checks and outcomes; it is not a
trusted attestation and does not replace independent CI or human protected-path
review. Check output used for repair is untrusted data, bounded in size and kept
private; evidence must not claim a pass for skipped checks or unknown exit.

Why: the next user-selected roadmap item is Loop engineering. The discussion of
https://stack72.dev/the-feedback-loop-is-moving-out-of-ci/ (fetched 2026-09-06)
reinforces moving iteration before integration while preserving the independent
verification boundary. Keep feature names/priorities stable and costs opt-in.

Provenance: user authorized merging PR #71 and starting the next feature on
2026-09-06. PR #71 merged as ccb1a3340be51c9c25e2e999d4ed3e74f465edaf.

Decision 47 refinement before policy change: arm this template's own test boundary
with test_file_patterns scripts/selftest/. The loop and native test-edit hook must
use the same POSIX extended-regex semantics as language packs, and hash native
permission/role files even when Git ignores them. Budget deadlines must be checked
inside admission and immediately before spawn, including lock contention.

Decision 47 review follow-up (2026-09-06, PR #72): deterministic native
preflight rejection with readable accounting and no owned active process ends
the loop without an uncertain checkpoint. Retain uncertainty for unreadable
accounting, an active reservation for the current session/task, or an explicitly
reported preflight process whose exit could not be confirmed. Propagate that
probe ownership as a typed error carrying its PID, including when probe parsing
fails before cleanup; an empty budget ledger alone cannot establish probe exit.
Keep the original error visible, and correct the shared configuration citation
to the actual reader and role-routing contract.

Provenance: review comments read 2026-09-06:
https://github.com/anoop2811/software-factory-template/pull/72#discussion_r3945498221
https://github.com/anoop2811/software-factory-template/pull/72#discussion_r3945498232

Review verification additionally reproduced signal/wait OSError during probe
cleanup clearing ownership and admitting another manual controller. Cleanup must
close probe resources despite those errors and retain typed PID ownership when
termination or exit cannot be established. Provenance: observed 2026-09-06 by
independent fault injection into the actual preflight/controller path during
PR #72 review (LOOP-PREFLIGHT-CLEANUP-OSERROR).

## Decision 48 (2026-09-06): specify a compatible Go conversion before implementation

What: draft specs/001-go-runtime-conversion.md using ai-craft's twelve-section
SPEC_TEMPLATE.md at commit 3d6c1bbb8f84116e34519382c826030324a06e77. The
proposal covers staged conversion of factory-owned runtime logic into Go,
with stable command/hook/sourced-library compatibility, safe delivery, existing
state preservation, recoverable upgrades and evidence-gated legacy cleanup.
Existing capability roadmap names and percentages remain unchanged.

Why: the user requested the Go conversion spec after merging PR #72, explicitly
requiring backward compatibility and cleanup as part of conversion. The spec is
a draft for human review; this decision authorizes documentation, not an
implementation, toolchain update, production migration or release. Detailed
proposed alternatives and consequences live in the spec's Decision Record.

Provenance: user direction, 2026-09-06; PR #72 merged as
76952eaa63aebd1ecd282f5ab51dd7c3627cb497, read back from GitHub this session.
Template: https://github.com/anoop2811/ai-craft/blob/3d6c1bbb8f84116e34519382c826030324a06e77/SPEC_TEMPLATE.md
(read from the reference checkout 2026-09-06).

Decision 48 user refinement (2026-09-06): Cobra is required for the Go CLI,
and every conversion slice follows outside-in TDD with Ginkgo v2 and Gomega.
The spec records external acceptance RED before implementation, focused
collaborator RED/GREEN as needed, then refactor, preserving evaluator separation
and the existing command/error/flag contracts. This remains a documentation task.

Decision 48 retention refinement (2026-09-06): the user requested that upgrades
retire superseded factory assets into a local gitignored recovery folder rather
than retaining old implementations indefinitely. Specify private per-migration
backups of replaced/removed owned assets, preserved original paths and restore
metadata, exclusion from all active discovery, and one successful release
transition of default retention. A later distinct release may prune unchanged
eligible backups only after its own required deterministic checks pass, retaining
the immediately preceding installation's recovery set. Failed upgrades, explicit
holds, edits or uncertain ownership prevent automatic deletion and are reported.
This updates the spec only; it moves or deletes no existing factory files.

## Decision 49 (2026-09-06): start Go conversion with characterized contracts

What: begin the user-authorized conversion on the merged Decision 48 spec.
The first reviewable slice records the baseline asset/surface inventory and
independent outside-in Ginkgo/Gomega compatibility cases, and introduces the
Cobra command boundary behind a developer-built candidate rather than switching
installed entrypoints before release/recovery readiness is established. A
command converted in this slice must meet its external behavior before any
production routing changes; unconverted commands retain the canonical scripts.

The inventory covers every tracked baseline asset, its hash/mode, intended
stage, ownership class and convert/retain/retire disposition. It is a reviewed
planning artifact, never permission to delete adopter files. Negative controls
must reject missing/unclassified assets and command-contract drift. Runtime
activation, backup/cleanup and artifact distribution remain gated by Decision
48's target/trust/recovery questions; nothing may silently download or activate
a development candidate in an adopter.

Why: the user requested starting the highest-priority Go conversion, using
Cobra and outside-in TDD with Ginkgo/Gomega, after merging PR #73. Baseline
a380dffb76bb18f1e616504a34775853eedad0ad includes the specification; behavior
comparison remains anchored to 76952ea and v0.1.6 as recorded there. The
configuration-precedence discrepancy EX-001 is pending the user's explicit
choice and must not be silently folded into parity. Progress tables belong in
the chat after each iteration; do not add the new row to FEATURE_ROADMAP.md.

Decision 49 toolchain research before pinning (2026-09-06): Go 1.27.1
(released 2026-09-01, https://go.dev/doc/devel/release), Cobra v1.10.2
(published 2025-12-04, https://github.com/spf13/cobra/releases/tag/v1.10.2),
Ginkgo v2.32.1 (2026-08-10, https://github.com/onsi/ginkgo/releases/tag/v2.32.1)
and Gomega v1.43.0 (2026-08-27, https://github.com/onsi/gomega/releases/tag/v1.43.0)
were read from their authoritative releases this session. Pin these development
dependencies in the factory's own module; do not alter adopter pack selection.
The installed shell dispatcher stays the default throughout this candidate slice.

Decision 49 enforcement refinement: the factory module's Go acceptance and
quality checks join its own check target, while adopted non-factory modules
remain unaffected. Reuse the Go pack dialect gate and lint configuration rather
than copying policy. Extend configured test patterns to _test.go and protect
cmd/internal implementation paths. Template-only CI fetches the baseline Git
history needed by independent inventory comparison.

Quality/action releases checked from official pages/API 2026-09-06 before pinning:
- golangci-lint v2.13.2, published 2026-08-27:
  https://github.com/golangci/golangci-lint/releases/tag/v2.13.2
- gosec v2.29.0, published 2026-08-26:
  https://github.com/securego/gosec/releases/tag/v2.29.0
- govulncheck v1.1.4, published 2025-01-13:
  https://github.com/golang/vuln/releases/tag/v1.1.4
- actions/checkout v7.0.1, published 2026-07-20:
  https://github.com/actions/checkout/releases/tag/v7.0.1
- actions/setup-go v7.0.0, published 2026-07-16:
  https://github.com/actions/setup-go/releases/tag/v7.0.0

Decision 49 lint integration: permit only the blessed Ginkgo/Gomega packages
in revive's dot-imports rule in the shared Go pack config; retain the rule for
all other imports. The installed revive rule documentation explicitly supports
allowedPackages (github.com/mgechev/revive v1.15.0 RULES_DESCRIPTIONS.md, read
2026-09-06). Ignore the developer-only /factory-go binary and document its
colocated build; neither the shell entrypoint nor installed assets change.

Decision 49 review correction: use the Go pack's test filename boundary for
factory test protection, including shell-command payloads with trailing tokens.
An end-of-string-only pattern was observed to allow a test edit followed by
`&& echo done`; this new configuration must preserve the existing hook contract.

Decision 49 execution-edge refinement after observed acceptance RED: retain
normal direct process replacement, and on an exec failure use the baseline's
PATH-selected Bash through a constant positional exec program. Bash supplies
its own no-shebang fallback and platform-specific failure status; no caller
argument is interpolated into shell source. Bash remains a prerequisite for
this candidate stage. The Go dispatcher still selects only canonical routes.

Decision 49 lint review correction: explicitly enable revive default rules
while customizing the two allowed dot-import packages. Pinned linter debug
output showed a custom rule list otherwise drops 22 defaults; retain all 23.

Decision 49 diagnostic characterization: native Bash exec failures preserve
status and error meaning but identify a different invocation/source-line context
in this candidate. Record that raw-framing difference explicitly, strengthen
independent comparison after narrow fixture-context normalization, and leave
production acceptance open rather than silently approving a parity exception.

Decision 49 CI/review follow-up: the first Linux matrix run passed acceptance,
lint and gosec, then govulncheck v1.1.4 panicked inside its old x/tools SSA
builder on Go 1.27.1. Repair scanner/toolchain compatibility without removing
or weakening the vulnerability gate. Source: GitHub Actions run 34071286184,
read 2026-09-06. Simplify the reviewed syscall.Exec boundary by removing its
unreachable success-return branch; a successful exec never returns.

Decision 49 scanner pin correction (2026-09-06): the authoritative Go module
source has golang.org/x/vuln v1.7.0, tagged 2026-08-13 at commit
617f44b718537dccdea1915395650e0529e3b72e:
https://go.googlesource.com/vuln/+/refs/tags/v1.7.0 .
`go list -m -json golang.org/x/vuln@latest` independently reports v1.7.0 and
2026-08-13T18:01:04Z. The earlier GitHub Releases page was stale; use this
current authoritative module tag for the scanner and retain symbol-level
vulnerability scanning on both platforms.

## Decision 50 (2026-09-06): approve precedence correction and initial rollout coverage

What: Anoop answered yes to both implementation questions. Correct EX-001 as
a separately tested prerequisite before Go configuration conversion: explicit
caller values take priority over factory.yaml, then legacy factory.config.
Preserve explicitly set empty values, fixed-key parsing, literal data handling
and unrelated configuration behavior. Observe independent external Ginkgo/
Gomega RED before changing the shared Bash implementation; retain immutable
historical evidence and identify the correction when constructing later Go
parity baselines rather than rewriting historical hashes.

The initial rollout covers v0.1.6 and merged Bash baseline
76952eaa63aebd1ecd282f5ab51dd7c3627cb497. Preserve unsupported older/customized
installations without destructive migration. A manual adopter pilot is required
before Go becomes default. Minimum platform/runners, artifact authenticity and
the detailed pilot evidence/exit criteria remain to be settled at their named
stages; this approval does not authorize default cutover or deletion.

Why: user confirmation in this conversation, 2026-09-06, to both explicit
questions on EX-001 and release coverage/manual pilot. PR #74 remains open;
keep this prerequisite in a separate stacked PR using its existing independent
Go acceptance tooling. Do not merge either PR automatically. The feature table
continues to be reported only in chat after each iteration.

Decision 50 compatibility refinement before implementation: retain the standalone
one-argument legacy loader's existing behavior. During full configuration export,
an optional caller-key snapshot may suppress only assignment to an already-set
caller variable, including empty/readonly values. A matching legacy entry still
exports that variable, preserving the existing sourceable export-bit effect; an
unmatched local caller remains local. No value serialization or shell evaluation
is introduced. Preserve duplicate-key parsing behavior outside the correction.

Decision 50 baseline identity: the official v0.1.6 release API reports
b71ecc32e07ecd87eb330ba8e497c86612f92acd, published 2026-09-06T19:10:47Z,
matching local tag resolution. Source read 2026-09-06:
https://github.com/anoop2811/software-factory-template/releases/tag/v0.1.6 .
Keep this identity alongside the merged Bash baseline for fixture provenance.

Decision 50 baseline correction artifact: derive an inert EX-001 patch
deterministically from the reviewed shared-library diff, with metadata recording
its patch SHA-256, both immutable baseline commits, original blob hash/mode and
corrected blob hash/mode. Independent acceptance must apply it to each exact
historical source and exercise desired precedence; mismatched bytes or corrupt
artifacts must fail. This is compatibility-fixture evidence, not installer
ownership/deletion authority, a runtime fallback or a rewritten historical tree.

Decision 50 integration refinement: all four current CI workflows filter pull
requests to main (for example .github/workflows/go-runtime.yml:8). A separate
stacked PR targeting the foundation branch would receive no CI. Keep the
prerequisite separately committed and reviewed within still-open PR #74 instead,
so its Linux/macOS checks run without weakening or expanding workflow triggers.
The temporary worktree remains isolated from the user's existing checkout.

## Decision 51 (2026-09-06): Go read-only configuration and role bridge

What: after PR #74 merged at 732d2736a192085b2f9cc2f58a51fb523d1a8887,
implement the next independently tested G1 candidate slice: configuration path
resolution, flat-format get/has, role_tier and resolve_tier. Use one Go binary
and Cobra routing. Keep the existing public factory commands and installed
sourceable libraries unchanged while artifact delivery/recovery remain open.

Private local-build protocol: FACTORY_BRIDGE_PROTOCOL=1 selects a separate
Cobra command tree in the same cmd/factory binary; ordinary invocation does not
gain public commands. Supported requests are config file, config get KEY
[DEFAULT], config has KEY, role tier ROLE, and role resolve PROFILE TIER.
Only flat identifier keys ([A-Za-z_][A-Za-z0-9_-]*) are accepted by this private
protocol. Regex-like key invocations in the old sed/grep helpers remain an
explicit characterization boundary before any public adapter replacement.
Unknown protocol versions and malformed private requests refuse with exit 2.
The key selector restriction is not an approved legacy behavior correction.

Candidate sourceable runtime/shell/readers.sh exposes the five existing reader
function names, forwarding only to an explicitly configured absolute local
FACTORY_RUNTIME_BINARY. Missing/nonexecutable runtime refuses; no PATH search,
fallback, download or compilation occurs during a call. The POSIX-compatible
shim forwards literal argv/stdout/status without eval, assignments from Go output
or temporary files. Sourcing it has no I/O or environment mutations.

Preserve the supported baseline semantics: FACTORY_CONFIG selection, Git-root
fallback, first matching key, quoted hashes, unquoted comments/trailing spaces,
empty versus missing get/has behavior, missing/nonregular files, large values,
and case-sensitive standard/economy role mapping. Compare both immutable
baselines (with the approved EX-001 correction where relevant), independent
expected vectors, and the compiled Go boundary before implementation.

Configuration export/legacy loading, config writes, local-hook tokenization,
installed routing, packaging and lifecycle cleanup are separate subsequent
slices. No G0/G1 stage is complete from this read-only slice, and no active
legacy implementation is retired before the approved recovery/activation gates.
The new Go computation is canonical for candidate reader calls and contains no
Bash parser or per-harness policy copies. Existing pinned tooling is unchanged.

Why: user direction to proceed with the next conversion step after merging
PR #74. This bounds the next outside-in TDD cycle while preserving the approved
release coverage, manual pilot and cost-conscious native-call policy. Progress
tables remain in chat; no automatic merge or release is authorized here.

Decision 51 characterization refinement before parser implementation: candidate
whitespace parsing covers C/POSIX ASCII classification. Historical sed/grep
classification varies with locale and platform; non-C locale parity remains an
explicit unresolved activation boundary, not an approved behavior correction.
Do not change the parent locale. Preserve Bash command substitution's removal
of NUL bytes in selected values, after literal key selection and leading-space
removal; a NUL inside a key must not make a different key match. Historical
Linux NUL-warning text and sed/grep versus Go read-error framing remain diagnostic
characterization boundaries. Read errors retain the legacy get default/status 0
and has status 2, with the file and reason on stderr.

Decision 51 enforcement refinement: protect runtime alongside the existing Go
and shell implementation paths. Require the candidate sourceable shim in the
factory-only Go source gate, run POSIX syntax there on both platforms, and add
POSIX shellcheck to the existing provisioned Template CI shellcheck step. These
source-tree checks must not add a runtime or tool requirement to adopters.

Decision 51 shell-state refinement before the corresponding implementation fix:
pass child-only configuration/protocol values through /usr/bin/env with literal
assignment operands, rather than shell prefix assignments that collide with
readonly caller variables. The source candidate already targets Linux/macOS;
/usr/bin/env is an explicit candidate prerequisite, not a PATH runtime search.
Preserve sourceable helper missing-argument behavior under nounset by retaining
the existing required positional expansions; optional defaults remain optional.
Independent regression RED must precede these adapter corrections.

Decision 51 test-portability refinement: characterize the existing missing-
interpreter fixture under the caller-selected Bash as well as the system Bash.
If the immutable baseline and candidate both return 126, admit that observed
platform result alongside 1/127 in the baseline sanity assertion; retain exact
candidate-to-baseline status and normalized diagnostic equality. Do not change
production dispatch or mask a differential failure by selecting a different PATH.

## Decision 52 (2026-09-06): configurable adversarial-review output cap

The advisory OpenRouter review lane's fixed 4096-token cap produced an
incomplete live review with `finish_reason: length`. Raise the repository
default to 8192 and expose `review_max_tokens` / `REVIEW_MAX_TOKENS` with
caller-over-YAML-over-legacy precedence. Accept only decimal values from 1024
through 32768 and reject invalid input before the HTTP request. Keep Anthropic's
4096 request and OpenAI's existing body unchanged. The value is a ceiling, not
a spend guarantee; one request, the diff bound, timeout, provider pin and
truncation refusal remain in force. Record the live failure and authoritative
OpenRouter token semantics in ADR-0057.

## Decision 53 (2026-09-07): candidate runtime artifact verification

Continue G1 with a private, read-only artifact verifier. A versioned inert
manifest names one release identity, one `GOOS/GOARCH` target, one relative
binary path and one SHA-256 digest. Verification rejects duplicate/missing
fields, traversal or absolute paths, symlink/nonregular files, target mismatch,
bad digests and unreadable inputs before any candidate execution. The Cobra
request is `FACTORY_BRIDGE_PROTOCOL=1 runtime verify MANIFEST ROOT TARGET`;
status 0 emits deterministic metadata, status 1 reports I/O/integrity failure,
and status 2 rejects malformed private operands. No public dispatcher,
installer, download, activation, fallback, cleanup or legacy asset changes are
part of this slice. AC 5.2/5.4 and FR-019/020/022 remain incomplete until
authenticated release delivery, all four target artifacts and lifecycle
recovery are separately evidenced.

CI follow-up: construct malformed artifact manifests from test-owned fixture
data rather than reading a path operand back into the fixture writer. Remove
unused fixture parameters without changing assertions or disabling lint rules.
Manifest values must also reject embedded tabs so emitted metadata retains
exactly four tab-separated fields; spaces in artifact filenames remain valid.
Open the binary through an `os.Root` handle confined to the artifact directory
and check the opened file type before hashing. The manifest remains an explicit
caller-selected read-only input and may live outside the artifact directory.

## Decision 54 (2026-09-07): deterministic local runtime selection

Add the explicit private `runtime resolve STORE VERSION TARGET` prerequisite
described in ADR-0059. Resolve one version/target slot and verify both identity
and integrity without execution, fallback, compilation or network access.
Independent acceptance precedes implementation. Release qualification and
authentication remain open questions; this read-only candidate does not
activate adapters, replace legacy assets or claim completed packaging.

## Decision 55 (2026-09-07): source bundles and attested release delivery

Anoop approved Ubuntu 24.04+/macOS 14+ on amd64/arm64 and GitHub build
attestations with offline bundles. Implement ADR-0060: build an explicit source
commit into a deterministic candidate archive, test native packaged binaries,
and attest release archives in a trusted release workflow. Keep local labels
distinct from authentication; trust roots and expected source/workflow identity
come from outside the downloaded artifact. Preserve existing outputs and clean
owned build staging. No adopter activation or legacy deletion occurs here.

## Decision 56 (2026-09-07): authenticated bundle staging

Implement ADR-0061 as the next G1/G4 distribution prerequisite after PR #83.
Stage exact local or attested release archives through an explicit developer
Cobra command. Authenticate private input snapshots before interpreting archives,
validate the complete bundle identity, and publish only into a new private root.
Independent outside-in acceptance precedes implementation. Keep delegated trust
tests distinct from live signing evidence; activation and recovery lifecycle work
remain separate gates. No existing installation assets are replaced in this slice.

Review refinement: keep the source-bundle compiler identity in the shared artifact
contract so packaging and staging cannot drift through separate version literals.
The independent acceptance fixtures retain their explicit expected version.

## Decision 57 (2026-09-07): Go local-hook entry normalization

Implement ADR-0062 as the next G1 sourceable-library slice. Keep caller-shell
field splitting and pathname expansion in the thin adapter; move hook grouping
and comma-field normalization into one Go implementation behind the private
Cobra protocol. Configuration remains literal data, source-time execution is
forbidden, and the candidate retains explicit runtime selection without fallback.
Independent baseline/expected-output Ginkgo acceptance must fail before code.
Public routing and installation lifecycle remain unchanged; this does not
authorize legacy cleanup or claim full G1 compatibility.

Pre-implementation characterization refinement: empty tokens produced by adjacent
non-whitespace IFS delimiters terminate the prior hook and reset flag attachment.
They cannot simply be discarded: `a.sh::--strict:b.sh` with IFS `:` prints only
`a.sh` and `b.sh`. Preserve that boundary in Go and independent acceptance.

Security refinement before correction: review reproduced arithmetic execution of
configuration assigned to an inherited integer scratch variable. Remove named
scratch assignments from the new adapter; use positional data/status transport
and preserve IFS through literal positional slots. Require an independent
marker-file RED/GREEN regression and literal output with inherited attributes.

## Decision 58 (2026-09-07): candidate Go configuration writes

Implement ADR-0063 for `factory_config_set` behind the private Cobra protocol.
Preserve baseline literal replacement/append bytes and unrelated settings, use
a same-directory prepared replacement for admitted regular files, and refuse
unsupported links/modes or invalid requests without fallback. Independent
baseline and failure acceptance must fail before implementation. This explicit
single-writer candidate does not claim installed activation, concurrent legacy
writer exclusion, transactional migration or recovery retention/cleanup.

Review refinement before correction: when publication detects an unexpected
temporary-file identity, cleanup must not delete that unknown replacement by
pathname. Capture and recheck the created inode before cleanup; preserve
mismatches with a visible refusal. A deterministic collaborator regression must
fail before correction. This does not expand the single-writer contract to CAS.

Path characterization refinement before correction: the legacy setter captures
its resolved filename through command substitution, which removes trailing LF.
Preserve that trimming at the setter boundary, including an empty result, without
cleaning embedded path components or changing the independent reader protocol.

Delivery evidence refinement: add writer cases to existing packaged conformance,
prove an immutable pre-writer binary fails them, and exercise the staged writer
on all four native targets with Go/Python absent from runtime PATH.


## Decision 59 (2026-09-07): Go native usage accounting candidate

After merged PR #86, implement ADR-0064's metadata-only accounting boundary for
Codex, Claude Code and OpenCode as the first G2 candidate slice. Preserve native
unknown/null and failure/completeness semantics before porting admission and
process supervision. Use an explicit private Cobra request over decoded event
arrays, an immutable Python normalization oracle, outside-in Ginkgo/Gomega TDD
and native packaged conformance. No installed routing, paid call, active legacy
retirement or upgrade cleanup is authorized by this slice; their existing
migration acceptance gates remain open.


## Decision 60 (2026-09-07): distinguish review transport deadlines from token exhaustion

Implement ADR-0065 after the confirmed curl 180-second cutoff on PR #87. Give the
single request a configurable bounded deadline through an environment/Actions
variable, preserve cost controls and expose safe failure diagnostics. Do not
pretend a timeout returned a model review or claim a provider-side root cause
that the old logs cannot establish. Decision 59 belongs to the separate pending
Go accounting PR #87; this correction is based directly on main.


## Decision 61 (2026-09-08 UTC): select GLM 5.3 Flash for adversarial review

Select `z-ai/glm-5.3-flash` in the repository's
`review_model`. Retain the DeepInfra provider selection, reasoning effort `none`,
8192-token cap, bounded transport deadline and single-request policy. Update
the repository request fixture and self-hosting documentation to match. Native
harness model tiers and adopter defaults are outside this configuration change.

Source fetched 2026-09-08:
https://openrouter.ai/api/v1/models/z-ai/glm-5.3-flash/endpoints confirms the
model ID and a DeepInfra endpoint advertising reasoning and max_tokens support.
This metadata does not establish live review quality or reliability. The trusted
base workflow adopts the setting on new PR events after this change is merged.

This decision supersedes only the DeepSeek model selection in ADR-0055; its
provider-routing contract remains in force. ADR-0057 continues to define the
output cap, and ADR-0065 defines the transport deadline. The requested model
change is tracked in https://github.com/anoop2811/software-factory-template/pull/89.
Dates in this entry and its source check are UTC.


## Decision 62 (2026-09-08 UTC): use supported GLM review reasoning

Supersede Decision 61's retained `none` reasoning setting with `low`, the lowest
documented effort for GLM 5.3 Flash. Keep the model, DeepInfra route, 8192-token
cap, transport deadline and single-request policy. Reasoning shares the output
cap; low effort does not disable thinking or guarantee a complete review.

PR #87 run 34178226454 returned HTTP 400 after 0.130382 seconds, not a timeout.
The exact server error body was not retained. The incompatible setting is a
confirmed configuration defect and a likely explanation, not a proven decoding
of the discarded response. A fresh trusted-base PR event after merge is needed
to establish live success.

Source fetched 2026-09-08 UTC: https://docs.z.ai/guides/capabilities/thinking
states that GLM-5.3/Flash cannot disable thinking and supports low/high/max API
efforts. Listing a reasoning parameter in endpoint metadata does not establish
which values a model accepts. Update the repository request assertion and
self-hosting guidance; keep generic effort support for other models unchanged.


## Decision 63 (2026-09-08 UTC): bound the GLM review output allowance

PR #87 run 34178898119 completed its HTTP request after the low-effort correction
but returned `finish_reason=length`, so no complete review was published. Increase
this repository's configured review_max_tokens from 8192 to 32768, the maximum
accepted by the current factory setting, as requested by the user. Retain GLM
Flash, low reasoning, DeepInfra, the 480-second deadline and one request per run.
Reasoning and final text share this allowance; raising the token ceiling can
increase billed output and does not guarantee completion or quality.

This supersedes only Decision 62's retained repository cap. Keep the shared
runner/adopter default at 8192 and the validated 1024..32768 range from ADR-0057.
Update the real repository request assertion and distinguish the configured cap
from the shared default in self-hosting docs. No automatic retry is introduced.

Observed source: https://github.com/anoop2811/software-factory-template/pull/87#issuecomment-5578045428
(run https://github.com/anoop2811/software-factory-template/actions/runs/34178898119).
Live completion requires a fresh trusted-base PR event after merge.


## Decision 64 (2026-09-08 UTC): Go raw native event parsing candidate

Implement ADR-0066 after PR #87's decoded usage-accounting boundary. Preserve
whole-document-first Python parsing and line fallback before shared accounting,
with independent compiled CLI and packaged conformance. Keep installed runtime
and recovery/retirement gates unchanged. Non-finite numbers, Unicode surrogate
identity and splitlines behavior require explicit parity rather than assuming
Go's default JSON decoder is equivalent.


## Decision 65 (2026-09-08 UTC): allow bounded long review completion

PR #92 run 34190938017 reached the 480-second client deadline with HTTP 200,
first byte at 0.336393 seconds and 1760 bytes received. No complete review was
produced. This confirms the request deadline, not the provider's exact latency
cause or the meaning of its partial bytes.

Raise the review request default/ceiling to 1200 seconds, configurable through
existing REVIEW_TIMEOUT_SECONDS (1..1200); raise both active and generated
workflow jobs to 25 minutes, leaving five minutes for setup and posting. This
supersedes ADR-0065's deadline/ceiling and ten-minute job sizing only. Keep the
15-second connection limit, model, reasoning, token cap, diff cap and one-request
policy. No retry, fallback or claim of provider reliability is introduced.
Longer execution consumes more Actions time; it does not raise the model output
cap. An empty/unset variable uses 1200; smaller explicit values remain supported.
Normalize leading zeroes and bound decimal length before arithmetic.

Source: https://github.com/anoop2811/software-factory-template/pull/92#issuecomment-5579866181.
Decision 64 belongs to the separate Go stream-parsing PR #92. A new PR event
after this correction is merged is required for live trusted-base qualification.


## Decision 66 (2026-09-09 UTC): bounded streaming adversarial review client

Implement ADR-0067 after the transport-only deadline correction. Use the existing
Go/Cobra runtime for an explicitly selected OpenRouter streaming transport,
retaining the shared shell entry point and legacy adopter default. Validate full
completion before publishing, distinguish safe progress from final findings,
and allow an opt-in single retry only for initial HTTP 429/503. Keep the selected
model/provider and output cap; no hidden model/provider failover or ambiguous
request replay. This repository selects the Go client and one retry in its
trusted-base workflow, with Actions variables permitting zero retries. Record
research and independent outside-in failure evidence before claiming delivery.


## Decision 67 (2026-09-10 UTC): Go native harness execution component

Implement ADR-0068 under the approved Go conversion specification. Port native
invocation preparation, local capability checks, process-group supervision and
answer selection for Codex, Claude Code and OpenCode. Exercise the internal
component through independently compiled fake-process acceptance. Do not expose
a public or private launch command that bypasses the controller's locked budget
admission and ownership publication. Record bounded help probing and refusal of
nonpositive allowances as explicit safety tightenings of the immutable baseline.
Installed controller activation, interoperable ledger integration and legacy
retirement retain their existing delivery/recovery gates. No paid native run is
part of implementation or acceptance.


## Decision 68 (2026-09-21 UTC): interoperable Go budget ledger and admission

Implement ADR-0069 under the approved Go runtime conversion specification.
Preserve schema-1 history, exact counters, unknown fields and the persistent
Python flock inode. Add read-only planning/reporting and atomic reservation,
PID publication and finalization as an internal component. Deadline-aware lock
waiting, bounded writes and explicit ambiguous-publication errors prevent
unsafe retry or spending after uncertain storage. Record narrowed input and
filesystem qualification before implementation. No public run route, installed
activation, paid invocation or legacy retirement belongs to this slice.
Decision 67 and ADR-0068 are in the separately open native-execution PR #95;
this independent component is based on main and does not assume its merge.


## Decision 69 (2026-09-22 UTC): compose the Go budget execution controller

Implement ADR-0070 by composing the existing ledger, native supervisor and usage
parser. Keep read-only admission before native probes, recheck deadlines inside
the shared lock, publish child ownership before stdin, and finalize exactly once
with bounded cleanup after cancellation. Return an answer only after confirmed
ownership and durable final metadata. Do not expose a launch route or activate
an installed replacement in this slice. Prefer idiomatic concrete Go composition
over new abstraction frameworks; additional libraries require concrete benefit
and verified permissive open-source licenses. Existing dependencies suffice.


## Decision 70 (2026-09-23 UTC): expose a source-only Go budget command candidate

Implement ADR-0071 using the existing Cobra, ledger and execution controller.
Preserve live admission-plan output, final metadata and answer privacy through a
private compiled command boundary. Characterize plan/report text and JSON against
the immutable Python baseline before implementation. Keep installed shell model
routing, public activation and legacy retirement for their existing gates.


## Decision 71 (2026-09-23 UTC): complete source budget argument compatibility

Implement ADR-0072 with the existing Cobra/pflag command schema and a bounded
legacy argument normalizer. Preserve help/usage channels, statuses, literal
values, unique prefixes and help/error precedence against the immutable Python
oracle. Enumerate permitted human-prose normalization before independent RED
tests; retain machine output and all no-effects requirements. Keep installation,
shell model routing and legacy retirement outside this source-only slice.

Follow-up 2026-09-25 UTC: Linux CI exposed a CPython patch-level difference for
malformed mixed short-help groups. Retain the specified deterministic Go refusal;
ADR-0072's short-help qualification explicitly bounds this source-parity exception
and separates fixed Go assertions from interpreter-dependent oracle observations.
The macOS job exposed further newer-parser differences; pin the CI oracle to
maintained Python 3.12.14 through version-pinned uv, without relaxing those tests
or adding a Python requirement to the Go runtime.

## Decision 72 (2026-09-24 UTC): establish Go loop checkpoint fingerprints

Implement ADR-0073 as the read-only foundation of loop-controller conversion.
Preserve Python's canonical identity, Git/source/policy inputs and explicit
configuration semantics. Reuse shared numeric handling and bound private probe
and file reads; qualify refusals before activation. Add independent compiled-CLI
RED evidence before implementation. Checkpoints, process execution, recovery
transitions and installed cleanup remain separate milestones.

## Decision 73 (2026-09-24 UTC): preserve Go loop checkpoint storage and recovery

Implement ADR-0074 as milestone two of the existing loop conversion package.
Share the proven budget filesystem mechanics, preserve persistent Python lock
interoperability and checkpoint identity, and expose private read/roundtrip and
read-only resume assessment for independent qualification. No process recovery,
counter reset, automatic retry or installed activation follows from assessment.
Keep manual and bounded controllers as subsequent milestones. Require independent
compiled RED and fault-injected publication/locking evidence before completion.

Follow-up 2026-09-25 UTC: a terminal-input cancellation reproduction remained
blocked after SIGTERM. ADR-0074 now requires pre-read refusal of unsupported
nonregular devices, preserving caller ownership and the regular-file caveat.

## Decision 74 (2026-09-25 UTC): execute and resume Go manual loops

Implement ADR-0075 as milestone three of the existing loop conversion package.
Compose stable fingerprints, locked checkpoints and shared process supervision
for deterministic checks with cumulative resume allowances. Require independent
compiled RED, Python parity and lifecycle failure evidence. Keep bounded paid
loops, public argument integration and installed activation/cleanup separate.

## Decision 75 (2026-09-25 UTC): compose Go bounded loops and loop commands

Implement ADR-0076 as the final source milestone of the existing loop package.
Share manual check lifecycle, checkpoint storage and budget admission/execution
for bounded implementation, review and repair. Preserve strict verdicts, finite
allowances, evidence freshness and terminal handoffs. Qualify command semantics
with independent outside-in tests; keep installed activation and cleanup pending.

## Decision 76 (2026-09-26 UTC): compose Go command configuration and model routing

Implement ADR-0077 by composing qualified configuration/export and role helpers
with existing Go budget and loop commands. Preserve wrapper-derived settings,
caller/model precedence, literal argument scanning and three-harness model choices.
Qualify private configured routes through independent shell-oracle and compiled
CLI tests before public dispatch or installed activation. Retain the existing
progress denominator and separate migration/retirement gates.

## Decision 77 (2026-09-26 UTC): route source-built budget and loop commands through Go

Implement ADR-0078 by sharing configured-command orchestration between private
qualification routes and public commands in the locally built binary. Preserve
unaffected script exec boundaries and exact statuses; prohibit implicit fallback
or repeated paid work. Qualify through independent outside-in tests before any
installed dispatch change, while retaining explicit compatibility exceptions.


## Decision 78 (2026-09-26 UTC): assess legacy installation reference files without mutation

Implement ADR-0079 as the first prerequisite of G4 ownership/preview planning.
Compare six budget/loop assets against a compiled immutable reference through
confined read-only observation. Matching bytes never establish installation
ownership, rollback readiness or activation authority. Require independent RED
and negative filesystem evidence, preserve every adopter file, and leave public
preview, trusted action planning and transactional delivery to later milestones.


## Decision 79 (2026-09-26 UTC): plan explicit legacy migration actions conservatively

Implement ADR-0080 by comparing the six assessed legacy paths with an explicit
local target source, reusing the confined observer. List candidate additions,
replacements and explicitly scoped retirements while preserving customizations
and reporting conflicts. Keep origin, authentication, quiescence and recovery
prerequisites visibly blocked; untrusted local metadata never grants ownership.
This closes only target-action planning, not positive provenance or activation.


## Decision 80 (2026-09-27 UTC): authorize explicit adoption of unchanged legacy assets

The user approved explicit legacy adoption and required transparent, bounded
cleanup. ADR-0081 refines historical-ownership-only requirements to permit new
operator-granted management authority over selected unchanged reference files.
Bind confirmation to exact observations and revalidate; never infer consent from
local metadata or claim historical provenance. Preserve modified/unknown files,
keep activation and recovery gates separate, and retain the existing successful-
later-release pruning policy with visible exceptions. No progress credit follows
from the decision before independent implementation qualification and merge.


## Decision 81 (2026-09-27 UTC): expose a scoped read-only Go upgrade preview

Implement ADR-0082 by composing the qualified planner and explicit adoption at
public upgrade --dry-run --source PATH. Reserve preview intent before legacy
dispatch so invalid requests cannot mutate through fallback. Report partial
six-file coverage, exact actions, confirmation and unresolved prerequisites.
Use the current directory without Git/config execution; preserve nonpreview
legacy dispatch and create no local migration state. Complete the existing public
preview milestone only after independent qualification and merge; installation,
recovery and cleanup remain separate work.

Follow-up 2026-09-27 UTC: compiled closed-stdout evidence exposed SIGPIPE exit
before the documented preview status-1 path. ADR-0082 now requires a separate
preview-scoped buffered SIGPIPE notification with deferred Stop, preserving
cancellation and all other routes. Independent RED preceded this correction.


## Decision 82 (2026-09-27 UTC): inspect recovery integrity without granting authority

Implement ADR-0083 as the read-only inventory prerequisite of backup/rollback.
An opt-in public preview inspects bounded private inert recovery records and
saved reference assets. Self-consistent metadata never proves a committed
transaction, restoration eligibility or pruning authority. Preserve current
preview defaults and every activation blocker; no state or backup is created.
Qualify independent outside-in failures, filesystem confinement and resource
limits before granting only the inventory milestone of the existing package.


## Decision 83 (2026-09-27 UTC): exclude recovery copies from active gate discovery

Implement ADR-0084 before durable recovery creation. Ignoring backups is not
sufficient: recursive citation and language-dialect gates still consume them,
and archived docs can satisfy current citations. Prune only the reserved recovery
subtree from source and target discovery, retain active enforcement elsewhere,
and explicitly exclude tracked recovery from the Go gate. Do not claim universal
control over arbitrary user checks or native scanners, or award writer progress
before its remaining prerequisites and implementation qualify.


## Decision 84 (2026-09-28 UTC): implement native Go initialization

Implement ADR-0085 for the user-requested command conversion sequence, beginning
with init. Preserve its installation and pack behavior while keeping independent
outside-in acceptance separate from production. Explicitly retain synchronization,
review-lane and gate subprocess boundaries until their corresponding conversions.
Do not confuse source-native orchestration with installed Go activation or authorize
legacy deletion through initialization. Qualify filesystem and cancellation safety
before merging this command and proceeding to doctor.

Follow-up 2026-09-28 UTC: PR #112 exposed an operating-system argument-size
failure in the trusted-base review script before any model request. Carry the
full prompt and JSON request through private temporary files/stdin, for both
request shapes and every transport, rather than command arguments. Preserve
request contents, provider settings, deadlines and no-fallback behavior. Remove
owned temporary data on exit and exercise a diff above 128 KiB independently.
The trusted-base workflow cannot consume this correction until it is merged;
its advisory success status is not evidence that a model reviewed this PR.

The macOS qualification then exposed the preexisting whole-diff whitespace
substitution in Bash 3 exceeding the test deadline for a permitted 192,226-byte
diff. Use a non-whitespace presence test without constructing a stripped copy;
preserve empty/whitespace-only behavior. Qualify the real /bin/bash interpreter
used by the script shebang, retaining the existing test deadline.


## Decision 85 (2026-09-28 UTC): implement native Go health diagnostics

Implement ADR-0086 after merged native init. Preserve doctor classifications,
proof and adapter checks while moving its orchestration into Go. Generate adapter
comparisons in private scratch state instead of rewriting and restoring adopter
files. Reuse shared configuration and child supervision, keep explicit validation/
synchronization boundaries, and report uncertainty honestly. No installed runtime
activation or legacy cleanup is authorized by a health report. Qualify and merge
this command before beginning the next requested conversion.

Implementation inspection corrected the documented inherited capture bound: the
shared supervisor limits each output stream to 16 MiB (internal/native/prepare.go).
ADR-0085's earlier 32 MiB statement was inaccurate; align it and ADR-0086 with
the unchanged implementation rather than increasing resource limits during a port.

## Decision 86 (2026-09-29 UTC): implement native Go cost reporting

After merged doctor PR #113, implement ADR-0087. Preserve the ordinary cost
report and configuration/event contracts without invoking the old report script.
Reuse configuration grammar and bounded process supervision. Keep clearing a
best-effort unlink that never removes directories or follows a final symlink.
Explicitly correct empty-log double-zero output and shell octal/wrapping
arithmetic: use decimal uint64 estimates with checked multiplication and a
nonzero diagnostic on overflow. Count newline-bearing hook names once instead
of counting their printed lines, and reject binary NUL event data whose shell
interpretation differs by Bash version. Qualify boundaries independently before merge;
do not award installed activation or legacy-retirement credit for this command.

## Decision 87 (2026-09-30 UTC): implement native Go local metrics

After merged report PR #114, implement ADR-0088. Move metrics computation and
text/JSON/HTML rendering from Bash and embedded Python to Go, retaining the
versioned schema, ordinary outputs and local-only behavior. Reuse bounded file
and process components. Make generated HTML publication atomic and refuse
unsafe destinations; preserve browser launch as an explicit detached,
best-effort presentation boundary gated by TTY, CI and --no-open. Document
numeric/resource bounds, stable sorting and per-file malformed-eval fallback
rather than silently inheriting interpreter-dependent failures. Qualify and
merge metrics before starting the next requested command.

Metrics review identified possible output amplification from repeated template
markers or per-task harness metadata. Bound generated JSON/HTML before full
allocation, require one template marker, and cap aggregate eval task rows as
specified in ADR-0088. Input byte limits alone do not bound derived output.

A compiled metrics regression then observed SIGTERM fail to terminate a JSON
write while the reader kept stdout open but stopped draining it. Correct the
shared pipe/socket output cancellation boundary, preserving borrowed descriptor
ownership and restoring its flags, before qualifying metrics. A closed-pipe
test alone did not exercise this blocked-write case.

## Decision 88 (2026-09-30 UTC): implement native Go review-lane management

After merged metrics PR #115, implement ADR-0089. Preserve the advisory lane's
ordinary command behavior with bounded local reads, exact managed-workflow
ownership and config-before-publication ordering. Validate GitHub secret names
before literal substitution, reuse cancellable terminal and publication
components where their contracts match, and route init/doctor lane operations
through the native service without changing process-global cwd. Keep hosted
review/model/provider behavior and installed legacy activation unchanged.
Qualify and merge this command before starting config migration.

## Decision 89 (2026-09-30 UTC): implement native Go config migration

After merged review-lane PR #116, implement ADR-0090. Preserve migration-specific
parsing, YAML precedence and the single legacy recovery name. Prepare and publish
one bounded YAML transformation, then perform a no-replace legacy rename.
Reject unsupported values and mismatched explicit config overrides before
mutation; preserve recovery artifacts and report partial publication honestly.
Reuse the configuration writer without changing its existing single-key
contract. Qualify this last requested native command before declaring the
six-command source implementation complete; installed cutover remains separate.

2026-10-01 UTC qualification refinement: hosted review identified preparatory
operations between the caller's final legacy guard and its rename syscall.
Revalidate the captured snapshot inside the pinned rename operation after those
operations, with a failing replacement regression first. Preserve the trusted,
quiescent directory contract rather than claiming a concurrent-writer atomic
compare-and-swap that a pathname rename does not provide.

Copilot's subsequent performance review found a separate bounded-input weakness:
planning repeatedly scanned/copied YAML for each of up to 4096 settings. Replace
that quadratic work with a selected-key index and accumulated physical edits,
then render once. Preserve frozen duplicate and unterminated-tail semantics and
every intermediate size bound. Qualify representative large valid inputs with
an observed admission handshake and a finite deadline before merging.

Final CI qualification observed the preceding macOS run 36813827308 exceed the
15-minute whole-package allowance while progressing through existing command
environment fixtures, without an assertion failure. Use the existing make
override to allow 20 minutes for the CI suite and 25 minutes for the enclosing
job. Keep local defaults and every operation/performance deadline unchanged.

## Decision 90 (2026-10-01 UTC): create durable locally ignored recovery sets

After merged PR #117, implement ADR-0091 as the next approved conversion slice.
Create private inert copies only for explicitly adopted unchanged reference
assets, establish effective local Git ignoring before payload writes, and require
durable sync and integrity readback before reporting completion. Reuse the
existing confined observer and strict recovery format. Preserve interrupted or
conflicting sets and every active original; repeated creation must not overwrite
evidence or advance retention. Expose a strictly reserved source-built creation
mode while preserving previews and installed legacy dispatch. This closes only
the durable creation milestone after qualification; restoration, complete
installation coverage, activation, retirement and release cutover remain pending.

Disable repository-configured fsmonitor on the fixed Git metadata queries and
qualify a configured executable sentinel, so exclusion checks cannot implicitly
run a user helper. Sanitizing inherited Git variables alone does not override
repository-local configuration.

2026-10-02 UTC qualification refinement: a partial local-exclude append can turn
the intended backup-only pattern into `/.factory`, silently hiding unrelated
runtime files. Preserve narrow ignore semantics even on failure: stage an inert
comment, sync and read back the complete line, then activate its first byte and
sync/read back again. Require a real Git negative control before correction;
incomplete inert evidence may remain, but a broader active rule may not.

PR #118 review refinement, 2026-10-03 UTC: an active local rule surviving a sync
failure is visible evidence, not evidence of durable exclusion. Every creation
and exact reuse must establish the canonical narrow local rule, sync/read back
its validated file and sync `.git/info` before writing backup storage, including
retries and installations already ignored by broader or project rules. Preserve
all existing patterns, incomplete sets and active originals. Add fault regressions
for activation-file and parent-directory sync failures and repeated retry errors.

Preserve legacy operand ownership during dispatch: detached `--source` and
`--ref` values may literally equal the new marker. Only an independent marker
claims creation mode. Exercise explicit wrong confirmation with a correct
environment digest. Qualify the intended private Git fixture modes explicitly
instead of weakening the writer to accommodate inherited creation permissions.
The existing milestone and source-progress denominator remain unchanged.

## Decision 91 (2026-10-03 UTC): plan controlled recovery restoration safely

After merged durable-creation PR #118, implement ADR-0092 as a read-only
restoration prerequisite. Compare only one strict set's selected six-catalog
references against current installed paths, preserve later edits and distinguish
missing candidates from conflicts. Retain metadata/identity validation through
the whole observation and report deterministic ownership, quiescence,
compatibility and activation blockers. Existing recovery manifests are integrity
evidence, not reverse migration ownership; current locks cannot exclude an old
process paused before admission. Therefore active restoration remains gated.
No writes, probes, history mutation, Git changes or legacy execution are allowed.
Preserve creation/preview dispatch and literal legacy option operands. The source
progress denominator remains 30; merged PR #118 earns 60.0%, and this prerequisite
earns no additional controlled-restoration milestone credit.

2026-10-03 UTC review refinement: a changed installed observation must not mark
an otherwise intact backup unsafe. Discard the transient restoration plan and
report one fixed changed-observations diagnostic; preserve assessment/close
failure status-1 precedence. Static recovery exceptions retain their existing
bounded report. Require RED attribution regressions before source correction.

PR #119 review refinement: preserve an already observed assessment error during
the retained installed observer's own ancestry recheck, including a same-read
failure and ancestor replacement. The planner must discard the report with
status 1; successful changed observations remain status 2. Keep the unpinned
historical observer's unsafe classification unchanged. Require a failing
same-observation regression and an explicit historical compatibility control.

Use the production recovery Run entry in planning fault specifications and
remove the new test-only exported wrapper. Shared dispatch already owns the
signal context; do not maintain a second exported entry solely for tests.
## Decision 92 (2026-10-03 UTC): guard cooperating runtime transitions

Adopt ADR-0093 before implementation. Budget preflight precedes ledger locking,
so a shared permanent runtime transition flock must cover preflight through
terminal publication in both Go and legacy controllers. Durable activity
markers survive parent death and remain when child ownership or publication is
uncertain; future exclusive acquisition must refuse rather than infer exit.

Read-only and initially blocked commands remain read-only. Ship the temporary
Python protocol shim through legacy init/upgrade and Go init source inventories;
keep the restricted authenticated binary bundle unchanged. This prerequisite
does not authorize activation, restoration, pruning or unbridged legacy cleanup.
See [ADR 0093](adr/0093-runtime-transition-guard.md) and
specs/001-go-runtime-conversion.md:132.

Implementation refinement, before the help-probe correction: legacy help waits
for its leader through `subprocess.run` without owning a process group. Require
independent descendant RED, then supervised bounded help cleanup before it can
authorize harmless marker removal; typed unconfirmed ownership retains evidence.
This is an explicit unsafe-baseline correction under FR-028, not a new model call.

Further refinement before snapshot correction: independent real public manual
loop diagnostics in both Go and legacy scripts returned successful terminal
checkpoints with empty activity while a snapshot Git helper descendant survived.
Require failing acceptance coverage and reuse supervised command/probe cleanup
for execution snapshot helpers, including successful leaders, before removing
their guard evidence.

2026-10-04 UTC, before the compound-error correction: independent actual-module
fault injection observed guard-close failure replace typed unconfirmed preflight
ownership, dropping its PID and loop uncertainty. Preserve the original direct
error type/PID and report cleanup failure through one shared legacy release
helper; retain the activity marker. Ordinary success plus cleanup failure must
still fail rather than hide the cleanup error.

2026-10-04 UTC, before hosted-review corrections: Go signal acknowledgement plus
leader reaping does not establish owned-group disappearance. Require bounded
absence confirmation in the shared supervisor, within existing cleanup limits,
and a real ready-descendant RED before correction. Preserve typed ownership/PID
on remaining or uninspectable groups. A compound Go loop guard-close failure
must also preserve checkpoint PublicationError/MayHaveCommitted in an error chain;
qualify through an independent compound regression. See ADR 0093's Go refinement.

Qualification clarification, 2026-10-04 UTC: bounded group inspection may retry
non-absence observations within the existing cleanup deadline. Success requires
a later explicit ESRCH before expiry; no permission or inspection error is
absence evidence. Persistent errors and remaining groups retain typed ownership.

## Decision 93 (2026-10-04 UTC): derive restoration from live publication ownership

Adopt ADR 0094 before source changes. An imported v1 reference set cannot prove
that the factory changed a destination. Build a replacement-only live component
whose opaque ownership handle comes from an actual qualified publication. Fresh
exact consent and an inert checked original remain separate inputs; the handle
may restore only its own unchanged after-inode/content/mode under the same
exclusive guard. No new public rollback or activation command is enabled.

Durable fixed pending evidence precedes active mutation. Cooperating Go/Python
guards refuse any such evidence; unfinished close or crash preserves it. Only a
checked durable reversal can clear the exact owned pending entry. Join cleanup
errors without losing primary publication uncertainty. Future consumers retain
target/state/activation and unbridged-quiescence obligations. See
[ADR 0094](adr/0094-live-publication-restoration.md).

Define the remaining backup/rollback third before implementation as three equal
source deliverables: live restoration core, durable forward/reverse lifecycle,
and public compatibility integration. The fixed denominator remains 30; only
the first can earn 1/9 package after qualification and merge, moving 60.0% to
60.4%. This does not close installed rollback or release acceptance.

Pre-implementation clarification: preserve the trusted quiescent namespace
boundary of ADR 0091. Rechecks do not provide atomic compare-and-swap against
hostile same-user writes. Distinguish missing-API compile RED from subsequent
independent runtime RED on interface-only unsupported stubs before behavior.

Before source, explicitly make the live engine filesystem-only: no Git queries,
native probes or subprocesses. Inspect and re-sync existing saved data; do not
reuse creation's Git orchestration. Independent process sentinels start after
fixture backup creation and cover the component's complete lifetime.

Before the prepared-descriptor cleanup correction: the independent paired
actual opened-stage control observed unsafe mode plus actual close/EIO lose
the operational close failure and return refusal status 2. Report operational
status 1 while preserving the safe refusal and pending evidence; keep the
confirmed-close control at status 2. Reuse a private per-operation boundary,
not a forged identity or exported test wrapper. See ADR 0094's refinement.

Before the incomplete-close diagnostic correction: a distinct prepared-abort
control observed actual pending unlink followed by parent-sync EIO, with the
original durably unchanged. Close incorrectly claimed the absent evidence was
retained. Require neutral incomplete-operation wording and local inspection;
the applied-operation control masks the inner wording and was not a diagnostic
RED. Keep all checked durability, ownership and retry requirements unchanged.

Before the live-handle alias correction: an independent actual external API
value copy before first lifecycle use let alias Restore report success and
clear pending while the original handle's named replacement remained active.
Move lifecycle phase, mutex and owned resources behind one private shared state
pointer so legitimate aliases cannot fork authority or cleanup. Refuse nil/zero
handles and retain every actual after-image/durability check. Observe the direct
value-copy regression GREEN; a no-copy prose convention is insufficient.

Before the post-rename observation correction, 2026-10-04 UTC: four independent
evaluator controls performed actual forward/reverse renames and successful
named-stat calls, then reported one-time EIO for target or parent observations
without changing the filesystem. Restore subsequently rejected the unchanged
owned inode after the injected fault cleared. Retain the prepared candidate and
direction before fallible adoption, then reconcile its actual named identity,
complete mode and bytes under the retained guard before checking stale pins.
Reverse retries finish durability without another rename; foreign edits and
changed inputs remain preserved conflicts. Keep private observation boundaries
per operation with actual defaults, not global fault state or imported authority.
See ADR 0094's post-rename observation refinement. This is injected source-test
evidence, not a released incident or spontaneous OS error.

Before the observation-status correction: expanded actual controls passed their
preservation and exact resource/flock release assertions before finding four
status mismatches. Forward/reverse repeated parent EIO returned refusal 2 instead
of operational 1; forward/reverse actual deletion returned operational 1 instead
of conflict 2. Reuse existing assessment classification for observation errors
while retaining refusal for changed metadata. Keep candidate ownership, retry,
typed uncertainty, pending preservation and safe diagnostics unchanged. The
existing status contract remains ADR 0091:56; this grants no new recovery action.

Before the retained storage observation correction, 2026-10-04 UTC: the latest
advisory review identified ordinary writer checks reporting observation EIO as
refusal 2. Two independent actual named-stat-then-EIO controls confirmed this
after candidate promotion and during explicit restoration; preservation, later
checked restoration and exact resource/flock release passed before the status
assertions failed. Split observation errors from metadata mismatches in all
retained writer checks and reuse existing assessment classification. Ordinary
I/O remains operational 1; missing/unsafe names and actual metadata conflicts
remain refusal 2. Keep ownership, cancellation, mutation and retry rules intact.
See ADR 0094's retained storage observation refinement; no new authority is added.

Before the closed pending observation correction, 2026-10-04 UTC: an independent
actual-sync, actual-close and named-stat-then-EIO control completed preservation,
explicit retry without another rename and exact resource/flock release before
its status assertion failed with refusal 2 instead of operational 1. Apply the
same observation classifier to the named pending recheck after its descriptor
closes. Keep missing/unsafe names and actual ownership or metadata conflicts as
refusals, with original durability and explicit retry unchanged. See ADR 0094's
closed pending observation refinement; this grants no additional cleanup action.

## Decision 94 (2026-10-04 UTC): durable live completion and inert records

After merged PR #121, implement ADR 0095's R2.1 source slice. Add durable live
forward Finish and journaled reverse completion while preserving opaque actual
ownership, the permanent exclusive guard and the fixed pending barrier. Keep
records outside immutable v1 sets in a reserved inert namespace under the
already-excluded backup root; qualify its actual Git exclusion/index state before
writing. Record retries use actual retained candidate ownership, not local JSON
as permission. Restart inspection remains read-only with every authority false.

Qualified recovery after interruption is R2.2, with a fresh capability and known
after-image/compatible-state contract; it is not silently credited to journal
inspection. Divide R2 into those two equal deliverables before implementation.
The fixed 30-package denominator remains; merged PR #121 earns 60.4%, and only
qualified/merged R2.1 can earn 60.6%. This source slice enables no public rollback,
installer/default cutover, legacy retirement, retention or release readiness.
Use independent outside-in Ginkgo/Gomega RED before code, shared Go storage and
staging primitives, and verified review-diamond findings. No new dependency or
paid/background invocation is authorized.

Before implementation, constructor ordering refinement: ADR 0095 requires the
actual durable pending barrier before any read-only Git subprocess. Exclusive
guard ownership alone has no durable activity entry, and the existing supervisor
can report unconfirmed query-group ownership. A failed constructor preserves
pending before releasing its guard, including before target mutation. Only inert
filesystem occupancy preflight may precede pending; it launches no process.

Before implementation, exclusion durability refinement: reuse ADR 0091's exact
local `/.factory/backups/` rule invariant without changing ignore files. Pin,
read back and sync the existing rule-bearing exclude file and `.git/info`, then
confirm effective ignoring and untracked journal paths before any record write.
Refuse a missing canonical rule even if a broader project ignore currently hides
the path. Query visibility alone cannot establish durable recovery exclusion.

Before implementation, query ownership refinement: the new constructor must
preserve the supervisor's actual PID and typed native ownership uncertainty in
its returned error, including cancellation. A generic local-Git diagnostic may
not erase that owned state. The pending barrier remains independent evidence
blocking admission; it does not imply that the query group has exited.

Documentation reconciliation, 2026-10-04 UTC: the current source specification
already resolves Q2 platform scope and Q3 artifact trust at
specs/001-go-runtime-conversion.md:481 and
specs/001-go-runtime-conversion.md:482. Correct the older compatibility inventory
wording; actual platform/authentication qualification remains pending, while
specs/001-go-runtime-conversion.md:484 still leaves detailed Q5 pilot criteria
open. Existing approvals are not additional unfinished approval tasks.

Before required-record parser correction, 2026-10-04 UTC: two independent
actual empty-replacement records passed their valid baseline, then inspection
incorrectly accepted an omitted required `after.bytes` field or JSON null.
Preservation and false-authority checks passed before status assertions failed.
Clarify ADR 0095's closed shape: all declared top-level/nested keys are required,
including nullable identity keys; only phase-eligible identity values may be
null. Reject missing fields and null required scalars without changing v1 sets,
inspection authority, live ownership or pending rules. This is source-test
evidence, not a released incident.

Before record-count admission correction, 2026-10-04 UTC: independent correctness
and security controls both observed 63 valid records admit record 64, but 64
valid records incorrectly admit record 65. Namespace validation had exhausted
the retained directory cursor before the admission read. ADR 0095 now explicitly
requires complete bounded counting independent of cursor state, preserving pins
and revalidation rather than weakening the separate 64-record bound. A persistent
independent paired regression must precede correction. Active originals and prior
records remained preserved; this is source-test evidence, not a released incident.

Before inspection-precedence correction, 2026-10-04 UTC: independent reviewer
and persistent spec-writer controls observed real-read/EIO status 1 being reduced
to status 2 after actual record-mode invalidation. The no-invalidation EIO and
metadata-only refusal controls passed. Refine ADR 0095: discard invalid rows and
keep authority false while preserving previously observed I/O priority in the
operation and report Status. Metadata-only conflicts remain refusal 2. This
changes no mutation, restoration or cleanup authority.

Before terminal-direction admission correction, 2026-10-04 UTC: independent
security and verifier controls observed unapplied durable Restore select reverse,
perform a real original-file sync and report EIO, then Apply incorrectly publish
forward. The completed-abort no-mutation control passed. Refine ADR 0095's live
direction invariant explicitly for Apply: refuse new forward work after any
valid terminal direction is latched, preserving explicit chosen-direction retry,
non-latching invalid Finish and legacy journal-free behavior. A persistent
independent regression must precede correction.

Before late Copilot review corrections, 2026-10-04 UTC: review threads
4179354651, 4179354694 and 4179354727 identify accepted root spelling being
compared directly with Git's absolute output, operational errors first observed
in final metadata checks being collapsed into boolean conflicts, and shared
recovery inspection erasing earlier record-read I/O after invalidation. These
claims are under independent runtime qualification; no correction is claimed yet.
Refine ADR 0095 before regression and implementation: normalize only a qualified
no-follow root, retain final metadata failure classification, and preserve I/O
priority while discarding unsafe recovery/publication observations. Private fault
collaborators retain real syscall execution and production defaults. Persistent
independent runtime RED must precede behavior correction. This adds no restart,
restoration, activation, retention or pruning authority.

Independent late-review qualification, 2026-10-04 UTC, before behavioral
correction: actual local Git controls accepted a canonical absolute root but
refused both `.` and an absolute trailing separator after durable pending;
the originals remained unchanged. A real record read followed by reported EIO
returned status 1 alone, but an actual mode mutation reduced it to status 2.
The root/read run selected five cases: two passed and three failed (package
2.038s). Six separate final-only controls covered both inspectors and root
Fstat, record Fstat and record Fstatat. Each performed a successful real syscall
before reporting one injected EIO; preservation, discarded rows, closure and
false authority passed before status 1 assertions failed (six failed, package
2.498s). These are injected source-test observations, not kernel EIO or released
incidents. Narrow private collaborator wiring precedes persistent author RED;
ordinary default behavior and error classification are intentionally unchanged
until those regressions fail.

## Decision 95 (2026-10-04 UTC): grant fresh interrupted publication recovery

After user-merged PR #122 (`0e3c1fce946a0f303743e52861bec7e530ffd44f`), implement
R2.2 under [ADR 0096](adr/0096-interrupted-publication-recovery.md). Independent
correctness/security source review refined the contract before code: existing
exclusive recovery controls, explicit operator quiescence affirmation, independent
known after-reference, actual compatible G2 state and fresh consent constrain a
new capability. Local journals cannot recreate historical authority or authenticate
self-consistent prior forgery. Preserve ordinary pending admission barriers.

The bounded phase matrix finishes an already published image, restores its checked
original or aborts a prepared operation. It does not replay a forward replacement
from the original. Retained budget PIDs need recorded exit evidence; retained loop
process PIDs block. Prepared candidate ctime is descriptive across rename, while
complete current identity is bound by fresh consent and subsequent revalidation.

Independent outside-in runtime RED precedes behavior. Public rollback, complete
installer/cutover, cleanup/retention and release qualification remain pending.
The fixed 30-package source plan reports 60.6% merged; only qualified and merged
R2.2 earns 60.7%. This decision records intended work, not completed qualification.

R2.2 independent qualification sequence before behavior: the actual external client
first failed compilation on the missing API (four cases, zero passed). After the
interface-only unsupported source snapshot, it compiled and completed actual owner
SIGKILL setup, then failed all four runtime recovery controls.

```text
go test -v ./acceptance -run '^TestAcceptance$' -ginkgo.focus 'Interrupted recovery compiled client core' -ginkgo.no-color -count=1
Ran 4 of 2498 Specs in 4.904 seconds
FAIL! -- 0 Passed | 4 Failed
FAIL github.com/anoop2811/software-factory-template/acceptance 5.563s

go test -v ./acceptance -run '^TestAcceptance$' -ginkgo.focus 'Interrupted recovery compiled client core' -ginkgo.no-color -count=1 -ginkgo.succinct
Ran 4 of 2498 Specs in 5.821 seconds
FAIL! -- 0 Passed | 4 Failed
FAIL github.com/anoop2811/software-factory-template/acceptance 6.345s

go test -v ./internal/budget ./internal/loop ./internal/transition -ginkgo.focus 'Interrupted recovery' -ginkgo.no-color -count=1
Budget: 0 Passed | 7 Failed; package 0.777s
Loop: 0 Passed | 8 Failed; package 0.445s
Transition: 12 Passed | 2 Failed; package 1.044s
```

The independent spec-writer ran these with its explicit role, the qualified
interpreter/tool PATH and temporary Go cache; external clients were race-built.
The first two outputs were captured directly by the tool. The component output
was logged to /private/tmp/factory-r22-component-red.log and read back. Twelve
refusal-only guard controls passed unsupported stubs; the two real grant/close
controls failed, preventing a vacuous qualification claim. An initial missing-Go
PATH invocation and a new-test Ginkgo import collision were evaluator issues,
corrected before these runs without changing production behavior or assertions.
This is RED evidence, not completed implementation or release qualification.

The independent assessment evaluator was tightened before qualification: displaced
record/pending inodes are retained outside the inspected namespace, and fresh
eligible proposals precede stale-consent refusal controls. This isolates changed
consent from an unrelated unknown-name blocker. A terminal crash witness also
now permits the constructor's initial publication-directory sync before its JSON
slot exists; it still requires the actual terminal record and real directory sync
before acknowledging the target kill boundary. These are evaluator corrections,
not product defects or relaxed assertions. Broadened crash/fault cases do not
count as isolated production RED while an earlier unsupported API blocks them.

Root independently reran the helper/guard race qualification on 2026-10-04 UTC
and read back /private/tmp/factory-r22-component-green.log:

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -v ./internal/budget ./internal/loop ./internal/transition -ginkgo.no-color -ginkgo.succinct
Budget: 58/58 SUCCESS! 6.330724583s; package 8.445s
Loop: 90/90 SUCCESS! 10.172179334s; package 11.754s
Transition: 61/61 SUCCESS! 349.934083ms; package 2.175s
```

These include the original 51/82/47 and new 7/8/14 cases. This qualifies only
the helper/guard stage; the recovery engine and crash/fault checks remain pending.

Independent correctness review isolated a recovery-only activity gap. Its real
empty ReadDir ran under a proven held permanent exclusive flock; the evaluator
then created one real retained activity file before acquisition returned. The
guard returned, Check and Close succeeded, and the entry remained. The same
pair without that creation passed. Root read the overlay, raw output and source
and retained this finding against ADR 0096's acquisition contract; ordinary guard
behavior is outside this correction. The intended stable-empty-directory
refinement was committed before the independent author persists RED and before
implementation changes.

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -count=1 -timeout=120s -overlay=/private/tmp/factory-r22-guard-verifier-_e0yilgk/overlay.json -v ./internal/transition -ginkgo.focus='Reviewer interrupted recovery late activity admission' -ginkgo.no-color -ginkgo.v
actual empty_ReadDir_before_marker=true held_permanent_EX=true late_activity=true returned_guard=true Check=<nil> Close=<nil> preserved_entries=1 primary=<nil>
Ran 2 of 63 Specs in 0.010 seconds
FAIL! -- 1 Passed | 1 Failed
FAIL github.com/anoop2811/software-factory-template/internal/transition 0.524s
```

Raw output: /private/tmp/factory-r22-guard-verifier-_e0yilgk/qualification.log.
This is an actual mutation scheduled by a source-test collaborator, not evidence
of a released incident. A separate missing-errno hypothesis was refuted: the safe
typed guard cause is classified by assessment's existing errno policy, so an
explicit Conflict=false does not itself imply operational status 1.

Two persistent Git-refusal controls then isolated a constructor cleanup defect.
Each first granted against valid Git, later reached real supervised Git with an
eligible fresh proposal, preserved existing pending/journal/current/index/ignore
bytes and closed nonempty captured descriptors plus the actual flock. Missing
exact local exclusion and a force-tracked selected record both ended with status
1 rather than the required refusal 2. Root read the independent tests and log.
ADR 0096 now distinguishes failed-constructor borrowed evidence from incomplete
returned-capability reporting before correction.

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -v ./internal/assessment -run '^TestAssessment$' -ginkgo.focus 'Interrupted recovery qualified Git refusal status' -ginkgo.no-color -count=1
Ran 2 of 273 Specs in 1.012 seconds
FAIL! -- 0 Passed | 2 Failed
FAIL github.com/anoop2811/software-factory-template/internal/assessment 1.547s
```

Raw output: /private/tmp/factory-r22-git-refusal-red.log. Independent late-activity
controls also persisted: three selected, one passed and two failed (package
0.508s), including actual marker creation after grant before Check. A separate
directory-Stat taxonomy concern remains unqualified. Its private native-default
observation seam is specified before wiring; no kernel error or correction is
claimed until independently scheduled native operations reach property RED.

The private native-default Stat seam then isolated four operational-status
regressions. Each active/record-directory root.Stat or retained file.Stat actually
succeeded before one reported EIO. Paired eligible grants, nonempty descriptor
closure, actual os.Root closure, unchanged tree/pending and real flock release
passed before the final status assertion received 2 instead of 1. Root read the
tests and raw log before authorizing the classification correction already
specified in ADR 0096.

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -v ./internal/assessment -run '^TestAssessment$' -ginkgo.focus 'Interrupted recovery qualified metadata error status' -ginkgo.no-color -count=1
Ran 4 of 277 Specs in 1.673 seconds
FAIL! -- 0 Passed | 4 Failed
FAIL github.com/anoop2811/software-factory-template/internal/assessment 2.174s
```

Raw output: /private/tmp/factory-r22-stat-error-red.log. This is real native
observation followed by an injected report, not kernel EIO or a released incident.

The inherited writer's initial named-directory/file classification was separately
isolated through its existing private collaborator. Six paired proposal/grant
cases performed successful real named observations of .factory, pending and the
selected current file before one reported EIO. Eligible baselines, complete
preservation, nonempty descriptor closure and actual flock release passed before
the final status assertion received 2 instead of 1. Root read the tests and log;
reuse the existing errno policy in the shared helper before any correction,
retaining ordinary missing/unsafe refusals and requalifying existing write paths.

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -v ./internal/assessment -run '^TestAssessment$' -ginkgo.focus 'Interrupted recovery qualified named observation error status' -ginkgo.no-color -count=1
Ran 6 of 283 Specs in 2.366 seconds
FAIL! -- 0 Passed | 6 Failed
FAIL github.com/anoop2811/software-factory-template/internal/assessment 2.839s
```

Raw output: /private/tmp/factory-r22-named-error-red.log. This qualifies the
initial lookup error path only; it does not claim a native kernel error.

Further independent review on 2026-10-05 UTC isolated two compound boundaries.
An actual late activity file made Begin refuse, while Guard.Close detected a
validation conflict and successfully released all descriptors/flock. Shared
cleanup nevertheless manufactured status 1. The paired overlay selected two:
one passed and one failed (package 1.163s); root and independent security review
read the actual probe/log and retained the finding. A second overlay displaced
the qualified catalog file before real confined Openat, with separate native
ENOENT and ELOOP outcomes. Both preserved all post-change evidence and closed
actual descriptors/flock, then reported 1 instead of 2. Its three selected cases
had one pass and two failures (package 2.050s). These are actual filesystem
changes and errno observations, not kernel-error injection or released incidents.

Evidence remains in /private/tmp/factory-r22-constructor-late-6hl7tzaw,
qualification.log and open-qualification.log. ADR 0096 specifies guard-conflict
versus real-cleanup precedence across compound errors and existing-policy Openat
classification before persistent independent RED and implementation correction.
The private native-default guard-close seam must retain the old behavior until
its independent real-close-then-reported-error control qualifies precedence.

Exact independent review commands for those retained outputs:

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -count=1 -timeout=120s -overlay=/private/tmp/factory-r22-constructor-late-6hl7tzaw/overlay.json -v ./internal/assessment -ginkgo.focus='Reviewer interrupted constructor late evidence status' -ginkgo.no-color -ginkgo.v
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -count=1 -timeout=120s -overlay=/private/tmp/factory-r22-constructor-late-6hl7tzaw/open_overlay.json -v ./internal/assessment -ginkgo.focus='Reviewer interrupted actual open conflict status' -ginkgo.no-color -ginkgo.v
```

Root independently read the second actual probe and native-errno output and
retained it against the existing missing/unsafe-evidence contract. Executable
overlay files are evaluator inputs, not production replacements or shipped tests.

The independent author then persisted eight unchanged cleanup/open controls.
Eligible controls and actual Guard.Close followed by one reported EIO passed.
Late activity with successful native cleanup, and real file/catalog-directory
disappearance or symlink substitution before Openat, failed only their final
status assertion after native errno, preservation and resource-release checks.
Root read the actual log before authorizing the bounded shared-policy correction.

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -v ./internal/assessment -run '^TestAssessment$' -ginkgo.focus 'Interrupted recovery qualified (constructor late activity|confined open conflict) status' -ginkgo.no-color -count=1
Ran 8 of 301 Specs in 3.236 seconds
FAIL! -- 3 Passed | 5 Failed
FAIL github.com/anoop2811/software-factory-template/internal/assessment 3.855s
```

Raw output: /private/tmp/factory-r22-close-open-red.log. Compound operational
cleanup precedence already passed before correction and must remain unchanged.

The independent test set is frozen at 105 runnable criteria plus one
subprocess-only witness across five new files; no baseline tests changed.
Final source-qualified affected race output was read back on 2026-10-05 UTC:

```text
rtk proxy env FACTORY_AGENT_ROLE=implementer GOCACHE=/private/tmp/factory-durable-recovery-go-cache PATH="/var/folders/83/yj7qqyt551xbbpvm54tqkcbw0000gn/T/factory-pr113-python-_gp80gpr/venv/bin:$PATH" go test -race -v ./internal/assessment ./internal/budget ./internal/loop ./internal/transition -ginkgo.no-color -ginkgo.succinct
Assessment: 300 Passed | 1 intentional child-witness skip; package 64.844s
Budget: 58/58 SUCCESS! 6.784260875s; package 8.568s
Loop: 90/90 SUCCESS! 12.163744417s; package 14.848s
Transition: 64/64 SUCCESS! 525.79725ms; package 2.664s
```

Raw output: /private/tmp/factory-r22-implementer-final-affected-race.log.
The independent author separately reran the final eight cleanup/open controls
(eight passed, package 5.728s) and eight real compiled clients with race and
qualified Python admission (eight passed, package 13.100s). Native operation
faults and actual SIGKILL remain source-process evidence, not power-loss proof.
Canonical all-package lint independently returned `0 issues.`:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GOLANGCI_LINT_CACHE=/private/tmp/factory-durable-recovery-lint-cache /private/tmp/factory-quality-tools/golangci-lint run --config packs/go/.golangci.yml ./...
0 issues.
```

Raw output: /private/tmp/factory-r22-pack-lint-qualified.log. One explained
function-level errorlint exception preserves actual-node error-tree traversal;
first-match errors.As would skip a joined operational sibling. No behavior was
changed for that annotation. Independent correctness/security/test rechecks
reported no surviving findings on eight source and five test hashes. Root
subsequently proved exactly three citation-only comment corrections by restoring
their old text in memory and matching the reviewed SHA256 values.

The full repository/local Go gate and hosted qualification are still separate
pending checks at this recorded checkpoint. No merged credit or release claim.

Post-submission qualification on 2026-10-05 UTC identified an evaluator-only
confinement issue. Hosted Linux at PR #123 head 30e59a5 passed the complete race
suite (acceptance 422.821s; assessment 15.285s), then canonical lint reported
G703 at unchanged publication_test.go:29. The new subprocess witness supplies
its parent-created root and request through environment data; its setup helper
read the selected journal through the older unconstrained fixture reader.
The independent author reproduced that same lint finding without edits:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOOS=linux GOARCH=amd64 GOCACHE=/private/tmp/factory-durable-recovery-go-cache GOLANGCI_LINT_CACHE=/private/tmp/factory-durable-recovery-linux-lint-cache /private/tmp/factory-quality-tools/golangci-lint run --config packs/go/.golangci.yml ./internal/assessment
internal/assessment/publication_test.go:29:26: G703: Path traversal via taint analysis (gosec)
1 issues:
* gosec: 1
```

Root read /private/tmp/factory-r22-linux-lint-red-local.log before authorizing
the correction. Confine only the new evaluator helper's selected-journal read
through os.OpenRoot and Root.ReadFile, with checked closure. Preserve the actual
request/record selection, bytes, reference, all behavioral assertions and native
fault/crash controls. Do not edit the baseline helper, suppress the rule, change
production behavior or add a dependency. Requalify affected independent cases
and canonical Linux lint before freezing the evaluator again.

The stronger local invocation with FACTORY_CLI_TEST_RACE=1 reached its existing
30-minute whole-suite allowance while executing the unchanged doctor unsafe-
input matrix. All internal packages passed, but the acceptance package timed out
at 1800.503s and make exited 2. This is not a green full invocation, nor evidence
that the doctor case itself hung. Hosted suite qualification and remaining local
quality checks must be reported separately; no assertion or operation deadline
is relaxed to hide that result.

The confined evaluator correction then passed canonical all-package Linux lint
(`0 issues.`; /private/tmp/factory-r22-linux-lint-corrected.log). Independent
focused race requalification retained all 105 runnable criteria: assessment 65
passed (package 27.324s), budget seven (1.741s), loop eight (2.039s), transition
17 (2.434s), and eight actual compiled clients with child race (10.883s). Root
read those outputs in factory-r22-evaluator-correction-components.log and
factory-r22-evaluator-correction-external.log. Independent review checked the
exact +12/-1 test-helper diff and found no changed assertions, reference bytes,
request selection or production behavior. The other four new test files and all
eight source files retain their frozen hashes.

Hosted advisory concerns about existing shared writer consumers were also
qualified independently without changing shipped tests or code:

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -count=1 -timeout=120s -overlay=/private/tmp/factory-pr123-ordinary-consumer-xk6zabxc/overlay.json -v ./internal/assessment -ginkgo.focus='Reviewer PR123 ordinary publication shared writer qualification' -ginkgo.no-color -ginkgo.v
Ran 9 of 310 Specs in 0.328 seconds
SUCCESS! -- 9 Passed | 0 Failed | 0 Pending | 301 Skipped
ok github.com/anoop2811/software-factory-template/internal/assessment 1.686s
```

The positive ordinary abort, four actual named/open operations followed by
reported EIO, and four native disappearance/symlink opens qualified status 1/2
after immutable-fixture, descriptor and flock checks. Root read the actual
qualification.log; executable evaluator overlays were then removed. Full-source
review refuted the missing default-method, history-validation, inventory-overflow
and pending-emptiness claims; optional fixture diagnostics do not alter authority.

For a separate local full-gate rerun, retain both outer and child race
instrumentation and the same 30-minute suite allowance, using
GORACE=atexit_sleep_ms=0 as already used in the acceptance fixture environments.
This changes the race runtime's exit pause, not factory deadlines or assertions.
The authoritative Go race-detector options document describes the default
1000-millisecond main-goroutine exit pause: https://go.dev/doc/articles/race_detector
(fetched 2026-10-05 UTC). The earlier timeout remains an observed failed invocation;
the new invocation must produce its own result. Hosted qualification remains
pending on the next submitted evaluator revision.

Copilot thread PRRT_kwDOTa7EQ86o45TV (comment 4180316394 on PR #123)
identified another composition boundary: failed Begin joins cleanup before its
primary error, while ErrorStatus selects the first Failure. Source review confirms
that a cleanup conflict can precede a primary operational error or cancellation.
Apply ADR 0096's constructor/cleanup refinement before tests and code: operational
precedence covers both trees, both causes remain reachable, conflict-only remains
status 2 and cleanup preserves evidence while releasing owned resources. Reuse
the existing complete-tree classification; do not change global ErrorStatus,
ordinary Close semantics, authority, deadlines or dependencies. Independent
runtime RED, correction and requalification remain pending at this checkpoint.

Independent reviewer reproduction then reached the real exclusive flock, native
Root.Stat, actual late activity and native Guard.Close. Captured descriptor/root
closure, raw flock reacquisition and complete fixture/pending preservation passed
before the final status assertion. Native Stat followed by reported EIO and native
cancellation each returned status 2 instead of 1 when paired with cleanup conflict;
their clean counterparts and eligible constructor passed. Root read the RED log:

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -count=1 -timeout=120s -overlay=/private/tmp/factory-pr123-constructor-priority-cbhpn_nh/overlay.json -v ./internal/assessment -ginkgo.focus='Reviewer PR123 failed constructor operational precedence' -ginkgo.no-color -ginkgo.v
Ran 5 of 306 Specs in 1.995 seconds
FAIL! -- 3 Passed | 2 Failed | 0 Pending | 301 Skipped
FAIL github.com/anoop2811/software-factory-template/internal/assessment 2.820s
```

The EIO compound tree contained Failure codes [2, 1]; cancellation remained
reachable through errors.Is despite the wrong status. This verifies the reported
composition defect at source-test level, not a released customer incident.
Independent persistent regressions and production correction remain pending.

The independent spec-writer then added ten persistent Ginkgo/Gomega cases without
editing production or existing assertions. Four compound cases failed only the
final status check: observation EIO, cancellation, reported typed query uncertainty
and query uncertainty plus cancellation, each with actual activity-conflict cleanup.
The six eligible/clean-primary/conflict-only/operational-cleanup controls passed.
Actual supervised queries exited and were reaped before reported uncertainty;
no surviving-process claim is made. Both original cancellation and exact typed
ownership pointer/PID remained reachable, and preservation/closure checks passed
before status. Root read factory-pr123-constructor-composition-red.log:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -v ./internal/assessment -run '^TestAssessment$' -ginkgo.focus 'Interrupted recovery failed constructor error composition' -ginkgo.no-color -count=1
Ran 10 of 311 Specs in 3.936 seconds
FAIL! -- 6 Passed | 4 Failed | 0 Pending | 301 Skipped
FAIL github.com/anoop2811/software-factory-template/internal/assessment 4.471s
```

The evaluator is frozen at SHA256
e2b0e8c23570d689aa079f301e257c46ff098bfd83a6e879da5300c1f511cd25.
Authorize only the private failed-Begin composition correction in the production
file, reusing complete-tree operational classification and retaining both branches.
The implementation role may not edit the evaluator.

The production correction changed only failed Begin's defer: close resources once
outside cancellation, classify both complete error trees, prepend one safe status-1
Failure when either is operational, and join both original branches. Shared
ErrorStatus, ordinary Close, evidence mutation and authority are unchanged.
The frozen independent evaluator passed without edits after that correction:

```text
rtk proxy env FACTORY_AGENT_ROLE=implementer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -v ./internal/assessment -ginkgo.focus='Interrupted recovery failed constructor error composition' -ginkgo.no-color
Ran 10 of 311 Specs in 3.776 seconds
SUCCESS! -- 10 Passed | 0 Failed | 0 Pending | 301 Skipped
ok github.com/anoop2811/software-factory-template/internal/assessment 5.509s
```

Root read factory-pr123-constructor-composition-green.log. The reviewer's unchanged
five-case overlay also passed (5 Passed, 0 Failed, package 3.512s); both former
compound failures now return 1 while original cancellation/Failure branches remain
reachable. Correctness, security and independent test-methodology review found
no surviving findings in the narrow correction. The source/test hashes remained
6ff9c16de37506a28454ed0194360520ad0485770a6d2efbb5ed83cf9766b4cd and
e2b0e8c23570d689aa079f301e257c46ff098bfd83a6e879da5300c1f511cd25.

Root's affected-package and full-source quality checks returned exit 0. The
runner supplied FACTORY_AGENT_ROLE=reviewer, the existing GOCACHE and lint cache,
and prefixed PATH with /private/tmp/factory-quality-tools; child argv below is
recorded exactly. The separate Linux invocation set its own environment:

```text
rtk proxy go test -race -count=1 -timeout=10m -v ./internal/assessment ./internal/budget ./internal/loop ./internal/transition -ginkgo.no-color -ginkgo.succinct
ok github.com/anoop2811/software-factory-template/internal/assessment 64.895s
ok github.com/anoop2811/software-factory-template/internal/budget 8.430s
ok github.com/anoop2811/software-factory-template/internal/loop 13.331s
ok github.com/anoop2811/software-factory-template/internal/transition 2.811s
rtk proxy go vet ./...
(exit 0, no output)
rtk proxy golangci-lint run --config packs/go/.golangci.yml ./...
0 issues.
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOOS=linux GOARCH=amd64 GOCACHE=/private/tmp/factory-durable-recovery-go-cache GOLANGCI_LINT_CACHE=/private/tmp/factory-durable-recovery-linux-lint-cache /private/tmp/factory-quality-tools/golangci-lint run --config packs/go/.golangci.yml ./...
0 issues.
rtk proxy gosec ./...
Issues : 0
rtk proxy govulncheck ./...
No vulnerabilities found.
```

The four suites ran 522 passing criteria plus the intentionally skipped
subprocess-only witness. Root read the actual factory-pr123-copilot quality logs.
Ginkgo, workflow, shared-script, hook-existence and pending-lesson checks passed;
citation-lint skips because no prefix is configured, so ADR line citations were
checked directly. New-head hosted checks and the review-thread reply/resolution
remain pending at this delivery checkpoint; protected-path human review remains
required, and review corrections earn no additional conversion progress.

The independent spec-writer separately rechecked the unchanged evaluator; root
read factory-pr123-constructor-composition-independent-green.log:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache go test -race -v ./internal/assessment -run '^TestAssessment$' -ginkgo.focus 'Interrupted recovery failed constructor error composition' -ginkgo.no-color -count=1
Ran 10 of 311 Specs in 3.768 seconds
SUCCESS! -- 10 Passed | 0 Failed | 0 Pending | 301 Skipped
ok github.com/anoop2811/software-factory-template/internal/assessment 5.319s
```

## Decision 96 (2026-10-06 UTC): bind complete source images before installation rollback

The user authorized the complete Go replacement release with safe script retirement.
Pre-code review of the R3 boundary found that existing one-file journals and
three-file runtime bundles cannot qualify a whole installed upgrade or rollback.
Implement ADR 0097's complete committed-source image and immutable v0.1.6/Bash
reference catalogs first, then one installation transaction and public rollback.
Do not expose a partial rollback as complete compatibility or infer authority from
journal metadata. Default dispatch and destructive cutover remain gated by the
complete consumer, retirement, retention, target qualification and mandatory pilot.

Add explicit producer/stager --installation mode while retaining exact V1 defaults.
The archive binds inert source payloads and fixed reference catalogs to the binary,
source revision and existing authentication policy. The collector uses committed
objects, not the working tree, and never follows source symlinks. Independent
runtime RED precedes source behavior; the implementation role cannot edit tests.
No new dependency, pin, model invocation or progress denominator is introduced.
The measured Go source plan remains 60.7% until an existing milestone qualifies
and merges. Manual pilot project/exit criteria were requested from Anoop and are
still pending; this does not block independent bundle/source implementation.

Independent outside-in surface RED occurred before interfaces: native producer and
stager both rejected --installation as an unknown flag, returning 2 instead of 0.
Root read factory-installation-image-surface-red.log:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test ./acceptance -count=1 -ginkgo.focus='accepts the (producer|stager) installation flag'
Ran 2 of 2568 Specs in 4.040 seconds
FAIL! -- 0 Passed | 2 Failed | 0 Pending | 2566 Skipped
FAIL github.com/anoop2811/software-factory-template/acceptance 4.665s
```

Authorize interface-only fields/flags and explicit unsupported behavior before the
independent semantic runtime RED. The next behavior remains unimplemented at this
checkpoint. New acceptance cases are owned by the separate evaluator; the source
role does not edit them. Strict rejection cases passing an unsupported stub do
not establish semantic negative-control coverage.

The interface-only checkpoint 2fe5f33 then produced distinct runtime RED, not an
unknown-flag or compilation failure. Both flags were accepted and each valid
operation returned its explicit unsupported diagnostic (status 1 rather than 0).
Root read factory-installation-image-runtime-red.log:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test ./acceptance -count=1 -ginkgo.no-color -ginkgo.succinct -ginkgo.focus='accepts the (producer|stager) installation flag'
Ran 2 of 2571 Specs in 3.747 seconds
FAIL! -- 0 Passed | 2 Failed | 0 Pending | 2569 Skipped
FAIL github.com/anoop2811/software-factory-template/acceptance 4.366s
```

The independent evaluator's 69 new criteria are frozen at SHA256
 d1ee58574f20f88589aa2060b234dd2d4043a2227d2d05b40d0262add3767cd9.
Every malformed producer/stager fixture first requires its corresponding valid
fixture to succeed. No negative-control coverage is credited from unsupported
refusals. Authorize the production behavior now; the source role cannot edit the
evaluator. Full semantic, race, quality, native-target and review qualification
remain pending; installation activation and release readiness remain open.

Independent test-method review identified a masking gap in four new malformed
fixtures: empty/path/prefix catalog mutations retained the original tar payload
names. Root read the exact switch and deterministically compared declared/member
sets; each had unrelated undeclared or missing members that could reject without
the intended catalog check. This is an evaluator coverage gap, not a reproduced
production acceptance bug. The outside-repo member comparison is recorded in
factory-installation-image-evaluator-mask-verification.json.

Authorize only the independent evaluator to regenerate matching payload members
for those manifest mutations, preserving positive controls, bytes, hashes and
expected refusal. Empty catalogs carry exactly four controls. A pure shared
schema test is needed for prefix rejection because native directory/file collision
can independently refuse before publication even with matching member names.
Do not credit a new runtime RED from this coverage correction or permit the
implementation role to change the evaluator.

The first implementation's historical 69-case run reported 67 passing and two
failing evaluator observations. Root did not have that tool-output-only run as a
raw file and does not claim to have read a retained original log. A separate exact
two-case reproduction retained factory-installation-image-observation-defects.log;
root read it before authorizing the evaluator correction: 0 Passed, 2 Failed,
package 4.574s. Staging had returned 0 before the helper's absolute Lstat exceeded
macOS PATH_MAX for an otherwise supported 1024-byte logical path. The other case
returned 1 with no output at the existing archive snapshot bound, but the test
required the uncontracted literal word limit rather than the observed fixed
bounded-input diagnostic.

Authorize the evaluator alone to walk/read/stat through descriptor-confined
os.Root APIs, preserving every tree/type/mode/byte assertion and path boundary.
Keep compressed-size refusal and no-output assertions, and identify the actual
archive snapshot failure phase instead of inventing a diagnostic string. This
does not change production limits or behavior, and it does not earn new source
bug-fix or RED credit. The original 69-case result and the two-case reproduction
remain separate observations; final corrected evaluator qualification is pending.

The shared image reader is also a reusable boundary for the later installation
consumer. Checking imported identity only for equality with a caller-supplied
Identity is insufficient when both contain the same malformed version, target or
revision. Its existing unsupported-value contract therefore includes independent
validation of the literal version, lowercase full SHA and four approved targets,
with moving aliases refused. This is direct image-API qualification; current
producer/stager CLI request validators already guard their callers, so no current
CLI acceptance bug is claimed.

Authorize the independent evaluator to add paired direct Decode cases for matching
invalid manifest and caller identities and observe them fail before the source
role adds the shared check. Keep the frozen V1 request policy and diagnostics
unchanged. The shared invalid-identity regression's RED/GREEN is separate from
both new flag RED phases and evaluator methodology corrections.

Independent direct-image identity regression then reproduced the reuse gap on
all eight cases, after each valid sibling control succeeded. Root read
factory-installation-image-identity-grammar-red.log before the source correction:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test -race ./internal/installationimage -count=1 -ginkgo.no-color -ginkgo.succinct -ginkgo.focus='matching but invalid requested image identity'
Ran 8 of 14 Specs in 2.492 seconds
FAIL! -- 0 Passed | 8 Failed | 0 Pending | 6 Skipped
FAIL github.com/anoop2811/software-factory-template/internal/installationimage 2.988s
```

Matching invalid identities were accepted: empty/moving/path versions, empty,
uppercase or short commits, and an unsupported target. This qualifies a shared
reader bug, not a current CLI bypass. Authorize the minimal shared grammar check;
retain the existing CLI/V1 policy and unchanged independent assertions.

Security review then reproduced one collector ownership defect, verified again by
an independent correctness reviewer. Root read both retained actual-operation
probe results before this refinement. At a supplied 400 ms deadline: native control
403/404 ms; stdout-tail 3017/3018 ms; stderr-tail 3021/3024 ms; closed-pipe tail
402/403 ms with the actual descendant still alive. All failed operations produced
no final output, and reviewer-owned surviving PIDs were explicitly cleaned.
Evidence: factory-installation-security-5icl_36v/{results,tail-results}.json and
factory-installation-tail-verifier-cyeeozks/qualification.json outside the repo.
These are source/API process tests, not released customer incidents.

ADR 0097 now requires reuse of qualified native process-group ownership through
an additive per-stream bounded parent-context tool API. Preserve all existing
V1/tool/harness deadlines and defaults; no copy of a new cleanup protocol and no
new operation timeout. Independent persistent descendant/PID regressions precede
that correction; existing 83 image cases and 72 V1 cases must be requalified.

The independent persistent process regressions then reproduced the three cases
against the unchanged collector after successful actual Git/PID handshakes.
The identical no-tail wrapper completed a healthy Build. Held stdout/stderr
exceeded the existing five-second cleanup allowance; closed pipes returned while
the actual descendant remained alive without typed ownership uncertainty.
Root read factory-installation-image-process-red.log before correction:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test -race ./internal/packaging -count=1 -ginkgo.no-color -ginkgo.succinct
Ran 4 of 4 Specs
FAIL! -- 1 Passed | 3 Failed | 0 Pending | 0 Skipped
FAIL github.com/anoop2811/software-factory-template/internal/packaging 22.567s
```

The two new process evaluator files are frozen at
f7923cccfee5893a0e239b19a4e73e19eafe8303b413ac62edce99af93caa54a and
75a1deacd9f1619e840681f5a991f727108f85277e5ce63d583426804e15f4cd.
Authorize the bounded native tool entrypoint and installation-only Git transport
replacement now. Source role ownership expands only to the necessary native
command/supervisor production files; independent tests stay author-owned.

The bounded transport correctly terminates an owned group after leader exit, so
its first run of the new process fixture failed before the cancellation handshake:
the fixture leader released its child and exited immediately, allowing termination
before the descendant published its PID. Root read that actual phase failure in
factory-installation-image-process-green-implementation.log (1 Passed, 3 Failed,
package 38.496s); it is not a new collector behavior failure.

Authorize only the evaluator to keep its fixture leader alive after the real Git
operation and descendant spawn until the observer's cancellation/release. Preserve
the finite safety lifetime, actual PID/readiness handshake, all cancellation,
cleanup/PID/typed-uncertainty/output/source-preservation assertions and the healthy
control. Do not delay group termination in production. The original persistent
RED remains retained; recheck corrected fixture semantics against the old compiled
probe where feasible before current GREEN.

Root also reproduced the new fixture's sole repository lint failure: staticcheck
SA1019 at runtime.GOROOT. Actual go doc runtime.GOROOT directs callers to locate
go and query go env GOROOT. Author-only compiler discovery will follow that
observed API guidance before PATH-wrapper injection, keeping the pinned compiler
and positive fixture behavior unchanged. No production version or compiler pin
is changed by this evaluator correction.

Independent post-implementation bounded-tool qualification ran eleven cases:
nine passed, two exposed contract/evaluator distinctions (package 2.326s).
Root read factory-installation-image-bounded-command-qualification.log and the
existing native capture implementation. Its limit+1 sentinel is intentional
internally. Clarify and enforce the new API's returned data limits without
changing existing native capture semantics; the independent stdout bound
assertion remains unchanged. The stderr case incorrectly required certainty
while retaining no temporal distinction between return-time proof and a later
PID/group observation. Author-only correction must check typed PID evidence when
uncertainty is true, retain actual process/group readback and require certainty
for the healthy control. This is not permission to discard uncertainty.

Root reproduced the sole new test lint G306 at WriteFile0700. Author may write
private0600 then explicitly chmod the test executable0700, retaining the same
execution and marker assertions without suppressing the rule.

Final focused qualification used the corrected transport and independently owned
evaluators. Root read the retained command metadata and output, then compared all
15 production hashes with the final freeze: no mismatches. Both unchanged user
files retained their initial hashes. Exact commands and observed results:

```text
rtk proxy env FACTORY_AGENT_ROLE=implementer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 FACTORY_CLI_TEST_RACE=1 go test -race -v ./acceptance ./internal/installationimage -count=1 -timeout=20m -ginkgo.focus='G1 complete installation source images|Installation source image catalog admission' -ginkgo.no-color -ginkgo.succinct
Go factory command acceptance - 69/2571 specs: SUCCESS!
ok github.com/anoop2811/software-factory-template/acceptance 158.634s
Installation source image schema - 14/14 specs: SUCCESS!
ok github.com/anoop2811/software-factory-template/internal/installationimage 3.499s

rtk proxy env FACTORY_AGENT_ROLE=implementer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 FACTORY_CLI_TEST_RACE=1 go test -race -v ./acceptance -run TestAcceptance -count=1 -timeout=20m -ginkgo.focus='G1 (committed-source runtime packaging|runtime bundle staging)' -ginkgo.no-color -ginkgo.succinct
Go factory command acceptance - 72/2571 specs: SUCCESS!
ok github.com/anoop2811/software-factory-template/acceptance 38.444s

rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test -race ./internal/native ./internal/packaging -count=1 -ginkgo.no-color -ginkgo.succinct
ok github.com/anoop2811/software-factory-template/internal/native 7.473s
ok github.com/anoop2811/software-factory-template/internal/packaging 9.174s
```

The native package ran eleven new bounded-tool criteria and six existing native
criteria; packaging ran four new process criteria. The 98 new criteria are not
98 independently observed REDs: the surface/runtime pairs, eight shared grammar
cases and three process regressions have retained failure evidence; additional
coverage and evaluator corrections are identified separately above.

Correctness and security recompiled their unchanged public probes against the
final source. Both observed 400 ms deadlines returning in 401-404 ms, all actual
descendants absent, original deadline errors retained and failed output absent.
Direct native Git cancellation with its FIFO writer held open returned in 92 ms,
with the child reaped, borrowed FIFO preserved and no owned workspace. Seven
external bounded-API controls additionally covered exact channel limits,
independent overflow, invalid limits before spawn and already-cancelled admission;
overflow retained typed uncertainty even when a later observer saw the group gone.
Review-diamond's verified collector finding deduplicates to one resolved item;
both final reviewer syntheses have no surviving findings. Root read the actual
JSON artifacts and recorded the deterministic ledger outside the repository.

These observations qualify source/components on local macOS arm64. Full source
gates and the native four-target V1/image workflow remain pending at this
checkpoint. Additive workflow qualification preserves the original V1 steps and
adds native installation-image packaging, inert staging and packaged conformance
without publishing a release or changing installed selection. Whole-installation
upgrade, public rollback, retirement, retention and the mandatory pilot remain
unfinished; source progress remains 60.7%.

The first aggregate local source run and hosted macOS source gate then reached
their existing twenty-minute suite timers. Root read the complete retained logs:
local acceptance 1200.583s, 2098 passing glyphs, seven skips, no assertion-failure
blocks; hosted acceptance 1200.202s, 2282 passing glyphs, no assertion-failure
blocks. The different timeout stacks were in unchanged public-command and legacy
init operations. The exact local child was absent on independent process readback;
no cleanup signal was sent. The interrupted public-command phase independently
passed with outer/CLI race detection:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 FACTORY_CLI_TEST_RACE=1 go test -race ./acceptance -count=1 -ginkgo.no-color -ginkgo.succinct -ginkgo.focus='G2 public native command forwarding.*runs public manual checks and reads their status without native clients'
ok github.com/anoop2811/software-factory-template/acceptance 3.145s
```

Linux's same complete source gate passed at eabe3ee, with acceptance 616.131s,
repository lint 0 issues, security 0 issues and no vulnerabilities. Local lint,
candidate build, security and vulnerability commands also passed independently;
the interrupted local full test gate is not counted as a pass.

Authorize the bounded aggregate allowance in ADR 0097: developer/CI source tests
twenty-five minutes and host job thirty minutes. No operation, fixture, model,
lock, ownership cleanup or spending deadline changes. This does not qualify
untested remaining acceptance cases; the complete gate must run again under the
new allowance. Production and evaluator hashes remain unchanged. The hosted
advisory models were unavailable: OpenRouter returned HTTP 429 on the original
run and one delayed rerun; Copilot reported quota exhaustion. Neither is credited
as a model review. The three independent review syntheses remain source evidence,
and protected paths still require human review.

## Decision 97 (2026-10-09 UTC): implement one complete installation consumer

After Anoop merged PR #124 and requested the next release delivery, use the
complete source-image provider for one installation transaction with public
opt-in upgrade, interrupted recovery and fresh completed rollback. Keep package
and stage CLIs as developer tools; regular users use factory.

Pre-code review exposed concrete integration gaps: existing assessment/publication
is restricted to six single-file references; native init requires old controller
files; installed asset lookup assumes a colocated source executable; ordinary
commands lack full-lifetime admission; syscall.Exec would discard lease cleanup;
legacy selftest depends on implementations being replaced. Whole source catalogs
are not installed asset selections, and v0.1.6 has no budget/loop controllers.

Record ADR 0098 before implementation. It includes explicit source-to-installed
selection and transformations, sourceable/public adapters, an opt-in go-hybrid
target, native installed health proof, physical root admission, one permanent
exclusion/pending lifetime, verified ignored before-images, bounded streaming
binary publication, complete durable phases, state compatibility and fresh
rollback authority. Unbridged maintenance quiescence remains explicit. No
environment-only health bypass or one-file publication loop is permitted.

Pre-code analysis used the actual native init/legacy copy rules and current code;
the outside-repository inventory records selected/generated destinations. It is
planning evidence, not deletion authority. Root-directory flock and installed
inherited-stream behavior still need native qualification before reliance.
Independent external surface/runtime RED precedes source behavior; the evaluator
owns tests and the implementer owns production. Draft design is not a pass.

Full bootstrap/default selection, remaining orchestration, retention, real
release/minimum-platform qualification and the mandatory adopter pilot remain
open. The installed hybrid target is not a complete Go release claim. The current
fixed source measure remains 60.7%; no inventory or interface credit is added.

Independent public interface RED was then observed before any production route.
Root read the retained raw log: installation help and marker forms reached the
sentinel legacy fallback (status 99); mixed old-preview/recovery requests produced
old diagnostics instead of an installation-owned response. Exact command/result:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 GOPROXY=off GOTOOLCHAIN=go1.27.1 go test ./acceptance -count=1 -ginkgo.focus=Whole.installation.upgrade.public.interface -ginkgo.v
Ran 2 of 2573 Specs in 5.519 seconds
FAIL! -- 0 Passed | 2 Failed | 0 Pending | 2571 Skipped
FAIL github.com/anoop2811/software-factory-template/acceptance 6.067s
STATUS: 1
```

Authorize only installationcmd's Cobra marker/help/options interface and explicit
unsupported operational response, routed before old preview/recovery/fallback.
The evaluator remains separate. A real semantic runtime RED with valid native
legacy installations and complete images is still required before behavior.

Correctness review's three implementation-choice gaps are incorporated in ADR
0098 before source: nonblocking root/transition/store lock order with whole routes
selected first; dedicated inherited-stream/foreground supervision preserving
existing ceilings; profile-aware legacy reverse validation. Native Darwin directory
flock probing observed SH/SH success, EX contention, later EX success, unchanged
directory identity/mode/times and no entries created. Linux evidence remains open.
Security review found no surviving draft issue. These are design/probe observations,
not completed installation behavior or release qualification.

Legacy before evidence uses reviewed inert reference blobs and exact projections,
not historical Go archives that cannot be built from those baseline commits.
Specify source/before operands and allowlisted explicit project inputs for the
evaluator/implementation. No journal, descriptor or environment supplies consent.

The interface-only implementation then passed independent root execution:

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 GOPROXY=off GOTOOLCHAIN=go1.27.1 go test ./acceptance -count=1 -ginkgo.focus='Whole installation upgrade public interface' -ginkgo.no-color -ginkgo.succinct
ok github.com/anoop2811/software-factory-template/acceptance 5.310s
```

Only marker ownership, help and operand parsing are implemented. Valid operations
still explicitly return unsupported status 1. This does not qualify installation
behavior, and invalid requests cannot supply semantic refusal coverage.
The reviewed exact selection is INSTALLATION_ROLE_MAP.json; native source data
is distinct from active roles, preserved identity files and forbidden state paths.

The evaluator then qualified the semantic fixture carrier before runtime RED:
an owned temporary Git commit contains the exact target source snapshot, excluding
user edits; the binary was compiled from that snapshot. Independently constructed
archive/catalogs passed the existing installation stager. Both actual immutable
legacy initializers completed their proofs (159 passed, 0 failed, 8 explicitly
skipped each). This does not claim every historical installation is recognized.

Root read factory-installation-semantic-qualified-red.log. Six scenarios (two
profiles times preview, complete activation and fresh rollback) all stopped at
the first valid preview, which returned the interface's explicit unsupported
status 1 instead of 0. These are six failing scenarios at one missing boundary,
not six independently reproduced source defects or negative-control coverage.

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 GOPROXY=off GOTOOLCHAIN=go1.27.1 go test -v ./acceptance -count=1 -ginkgo.focus=Whole.installation.upgrade.semantic.consumer -ginkgo.no-color
Ran 6 of 2579 Specs in 96.243 seconds
FAIL! -- 0 Passed | 6 Failed | 0 Pending | 2573 Skipped
FAIL github.com/anoop2811/software-factory-template/acceptance 96.669s
STATUS: 1
```

The earlier semantic-red.log fixture used mismatched source identity and earns
no qualified RED credit. Preserve it separately rather than rewriting history.
Authorize installation consumer behavior now against the corrected independent
criteria. Shared additions remain bounded to the reviewed streaming/no-replace
publication, read-only image inspection, root admission, installed layout/proof
and inherited-stream ownership boundaries. Old tests and assertions remain owned
by the evaluator; implementation may not weaken them. No qualification or progress
credit follows until actual complete behavior, review and delivery pass.

During early shared-code review, the new read-only root grant called existing
Guard observation, whose old public error hides ENOENT. Its attempted absent-state
allowance could therefore never accept a healthy root lacking .factory. Root read
both implementations; independent persistent native regression is required before
the localized constructor correction. Preserve old Guard contracts and no-write
admission, and revalidate recorded state/pending absence under the held root.

A separate interface verifier reproduced explicit empty --rollback= returning
unsupported status 1 on otherwise valid preview operands, while malformed nonempty
--rollback=INVALID! returned invalid status 2. Canon now requires operand presence
and content validation before operation selection. Independent persistent paired
regressions precede correction; this is an interface defect, not activation proof.

Root then read both persistent regression logs before localized corrections:
factory-root-lease-red.log ran four native race criteria, two passed/two failed
(package 0.394s): absent .factory refused, and a new pending entry was missed by
retained Check. Existing-state exclusion/closure and changed-state refusal passed.
factory-installation-empty-mode-red.log ran five paired public parser criteria,
zero passed/five failed (package 2.949s): explicit empty mode/consent operands
returned status 1 while malformed operands required status 2. These preserve
healthy controls and do not count unsupported execution as semantic coverage.

Authorize the minimal root-lease absence/pending revalidation and scalar flag
presence corrections now. Keep original assertions and old Guard classification.
A separate verifier found raw duplicate detection treating --source's literal
value --local as an option: split and attached spellings yielded different status.
The evaluator will qualify that operand-aware parsing correction before source.

The independent evaluator observed the literal-source parser regression fail:
factory-installation-literal-source-red.log, zero passed/one failed, package
1.658s. Attached --source=--local reached inspection (status 1), whereas the
equivalent split operand was rejected as a repeated flag (status 2). Authorize
only declared-type-aware flag occurrence scanning; preserve the literal operand
and duplicate scalar/unique project-input contracts.

The installed descriptor shape and shared confined-parent scope are recorded in
ADR 0098. A verifier demonstrated that the early Lstat-parent/leaf-only-no-follow
sequence can read a substituted internal subtree, with both original leaf checks
still succeeding. Production observation advanced to retained installationfs
parents during the probe. This proves the prior sequence, not a current completed
transaction defect; qualify the replacement's actual boundary before credit.

Independent current-source preview then passed for both real legacy profiles:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 GOPROXY=off GOTOOLCHAIN=go1.27.1 go test -v ./acceptance -count=1 -ginkgo.focus=proposes.a.complete.read-only.installation.from.actual.legacy.init -ginkgo.no-color
Ran 2 of 2628 Specs in 96.497 seconds
SUCCESS! -- 2 Passed | 0 Failed | 0 Pending | 2626 Skipped
ok github.com/anoop2811/software-factory-template/acceptance 96.940s
STATUS: 0
```

This qualifies complete read-only proposal rows and preservation, not forward
application, completed rollback or recovery. Prior fixture/stager setup failure
remains separate; its cause was not established across changing source snapshots.

Review also found final native observation failures being relabeled as preserved
conflicts. Before changing that behavior, authorize a private per-operation
observeOps.statFile collaborator and observeWith wrapper, with empty operations
using the existing native statFile. Both before/final stats dispatch it. The
evaluator must perform actual Fstat then report EIO/cancellation, preserving
healthy and changed-parent controls, and observe loss of cause/status before fix.
This is interface plumbing only, not permission to change error classification
or add a shipping test export. New parent helper/root cause preservation already
written separately is not retroactively credited with a persistent RED.

After session recovery the private observation collaborator was added with native
defaults only. The independent evaluator then reproduced final-stat cause loss
before the classification correction. Root read the retained exact evidence:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 GOPROXY=off GOTOOLCHAIN=go1.27.1 go test -race -v ./internal/installation -count=1 -ginkgo.no-color
Ran 3 of 3 Specs in 0.006 seconds
FAIL! -- 1 Passed | 2 Failed | 0 Pending | 0 Skipped
FAIL github.com/anoop2811/software-factory-template/internal/installation 0.396s
STATUS: 1
```

The two failing cases performed actual native Fstat then returned EIO or canceled
context; both original causes were lost as a file-change conflict. The actual
changed-parent symlink control passed and preserved both trees. Authorize minimal
operational-cause propagation and status precedence now, keeping those assertions,
parent confinement and genuine identity-mismatch refusals unchanged.

The frozen independent observation suite then passed after correction:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 GOPROXY=off GOTOOLCHAIN=go1.27.1 go test -race -v ./internal/installation -count=1 -ginkgo.no-color
Ran 3 of 3 Specs in 0.005 seconds
SUCCESS! -- 3 Passed | 0 Failed | 0 Pending | 0 Skipped
ok github.com/anoop2811/software-factory-template/internal/installation 0.331s
STATUS: 0
```

Root read the retained GREEN log. EIO/cancellation retain their original causes
and operational status 1; actual changed-parent conflict remains status 2 and
preserves both trees. Test-file hashes stayed unchanged. This is component error
qualification only; full forward/rollback/recovery still await implementation.

Before changing the retained hook-existence gate, clarify its installed contract:
the sourceable config.sh library is regular, readable and tracked, with declared
mode 0644; it needs no executable bit. Invoked shipped and configured local hooks
remain regular, readable, executable and tracked. The independent evaluator will
observe the current gate reject that real installed library mode and preserve
missing/non-executable hook controls. The native proof must use the installed
mode directly rather than chmod its fixture into a historical executable reader.

The current activation run reached real checks and journaled writes but exceeded
the evaluator helper's generic ten-second process deadline. Before optimizing,
authorize reuse only of a private in-memory proof bound to the complete candidate
selection. All gate violation/healthy controls still execute before activation.
Post-apply owner validation independently rereads all active bytes, modes and
identities and actual project state under retained exclusion. A mismatch refuses
completion. Journals, environment flags and caller receipts provide no proof.
This removes repeated identical isolated fixtures, not active-root validation.

The independent installed hook-mode suite observed the intended regression before
the retained gate correction, then passed with its assertions unchanged:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 GOPROXY=off GOTOOLCHAIN=go1.27.1 go test -race -v ./acceptance -count=1 -ginkgo.focus='Installed hook-existence library and invocation modes' -ginkgo.no-color
RED: 9 Passed | 3 Failed; package 4.972s; STATUS: 1
GREEN: 12 Passed | 0 Failed; package 4.874s; STATUS: 0
```

The actual failures were config.sh mode 0644 refused and unreadable executable
shipped/local hooks accepted. Missing, non-executable, untracked and non-regular
hook controls remain effective. Root read both retained logs. The target fixture
carrier now includes only the changed hook in its explicit production overlay;
this keeps the committed archive consistent with its compiled source while
preserving every behavioral assertion and excluding user-only files.

An independent transaction review reproduced a failed candidate check leaving a
checking journal without a before-image manifest or pending marker. Root replayed
rtk proxy python3 /private/tmp/factory-transaction-review-preflight.py on a fresh
fixture: preview 0, apply 1, journal present, backup/pending absent, same-ID retry 2
and recovery preview 1. The deliberately older qualified target explains its gate
failure; current driver ordering explains the stranded identifier. Before fixing,
authorize checked cleanup of newly owned preparation evidence only after confirmed
child exit and no active changes, plus fresh interrupted-preparation qualification
without requiring an uncreated backup. Add an independent persistent regression.
Also qualify final committed-journal/pending-marker cleanup through actual native
interruption and fresh consent; committed must not blanket-refuse that route.

The independent verifier rebuilt the current driver and reproduced those
preparation and terminal-cleanup gaps on fresh fixture copies. It also observed
interrupted reverse preview propose retiring a foreign equal-byte source.json
inode with no blockers: enforce the existing checked publication-identity
requirement on interrupted rows as well as committed rows. This qualifies the
unsafe proposal only; no deletion was executed. The evaluator will add a
persistent native-interruption and equal-byte replacement regression before code.

The runtime verifier rebuilt the inherited-stream probe and compared it with
direct Bash on a real PTY: Ctrl-Z returned the direct-shell prompt but stranded
the supervised invocation. The installed init boundary also refused an empty
project for missing canonical README, while an existing application README
reached its confirmation prompt. Preserve the existing stop/continue and
canonical-source requirements; qualify persistent regressions before correction.
An installed report path correction passed the verifier's then-current snapshot;
that isolated command evidence is not full installer qualification.

Root read the new persistent installed-runtime RED log: report read/clear failed
at their public boundary. Its third failure used an invalid non-TTY prompt
expectation and does not qualify the initializer regression. The evaluator
corrected that test-only expectation before source changes, then observed the
existing-README sibling reach Summary and Aborted while the empty target refused
a missing required template in factory-installed-readme-red.log (zero passed,
one failed). Before correcting the initializer selection, add only inert
canonical README.md at mode 0600. Its source is conditionally required by
internal/initcmd/plan.go:100; application README files remain preserved. The
reviewed canonical count changes from 84 to 85, independently reflected by the
evaluator's exact map-count criterion rather than relaxing that criterion.

The independent public installed report regressions passed after the root-routing
correction:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer PATH='/Users/anoopgopalakrishnan/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.1.darwin-arm64/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin' GOTOOLCHAIN=local GOPROXY=off GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test ./acceptance -run '^TestAcceptance$' -ginkgo.focus='reports actual installation events|clears only the installation event log' -ginkgo.no-color
ok github.com/anoop2811/software-factory-template/acceptance 2.116s
```

Root read the retained report GREEN log. The evaluator also observed the native
PTY regression before terminal source correction: direct Bash stop/resume and
literal pipe argv/cwd/environment/status controls passed, while the inherited
runtime failed to return the shell prompt after Ctrl-Z. The narrow native command
selected one spec and failed (spec 3.553s, package 3.865s) in
factory-inherited-pty-red.log.
Correct terminal stop/resume through owned supervision with these assertions
unchanged; do not extend this evidence to complete installer qualification.

A diagnostic-only timed driver completed actual local v0.1.6 application on a
fresh genuine initializer root and independently committed target archive
011e11e2d2a1208149e1f1a796a883cae6b501c6: status 0, wall 14.806 seconds. Its
temporary source timing instrumentation was removed. Candidate checks ended at
9.522 seconds, backup at 10.055, rows at 13.922 and pending cleanup at 14.758.
Root read the retained timing log. This qualifies that diagnostic operation, not
the frozen suite or publisher authentication. The generic ten-second acceptance
helper is not a specified whole-operation ceiling and caused false timeouts.
Before changing test plumbing, authorize a finite sixty-second harness allowance
only for explicit whole-installation mutations, preserving every behavioral
assertion, existing read-only ceilings and production/cleanup deadlines.

Source tracing found installed unmarked upgrade falling back to its generated
upgrade adapter, which invokes the same public command again. Before correction,
declare installed-only native bare/--help/-h aliases and a status-2 guided refusal
for unsupported unmarked mutation operands. Preserve unmarked source-mode legacy
behavior. The evaluator will use a bounded second-invocation witness so the
regression cannot spawn an unbounded process chain during qualification.

The independent bounded upgrade-alias test observed all eight public/direct
unmarked routes enter a second launcher invocation and stop at its test sentinel
(status 99), while explicit whole-installation help succeeded (status 0). Root
read factory-installed-upgrade-alias-red.log: one failed spec, package 2.961s.
The fixture stops before a second runtime launches. Correct only installed alias
dispatch now, preserving explicit whole and unmarked source-mode contracts.
The new preparation regression also reached a real healthy activation sibling
before reproducing the failed candidate's occupied identifier and blocked retry;
its persistent criterion now qualifies the checked preparation-cleanup correction.

The independent native-interruption regression now witnessed the actual terminal
boundary after replacing only its polling plumbing with a bounded phase-prefix
probe. Full journal/pending rereads and actual SIGKILL assertions were unchanged.
Root read factory-installation-terminal-qualified-red/runtime.log: PID 67570,
committed record and pending present, then fresh forward recovery refused with
"installation is already committed"; one failed spec, package 107.491s. Authorize
terminal cleanup correction now. Add the actual pending image as descriptive
whole-journal evidence before code; require its continuity plus full fresh source,
terminal images, state and consent. Existing released R1/R2 protocols stay intact.

A narrowed source review identified unresolved-child scratch deletion and the
descriptor's missing separate publication-identity comparison. These are not yet
runtime-qualified findings. Before correction, authorize a private per-operation
observed-command collaborator with native defaults, for an independent evaluator
to report uncertainty after an actual fixture child executes. Add a native
equal-byte descriptor replacement control separately. Preserve unknown scratch
and durable admission evidence, and check the descriptor's retained identity;
neither a private test hook in public dispatch nor journal-derived authority is
permitted. The source review does not earn a runtime completion claim.

The two source concerns now have independent component runtime RED. Actual native
fixture children executed and recorded their onSpawn PIDs before the collaborator
reported exit-observation uncertainty with EIO. Close deleted that candidate
scratch and admitted both ordinary readers/work; confirmed-exit controls cleaned
up normally. Separate published/retained descriptor controls validated healthy
native identity, then wrongly accepted a different inode with identical bytes.
Root read factory-installation-component-red.log: three failed specs, package
0.986s. Authorize the localized preservation/admission and descriptor-identity
corrections now. These component fixtures do not claim publisher authentication,
complete activation or execution of every installed gate.

The five-case recovery qualification passed preparation cleanup and actual
committed/pending cleanup, but exposed an existing interruption regression:
after two durably applied rows, the next rename can precede its journaled
observed_after. Strict foreign-identity protection correctly refuses that row
without prepared-object evidence. Root read the actual SIGKILL failures and
blocker for the reviewer.toml canonical asset in the retained five-case log:
two passed, three failed, package 257.083s. Before correction, refine the already
required prepared-identity contract with prepared_after and explicit rename
continuity. Preserve full observed identity and every foreign-edit assertion;
do not substitute target byte equality for recorded object evidence.

The full selected suite then exposed completed rollback comparing its new marker
with the previous successful forward marker. Root read both actual status-2
failures before the correction. Each fresh grant must capture its own published
marker; strict continuity remains for recovery retaining an existing marker.

The missing-input fixture removed PROJECT_NAME, although that input is used only
by preserved prompt/agent files in the pinned predecessors. It is not required by
the selected active baseline transformations. Do not invent a blanket required
input to satisfy that fixture. The independent evaluator may replace only its
missing operand with an actually needed selected transformation input after
checking the immutable reference, retaining its status-2 and preservation
assertions. The existing contract remains ADR 0098's needed-input rule.

The independent immutable-reference audit found no required project marker in the
existing selected predecessor stimulus. The evaluator therefore qualifies the
same needed-input assertion using a bounded, valid target asset with a harmless
PROJECT_NAME marker in a reviewed substitution row: public staging and the
same-archive healthy preview precede the missing-operand case. Source policy is
unchanged. The direct budget help fixture also used an invalid lowercase needle;
it now requires the existing native plan/report/run help contract from
docs/adr/0072-go-budget-argument-compatibility.md:37, retaining status, path, cwd
and stderr assertions.

Two real lease-refusal cases then returned operational status 1 rather than
conflict status 2. Root read the held-shared/held-exclusive native failures before
correction. Treat expected EAGAIN/EWOULDBLOCK only beneath the explicitly typed
root-conflict domain as a refusal; retain actual causes and inspect independent
joined I/O/cancellation failures with operational precedence. The exclusion itself
already prevented conflicting work and is unchanged.

The full selected race pass executed all 76 criteria and finished with 69 passed
and seven failed (package 1250.409s). The immutable target in that run predates
the fresh-marker/status corrections and the two test-stimulus corrections. The
independent evaluator then reran only those seven against the current fixed
target and frozen corrected fixtures:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 GOPROXY=off GOTOOLCHAIN=go1.27.1 FACTORY_CLI_TEST_RACE=1 go test -race -v ./acceptance -count=1 -timeout=15m '-ginkgo.focus=Whole installation upgrade semantic consumer (uses fresh consent to restore a completed legacy installation|qualifies unchanged baseline budget state|refuses installation under an independently retained shared physical-root lease|refuses an installed read-only command under an independent exclusive root lease|rejects unbound or ambiguous project inputs beside a valid request missing selected transformation input|uses installed native commands and canonical data from a different application cwd generated direct native adapter)' -ginkgo.no-color -ginkgo.v
Ran 7 of 2647 Specs in 315.361 seconds
SUCCESS! -- 7 Passed | 0 Failed | 0 Pending | 2640 Skipped
ok github.com/anoop2811/software-factory-template/acceptance 316.046s
STATUS: 0
```

The exact executable command and output are retained in
factory-installation-seven-affected-qualified/runtime.log.
Root read both logs. This closes the observed seven failures across those source
snapshots; it is not a claim of one current 76-pass run or hosted CI success.

The canonical complete race command exhausted the acceptance package's 25-minute
allowance (acceptance 1500.974s; wrapper status 2). All other test packages passed.
The log separately records denied ps, loopback-server and invalid-UTF8 fixture
operations; actual native observation showed requested setuid/setgid bits absent.
These are unavailable fixture evidence, not green checks or source defects.
Build, lint and gosec subsequently passed as separate runs; vulnerability data
remained unreachable. Before correcting scheduling, declare base/installation
qualification groups with complete test coverage, unchanged 25-minute group
allowances and preserved existing CI check names. Default local checks run both;
the two OS-matrix groups run independently in CI. No paid calls or operational
deadline changes follow from this partition.

The independent scheduling regression executed real Make recipes against a
recording fixture runner. Before correction eight criteria failed; after the
Make/CI partition eight passed under race:

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 PATH='/Users/anoopgopalakrishnan/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.1.darwin-arm64/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin' GOTOOLCHAIN=local GOPROXY=off GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test -race ./acceptance -run '^TestAcceptance$' '-ginkgo.focus=Go source qualification scheduling|Go source qualification workflow partition' -ginkgo.no-color -v -count=1
Ran 8 of 2655 Specs in 7.312 seconds
SUCCESS! -- 8 Passed | 0 Failed | 0 Pending | 2647 Skipped
ok github.com/anoop2811/software-factory-template/acceptance 7.959s
```

Root read factory-source-scheduler-race-green.log. The assertions exercise
partition membership and union, failure propagation, invalid selection before
test launch, retained quality stages and the actual CI recipes against their
prior OS/check-name/tool-pin baseline. This qualifies scheduling; it is not a
claim of successful execution of the full source or hosted CI suites.

The actual partitioned installation command completed in 0.705s because its
anchored expression omitted Ginkgo's suite-description prefix and selected no
criteria. This is a real scheduling defect; the earlier recording fixture's
unprefixed corpus did not qualify actual Ginkgo selection. Before correction,
bind the actual acceptance-suite prefix and add an independent real dry-run count
alongside the prefixed recording corpus. A zero-selected run earns no pass.
The independent source fixture carrier may include only the changed Makefile and
Go-runtime workflow in addition to its existing production allowlist, preserving
all behavioral assertions and excluding user files.

The persistent native-discovery regression reproduced installation selecting
0 of 2,655 with status 0 and base selecting all 2,655. Its real nonmatching
fail-on-empty control selected zero and returned status 1. After binding the
actual suite prefix and adding fail-on-empty to installation, all eight original
scheduling criteria passed with race detection. Actual discovery selected 76
installation criteria and the complementary 2,579 base criteria.

```text
rtk proxy env FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 PATH='/Users/anoopgopalakrishnan/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.1.darwin-arm64/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin' GOTOOLCHAIN=local GOPROXY=off GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test -race ./acceptance -run '^TestAcceptance$' '-ginkgo.focus=Go source qualification scheduling|Go source qualification workflow partition' -ginkgo.no-color -v -count=1
Ran 8 of 2655 Specs in 11.330 seconds
SUCCESS! -- 8 Passed | 0 Failed | 0 Pending | 2647 Skipped
ok github.com/anoop2811/software-factory-template/acceptance 11.907s
```

Root read factory-source-native-selection-race-green.log. Dry-run discovery
qualifies selection only; the current selected installation execution is separate.
Final lint returned `0 issues.` and gosec reported 172 files, 29,903 lines and
zero issues, both status 0:

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOTOOLCHAIN=local GOPROXY=off GOCACHE=/private/tmp/factory-durable-recovery-go-cache GOLANGCI_LINT_CACHE=/private/tmp/factory-durable-recovery-lint-cache PATH=/var/folders/83/yj7qqyt551xbbpvm54tqkcbw0000gn/T/factory-pr113-python-_gp80gpr/venv/bin:/Users/anoopgopalakrishnan/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.1.darwin-arm64/bin:/private/tmp/factory-quality-tools:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin golangci-lint run --config packs/go/.golangci.yml ./...
0 issues.
STATUS: 0
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOTOOLCHAIN=local GOPROXY=off GOCACHE=/private/tmp/factory-durable-recovery-go-cache PATH=/var/folders/83/yj7qqyt551xbbpvm54tqkcbw0000gn/T/factory-pr113-python-_gp80gpr/venv/bin:/Users/anoopgopalakrishnan/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.1.darwin-arm64/bin:/private/tmp/factory-quality-tools:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin gosec ./...
Files: 172
Lines: 29903
Nosec: 19
Issues: 0
STATUS: 0
```

The command outputs are retained in factory-installation-final-lint.log and
factory-installation-final-gosec.log. No hosted-CI or release-readiness claim
follows from these local checks.

The one current-source installation execution then passed every selected
criterion under race detection. It used the exact corrected Make selector and
fail-on-empty flag, without dry-run:

The qualified environment used cached Go 1.27.1, Python 3.12.14,
FACTORY_AGENT_ROLE=implementer, FACTORY_CLI_TEST_RACE=1,
GOTOOLCHAIN=local, GOPROXY=off, GORACE=atexit_sleep_ms=0 and the existing
factory-durable-recovery Go/lint caches. No tool pin changed.

```text
go test -race -v -count=1 -timeout=25m ./acceptance '-ginkgo.focus=^Go factory command acceptance (Whole installation upgrade|Installed runtime root separation|Installed hook-existence library and invocation modes)( |$)' -ginkgo.fail-on-empty
Ran 76 of 2655 Specs in 1256.363 seconds
SUCCESS! -- 76 Passed | 0 Failed | 0 Pending | 2579 Skipped
--- PASS: TestAcceptance (1256.47s)
ok github.com/anoop2811/software-factory-template/acceptance 1257.089s
STATUS: 0
```

Root read the exact argv and actual summary in
factory-installation-current-76-qualified.log. Unlike the earlier split 69/7
evidence, this is one complete current-source 76-pass run. The source fixture
carrier includes the changed Makefile and Go-runtime workflow. Broader local
fixture restrictions, unreachable vulnerability data, hosted CI, merge and
replacement-release gates remain separate and incomplete.

PR #125 was created under Anoop's identity on 2026-10-10 after Git/GitHub access
was restored, at initial head 9737e4fd32067bfaf37306a07a4ce5cee586aef0.
Hosted installation race tests passed on Linux/macOS, but their final security
stage reported reachable standard-library vulnerabilities fixed in Go 1.27.2.
Linux base qualification separately observed the real Ctrl-Z/fg criterion fail:
17 native criteria passed and one failed; the inherited child stopped again
before consuming resumed input. Record the hosted correction contract in
ADR 0098 before source edits; retain the independent native assertions and
qualify actual resumption instead of crediting Linux compile-only evidence.

The authoritative Go release history was fetched 2026-10-10 and identifies
Go 1.27.2 released 2026-10-08 with security fixes. Update active factory toolchain
pins, not historical logs, adopted project packs or user-local .tool-versions.
Actual local govulncheck using 1.27.1 exited 3 with nine reachable standard-library
vulnerabilities; this is observed failure evidence, not a passing scan.

After the active factory compiler/metadata/CI pins moved to Go 1.27.2, the
security scan returned status 0. The exact tool command and actual output were:

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOTOOLCHAIN=go1.27.2 GOPROXY=https://proxy.golang.org,direct GOCACHE=/private/tmp/factory-durable-recovery-go-cache PATH=/Users/anoopgopalakrishnan/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.2.darwin-arm64/bin:/private/tmp/factory-quality-tools:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin govulncheck ./...
No vulnerabilities found.
STATUS: 0
```

Output is retained in factory-pr125-go1272-govulncheck.log. This closes the
observed security failure locally; native Linux resumption and current-head
hosted qualification remain open until their actual execution evidence exists.

Follow-up qualification found the old development analyzers could not decode
Go 1.27.2 export data, even when rebuilt. Official golangci-lint 2.14.0 was
fetched before selection; its source scan returned `0 issues.`, status 0. Keep
the published gosec 2.29.0 engine, selecting compatible x/tools 0.50.0 in a
separate checksummed development module. Its full standalone scan reported
172 files, 29,904 lines, 19 nosec entries and zero issues, status 0. The prior
scanner's zero-issue summary with parser errors and exit 1 was not a pass.

```text
go -C tools/security install -mod=readonly github.com/securego/gosec/v2/cmd/gosec
STATUS: 0
golangci-lint run --config packs/go/.golangci.yml ./...
0 issues.
STATUS: 0
gosec ./...
Files: 172
Lines: 29904
Nosec: 19
Issues: 0
STATUS: 0
```

These commands used Go 1.27.2 and the qualified development tool binaries.
Actual outputs are retained in factory-pr125-lint214.log and
factory-pr125-gosec-compatible.log. The tool module adds no runtime dependency.

The discarded sampled-running latch was independently observed missing a
genuine immediate second stop beside a healthy direct Bash control. Replace
only Linux's level observation with WSTOPPED/WNOHANG waitid notifications;
Cmd.Wait retains exit/reap ownership. The final unchanged Darwin observer with
the strengthened existing real PTY criterion passed under race:

```text
go test -race ./internal/native -ginkgo.focus='Native inherited terminal job control' -ginkgo.no-color -v -count=1
Ran 1 of 18 Specs in 0.867 seconds
SUCCESS! -- 1 Passed | 0 Failed | 0 Pending | 17 Skipped
ok github.com/anoop2811/software-factory-template/internal/native 1.269s
```

The active compiler/metadata fixture qualification separately ran 153 selected
acceptance criteria with 153 passed, zero failed and eleven runtime skips;
packaging ownership ran four with four passed. Updated Linux execution and
the complete current-head hosted gate still require their own CI results.

The subsequent real Linux trace showed that waitid alone did not close the
foreground-resume race: the child received SIGTTIN after its supervisor executed
terminal handoff before actually completing self-SIGSTOP. ADR 0098 records the
continuation-witness contract before the production correction. The supervisor
now registers SIGCONT, discards an older notification, and waits for actual
continuation before handing off the terminal and continuing the child.
Cancellation, leader exit and watcher cleanup remain selectable while waiting.

Actual Linux qualification used a Docker container with an init process so that
orphan cleanup was reaped correctly. Source was mounted read-only, and the
existing real-terminal and repeated-stop controls were unchanged:

```text
rtk proxy docker exec -e GOTOOLCHAIN=go1.27.2 -e GOMODCACHE=/tmp/factory-modcache -e GOCACHE=/tmp/factory-gocache -e GOPROXY=off -e FACTORY_AGENT_ROLE=reviewer factory-pr125-linux-native /bin/bash -c 'go test -race -v -count=1 ./internal/native > /tmp/factory-native-final-with-init.log 2>&1; status=$?; tail -8 /tmp/factory-native-final-with-init.log; exit "$status"'
Ran 18 of 18 Specs in 7.005 seconds
SUCCESS! -- 18 Passed | 0 Failed | 0 Pending | 0 Skipped
--- PASS: TestNativeOwnership (7.01s)
PASS
ok github.com/anoop2811/software-factory-template/internal/native 8.021s
STATUS: 0
```

The actual output was copied to factory-pr125-native-final-linux.log. Darwin
qualification of the same final continuation guard also passed:

```text
rtk proxy env FACTORY_AGENT_ROLE=reviewer GOTOOLCHAIN=go1.27.2 GOPROXY=off GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 go test -race ./internal/native '-ginkgo.focus=Native inherited terminal job control' -ginkgo.no-color -v -count=1
Ran 1 of 18 Specs in 2.518 seconds
SUCCESS! -- 1 Passed | 0 Failed | 0 Pending | 17 Skipped
ok github.com/anoop2811/software-factory-template/internal/native 3.198s
STATUS: 0

golangci-lint run --config packs/go/.golangci.yml ./...
0 issues.
STATUS: 0
```

Independent source review reported no unresolved finding in this correction.
These are local results; the hosted checks must run against the new commit.
The advisory model review skipped the large diff, and Copilot reported exhausted
quota; neither supplies a completed model review.

Current-head hosted installation gates passed on Linux and macOS, including
lint, gosec and vulnerability checks. Linux base qualification passed normal
inherited Ctrl-Z/fg but failed the immediate-restop fixture: buffered Python
print raised RuntimeError from SIGCONT while mainline stdout was active. The
production continuation correction remains; the separate fixture correction
uses descriptor output, retaining every event assertion and deadline. Python's
authoritative reentrancy documentation confirms this failure mode:
https://docs.python.org/3/library/io.html#reentrancy (fetched 2026-10-16).

The spec-writer made the minimal fixture correction and a separate reviewer
parsed both Python layers, confirmed the exact newline-terminated marker and
unchanged immediate SIGSTOP/control assertions, and reported no finding.
Repeated local execution used independent test processes because Ginkgo rejects
go test -count greater than one; that rejected invocation is not a test pass.
The Linux container also required its task-local Git safe.directory entry for
read-only source ownership before the fixture could build its probe.

```text
rtk proxy docker exec factory-pr125-fixture /bin/bash -c 'for iteration in {1..10}; do go test -race -v -count=1 ./internal/native "-ginkgo.focus=Native inherited terminal job control" -ginkgo.no-color >> /tmp/factory-tty-fixture-ten-independent-final-race.log 2>&1 || exit "$?"; done; tail -12 /tmp/factory-tty-fixture-ten-independent-final-race.log'
Ten independent runs each reported:
SUCCESS! -- 1 Passed | 0 Failed | 0 Pending | 17 Skipped
Final package: ok github.com/anoop2811/software-factory-template/internal/native 1.412s
STATUS: 0

rtk proxy /bin/bash -c 'for iteration in 1 2 3 4 5; do env FACTORY_AGENT_ROLE=spec-writer GOTOOLCHAIN=go1.27.2 GOPROXY=off GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 FACTORY_CLI_TEST_RACE=1 go test -race ./internal/native "-ginkgo.focus=Native inherited terminal job control" -ginkgo.no-color -v -count=1 || exit "$?"; done'
Five independent macOS runs each reported:
SUCCESS! -- 1 Passed | 0 Failed | 0 Pending | 17 Skipped
Final package: ok github.com/anoop2811/software-factory-template/internal/native 1.026s
STATUS: 0
```

Root read the complete retained logs, counted ten Linux and five macOS successful
criteria, and observed zero command exit status. Hosted CI must run again on the
fixture correction; previous-head successes do not qualify the new head.

On 2026-10-17 the user requested fewer test dependencies and Go replacements
for Python fixtures. ADR 0098 records the bounded conversion before source
changes. Native terminal and detached-process fixtures now re-execute the
already compiled test binary; Darwin/Linux PTY allocation uses the existing
x/sys module. The 18 criteria, four real-terminal controls and detached-group
assertions remain. No production file, module pin or Cgo dependency changed.
The remaining fixture/oracle inventory is in migration/TEST_DEPENDENCIES.md.

The interpreter-refusal wrapper prepended executable python/python3 tripwires
that record any call and exit 127. Before conversion, the complete native race
suite ran 18 criteria: 15 passed and the terminal/two group criteria failed.
The final same refusal check passed on macOS and Linux with no recorded calls:

```text
rtk proxy /bin/bash -c 'fixture_root=$(cat /private/tmp/factory-native-go-fixtures-root); env FACTORY_AGENT_ROLE=reviewer GOTOOLCHAIN=go1.27.2 GOPROXY=off GOCACHE=/private/tmp/factory-durable-recovery-go-cache GORACE=atexit_sleep_ms=0 FACTORY_CLI_TEST_RACE=1 FACTORY_TEST_PYTHON_CALLS="$fixture_root/python-calls-green" PATH="$fixture_root/bin:/Users/anoopgopalakrishnan/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.2.darwin-arm64/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin" go test -race ./internal/native -ginkgo.no-color -v -count=1 > "$fixture_root/native-no-python-green-mac.log" 2>&1; status=$?; tail -9 "$fixture_root/native-no-python-green-mac.log"; if test -e "$fixture_root/python-calls-green"; then cat "$fixture_root/python-calls-green"; exit 91; fi; printf "STATUS: %s; Python calls: 0\n" "$status"; exit "$status"'
Ran 18 of 18 Specs in 7.054 seconds
SUCCESS! -- 18 Passed | 0 Failed | 0 Pending | 0 Skipped
ok github.com/anoop2811/software-factory-template/internal/native 7.476s
STATUS: 0; Python calls: 0

rtk proxy docker exec -e PATH=/tmp/python-refused:/usr/local/go/bin:/usr/bin:/bin -e FACTORY_TEST_PYTHON_CALLS=/tmp/python-calls-green factory-pr125-native-go /bin/bash -c 'go test -race -v -count=1 ./internal/native -ginkgo.no-color > /tmp/native-no-python-green-linux.log 2>&1; status=$?; tail -10 /tmp/native-no-python-green-linux.log; if test -e /tmp/python-calls-green; then cat /tmp/python-calls-green; exit 91; fi; printf "STATUS: %s; Python calls: 0\n" "$status"; exit "$status"'
Ran 18 of 18 Specs in 5.337 seconds
SUCCESS! -- 18 Passed | 0 Failed | 0 Pending | 0 Skipped
ok github.com/anoop2811/software-factory-template/internal/native 5.351s
STATUS: 0; Python calls: 0
```

The Linux container uses init for orphan reaping and read-only source. Its
actual log was copied to factory-native-no-python-green-linux.log. A separate
compiler overlay replaced only child SIGCONT with SIGWINCH; the tracked file
was never changed. The overlay execution actually failed at resumed stdin:

```text
go test -race -overlay=/tmp/native-negative-overlay/overlay.json -count=1 ./internal/native "-ginkgo.focus=Native inherited terminal job control" -ginkgo.no-color -v
Ran 1 of 18 Specs in 6.142 seconds
FAIL! -- 0 Passed | 1 Failed | 0 Pending | 17 Skipped
FAIL github.com/anoop2811/software-factory-template/internal/native 6.155s
EXPECTED-FAIL STATUS: 1
```

The unchanged source then passed five independent Linux terminal race runs
with Python refused; each reported one passed, zero failed and 17 skipped.
The spec-writer separately observed five passing macOS terminal runs. Root
read and counted the five Linux summaries in the retained log:

```text
rtk proxy docker exec -e PATH=/tmp/python-refused:/usr/local/go/bin:/usr/bin:/bin -e FACTORY_TEST_PYTHON_CALLS=/tmp/python-calls-repeat factory-pr125-native-go /bin/bash -c 'for iteration in {1..5}; do go test -race -v -count=1 ./internal/native "-ginkgo.focus=Native inherited terminal job control" -ginkgo.no-color >> /tmp/native-terminal-repeat-green-linux.log 2>&1 || exit "$?"; done; tail -10 /tmp/native-terminal-repeat-green-linux.log; test ! -e /tmp/python-calls-repeat'
Final run: SUCCESS! -- 1 Passed | 0 Failed | 0 Pending | 17 Skipped
Final package: ok github.com/anoop2811/software-factory-template/internal/native 0.175s
STATUS: 0

golangci-lint run --config packs/go/.golangci.yml ./...
0 issues.
STATUS: 0
```

Three independent source-review lenses reported no surviving correctness,
safety/cleanup or coverage finding. Hosted CI must qualify this new commit;
the earlier 15-green head does not establish that. Python stays provisioned for
remaining fixtures and actual supported legacy/cross-language compatibility
oracles. A Go rewrite of those reference implementations would remove evidence.

## Decision 98 (2026-10-17 UTC): complete remaining factory orchestration in Go

The user authorized the complete remaining orchestration workstream after PR
#125: all three harness syncs, check/prerequisite wiring, evaluation/review and
shared helpers. ADR 0099 records the scope and compatibility/correction contract
before code. Use independent Ginkgo/Gomega RED before implementations, existing
Go supervision/configuration/publication primitives, no new module or Cgo
dependency, and fake models/providers for qualification. Preserve the configured
cost choices and the supported sourceable/host validation boundaries.

Native installation roles must activate Go adapters and shared bridges, not
merely add source commands beside copied shell business logic. Keep source-mode
legacy evidence until default bootstrap cutover, which is a separate release
workstream. Retain the fixed source-plan denominator and chat-only feature table;
status must distinguish implemented, qualified, merged and released behavior.

## Decision 99 (2026-10-17 UTC): make adversarial review bounded and explicit

User-approved ADR 0100 requires independent Ginkgo/Gomega TDD and model review.
Never execute PR-head code with secrets.
PR #126 stays separate, with ADR 0099 and Decision 98 reserved.

Manual reruns bind recorded PR revisions separately from trusted code provenance.

The user requested resolving PR #126 conflicts after #127 merged. Retain both
native orchestration and budgeted review routes and their independent acceptance
coverage. Rediscover the combined scheduling counts. Review the resulting head
from trusted main; an earlier review of 7e4f1b9 does not qualify the merged code.


## Decision 100 (2026-10-18 UTC): hand off official candidate releases to the Go factory

The user authorized the next delivery after merged PR #126: connect ordinary
installation and upgrade to authenticated prebuilt Go assets without a Go/Python
runtime prerequisite. ADR 0101 records the contract before production changes.
Use explicit immutable `--go-candidate TAG` selection while preserving existing
bootstrap defaults and fetch-only consent until pilot/default-cutover gates pass.

Publish and attest complete installation archives plus raw host-specific bootstrap
executables. An independently trusted GitHub CLI verifies repository, signer
workflow, tag, full commit and exact host subject/digest before chmod or execution;
then reuse strict Go staging and the existing whole-installation transaction.
Do not use the candidate to establish its own authenticity or add a shell archive
installer. Fresh init must select the installed Go runtime; recognized legacy and
subsequent Go upgrades retain explicit proposal consent, quiescence, checked ignored
backups, state/customization preservation and recovery. Independent Ginkgo/Gomega
RED precedes implementation. Automatic retention, real release authentication,
four-platform qualification, adopter pilot and default cutover remain separately
evidenced gates; this decision does not claim those gates complete.


ADR 0101's preimplementation refinements require a typed qualified selection overlay
in native init before any destination writes, retaining the ordinary 16 MiB file
limit and a separately streamed 256 MiB fixed runtime role. Fresh mode refuses
existing factory/private installation metadata, omits retired code upfront and
publishes activation only after required validation; no complete init rollback is
claimed. Go predecessor recognition requires freshly authenticated before images,
actual installed evidence and a closed supported generator recipe, never descriptor
trust or executing predecessor code. Candidate confirmation binds fresh release
identities and archive digests rather than random acquisition paths, while retaining
all project observations, explicit consent and fresh authentication under exclusion.


## Decision 101 (2026-10-18 UTC): parallelize Go acceptance without reducing qualification

After merged PR #128, the user approved priorities 1, 2 and 3 from the CI audit.
ADR 0102 records the contract before implementation: bounded two-process Ginkgo
execution for base and independent handoff scenarios, lean component fixtures,
per-spec reports and measured final-head timings. Preserve the complete criterion
inventory, all non-acceptance Go packages, Linux/macOS qualification, race/fresh-run
checks, failure propagation, source/image identity and crash/recovery assertions.
Keep the existing test/job allowances, runtime behavior and all quality stages.
Independent scheduler RED precedes runner wiring. Source cache redesign and
quality-stage consolidation remain outside this authorized slice.

The first hosted macOS handoff report exposed two undifferentiated native
ownership failures during installed-proof preparation. ADR 0102's qualification
addendum permits bounded, private cleanup diagnostics before another diagnostic
run, preserving the fixed typed error, cleanup order, deadlines and fail-closed
policy. A passing rerun alone does not establish the cause or close this failure.

## Decision 102 (2026-10-18 UTC): require positive terminal proof for Darwin exit reconciliation

Hosted qualification captured EPERM from group signaling after reported reap and
pipe drainage. ADR 0103 records the independent kernel probe and authoritative
XNU source before implementation. For Darwin natural completion only, an already
reaped leader and drained workers may proceed from EPERM to an explicit group
ESRCH observation within the existing deadline. No unresolved group, pre-reap
termination, timeout, interruption, overflow or unknown signal error may use this
path. Preserve the real exit code and fixed typed diagnostics. Independent RED,
negative controls, full-source review and protected-path human review precede
merge; no successful rerun substitutes for the required terminal proof.

## Decision 103 (2026-10-18 UTC): choose bounded Ginkgo workers from runner resources

The user requested CPU-aware parallel qualification beyond the fixed two-worker
limit after merging PR 129. [ADR 0104](adr/0104-adaptive-qualification-workers.md)
defines automatic CPU/memory budgets, a configurable cap, explicit reproducible
overrides and a two-group ceiling for release handoff. It preserves complete
qualification and adds no installed CLI or dependency. Go is already pinned to
1.27.2; no fictitious version upgrade or unmeasured timing improvement is claimed.

Review refinement for Decision 103: retain the cheap group, module-identity and
required-source guards before compiling the private worker helper. The exact
helper plan is the dispatch oracle for every selected partition; a bounds-only
check is insufficient to detect an accidentally clipped automatic worker count.
Independent fixture mutations establish the negative controls before the change.


## Decision 104 (2026-10-19 UTC): reduce installation fixture compression work

After merged PR #130, continue the measured CI optimization work with
[ADR 0105](adr/0105-installation-fixture-compression.md). Use faster compression
only for the aggregate-wire test fixture and avoid recompressing successful
staging inputs solely to obtain an expected digest. Preserve the full real
boundary cases, independent pre-execution input oracles, criterion inventory,
race settings, compiled subprocesses and publication/refusal assertions.
Measure before and after under CI's harness-race policy; no whole-workflow
speedup or new Go API benefit is inferred from a local focused measurement.


## Decision 105 (2026-10-19 UTC): retain one usable predecessor and prune qualified older backups

After merged PR #131, implement the approved release-blocking backup lifecycle
in AC 4.5/4.6 and FR-033/034 of the Go conversion specification.
[ADR 0106](adr/0106-go-backup-retention.md) defines automatic forward-release
retention, explicit holds/pruning, fresh ownership and alternate-recovery proofs,
preview binding, bounded durable cleanup and transparent exceptions before code.
Keep the existing generation recipe compatible and reuse native exclusion,
verification, publication and confined filesystem primitives. Outside-in
Ginkgo/Gomega RED precedes implementation; independent review and hosted
qualification precede human merge. No default cutover or release is claimed.


## Decision 106 (2026-10-19 UTC): qualify published attested release candidates through the public installer

After merged PR #132, the user authorized the next release milestone: actual
published-release qualification, rather than another locally staged bundle pass.
[ADR 0107](adr/0107-published-release-qualification.md) records the contract before
workflow implementation. Reuse existing authenticated acquisition and migration
engines in an opt-in native Ginkgo lane for fresh init, both genuine supported
Bash predecessors, state/customization preservation, inert ignored backups,
rollback and witnessed interrupted recovery. A trusted manual/reusable workflow
runs after asset upload with read-only permissions and exact tag/source identity.
Keep live per-target evidence separate from hermetic source checks, preserve the
approved minimum-OS gate and record any macOS 14 qualification gap explicitly.
Independent RED precedes wiring; no new CLI, dependency version, default cutover,
pilot completion, release publication or platform success is claimed by the lane.


Review follow-up (2026-10-20 UTC, PR #133): require every expected native asset
and the shared attestation bundle in the read-only guard before matrix scheduling;
presence grants no trust and leaves real per-subject verification unchanged.
Independent missing-asset RED precedes wiring. Simplify default non-cancelling
scheduling and retain bounded deadlines; inherited harness tools/read tokens are
qualified with synthetic child receipts rather than inferred from partial diffs.


Further review follow-up (2026-10-20 UTC): require existing policy-refusal status 2
for the interrupted installed-runtime probe, excluding signal death from the
negative oracle without changing runtime exit semantics. Preserve the separately
observed source-CI Git-init timeout and its same-head rerun in review evidence;
a source rerun is not actual published-release qualification.

Source-CI follow-up (2026-10-20 UTC): the retained PR #133 macOS handoff report
records a suite timeout with all 44 criteria passed and both longest indivisible
`Ordered` groups assigned to one worker. ADR 0107 now requires three coarse Ginkgo
scheduling buckets (2/1/0), preserving criterion identities, fixture ownership,
real recovery proofs, worker/resource limits, deadlines and source gates. An
independent real-scheduler oracle and removed-priority negative control precede
the three decorators. This is a source-CI scheduling correction; hosted performance
improvement and actual published-release qualification remain unproven.

## Decision 107 (2026-10-22 UTC): require the Go 1.27.3 security patch before candidate qualification

PR #133's current source CI at `4450120` passes its observed behavioral criteria
but fails the mandatory vulnerability scan with reachable GO-2026-6809:
`Found in: crypto/x509@go1.27.2; Fixed in: crypto/x509@go1.27.3`.
The [failed source run](https://github.com/anoop2811/software-factory-template/actions/runs/39613553886)
and [official Go advisory](https://pkg.go.dev/vuln/GO-2026-6809) establish the
required patch; [Go's release history](https://go.dev/doc/devel/release), fetched
2026-10-22 UTC, records Go 1.27.3 released 2026-10-19. Do not defer the patch to
an RC or suppress the scan. Record this decision before changing the active pins.

Move the factory compiler contract, root and isolated analyzer module declarations,
four factory-development workflows, exact compiler-scoped quality cache keys and
independent active valid-artifact fixtures together to 1.27.3. Preserve tool
dependency versions, adopter language packs, immutable Bash references, generation
recipes, malformed/wrong-compiler controls, criterion counts, deadlines and
historical evidence. The existing strict source-artifact contract in
docs/adr/0098-whole-installation-upgrade-and-rollback.md:574 still requires
repackaging previously unreleased Go candidates; do not silently accept mismatched
compiler metadata. An independently updated workflow expectation must fail against
the old pin before implementation, followed by source, packaging, race, quality,
vulnerability and hosted native qualification with the patch. No default cutover,
pilot completion or release publication is authorized by a passing source check.

Review follow-up (2026-10-22 UTC): the shell assertion for the privileged
workflow's compiler also accepts prefix versions such as 1.27.30. Require an
exact complete value and observe the prefix-version negative controls before
claiming the assertion is effective. The read-only source/bundle workflows
currently retain their existing mutable checkout/setup-go tags; this does not
violate the privileged-review-only policy. Accept the bounded hardening to
pin those same already-fetched versions to their existing immutable commits,
without a dependency upgrade: checkout v7.0.1 at
`3d3c42e5aac5ba805825da76410c181273ba90b1`, setup-go v7.0.0 at
`b7ad1dad31e06c5925ef5d2fc7ad053ef454303e`. Independent baseline comparisons
permit only these explicit reference substitutions alongside the compiler patch;
all other operands, checks, permissions and source criteria remain unchanged.

Hosted-CI follow-up (2026-10-22 UTC): source run 39725376503 passes five Go
jobs but the macOS base criterion reads an empty PID from the existing live
transition fixture (`strconv.Atoi: parsing "": invalid syntax`). Its fake native
help process creates the published path before `Path.write_text` writes the PID;
the reader correctly waits for publication but observes that intermediate inode.
Publish the complete fixture PID by writing and closing an exclusive private
sibling, then atomically renaming it to the ready path in the same directory.
Keep the production controllers, reader deadline, PID parsing, process-liveness,
real flock and durable-marker assertions unchanged. An independent temporary
overlay must witness the old empty-publication window and the corrected complete
publication before rerunning the actual transition lifecycle criteria. This is a
test-fixture handshake correction, not evidence of an adopter runtime failure;
ordinary criterion identities and the 2,996 source census remain unchanged.

## Decision 108 (2026-10-22 UTC): describe the project consistently for repository and website discovery

Anoop requested a populated GitHub About section and search optimization of the
project site while the separately approved v0.2.0-rc.1 release rehearsal proceeds.
The repository API currently reports null description/homepage and no topics.
CNAME and GitHub Pages identify https://softwareaifactory.sh/ as the intended site;
the extra-w spelling supplied in chat does not resolve. Preserve that canonical
domain rather than inventing or changing domain ownership.

Describe the actual main-branch factory and its Codex, Claude Code and OpenCode
support, independent checks/reviews, budget controls, observability and bounded
loops. Add factual repository topics and the canonical website. Update descriptive
title/snippet/share metadata, a static crawlable brand favicon, WebSite/WebPage
and SoftwareSourceCode JSON-LD, a single-canonical-URL sitemap and its robots
reference. Keep meaningful visible product text aligned with metadata. Do not
add fictitious ratings, pricing claims, unreleased-default Go claims, keyword
stuffing, a search endpoint that does not exist or noncanonical sitemap entries.
Preserve the existing visual identity, CSP, analytics preferences and runtime
installation behavior. No new product dependency is required.

Google's primary title/snippet, site-name and sitemap documentation and Schema.org
SoftwareSourceCode were fetched on 2026-10-22 before edits:
https://developers.google.com/search/docs/appearance/title-link,
https://developers.google.com/search/docs/appearance/snippet,
https://developers.google.com/search/docs/appearance/site-names,
https://developers.google.com/search/docs/crawling-indexing/sitemaps/build-sitemap,
and https://schema.org/SoftwareSourceCode. These changes improve discoverability
signals; they do not establish indexing, rankings or Search Console ownership.
Validate actual generated HTML/JSON-LD, XML, local asset paths and the diff before
opening a reviewable PR. Observe deployed responses separately after merge.

Before the operator change, the public HTTP homepage returned 200 rather than
redirecting to HTTPS; Cloudflare fronts Pages and Pages reports no origin HTTPS
certificate. Canonical metadata is not a server redirect. After Anoop enabled
the Cloudflare setting, independent curl checks at 14:19 UTC observed HTTP 301
with Location: https://softwareaifactory.sh/, then HTTPS 200 after exactly one
redirect. That observed edge change is separate from these repository edits.

## Decision 109 (2026-10-23 UTC): document the native CLI and the v0.1.6 upgrade boundary

Anoop requested an audit of the public index against delivered source, a usable
command reference and README instructions for moving from v0.1.6 to the planned
v0.2.0 Go replacement. GitHub release readback on 2026-10-23 identified
v0.1.6 as latest stable and showed no published v0.2.0 or Go candidate. Existing
source and opt-in release handoff are implemented; default selection, published
native qualification, adopter pilot and stable publication remain separate gates
in docs/migration/GO_RELEASE_READINESS.md.

Add a user-facing command reference grounded in the actual source command map
and safe help invocations. Distinguish the ordinary script launcher from the
native Go command surface; one public factory CLI remains the adopter interface.
Keep staging, packaging and protocol entrypoints as maintainer internals. Explain
command purpose, usage, side effects and explicit model-cost choices, linking to
the existing detailed guides instead of copying their contracts.

Add one upgrade guide for supported v0.1.6 adopters: release availability and
prerequisites, authenticated read-only candidate preview, digest-bound consent
with a quiet maintenance window, post-upgrade checks, classified script retirement,
inert ignored recovery, retention and safe refusal/recovery. Give v0.2.0 commands
as a conditional recipe for a complete published release, not as an available
upgrade today. Existing source/ref updates keep their current script selection.
Do not manufacture a release or assert seamless migration before its gates pass.

Update the README and website with the source/runtime boundary, the guides and
concrete developer use cases. Correct conflicting maturity or stale example counts
only against existing project evidence. Preserve the public installer, runtime
selection, CSP, analytics and enforcement. This is a documentation change, not a
runtime cutover. Validate command examples without paid model calls, parse page
metadata, resolve local links/citations and independently review the final diff.

## Decision 110 (2026-10-24 UTC): preserve attestation bundle format in private verification snapshots

The first published Go candidate, v0.2.0-rc.1 at
5ef20c186676069229cae3781c85ec509f377af2, built and attested all twelve native
subjects in release run 40103396983. The real Linux amd64 and arm64 qualification
jobs then refused initialization/upgrade before activation: the GitHub verifier
reported `bundle file extension not supported, must be json or jsonl`.
Their retained release.json artifacts identify the exact authenticated subjects;
all five live scenarios failed on each observed Linux target. This is an observed
candidate consumer defect, not successful migration evidence. RC1 now carries a
failed-qualification notice; v0.1.6 held the Latest designation at that milestone.

The generic staging component copies caller-owned inputs into private pinned
custody, but names the attestation snapshot `attestation`, discarding the format
suffix consumed by the real verifier. Keep verifying those exact private bytes;
never pass the mutable original path or weaken the signer/source/digest checks.
Preserve the supplied filename extension when naming the confined attestation
snapshot, with one shared name derivation for copying and verifier arguments.
Retain both JSON and JSONL behavior rather than renaming every input to JSONL;
unknown/absent suffixes remain subject to the verifier's existing refusal.

An independent test author must reproduce the public staging failure with a
strict consumer-format boundary before production edits. Qualify JSON and JSONL,
private same-byte custody, and unchanged refusal/ownership behavior; retain the
existing live four-target lane as the actual GitHub trust oracle. Do not edit the
published RC1 source/tag/assets. After a reviewed correction, publish a new
candidate and rerun real native authentication/init/upgrade/rollback/recovery.
Minimum-OS evidence, adopter pilot and stable/default cutover remain open.

Authoritative GitHub CLI parser source was fetched on 2026-10-24 before the
correction: https://github.com/cli/cli/blob/4f2cfe92e3499f8581bf39db77e0a1431fa7b55c/pkg/cmd/attestation/verification/attestation.go.
GetLocalAttestations dispatches by filepath.Ext; the JSON and JSONL parsers have
different single-bundle/stream semantics. This confirms preserving format rather than
only appending one universal suffix.

Observed correction checks on 2026-10-24: independent public-format criteria were
2 failed/1 passed before production edits, then 3 passed. Broader race-enabled
staging/source-image checks passed 124/124, targeted pinned-CI lint reported
`0 issues.`, and Go vet exited 0. The corrected public stager additionally passed
real GitHub authentication with RC1's actual signed Darwin arm64 image and both
JSON/JSONL bundle forms. Detailed commands and their scope are recorded in
PUBLISHED_RELEASE_QUALIFICATION.md; these are not new-candidate migration results.

CI follow-up retains the same 2,999 source criteria and changes only the active
scheduler census from 2996/2855 to 2999/2858; its native partition criterion passed
with all disjoint/exhaustive identities and quality stages retained. The advisory
review's one confirmed minor fixture gap is addressed with public caller modes
and forced-private snapshot assertions. A mode-breaking temporary compiler overlay
failed both valid cases; unchanged production passed all three. These test-only
follow-ups do not alter the staging correction or broaden the release claim.

A later Linux installation job at head 33507ff failed the unchanged committed
cleanup interruption criterion: after acknowledging SIGSTOP and reading the
pending marker, SIGKILL was followed by an absent marker. The observer currently
reads its witness immediately after sending SIGSTOP, without confirming actual
process stop. Investigate that asynchronous-observation gap before changing any
runtime behavior. A test-only correction must observe actual stopped state before
accepting the journal/pending witness, preserve the SIGKILL/result/pending checks,
and retain the existing bounded attempts. It must not convert an unwitnessed
healthy completion into a successful crash/recovery claim or add production fault
flags. Use an independent controlled observation-race probe and the real recovery
criterion to qualify any fixture correction.

The independent observer probe omitted only the first SIGSTOP and returned its
successful acknowledgement after the actual healthy completion. Old observation
failed (0 passed/1 failed); corrected observation rejected that attempt, then
required a real stopped committed/pending child and SIGKILL recovery (4 passed).
The unchanged final four recovery criteria passed natively on Darwin arm64 under
the race detector in 195.659 seconds, including the adjacent forward/reverse applying witness with
exact SIGKILL and unchanged stopped-journal bytes. The published five-criterion
lane was compiled/discovered only; no live replacement qualification is claimed.
Three independent review lenses found no remaining observer issue.

The same source CI run also recorded a separate macOS healthy-control Git-init
proof timeout at the existing five-second deadline. Its cause is unproven; retain
the production bound and assertions. The unchanged archive-subject criterion then
passed locally (1 passed/0 failed in 23.962 seconds). Inspect the next head's full
native CI; do not infer hosted success or change the source timeout from that
local result.

## Decision 111 (2026-10-25 UTC): rehearse migration and a disposable adopter feature cycle

Anoop requested actual adopter migration, product tests and a reversible feature cycle
to gather release-readiness evidence. The observed original checkout is clean at
an independently recorded project revision, with factory marker an older source revision,
project-specific hooks/configuration and Go/TypeScript product code. Its files must
remain unchanged. The corrected factory source is bb8815a5f214fc9977fccdb4d111fb3e93a62426
in unmerged PR #136; RC1 remains failed. A local source build is explicitly
unauthenticated rehearsal evidence, not a replacement published candidate.

Use an isolated independent clone and record original file/mode, Git, configuration
and runtime-history identities before testing. Try the exact observed installation
first; preserve unsupported/customized blockers rather than replacing markers,
forcing ownership or deleting hooks to manufacture success. If necessary, run a
separately labeled supported-v0.1.6 fixture containing unchanged adopter product code
alongside that exact-state refusal. That fixture does not establish migration of
the existing adopter installation.

Run baseline and post-change product checks, native factory health and harness
wiring checks where available. A minimal temporary HTTP health-response feature
will be specified/tested independently with Ginkgo/Gomega before implementation;
exercise failure, success and feature reversal, then installation rollback if a
qualified migration is available. Keep all feature changes in the isolated clone.
Use private disposable database/services and existing declared language tools;
never connect tests to the user's data, copy credentials, call paid models or
publish the throwaway feature. Record blocked prerequisites and pre-existing
failures separately from migration regressions.

Retain a concise evidence report with exact source/target identities, commands,
outcomes, preservation/cleanup/rollback observations and unexecuted checks.
Compare the original checkout again at the end. No release gate is closed merely
by a local rehearsal; actual signed native qualification, minimum-OS evidence,
operator acceptance and default cutover retain their independent contracts.

Observed rehearsal outcomes: actual older adopter preview produced 24/26 ownership
blockers for the two supported profiles; its attempted apply changed no existing
file and created only the transition coordination lock. A genuine fresh-v0.1.6
fixture with identical product code/configuration migrated locally in 18.697s.
Backend, frontend build/type and three native manual harness checks passed;
frontend Vitest had no tests and the same invite browser criterion failed before
and afterward. The independently authored health-header criterion failed, passed
after implementation, then failed after reversal; the test was disposed and all
product source restored. Clean rollback succeeded; rollback after new loop history
was correctly blocked without erasing accounting. Original 207-file/HEAD/index/status
fingerprints matched; owned containers and VM/data were removed.

The trial also exposed a confirmed release blocker: native doctor requires execute
permission on scripts/lib/config.sh even though the declared installed bridge is
sourceable 0644. Independent review reproduced it and identified native fixture
chmod 0700 masking. Correct the readable-library versus executable-hook boundary
with independent installed-mode regressions before another published candidate.
The local evidence and all qualifications are recorded in ADOPTER_REHEARSAL.md; no new
release gate is marked complete by these observations.

## Decision 112 (2026-10-25 UTC): diagnose sourceable core libraries using their actual installed permissions

Anoop requested correction of the issues found in the adopter rehearsal and merged
PR #136 as f902a29b46d88d483ac25d760573060db7983689. Preserve the completed
attestation correction and sourceable bridge mode. The current native doctor
incorrectly checks scripts/lib/config.sh as an invoked executable even though
ADR 0098 declares it a readable regular sourceable library at mode 0644.

Correct the diagnostic classification: require the sourced library to be a
readable regular file, and retain readable/executable requirements for invoked
core hooks. Missing, unreadable or non-regular required entries remain failures;
ordinary inert/warning choices retain their existing exit semantics. Do not chmod
installed assets to resemble the frozen legacy fixture, broaden migration
ownership, delete modern controller history, weaken gate proofs or change model/
provider/dependency versions.

An independent test author must first demonstrate RED through the compiled public
CLI with the real installed library mode. Include an actual qualified installation
and focused missing/unreadable library plus non-executable invoked-hook controls.
Retain legacy-parity fixtures separately, without using their chmod0700 layout as
the sole native health oracle. Update only the scheduler's independently checked
coverage census when adding criteria. Root implementation follows observed RED,
then targeted race/static checks, adopter reproduction and independent review.
Rehearsal findings remain historical; append correction evidence instead of
rewriting the original failed observations into successes.

Decision 112 qualification observed: the independent nine-criterion RED had five
passes and four failures, including an actual upgraded installation rejecting its
own 0644 bridge. The correction passed all nine in 148.215s. All 60 native-doctor
criteria passed in 127.811s; after the lint-required switch refactor, all 8 focused
permission criteria passed in 8.767s. Pinned CI lint reported 0 issues, Go vet exited 0,
and the security scan reported 0 issues across 4 files. Three independent review
lenses found no actionable finding. The frozen source census was seen failing
at 2999 vs 3008, then passed actual disjoint/exhaustive discovery at
3008 = 2866 base + 98 installation + 44 handoff. No declared installation mode changed.

Decision 112 review follow-up: the advisory review completed all eight files and
ten fragments. Distinguish missing, inaccessible and non-regular entries; pin the
negative-case reason, register mode cleanup before guards, and require empty stderr
for healthy native and installed checks. The two directory diagnostics were seen
failing before correction; all eight permission criteria then passed in 12.353s.
The targeted pinned lint reported `0 issues.` and `go vet ./internal/doctorcmd
./acceptance` exited 0. Keep actual permission-denial guards fail-closed rather
than skipping them under privilege. Keep the fixed source census as the independent
coverage oracle alongside disjoint/exhaustive identity discovery.

Decision 112 final review follow-up: capture and restore each unreadable fixture
entry's observed original permissions; os.WriteFile preserves an existing mode.
The eight focused race criteria passed in 7.865s after this test-only correction.
A disposable Linux root/non-root probe refuted the advisory claim that root can
execute 0644/0000 hooks: X_OK denied both, while R_OK agreed with actual file opens.
Retain real access checks rather than substitute mode bits or skip negative proofs.
The immutable pre-correction link and the approved Linux/macOS target boundary
remain valid; repeated path stats in a read-only diagnostic add no activation
authority or claim of atomic concurrent-filesystem classification.

## Decision 113 (2026-10-26 UTC): correct the boundaries exposed by live RC2 qualification

After the reviewed merge of PR #137 as
`f6c179abba9e1062452f6cd6a51ba693fbcfa0f8`, publish v0.2.0-rc.2 as an explicit
prerelease without changing latest stable. Its source tree equals the reviewed
head that passed all 18 checks. Release run 40252592120 passed four native builds,
authentication of all twelve subjects, upload of fourteen assets and the release
guard. The four live qualification jobs failed: three of twenty scenario criteria
passed. The retained source, tag and assets remain unchanged; release notes mark
the candidate unqualified for migration. v0.1.6 held the Latest designation at that milestone.

The complete retained reports identify three separate boundaries:

1. The required-entry conflict preview returns the documented status 2 with a
   machine-readable proposal. The live evaluator incorrectly requires stderr.
   Require the exact preserved required entry and its blockers/conflicts in one
   valid proposal, rather than substituting an error-stream assertion. Keep
   non-conflict, malformed, trailing, wrong-path and operational failures rejected,
   and retain the read-only project snapshot proof.
2. Repeated recovery of an already completed transaction with no pending marker
   is refused because the record retains its historical owned-marker identity.
   Keep that identity as historical evidence. Distinguish present-marker cleanup
   from a freshly qualified completed replay: only a committed, direction-matched,
   fully reauthenticated and requalified installation may receive a confirmed
   no-op under exclusion when the marker is absent. Preserve all source, manifest,
   role/observed-identity, state, ownership, consent and direction checks. A partial
   transaction without its marker, a new/foreign/replaced marker, changed asset or
   state and disagreement with the manifest remain refusals. Replay must not
   rewrite assets, journal, backup, accounting or history. Independently extend the
   genuine forward/reverse interruption and committed-cleanup proofs to exercise
   a second preview and confirmed apply, with preservation and refusal controls.
3. The Linux arm64 dependency control observes a forbidden-tool probe, but the
   artifact does not retain its contents or caller. Optional npm dependency setup
   is a concrete possible source, not a proven attribution. Retain the poison
   contents and command boundary in diagnostics, establish a controlled source of
   the attempt, and preserve the compiler/interpreter-free shipped Go contract.
   Do not erase the flag, skip the platform or silently weaken that control.

Independent test authors own evaluator and regression changes before production
edits. Review findings pass the review-diamond verifier. A harness-only correction
can requalify unchanged signed assets; any runtime correction requires a reviewed
new candidate, not replacement RC2 assets. Minimum-OS evidence, the customized
adopter reconciliation/acceptance, default Go cutover and final audit remain open.

Decision 113 npm boundary refinement: Go-selected initialization must install its
optional OpenCode JavaScript dependencies without running transitive package
lifecycle scripts. Use npm's explicit `--ignore-scripts` policy for that selection;
preserve the existing legacy/source initialization behavior and dependency pins.
The optional native MessagePack acceleration chain can fall back to node-gyp and
probe Python; it is not a required factory interpreter. Independently demonstrate
the lifecycle attempt with a controlled real npm fixture and the compiled public
candidate init, then prove the install is successful without that attempt. Keep
the published forbidden-tool control and improve its diagnostics. Validate the
pinned plugin's JavaScript import/fallback without lifecycle scripts; do not infer
live client integration from package import alone.

Authoritative npm configuration documentation was fetched 2026-10-26 UTC:
https://docs.npmjs.com/cli/v11/using-npm/config/#ignore-scripts . It specifies that
this option suppresses package.json lifecycle scripts during installation; it does
not suppress commands explicitly requested through npm run/test. The upstream
MessagePack package describes its native addon as optional:
https://github.com/kriszyp/msgpackr . No dependency or npm version is changed.

Decision 113 retained-row refinement: the first corrected replay regression found
additional terminal blockers. Exact retained preview identities refute an ordinary
self-test mutation: recovery deliberately skips rows already at their requested
image, leaving their phase unobserved and ObservedAfter absent. For a row never
marked applied/reversed, terminal qualification may instead use full identity
equality with its original Before observation, after manifest agreement and fresh
baseline qualification. Forward still requires the target image; reverse still
requires the baseline image. Keep the earlier changed-observed refusal and every
inode, timestamp, owner, link, mode and byte check. PreparedAfter or equal bytes
alone cannot grant custody; a foreign equal-byte replacement remains a refusal.
This also supports existing committed recovery records without rewriting history.

Decision 113 recovered-observation refinement: the Go-to-Go forward and reverse
replay criteria then each blocked the same retained scaffold leaf. Source recovery
can qualify an already published prepared inode and retain it without creating a
full postpublication observation. The cleaned-up fixtures do not establish the
exact original prepared fields, so retain that attribution as a source-supported
explanation. Before the first actual recovery/rollback commits, reobserve each
originally changed row which the fresh plan retains. Require its complete current
identity to equal the consent-bound Before and its bytes/mode to equal the desired
After, then persist the actual ObservedAfter and applied/reversed phase in the
existing committed save. Preserve original Before/ExpectedAfter/PreparedAfter and
the before-image manifest. Completed replay still writes no records; terminal
qualification must not accept PreparedAfter as a substitute for final custody.

## Decision 114 (2026-10-26 UTC): record RC3 evidence and keep qualification tool identities explicit

PR #138 merged as `95486ecdd3868a319a0e6362ee99cafd8f154200` after eighteen
successful exact-head checks. Its tree equals the reviewed head. Published
v0.2.0-rc.3 uses that source; release run 40275363119 passed all four native builds,
attestation/authentication of twelve subjects, upload of fourteen assets and the
release guard. Original per-target reports record five actual live criteria
passed on each target, twenty passed and zero failed overall. The candidate and
harness identities match. These are published binary outcomes, distinct from
source-only tests. The observed systems are Ubuntu 24.04.5 on both architectures,
macOS 14.8.9 arm64 and macOS 15.7.9 amd64. The last does not establish macOS 14
Intel support; retain the full minimum-OS gate. v0.1.6 held the Latest designation at that milestone.

Keep the mandatory operator pilot in Q5 of
specs/001-go-runtime-conversion.md:484. Q1 at
specs/001-go-runtime-conversion.md:480 requires only v0.1.6 and the approved
immutable Bash baseline as initial predecessors; preserve unsupported customized
installations without forcing activation. Decision 111 permits a separately
labeled genuinely initialized supported installation containing real application
code. Reconciliation of an unsupported original checkout is separate adopter
work, not an additional initial-release prerequisite. Correct later checklist
wording that implies otherwise. The evidence period/exit criteria and operator
acceptance remain required; no calendar duration is invented here.

The merged-source macOS base job in run 40275252277 separately repeated the
unchanged archive-subject healthy control's isolated Git-init timeout: 5.091s,
exit -9, child exit confirmed and ownership not uncertain. Its original report
remains failed evidence; it does not change the successful published outcomes.
The runner checkout uses `/opt/homebrew/bin/git`, while the native handoff fixture
removes its Git poison and forces `/usr/bin:/bin`. This dependency-identity
mismatch is observed; the cause of the delay remains unproven. Before changing
runtime policy, compare exact real Git identities with fixture-owned bounded
trace diagnostics and the existing criterion. Preserve real Git output/status,
poisoned compiler/interpreter boundaries, all assertions and the production
five-second deadline. A fixture correction may explicitly select the qualified
harness Git, but must not claim to prove the unrelated implementation cannot
stall or silently relax platform support. Do not repeatedly rerun a recurring
failure without collecting new evidence.

Provenance: [published RC3 run](https://github.com/anoop2811/software-factory-template/actions/runs/40275363119)
and [merged-source run](https://github.com/anoop2811/software-factory-template/actions/runs/40275252277),
observed 2026-10-26 UTC. Original reports and logs are retained locally; no private
adopter data belongs in the public release evidence.

Decision 114 fixture-selection evidence: an independent transparent wrapper
executes the captured absolute real harness Git unchanged and records only
commands in `factory-init-ignore-*` scratch directories. The old archive-subject
criterion passed (1 passed, 0 failed, 23.524s), but recorded zero such calls; the
separate required-witness assertion exited 1. After explicitly symlinking the
resolved harness Git into the native fixture's existing isolated tools directory,
the same criterion passed (1 passed, 0 failed, 19.904s) and recorded 33 actual
ignore-proof Git commands, including init and check-ignore. Healthy installation,
wrong archive-subject refusal and no-publication assertions remain unchanged.
This establishes the dependency-selection correction, not the cause of the other
Git's timeout. The ordinary source census stays 3008; no criterion, poison,
production deadline or runtime implementation changed.

## Decision 115 (2026-10-27 UTC): complete the README command guide and require an actually live timeout witness

The README links the CLI reference but does not explain every registered public
command. Add a concise purpose/example table for all seventeen public commands
(sixteen operations plus help), including Go-only availability, execution boundaries and links
to detailed options, recovery and backup controls. Match the actual CLI surface;
do not imply uniform flags or activate spending while demonstrating a command.
Clarify the live qualification census: 3008 ordinary criteria plus six tagged
criteria make 3014; selecting five live criteria leaves 3009 focused-out cases.
Retain required file:line citations and the approved Ubuntu 24.04 floor.

PR #139's Linux source job separately failed the existing timeout-before-reap
fixture in internal/native/natural_exit_test.go. Its child is `read line` with
empty stdin, so EOF can terminate it naturally before cleanup. The actual CI
diagnostic correctly reports `reaped_before_signal=true`; a short deadline does
not establish a live-child witness. Keep production reconciliation unchanged.
For the publication/cancellation/timeout cases that require a pre-reap child,
use a self-contained child that cannot exit merely from stdin EOF. Before the
real group signal, require the actual leader to remain alive and the wait witness
not to be closed. Preserve the real signal/reap, typed EPERM uncertainty,
exactly-one-signal, outcome and diagnostic assertions and existing deadlines.
Independent test authors own this fixture correction; no skip or retry replaces
the missing witness. The ordinary acceptance census remains unchanged.

Record the resolved evaluator Git identity in the existing native handoff
fixture's retained report as diagnostics; keep portable harness selection rather
than hardcoding a Homebrew or system path. Its output/status, isolation and
compiler/interpreter poisons remain unchanged. The earlier Git delay's cause is
still unproven. No runtime/default-selection or minimum-platform policy changes
are authorized by this decision.

Provenance: [PR #139 Linux source run](https://github.com/anoop2811/software-factory-template/actions/runs/40335635683),
observed 2026-10-26 UTC; its original log records the true prior-reap diagnostic.
The public command registry is internal/cli/cli.go:75; platform and pilot scope
remain specs/001-go-runtime-conversion.md:481 and specs/001-go-runtime-conversion.md:484.

Decision 115 test-owned cleanup refinement: an EOF-independent live fixture must
also have bounded teardown if the supervisor under test fails to signal or an
assertion aborts. Retain the exact spawned Process through the existing wait
seam; use that owned object for cleanup rather than a potentially stale raw PID.
Await completion of the existing sole waiter, never start another Wait. This
independent cleanup must not increment the tested signal counter, fabricate
reaping or turn a failed supervision assertion into a pass. Preserve the real
pre-reap liveness witness and all production deadlines. Exercise the missing-
signal failure path with a bounded test-only mutation before claiming teardown.

Decision 115 observed follow-up (2026-10-27 UTC): the three corrected pre-reap
criteria passed with actual liveness assertions; the final full native race suite
passed all 33 criteria in 12.515s. A test-only compiler overlay omitted the
supervisor's real group termination. The existing real-leader ESRCH assertion
still failed (0 passed, 1 failed, 5.009s), while the retained teardown entry records
an actual owned Process kill and confirmed completion of the original waiter.
The control proves cleanup without concealing failed supervision. The existing
archive-subject criterion passed in 21.206s and retained two resolved-Git report
entries. The actual Go help and registry inventory match all seventeen README
commands, including exactly the five Go-only entries. Tagged scoped lint reports
zero issues. These local observations do not claim new-head hosted CI passed.

## Decision 116 (2026-10-27 UTC): disposition the final PR 139 review against the complete source

PR #139 merged as `87ac3679302272e9a5c24073f9fb0846a5c91ac3` after eighteen
successful checks. Its tree equals reviewed head
`006d769b1437cce7959699b68f5e40fb053ab7f5`. The earlier review received a reply,
but the final-head review did not. Check every final finding against the complete
source and reply to that exact reviewed head before advancing release work.

There are sixteen registered operations plus separately handled help, seventeen
public commands total. Clarify that wording without changing the count. Native
supervision returns immediately when Start fails; only successful Start reaches
the wait seam, before the publication callback. The suggested nil-process path
is not present in this implementation. Portable selection from the trusted
harness PATH and its retained resolved identity remain the approved Git policy.
No new hardcoded path or stronger authentication requirement is inferred.

Signal zero checks PID existence/permission and does not independently distinguish
a zombie. Describe that supplemental probe precisely; retain the EOF-independent
child, outstanding waiter and real signal/reap assertions. The single cleanup
timer intentionally bounds capture and wait confirmation together. Resetting it
would expand the allowance; preserve it and describe expiry as failure to confirm
within the allowance rather than proof that the process was never reaped.

Resolve the cited lines against current source. Keep the restricted-PATH citation,
explicitly label lesson 100's failing revision as historical and add its current
Git-selection pointer. Point lesson 101 directly at the EOF-independent child.
These are wording/citation and test-diagnostic clarifications; no runtime,
assertion, cleanup bound, platform scope or release status changes.

Provenance: [final-head review](https://github.com/anoop2811/software-factory-template/pull/139#issuecomment-6432936082),
[prior-head response](https://github.com/anoop2811/software-factory-template/pull/139#issuecomment-6432918852)
and complete source at merged revision above, read 2026-10-27 UTC. There are no
inline review threads on PR #139; the advisory issue comment requires an explicit
finding-by-finding reply rather than a fabricated thread-resolution claim.

## Decision 117 (2026-10-27 UTC): admit inherited terminal work before child execution

PR #140's Linux base run 40447328159 failed the real inherited Ctrl-Z/fg
criterion. Its transcript records initial child foreground false, prompt return,
and another stop after fg without resumed input. Direct Bash and both repeated-
stop controls passed. The report does not retain the stop signal, so SIGTTIN is
not asserted as the observed cause of that particular run. Keep the original
failed evidence rather than retrying or extending its deadline.

Two boundaries require independent qualification. The PTY observer waits for a
child PID marker, takes one foreground snapshot and sends Ctrl-Z even when that
snapshot is false. Require actual terminal foreground ownership within the
existing observation allowance before injecting Ctrl-Z; retain a failure and
transcript when ownership is not observed. Do not resume a child automatically,
clear stop evidence, replace the immediate-input program or skip either platform.

The runtime separately creates a new child process group, starts the child and
only then transfers foreground from the parent. Child code can attempt inherited
terminal input in that window. Independently force the real start boundary to
retain the child's initial controlling-terminal group before allowing the parent
to continue. This must produce an actual wrong-group RED on the old ordering,
not merely a compilation failure or elapsed-time assumption. A private start seam
may delegate to Cmd.Start unchanged alongside the existing process-operations
seams; it is not a shipped flag or environment-controlled behavior.

Capture eligible parent terminal ownership before Start. For an inherited TTY
currently owned by the supervisor group, use the standard library's child-side
SysProcAttr.Foreground/Ctty handoff before executable code can read input.
Preserve non-TTY and background-caller behavior. Retain the saved parent group for
normal cleanup and restore it if execution fails after the child-side handoff.
Keep resumed-job handoff, fresh continuation and genuine immediate re-stop
handling, sole exit/reap ownership, bounded cleanup and cancellation unchanged.
Independently cover initial input, failed Start restoration and the existing real
Ctrl-Z/fg/direct/re-stop controls. New helpers stay test-only; no dependency,
interpreter, Cgo or public CLI surface is added.

The existing Go 1.27.3 Linux and BSD syscall source was inspected before this
change: Foreground implies Setpgid, Ctty names the parent descriptor, and the
child performs TIOCSPGRP before exec and signal-mask restoration. API reference
fetched 2026-10-27 UTC: https://pkg.go.dev/syscall#SysProcAttr . Preserve all other
tool pins and platform requirements. A runtime correction requires a newly
reviewed candidate; RC3's recorded twenty passing scenarios remain immutable
evidence about its original source, not qualification of this correction.

Local qualification retained the old-ordering RED: the child reported process
group 28343 while its terminal foreground was supervisor group 28342, before
the parent's Start callback returned. The corrected Darwin arm64 native race
suite ran 37 criteria in 12.708 seconds: 37 passed, zero failed or skipped.
Four new criteria cover initial real input with a duplicated parent descriptor,
actual ENOEXEC restoration, a genuine background caller and cancellation after
admission. Removing the saved-terminal restoration separately failed both real
failed-exec and cancellation foreground assertions; the latter still proved
SIGKILL reap and ESRCH, isolating restoration from process cleanup.

The pinned native lint command returned `0 issues.` and Linux amd64 test-binary
cross-compilation exited zero. Cross-compilation is not Linux execution; the
replacement PR head must pass hosted Linux and macOS checks and receive its own
completed review before merge. Local reports and negative-control overlays are
retained under `.factory/qualification/pr140-foreground-20261027/`.

## Decision 119 (2026-10-29 UTC): qualify complete review input beyond GitHub's diff limit

PR #141's raw GitHub diff request failed with HTTP 406 at the service's 20,000-line
ceiling before any provider call. Retain complete coverage and trusted-base
execution: the normal diff remains first, and only 406 permits bounded per-file
reconstruction with exact tree/mode evidence and strict context/resulting-blob
identity checks. Missing, stale, truncated or unsupported content still refuses
before model spend. ADR 0109 records the contract and independent qualification.

Ship the review repair through a small main-based prerequisite PR because the
privileged workflow builds trusted main code. Do not run PR-head code with keys.
Rebase and repeat the Go-cutover PR after that trusted dependency is reviewed and
merged. This is a completion dependency of the current cutover, not a new feature
or permission to publish RC4.

## Decision 122 (2026-10-29 UTC): bound parallel review and retain automatic checkpoints

The operator requires a complete review within twenty minutes. Current serial
GLM calls and read-only automatic cache access produced repeated partial runs.
Add opt-in bounded concurrency with one shared set of existing spend limits,
per-batch cancellation, deterministic results and authenticated checkpoints.
Keep GLM 5.3 Flash on DeepInfra at low reasoning: current authoritative model
metadata reports mandatory reasoning and offers no disabled or minimal mode.

ADR 0112 defines the independent outside-in criteria, four-worker repository
selection, preserved conservative CLI default, twenty-minute hosted ceiling and
eighteen-minute execution allowance. Correct automatic completed-batch cache
writes only in the job that executes the trusted-base client. Preserve the
no-PR-head-execution boundary and independently review that cache permission.

Deliver the privileged review repair through a small trusted-main prerequisite,
then qualify the repaired cutover's complete real model coverage and elapsed
time. Do not claim an all-cached replay demonstrates uncached speed, or mark a
partial result successful to satisfy the deadline. These are repairs to the
active cutover's qualification, not permission to start an unrelated feature.

## Decision 124 (2026-10-29 UTC): split the cutover into complete function changes

The operator requested smaller consumable PRs after the combined cutover grew
to 134 files and roughly twenty thousand changed lines. Preserve PR #141's
committed source `07e323a76bbaeb34b2ef12321d958b1539fa528d` as the reference;
deliver complete functions independently from main, with their outside-in tests,
compatibility behavior, cleanup and documentation in the same change. Finish
reviews, responses and checks before each human merge and subsequent slice.

ADR 0114 records the dependency order and intermediate-state constraints. Start
with replayable structured recovery arguments through the existing installation
API and CLI. Compiler supervision is another independent slice. Keep adapters
coupled to working dispatch, retirement coupled to ownership/backup/recovery,
and historical recipe support ahead of inventory changes. Do not publish an RC
for every source merge or infer that smaller PRs resolve observed HTTP 429s.
The final single-candidate qualification and stable activation gates remain.

## Decision 125 (2026-10-30 UTC): supervise the existing compiler packager end to end

After human merge of #144 as `78648c6c414f2ca94c4fbd49da27fef1c0e66298`,
deliver compiler ownership as the next independent function. Reuse the existing
native process-group executor for packaging's version, module-inspection and
build operations; wire standalone Cobra cancellation into the same caller
context. Preserve literal source/tool selection, bounded capture, typed ownership
uncertainty, private workspace retention and refusal to publish incomplete output.

ADR 0110 scopes ten independently authored API/standalone criteria to the
currently available packager. Public local-init routing and its two prototype
tests remain with that later slice. Production changes belong only to the
packaging engine and standalone packager entrypoint, with tests and operator
documentation in the same PR. Keep main's existing CI partitions and derive
their updated census from actual discovery before claiming coverage.

Pre-PR correctness review reproduced a signal-handling integration regression
in the existing V1 Git source path: the base CLI exited immediately on SIGTERM,
while the signal-aware candidate waited over six seconds for a real Git
descendant's inherited capture. Extend this same packaging boundary to supervise
the remaining V1 Git operations. Reuse the bounded native Git reader for fixed
responses and supervise archives into private workspace files before extraction;
preserve large-repository compatibility without an in-memory tar-size ceiling.
Require independent failing Git-stage criteria before this additional repair,
then healthy, cancellation, signal and large-archive controls. ADR 0110 records
the integration contract; no new public route, dependency or release is added.

## Decision 126 (2026-10-30 UTC): freeze RC3 reconstruction before changing installation recipes

After human merge of #145 as `1cc0ebcc5b8dfc3fb528ee3cca5cd3f8752d87af`,
deliver the historical compatibility boundary in ADR 0114. Recognize the exact
eight-blob RC3 generation fingerprint from immutable source
`95486ecdd3868a319a0e6362ee99cafd8f154200` and reconstruct its 141 reviewed
role rows and original generated descriptor bytes through native code. Keep
current-recipe equality strict, including the newly added selector and frozen
role table; missing or unknown recipe members remain preserved conflicts.

ADR 0115 defines independent real-RC3 initialization, preview/apply/rollback and
tamper-refusal evidence before this prerequisite may merge. Reuse current
ownership, consent, backup and transaction controls; never execute code from a
supplied predecessor image to infer ownership. Keep the existing initializer
inventory and all 85 cache rows in this slice. Their later qualified cleanup,
default activation and the final replacement candidate remain separate work.

Run the new heavy real-RC3 family in a dedicated `historical-recipe` source
qualification partition on Linux and macOS. Reuse bounded worker selection,
race/quality stages and report plumbing. Require actual four-way disjoint
discovery and complete-union failure propagation without extending deadlines.

## Decision 127 (2026-10-30 UTC): let the selected local build initialize its own installation

After human merge of #146 as `38a1a59259e16021f0ca69ef00aae76eba375cc6`,
implement explicit `factory init --local [--source DIR]` as its own function.
Reuse native committed-source packaging, explicit-local staging, owned cache
custody and the qualified initializer. Reject dirty or malformed inputs and keep
local identity distinct from official publisher authentication.

Design review refuted the preserved prototype's invoker-side initialization
shortcut: role-recipe compatibility does not qualify another revision's complete
initializer. Hand off to the exact built runtime through a small private,
versioned local-image transport; bind archive/self/source identities and consume
once without rebuilding. Keep sourceable and authenticated protocols separate,
preserve installed admission and shared ownership-error retention, and clean
only after confirmed child completion. ADR 0116 defines the contract and
selected-source-only marker test before implementation.

Run the heavy public scenarios in a dedicated `local-init` source CI partition
on both operating systems, retaining bounded workers, reports and every quality
stage. Require actual five-way disjoint discovery and full-union failure
propagation. Local upgrade, defaults, inventory cleanup and release activation
remain later boundaries; no new release or tool/library pin is introduced.

The user's naming refinement keeps compatibility tests but names suites and
test files after their behavior. Rename the historical family to `Supported
predecessor recipe compatibility` and its data oracle to `Historical installation
recipe integrity`; immutable RC3 identifiers remain fixture provenance. Keep
the same criteria and update scheduler selectors atomically with their names.

## Decision 128 (2026-10-30 UTC): support macOS 15 and replace retired hosted runners

PR #147's native arm64 job `124215632371` was cancelled before any build step
by GitHub's scheduled macOS 14 image brownout. The official runner-image notice,
fetched on 2026-10-30 UTC, schedules that interruption until 2026-10-31 00:00 UTC
and retires the image on 2026-11-02:
https://github.com/actions/runner-images/issues/13518.
GitHub's current runner documentation identifies `macos-15` as arm64 and
`macos-15-intel` as Intel:
https://docs.github.com/en/actions/how-tos/write-workflows/choose-where-workflows-run/choose-the-runner-for-a-job.

The user explicitly approved ending macOS 14 support. Revise Q2's current
supported floor to macOS 15+ on both architectures, retaining Ubuntu 24.04+.
Use the pinned supported `macos-15` arm64 host for native bundle builds and
published-release qualification; retain `macos-15-intel` for amd64. Keep all
four target jobs, authenticity checks and existing scenario criteria. Do not
provision paid runners or publish a release as part of this correction.

Update current support claims, CI and the existing workflow contract together.
Historical RC3 observations remain immutable evidence under their original
criteria. They do not qualify the current binary or close a release gate;
the next candidate still requires fresh native qualification at the revised
minimums. Supersede the old macOS 14 evidence requirement explicitly rather
than silently treating a newer host as proof of the old platform.

## Decision 129 (2026-10-30 UTC): let the selected local build upgrade its installation

After human merge of #147 as `f18810ae3f7d08193e0575839a4731c9ab71c07a`,
deliver explicit local upgrade as its own complete function. Reuse local-image
packaging/custody and the whole-installation planner and transaction, but run
the selected build's own upgrader through a distinct private versioned handoff.
Installed callers must enter exclusive admission before retaining a shared lease.

ADR 0117 requires embedded legacy ownership references and an explicit clean
matching before checkout for Go predecessors. Reconstruct the exact predecessor
version and require independently matching runtime/role bytes; compiler drift
preserves and refuses instead of treating a source SHA as proof of installed
bytes. The existing qualified before-archive route remains available. Keep local
trust in proposal binding, retain exact replayable local recovery inputs, and
never use a local transition to advance release-backup expiry or fetch history.

Require independent failing public journeys before implementation and a separate
heavy `local-upgrade` qualification partition with actual disjoint census and
failure propagation. Ordinary defaults, inventory retirement, source bootstrap
and release activation remain separate PRs. The user's latest instruction
permits independent branches in parallel while keeping complete function
boundaries and dependency-ordered, individually reviewed human merges.

## Decision 130 (2026-10-30 UTC): qualify the intended loop publication deadline boundary

PR #149's macOS base job `124287845404` failed the existing bounded-loop
deadline criterion: its expected publication error was nil, with no paid call.
The fixture gives the entire bounded invocation 200 milliseconds and delays
its second file sync by 250 milliseconds. An earlier fresh snapshot can consume
that allowance and take the legitimate terminal handoff path; a second sync
alone does not identify the intended implementer-phase publication.

Authorize an independent, narrowly scoped test correction in the blocked PR.
First reproduce the wrong-phase path, then synchronize the fixture with the
actual phase and its real execution-context deadline. Preserve the no-paid-call,
publication-error and durable-state assertions; prove the corrected criterion
rejects a targeted deadline-guard defect. Keep the existing behavioral criterion
and runtime policy. Change no production timeout, retry, budget, worker or model
limit. Record observed RED/GREEN evidence before claiming this CI repair done.

This is required qualification of the existing boundary in
`docs/adr/0076-go-bounded-loop-controller.md:71`, not another conversion feature.
The complete local-upgrade suite already passed all thirteen criteria on both
Linux and macOS at the preceding reviewed source; rerun hosted checks and review
for the final commit before human merge.

## Decision 131 (2026-10-30 UTC): select packaged Go for ordinary Go initialization

After human merge of #149 as `9be9d0333d018c51dfccea18da966e6138e380ab`,
deliver ordinary Go initialization as the next complete function. Prepare the
literal v0.2.0 release selection, carry an admitted installed version, preserve
explicit candidate/local ownership and release-ref precedence, and reuse the
authenticated candidate initializer. Unavailable selections preserve the target;
the public stable installer and source launcher activate in later stages.

ADR 0118 records the selector/terminator, installed-local refusal and help
contracts before code. Keep existing native initializer component coverage
through a test-only driver and classify it separately from new actual public Go
delivery; update old ordinary-init refusal expectations deliberately. Require
independent public RED, exact selected-runtime proof and complete source CI
partition coverage before human merge. Minimal new inventory and native source
selftest are independent parallel branches with separate PRs and test authors.

## Decision 132 (2026-10-30 UTC): minimize new qualified initializer data without retiring existing caches

After human merge of #149 as `9be9d0333d018c51dfccea18da966e6138e380ab`,
publish only the metrics HTML and review-lane workflow data in a new qualified
installation's private scaffold cache. Keep the complete source image available
for private initialization planning and retain the project-facing scaffold.
The current 141-row inventory becomes 58 rows by omitting 83 unused inert cache
rows; do not delete or adopt existing cache entries in this function.

Freeze the exact current post-RC3 generation before changing role data. Use a
closed ten-blob fingerprint of immutable `9be9d033`, and independently compare
its complete ordered roles with the existing frozen `rolesV1` table before
reusing that identical inert data. Keep the original RC3 vector unchanged and
unknown predecessor recipes blocked. Share one image-specific role selector
across selection, descriptors, transactions, recovery and retention; old
141-row journals/receipts keep their original image generation. Fresh images,
not serialized row counts, remain qualification authority.

ADR 0119 defines the complete function, production seams and independent RED
before implementation. A historical rollback requiring a changed, missing or
unsafe old cache asset must refuse before publication and preserve the asset.
Keep existing backups, trust, admission, consent and expiry policy. Reuse the
historical-recipe lane if observed runtime fits its existing allowance; prove
the complete seven-partition census and failure propagation without raising caps.

Source/default command routing, source selftest, active script retirement,
release activation and dependency pins remain separate tasks. Independent
branches may proceed in parallel, with individually reviewed, checked and
dependency-ordered human merges.

Integration follow-up (2026-10-31 UTC): human merge of #150 is
`1cf03f52c6580040885b81533e12d82b8f0426d1`. Preserve its ten public
default-init criteria and all readiness/cleanup corrections. Integrate the
eight inventory criteria into historical-recipe, giving twelve in that family
and 3141 total across seven partitions before Decision 136's recovery split.
Requalify the source; standalone 3131-case discovery is historical evidence,
not the combined registry. Keep the fixed ten-blob predecessor fingerprint intact.

Hosted-regression follow-up (2026-10-31 UTC): source run 41161089293 at
`c55943b` records one outdated expectation in each of the installation and
local-upgrade families. The former reads a no-longer-selected private README
before its refusal probes; the latter expects a newly unowned loop-cache path
to behave as required. ADR 0119 records their bounded regression alignment
before test edits: preserve the two consumed files and application README,
prove omitted data stays read-only, and exercise the required-cache blocker
with metrics HTML. Keep historical required-cache behavior and all existing
refusal, source identity, count and custody checks. Require independent local
and hosted evidence without changing production or limits.

## Decision 134 (2026-10-31 UTC): measure local interruption after publisher admission

PR #150's macOS source job 124380501158 failed only the existing forward local
upgrade interruption readiness wait. Its sixty-second window begins before
both local builds, predecessor reconstruction and preflight. The hosted artifact
does not retain the child phase, so diagnose that measurement boundary through
a controlled compiler delay rather than asserting an unobserved CI cause.

ADR 0121 authorizes an independent test correction after meaningful RED: observe
atomic admission at the selected publisher, then time the intended durable
publication witnesses. Retain the existing ninety-second command context,
sixty-second publication allowance, both durable rows, live child ownership,
actual interruption and exact compiler-free recovery. Add failure evidence and
a missing-witness control. Change no production, compiler, CI or model cap.
Complete focused and family qualification plus exact-head hosted review before
human merge.

## Decision 135 (2026-10-31 UTC): confine the fixed sync JSON test writer

PR #150 head `e917e83` passed Linux base behavior but failed configured G703
lint at generic fixture directory creation. Fresh local Linux-target scans did
not reproduce the pinned hosted result. Expanded diagnostic tracing identified
an HTTP callback path connected by a same-signature call-graph edge to the sync
JSON helper; actual callers allocate independent fixture roots.

ADR 0121 records the evidence and its limits before a bounded test-only repair:
marshal unchanged configuration data, open the existing fixture root, and write
literal relative `opencode.json` through `os.Root` with the existing mode. Keep
all adversarial data scenarios and scanner settings. Require focused behavior,
configured lint and fresh hosted Linux qualification; change no production,
dependency, suppression, exclusion or timeout.

## Decision 136 (2026-10-31 UTC): isolate local recovery qualification from unrelated source builds

PR #151 source `97c5cf1` passed 25 of 26 checks. The remaining macOS local-upgrade
reverse interruption case expired before publisher admission under its existing
ninety-second test context. Its untimed Complete marker does not isolate the
slow stage. A reviewed evaluator-only timing probe passed all three selected
cases, including both actual interruptions and compiler-free recovery, without
reproducing that failure. Retain both outcomes; no runtime defect or unique
contention cause is asserted.

ADR 0121 records the bounded resource-isolation design before wiring changes.
Append `local-recovery` to the existing source workflow matrix; select only the
two durable recovery criteria there and leave the other eleven in local-upgrade.
Independent outside-in scheduler tests precede implementation and prove the
complete eight-group 3141-case identity union, reports, failure propagation and
both OS mappings. Keep each group's existing worker policy and all 90-second,
60-second, 25-minute and 30-minute limits. No runtime or compiler-environment
change is required. Extra jobs isolate the resource domain; they do not prove
why the earlier native run missed admission.

Review follow-up: retain the earlier seven-partition observation as historical,
cite the native artifact behind the additive scheduling estimate, and distinguish
legitimate preparation-journal removal from unexpected inspection errors in the
existing recovery criterion. These clarifications alter no runtime behavior,
criterion count or deadline.

## Decision 133 (2026-10-30 UTC): run source selftest through the native gate-proof engine

Deliver the source Go CLI's fourteen required gate break/fix pairs as a complete
independent function. ADR 0120 requires real outside-in failure before code,
shared native proof logic, invoked-source asset custody, and a digest-checked
snapshot of the actual running executable. Preserve the installed root-relative
driver authority rather than copying the preserved prototype's weaker lookup.

Own SIGINT/SIGTERM through native supervision, reconcile child groups before
identity-checked scratch cleanup, and retain uncertainty evidence and workspace.
Prove real gate allow/refuse faults, source selection, required assets, hostile
driver lookalikes and cancellation after a real Git child is ready. Preserve
generic process-boundary criteria through the still-mapped source upgrade
command without a production test escape hatch.

The historical shell suite includes broader regression and text checks; keep
them explicit until the remaining controller/proof cutover. This change neither
claims full shell-suite parity nor changes the source bootstrap, public release
pin, support floors, dependencies, paid limits or release gates. Independent
Tasks 2, 4 and 6 may progress on separate branches; each still requires its own
review, findings responses, green checks and human merge.

Review refinement: bound the selftest error diagnostic as well as successful
output. Reuse the existing context-aware writer with an independent one-second
diagnostic deadline after cancellation. Independent full-stderr SIGINT/SIGTERM
regressions must first reproduce the unbounded path with actual owned-child
readiness and reconciliation; retain ordinary diagnostics and operational status.

## Decision 137 (2026-10-31 UTC): select authenticated packaged Go for ordinary upgrade

After human merge of PR #152 as `00f6ef995ec4aab4c3fac2f65ca0b31008a849d7`,
deliver ordinary Go upgrade as one complete function under ADR 0122. Select an
exact stable explicit ref, environment ref or prepared v0.2.0 default, without
implicit installed-version reuse. Preserve explicit mode owners and strict
read-only source assessment; authenticate a supported official Go predecessor
before negative-only downgrade refusal and leave all asset authority with the
existing proposal/transaction. Unsupported local/nonrelease hints refuse
without guessed downloads; unavailable authenticated releases remain operational
failures. Exact official Go prereleases remain supported before images; only
the selected ordinary target must be stable. Installed modern upgrades must not retain their own shared lease
before exclusive mutation, while physical/bridge/pending controls remain intact.

Retain fourteen current public CLI root-boundary criteria and explicitly retain
the eleven now-obsolete mapped-script process criteria against the immutable
00f6 Go dispatcher as historical component evidence. New public native journeys
must prove selected ownership, consent, streams, custody, rollback and real-child
cancellation, including actual stderr backpressure before any diagnostic repair.
No shipping legacy escape, script/installer activation, retirement, dependency,
release or budget change belongs in this function. Independent public RED must
precede production; derive the actual full partition census and repeat relevant
qualification/review before merge rather than weakening old guards.


Decision 137 observed-boundary refinement: independent real selected-handoff
cancellation returned 247 after the selected group disappeared while its real
nested Git group remained alive. ADR 0122 now requires bounded optional
cooperation within the same five-second native cleanup budget, uncertainty and
parent-input retention after forced/abnormal termination, and operational status
1. Independent ignored-TERM/external-SIGKILL controls precede this optional mode;
no ordinary native kill policy or deadline changes. The independent 3179-case
acceptance registry gains a dedicated fourteen-case default-upgrade family under
the existing heavy worker policy, preserving the prior eight groups and every
quality/report/platform/failure obligation. Scheduler RED precedes wiring.


Decision 137 integration audit: retain fourteen further obsolete source-required
preview and raw mode-dispatch cases against the immutable 00f6 historical Go
component, preserving every old assertion and clearly labelling all twenty-five
historical dispatcher cases. Current assessment/adoption/recovery owners remain
on the current executable; ordinary release semantics have independent public
criteria. ADR 0122 records this before classification edits. Acceptance remains
3179 identities; final local current53 and historical25 passes are distinct,
sequential qualifications, with default-init shared-parser regression included.


Decision 137 review refinement: the retained source-assessment text still claimed
removing --dry-run selects a script, which is false for the ordinary Go upgrade
owner. ADR 0122 now requires same-Go fresh authenticated preview advice and an
explicit statement that removing dry-run never applies the partial plan. Preserve
its JSON/status/scope and all existing current assertions; independent public
text RED precedes the narrow presentation correction. No new acceptance case,
route, mutating command, dependency, limit or release change is introduced.


## Decision 138 (2026-10-31 UTC): retire qualified obsolete initializer cache without inventing ownership

After human merge of PR #153 as 777af387, deliver R1 under ADR 0123 before
source-bootstrap or direct-entrypoint conversion. Freeze that immutable 58-row
recipe before changing roles. Preserve historical 141/58 role data and records;
select generations only from freshly qualified complete images. The new current
inventory declares 83 optional obsolete-cache retirements alongside the original
56 noncache rows and two consumed cache assets, leaving 55 active assets and 53
descriptor entries. Keep the JSON order and role fields independently checked.

Only canonical unchanged paths actually selected by the qualified predecessor
may retire. Current58 lookalikes, edited/unknown/unsafe paths and outside
referents remain preserved. Reuse the existing ignored inert backup, consent,
exclusive transaction, recovery and retention machinery. Actually retired cache
restores from qualified saved bytes before old descriptor activation; retained
old-required cache must still block unusable reverse publication. Preserve the
closed journal generation despite equal141 path sets. First observe a compiled
public semantic RED, retain meaningful old assertions, and qualify bounded
fixtures without raising limits or changing release/default/entrypoint policy.


Decision 138 review refinement: no-write forward replay, terminal cleanup and
preparation abandonment must preserve optional unsafe retained cache without
misclassifying it as a mutation. All active-installation, owned journal/check,
root/pending and changing-path authority checks remain. A nil recorded original
cannot cover a required old cache merely because both unsigned records say
retire; independently qualify canonical before/saved data or refuse before
reverse publication. ADR 0123 records these boundaries before independent
focused REDs and any follow-up production repair.


## Decision 139 (2026-10-31 UTC): authenticate ordinary explicit Go installer requests

After human merge of R1 as 21f2913, deliver the first bounded R2 function under
ADR 0124 before source-factory/direct-entrypoint conversion. Stable init/upgrade
requests selected by explicit ref or FACTORY_REF at or after v0.2.0 reuse the
existing raw/image attestation and native handoff machinery. Keep literal stable
public default v0.1.6 and Git-only bare-fetch consent; no public release activation
or new persistent binary cache belongs here. Bare Go-tag fetch advice re-enters
authenticated init with its selected ref instead of executing fetched scripts.

Exact legacy stable refs below 0.2 and non-version branches retain the existing
legacy path in this intermediate stage. Malformed/version-looking/prerelease
execution refs, duplicate/mixed refs and conflicting selectors refuse before
tools; no failed Go validation may fall back into legacy argument re-splitting.
Stable Go refuses a conflicting repository override, authenticates exact tag,
revision, raw subject and stable publisher metadata before first execution,
then carries one explicit normalized --ref into the native owner. Preserve
literal argv, terminators, stdin/cwd/status, process ownership and existing limits.

Independent real compiled stable-init RED precedes installer production edits;
qualification includes actual legacy preview/fresh-confirm/apply, preserved
candidate regressions, bare-fetch safety and readiness-based cancellation.
Derive real criterion/census counts and measure lane cost. R2 remains partial
until its later coherent source/direct adapter function is human-merged; R7
still owns stable pin activation and final operator/release gates.


Decision 139 reviewed-routing refinement: a legacy execution terminator is an
unsupported form and must refuse before tools, because its retained initializer
does not implement native literal grammar. A downstream ref parser must not
reinterpret its data into a Go-tag source path. Missing ref values cannot consume
help options as legacy branch names; malformed literal Go execution verbs cannot
be trimmed/re-split or treated as bare fetch. ADR 0124 records these limits before
independent collected-path RED and parser repair; criterion counts and all native
Go/candidate literal-operand guarantees remain unchanged.

Decision 139 failure-oracle refinement: acquisition refusal must prove that
no forbidden tool or cached-source initializer ran, rather than inferring that
from a nonzero status. ADR 0124 records independent execution witnesses and
cache preservation before strengthening the existing criterion. A private
wrong-subject fallback mutant must fail its new guard while retaining every old
assertion, followed by actual-installer GREEN; no runtime or case-count change.

Decision 139 hosted-qualification refinement: macOS job 124660038324 failed the
existing no-task orchestration-eval criterion after 5.157 seconds with sanitized
evaluation-error prose. That trace does not prove the underlying failure, though
the intentionally non-Git fixture inherits host Git and its five-second probe.
Own that fixture dependency with an immediate ordinary nonzero, empty-output Git
result, preserving the fallback in ADR 0077's discovery contract. A delayed
ambient-Git control must reproduce the failure before fixture correction, then
remain uninvoked after it. Preserve the frozen oracle, every behavioral assertion,
case identity, production safety deadline and independent Git-discovery tests;
do not infer a production fix or a confirmed hosted root cause from this control.

Decision 139 watchdog-ownership refinement: private full-bootstrap scheduling
controls observed a timer survive cancellation before its PID assignment under
both local sh and dash, after authenticated child and installer success. Capture
closed in both controls; the hosted Linux timeout remains a separate unexplained
observation. ADR 0124 now requires deferred cancellation through timer publication
and one reused supervised pause for initial and escalation waits, preserving all
durations and trust policy. Add one independent public scheduling criterion with
owned-timer and outsider witnesses; its RED precedes production repair. Derive
the new registry counts, preserve every prior identity and retain the original
candidate and ordinary cancellation qualifications before delivery.

Decision 139 test-custody refinement: once the scheduling criterion has joined
its caller and observed timer and group absence, deferred teardown must not
signal those recorded IDs again. If failure cleanup forces termination without
establishing separate verifier-group closure, retain its fixture conservatively.
ADR 0124 records these test-owner limits before the narrow cleanup refinement;
keep every pre-teardown success assertion, criterion identity and duration.

Decision 139 review clarification: explicitly name nonempty FACTORY_REF as the
environment selector and missing/empty explicit --ref operands as refusals;
retain the prior empty-environment fallback. Reconcile the initial nine ordinary
criteria with the one later watchdog criterion in the census instructions.
These wording corrections change no installer behavior, test identity or limit.

Decision 139 operator-message refinement: metadata refusal must name the selected
stable or candidate policy, preserving the existing candidate diagnostic. Clarify
the classifier comment as execution routing; bare fetch retains the separate
Git-only contract. Strengthen the existing stable metadata-refusal criterion
before the one diagnostic change, without changing routing, counts or limits.

## Decision 140 (2026-11-01 UTC): give the native copy gate one initializer inventory authority

After human merge of PR #155 as 14c0d31, deliver ADR 0125 before the remaining R2
source/direct activation. The Bash copy scanner would inspect nothing after the
initializer becomes an adapter. Extract only the current Go base-input metadata
into a neutral package shared by initialization, native checking and its proof;
preserve all selection/substitution behavior, recipes and current cached data.

Use the existing explicit developer runtime and private Cobra protocol, retaining
physical installed admission and compiler-free adopter behavior. Keep legacy
scanning for real legacy copy bodies, refuse unknown empty inventories, and never
fall back after native validation failure. The native proof must leave a real
declared input untracked, observe refusal, then track it and observe acceptance.
Independent hook false-success RED and compiled outside-in coverage precede code.
Derive census/runtime evidence without increasing allowances. Source launchers,
direct adapters, branch forwarding, public pin and release gates stay separate.

Decision 140 review qualification: exact Git filenames must match in addition to
literal pathspecs, because pathspecs also select descendants. Bind automatic
installed execution to the physical hook owner, never to an untrusted subject's
selector. Reuse bounded cooperative supervision for the known native copy-hook
controller so parent cancellation cannot discard nested Git custody. Independent
regressions for these three cases precede their implementation refinements.

Decision 140 hosted review refinement: resnapshot selected copy inputs after Git,
reject symlinked hook files before sibling loads, and resolve directory aliases
physically before owner traversal. Extend exact tracking to the legacy scanner
and retain bounded diagnostic cause identity. Adapt the existing native-outcome
test overlay to the helper's options argument while preserving every assertion.

Decision 140 final protocol refinement: interpret reserved status 125 only at the
known native copy boundary, with the shared constant beside native ownership
errors. Keep typed uncertainty global. Sanitize subject-root diagnostics,
distinguish finite Git failure classes, and clearly log refusal of an unusable
owner wrapper. Preserve all runtime and cleanup allowances and test identities.

## Decision 141 (2026-11-01 UTC): activate native source and direct init/upgrade entrypoints

After human merge of PR #156 as 1754de2, implement the bounded source function
in ADR 0126. Reuse the existing Cobra owners and preserved compiler-bootstrap
design with fresh independent RED/GREEN and process-custody qualification.
Only source development builds Go; generated installed launchers remain
compiler-free. Preserve literal process boundaries, prior build on failure,
bounded cancellation and inert retained evidence when ownership is uncertain.

Turn direct init/upgrade scripts into owner-relative adapters. Preserve explicit
installer branch selection through the current adapter's local-source protocol,
legacy tag behavior, the public v0.1.6 pin and authenticated stable acquisition.
The copy gate recognizes its physical owner's declared native adapter and keeps
checking actual Go inventory. Freeze genuine legacy test fixtures at their
observed pre-conversion Git provenance; keep current entrypoint tests current.
Remaining command/helper adapters, historical controller cleanup, final audit,
candidate publication and adopter acceptance remain separate tasks and gates.

Decision 141 pre-implementation security refinement: reject source file aliases
before compiler selection. Its exact private compiler output publishes itself
through the existing Cobra bridge and confined native exact-leaf rename before
the shell execs the developer output. This avoids shell mv treating a changed
cache destination as a directory. The developer cache and private bridge grant
no installed or publisher identity.

Decision 141 pre-implementation branch qualification: both review lenses and the
independent verifier identified the retained installer upgrade vector missing
local consent/remaining operands, plus cached init selecting an unrelated HEAD.
Qualify these failures before repair. Native upgrade adapters carry explicit
local source and literal options into read-only preview/fresh-consent apply.
Cached branch init proves the requested repository/ref matches HEAD or refuses
read-only with actionable advice. Branch refresh checks a clean matching cache
and uses non-force checkout; preserve unrelated legacy-tag behavior.

Decision 141 physical-owner qualification: the independent direct-entrypoint
criterion observed both directory aliases execute a decoy parent factory before
repair. Use physical cd traversal before interpreting parent components in all
three current entrypoints; pwd -P after logical traversal cannot recover that
lost ownership. Preserve the collected literal transport and tree guards.

Decision 141 final review contracts: independently qualify automatic source-hook
dispatch rather than borrowing selftest's explicit runtime coverage. Bind native
installer upgrade to the original caller cwd with isolated, framed Git discovery
and a physical cache path. Keep successful named-branch cache refresh consistent
with later init reuse through transactional checkout; retain exact detached tags
and refuse dirty/conflicting caches. The verifier confirmed these scoped findings
before the added regression assertions and production refinements.

Decision 141 source-acquisition qualification: replace full-clone-only native
delivery evidence with the actual branch installer and fresh shallow file
transport. Native local packaging keeps its canonical two predecessor catalogs;
explicit native source installation obtains complete cache history before that
offline packager. Legacy and bare-fetch shallow behavior stay unchanged. Capture
the actual integration result before implementing any history-acquisition repair.

Decision 141 hosted review refinement: PR #157's first exact-head review completed
all 30 files and 59 fragments in three batches; its job took 182 seconds. Copilot
identified shared-cache exec interleaving, shallow bare-fetch advice and branch
terminator transport. Bind execution to a single-linked private invocation file,
publish an independent checked cache copy, and clean only the pinned private file
after return. Preserve original caller arguments and installed admission.

Re-enter init with quoted effective selectors from native fetch-only advice.
Native branch terminators are capability-checked after acquisition; legacy tags
retain early refusal. Provision the locked source module cache in Template CI
before its offline gate. Refute fragment-only model claims against complete code;
repair the independently observed self-satisfying historical nesting predicate.
New independent semantic REDs precede these behavioral repairs. No version,
dependency, worker/deadline or model/budget allowance is increased.

Decision 141 final review qualification: the second exact-head model review
completed 34 files and 64 fragments in 114 seconds. Its missing-Go fixture
finding exposed an unqualified system PATH fallback. Make that negative setup
hermetic, observe child compiler lookup fail, and require the actual launcher
diagnostic; a missing fake-compiler record is insufficient evidence. Production
compiler selection and all release/runtime boundaries retain their contract.

Decision 141 cancellation-fixture refinement: the macOS source gate on 27fc8cd
reported one failing absent-group criterion with its compiler child absent,
borrowed witness alive and status 125 after release. Its record does not
distinguish a live launcher from Go capture-copy EOF. An independent controlled
duplicate-capture experiment observed the launcher absent while Wait remained
blocked. Isolate the test-owned witness's captures, retain unrelated/release
descriptors and preserve every original Wait/group/timing assertion. Add the
missing liveness evidence; do not claim the hosted cause was established or
change production cleanup based on this ambiguous receipt.

Decision 141 witness portability: the Linux arm64 native-bundle job on a0cca67
could build the product but failed acceptance compilation because syscall.Dup2
is unavailable there. Use the portable wrapper from the already locked x/sys
dependency, then compile the acceptance package for all four supported targets
and rerun the witness criteria. No runtime behavior, dependency version or
timing allowance changes.

Decision 141 dependency transport: the Intel native-bundle job on 87e2c8b
failed resolving proxy.golang.org during go mod download; the dependency cache
was already configured. Give that existing matrix provisioning step three
bounded attempts with five-/ten-second pauses, preserving the final failure
status. Keep the cache keys, locked modules, proxy/checksum configuration and
job/runtime limits. Qualify recovery and exhaustion with the actual extracted
workflow step before pushing the network-resilience change.

Decision 141 authenticated-refresh refinement: review identified that clearing
every GIT_* variable also removes standard credential, SSH and TLS/proxy
overrides supported by the previous installer. Preserve a documented exact-name
transport allowlist only for authorized refresh; identity reads still clear all
Git overrides, and refresh still clears repository/configuration redirection.
Keep inherited values literal and the caller environment unchanged. Qualify the
actual installer boundary before repair. Exclude the three private source-build
namespaces from historical budget/loop temporary template copies, with private
copy-filter sentinels and the existing delivery suites as evidence.

Decision 141 local-init witness isolation: the final macOS gate on 32e2c71
failed its unchanged 30-second pre-signal READY assertion; the report lacks the
child-state evidence needed to identify that attempt's cause. Adjacent SIGTERM
readiness consumed about 28.338 seconds before confirmed cancellation. Full
installation-source collection runs before the compiler probe. Isolate the four
local-init/upgrade compiler-custody cases with a shared small committed Go source
and real pinned reference objects, retaining actual packaging, the descendant
handshake, all cancellation
bounds and full-source installation coverage. Qualify a suppressed-signal failure
and register owned parent cleanup before readiness. Do not change production
supervision or expand time/worker/model allowances based on the ambiguous report.

Decision 141 source-wait observation: the final macOS base gate on 32e2c71 also
failed its three-second absent-group Wait assertion. The launcher and child were
still visible before release, but the report cannot distinguish a running shell
from a zombie or time the eventual diagnostic. Three local scoped probes passed.
Add private-copy TERM/EXIT entry markers and exact fixture process states before
release, preserving every existing assertion and allowance. Keep spawn, jobs,
reap and wait commands unchanged: extra commands there could dispatch a pending
Bash trap and mask the behavior being investigated. Do not infer
a Bash job-table or capture defect and patch production without causal evidence.

Decision 141 source qualification lane: thirteen scoped reproductions, including
ten instrumented race runs, did not reproduce the hosted source stall. Give the
twelve existing source criteria their own Linux/macOS partition for bounded
hosted feedback, using the same base worker plan and all existing assertions and
deadlines. Preserve the complete 3,216-criterion census: 2,996 base plus twelve
source and the existing eight other groups. All/default still attempts every
partition and propagates failures, with empty selection refused. Require both
new lane checks and retain their phase/state reports; a green base is insufficient.
Record scheduling as harness isolation, not a claimed production repair.

## Decision 142 (2026-11-01 UTC): activate native source observability entrypoints

After the human merge of PR #157, begin R3 with the report/metrics function
boundary. Replace their active shell/Python command bodies with physical-owner
adapters to the existing Go commands. Preserve independent historical evidence
by loading the original report/metrics scripts only into the historical
selftest's private fixture, with explicit immutable provenance. Current direct
entrypoints receive independent outside-in acceptance before conversion.
ADR 0127 defines the source ownership, compatibility and qualification contract;
remaining direct helpers and proof controllers stay separate bounded work.

Decision 142 fixture closure: the optional-pack wrapper materializes a legacy
dispatcher before dropping source Git custody. Carry the matching historical
report/metrics bodies there as well, preserving both complete optional-pack
scenarios; a mixed historical dispatcher/current adapter is not a valid oracle.

## Decision 143 (2026-11-01 UTC): activate native source harness synchronization

After the human merge of PR #158, continue R3 with the three direct harness sync
paths. Delegate each to its existing Go owner and fixed harness, preserving the
historical rule that these script paths ignore extra operands. ADR 0128 defines
physical ownership, caller configuration, generated-output qualification and
historical-consumer closure. Preserve independent old-engine evidence in private
fixtures while adding outside-in current-source acceptance before conversion.
Remaining command/helper and proof-runner cleanup stays in separate bounded PRs.

Decision 143 consumer audit: carry the three immutable sync bodies into the
historical shell, optional-pack, Java, budget and loop fixtures. Existing Go
archives already retain their own original renderers. A private current-Go
rendering changes only object-key order in two generated JSON files; preserve
their equal semantic values while adopting the native owner's stable bytes.

Decision 143 review follow-up: require exact child-environment transport for the
native sync acceptance fixture. Keep its process watchdog while preventing a
general subprocess helper from restoring filtered host model settings. Preserve
the failing ambient-setting observation before changing this test runner.

## Decision 144 (2026-11-02 UTC): activate the native source doctor entrypoint

After the human merge of PR #159, continue R3 with the direct doctor path. Use
the established physical-owner adapter and forward literal operands to the Go
doctor that already ignores them. Preserve caller-project configuration, gate
and proof selection, native scratch-only drift inspection and supervised proof
failure semantics. ADR 0129 records the bounded contract and independent RED
requirement before replacing the old body.

Carry the matching immutable doctor into the five historical materializers so
their old dispatcher cannot recurse into a new adapter. Existing frozen Go
oracles remain independent. Keep other command/helper and proof-runner cleanup
separate; protect the primary checkout and its developer cache during all
qualification, including indirectly dispatched generator/build commands.
The health-only doctor criterion must also neutralize inherited review activation;
an exported review setting must not turn offline qualification into a GitHub query.
Review follow-up: omit the six GitHub credential/routing environment keys named
in ADR 0129 from that fixture, with synthetic child-inheritance regression evidence.
Keep the disabled lane and private client witness as the no-query controls.

## Decision 145 (2026-11-02 UTC): activate the native source prerequisite entrypoint

After the human merge of PR #160, continue R3 with the direct prerequisite path.
Delegate to the existing Go owner under ADR 0130, preserving ignored operands,
caller-relative explicit configuration and caller-PATH version probes. Apply the
already-approved removal of Python without changing the source compiler or
product-toolchain distinction. Independent semantic RED precedes replacement.

Keep coherent historical prerequisite bytes in the full shell and optional-pack
materializers; retain the Java/budget/loop stubs and frozen native oracles.
Qualify the current direct path with private tool witnesses and exact child
environments. Remaining command/helper and proof-runner cleanup stays bounded
separately, and no release-default or migration authority changes here.

Decision 145 CI follow-up: the macOS source partition failed while snapshotting
the branch-initializer criterion's foreign Git fixture, before installer
invocation. Its `objects/maintenance.lock` vanished between enumeration and
`lstat`. That fixture omitted the automatic-maintenance controls already applied
to its source and caller repositories. Apply the same private Git controls before
its first add/commit, retaining every object-database/index snapshot and assertion.
Do not ignore missing paths, retry snapshots or change runtime deadlines.
Preserve the hosted failure and qualify the existing criterion and complete source
partition; this repair does not claim to resolve the earlier cancellation observation.

Decision 145 review closure: native evaluation is Python-free, but the retained
direct golden evaluator still invokes Python after its runners. Give that legacy
path its own early presence check after help/task/runner validation, before scratch
files or potentially paid runner work. Keep the Go prerequisite owner Python-free
and preserve accurate inventory entries for pending source conversion. ADR 0130's
added retained-evaluator contract requires independent RED and runner-absence proof.

## Decision 147 (2026-11-02 UTC): resume R3 with native direct golden evaluation

The operator stopped further performance work on PR #162 and requested completion
of R3. Resume conversion on a separate branch based on merged PR #161. PR #162
is still open at this decision; no merge or performance outcome is assumed here.

Apply [ADR 0132](adr/0132-go-source-golden-evaluation.md) to the direct golden
evaluator and its Make target. Reuse `internal/evalcmd`; remove the duplicate
Bash/Python evaluator from this active entrypoint while preserving caller-owned
tasks, explicit runners, result schemas, fingerprints and failure behavior.
Independent outside-in RED must precede replacement. Keep historical regression
inputs coherent and explicitly test-only, with no production fallback.

Track remaining R3 command, helper and proof cleanup separately. This decision
authorizes the implementation boundary, not a completed test, merged PR, published
candidate or closed release gate.

Decision 147 local qualification (2026-11-02 UTC): the independent author ran
`rtk proxy env FACTORY_AGENT_ROLE=spec-writer go test -count=1 -timeout=5m ./acceptance -ginkgo.focus='Native orchestration eval|Go source runtime entrypoints golden evaluation adapter|refuses retained golden evaluation without Python' -ginkgo.no-color -ginkgo.json-report=../golden-and-native-eval.json`
in `.factory/qualification/r3-golden/private-source`; output:
`ok github.com/anoop2811/software-factory-template/acceptance 27.385s`.
The report records 42 passed, zero failed. Before replacement, the three new
criteria failed against the original script; its no-Python case reported
`golden-task-eval: this retained script requires python3; use ./factory eval golden for native evaluation.`
Independent report comparison found the criterion count increased from 3229 to 3232,
without removing or reducing any prior criterion. The historical Python guard
now reads its immutable PR #161 source instead of asserting a retired dependency
against the current native route.

The affected historical suites ran in a separate private copy and reported
`selftest: 217 passed, 0 failed, 0 skipped` and `optional-packs: 3 passed, 0 failed`.
The first full-suite attempt inherited the implementer role and failed its
unset-role control; the corrected fixture environment passed without a code
change. Source-review lenses found no correctness, security or evidence findings.
Local `go vet ./...`, shell syntax, shellcheck, Ginkgo dialect, workflow,
hook-existence and native copy-inventory checks exited zero. The ordinary local
linter refused because its build toolchain was older than the module; the existing
qualified linter then reported `0 issues.` with `packs/go/.golangci.yml`.
These are local results; hosted qualification, merge and the remaining R3 paths
are still open.

Decision 147 review follow-up: make the historical empty-task proof require both
a successful evaluator copy and an actual successful invocation. Previously,
both errors were swallowed and an absent results file could pass without an
evaluation. Independent private negative controls reproduced false success for a
missing script and an evaluator exiting 44 before this change. Retain the original
no-result assertion and add a separate exit-status assertion; no production
runtime behavior changes. Clarify inventory inspection versus later progress,
design acceptance versus qualification, and the frozen evaluator's remaining
configuration/runner fixture dependencies. The before/after native criterion
counts remain 3229 and 3232, not an inclusive range of IDs.

The first hosted Linux base run also exposed a missed qualification update:
the scheduler still pinned the old 3229-criterion inventory after the three
new golden criteria were added. Its actual discovery reported 3232 and failed
closed. Update the pinned total and affected source-family count only from
independent discovery, retaining the empty-selection negative control and exact
disjoint/exhaustive identity checks. This is an accounting correction, not a
change to runtime behavior, a timeout increase or reduced test coverage.

Follow-up local evidence: the independent empty-result controls changed from one
pass/two failures to three passes. The complete historical suite reports
`selftest: 218 passed, 0 failed, 0 skipped`; comparison retains all 217 earlier
assertions and adds the successful-execution assertion. Optional-pack cases remain
three passed, zero failed. Independent native discovery found 3232 total criteria
and 28 source-entrypoint criteria. The exact formerly failing scheduler criterion
then passed in 62.684 seconds, retaining all ten actual partition counts,
disjoint/exhaustive identity checks and the zero-selection failure control.
Receipts use separate `review-*` files under `.factory/qualification/r3-golden/`;
the original 42-criterion native evaluation receipt is unchanged.
Decision 147 CI follow-up (2026-11-03 UTC): keep PR #163 independent of the
stopped PR #162 performance branch. Hosted run 41473183811 reports a
default-upgrade fixture `publish bundle: context deadline exceeded` and a
release-handoff suite timeout with 43 of 44 attempted criteria passed. The three
cancelled macOS jobs have no assigned runner or executed steps; cancellation is
not evidence of a test failure. The completed handoff workers accumulated about
1443 and 1412 seconds of criterion time, so the final process stack alone does
not establish a hung child.

Use the real compiled packaging CLI for default-consumer setup, and fastest
compression only for independently authored test archives, as specified in
[ADR 0132](adr/0132-go-source-golden-evaluation.md). Preserve current budgets,
workflow scheduling, production packaging behavior, race-qualified packager
coverage and every existing behavioral criterion. This decision authorizes the
repair; it does not claim the next hosted run succeeds.

Local fixture comparison ran in private baseline/candidate copies at 33dc98f,
with `FACTORY_CLI_TEST_RACE` unset and `GORACE=atexit_sleep_ms=0`:

```sh
go test -race -count=1 -timeout=25m -v ./acceptance \
  -ginkgo.focus="^Go factory command acceptance (Go default packaged upgrade authenticates the declared stable default and previews a genuine legacy project through the selected planner|Whole installation upgrade release candidate handoff backup retention does not expire A when C fails its actual installed native proof)$" \
  -ginkgo.v -ginkgo.no-color -ginkgo.fail-on-empty \
  -ginkgo.json-report=../fixture-candidate-focused.json
```

The baseline used the same command with `fixture-baseline-focused.json`.
Outputs were `Ran 2 of 3232 Specs in 186.011 seconds` before and
`Ran 2 of 3232 Specs in 156.266 seconds` after; both reported
`2 Passed | 0 Failed | 0 Pending | 3230 Skipped`. This local comparison predates
the subsequent absolute-compiler-path and conservative failed-process custody
refinements; final broader and hosted qualification remain pending at this entry.
The scratch archive comparison demonstrated identical decoded headers, payload
and padding (17,800,704 bytes); its source and RED/GREEN receipts are retained
under `.factory/qualification/r3-golden/fixture_archive_parity_test.go` and
`fixture-parity-{red,green}.json`. The scratch criterion is not in the repository
test census. Final-tree `go vet ./...` exited 0 and the qualified
`golangci-lint run --config packs/go/.golangci.yml ./...` reported `0 issues.`

## Decision 148 (2026-11-03 UTC): route source evaluation runners through Go

Continue R3 after merged PR #163 with one bounded boundary: the five shipped
evaluation runners. [ADR 0133](adr/0133-go-source-evaluation-runners.md) records
physical-owner routing, POSIX invocation, literal transport, existing native
runner semantics, explicit legacy error differences and independent acceptance.
Keep mock evaluation free and real harness qualification behind owned fake CLIs.
Reuse the native runner rather than copying execution logic into new wrappers.
Keep customization guidance, frozen regression custody and every existing test
assertion. This decision precedes implementation and does not claim tests pass.
The paused performance PR #162 remains excluded.

Decision 148 review correction: a private fake Claude runner wrote a completion
marker after the evaluator had already reported its one-second cap. The converted
adapter enters a Go controller whose CLI child has a separate process group;
immediately killing the outer group orphaned that child. Reuse the existing
cooperative command supervisor at the external golden-runner boundary, as
specified in ADR 0133, and require independent timeout/cancellation regression
evidence before implementation. Keep explicit/custom runner execution and its
ownership checks; do not bypass a selected adapter by expanding frozen digests.
This also makes unacknowledged external-runner shutdown an explicit EX-002
failure with no published score. Keep the original nontrapping fixture as a
negative ownership case, and retain timeout score-zero coverage with a controlled
runner that acknowledges child termination and reap before exiting. Independent
review identified this distinction before implementation; it is a deliberate
contract correction, not an assertion that old timeout statuses are unchanged.

Decision 148 retention refinement: independent review then observed a deliberately
non-acknowledging controller's separate child still alive after evaluation
returned an ownership error, while its private task directory had been deleted.
Preserve and identify that directory when runner/oracle ownership is unconfirmed,
before any context-error return. Retain generic error sanitization and expose
only the quoted generated path. ADR 0133 records this bounded safety correction;
ordinary confirmed cleanup remains automatic.

Decision 148 nested-result correction: security review reproduced a pipe-holding
detached CLI child surviving an inner runner's ordinary status-1 error, while
the outer evaluator published score 1 and deleted the work directory. Normal
outer exit had hidden explicitly uncertain inner ownership. Add ADR 0133's
per-attempt private failure receipt, clear its token before invoking a harness,
and preserve ordinary custom nonzero scoring. Neither a reserved exit code nor
expanded built-in hashes may silently reinterpret a custom runner. Independent
detached-child regression and receipt isolation are required before implementation.

Decision 148 bootstrap receipt closure: a real source launcher with a fake
compiler exiting 42 returned 42 directly, but the evaluator still ran an
always-passing oracle and published score 1. A separate private observation-fault
fixture reached the existing compiler-uncertainty status 125 and had the same
false-pass problem. Extend the narrow requested receipt to pre-exec source
failures, including early refusals, without changing direct statuses or compiler
custody. This is source-bootstrap transport for the same runner boundary, not a
new compiler implementation or a global exit-code reservation.

Decision 148 local qualification (2026-11-03 UTC): the independent test author
first observed all twelve original runner criteria fail on the old scripts.
Additional RED runs exposed live nested harnesses/compilers after cancellation,
deleted uncertain work, lost nested failure status and pre-exec false passes.
The final focused race command ran in a private checkout:

```sh
FACTORY_CLI_TEST_RACE=1 go test -race ./acceptance -run '^TestAcceptance$' \
  -count=1 -timeout=10m -ginkgo.no-color \
  -ginkgo.focus='^Go factory command acceptance (Go source runtime entrypoints evaluation runner adapters|Native orchestration eval|Go source launcher signal ownership|Go source runtime entrypoints (enters the existing native command surface|forwards each direct entrypoint))( |$)' \
  -ginkgo.fail-on-empty -ginkgo.json-report=../runner-bootstrap-final-focused-green.json -v
```

Output: `Ran 72 of 3257 Specs in 96.651 seconds` and
`72 Passed | 0 Failed | 0 Pending | 3185 Skipped`. Subsequent fixture-only
quality changes used the actual executable path and validated the private work
path before reading it. Their five affected protocol criteria passed under race
in 28.088 seconds. Final independent discovery found 3257 total criteria and 53
in the existing source partition; all other partition counts are unchanged.
The scheduling/workflow selector
`^Go factory command acceptance Go source qualification (scheduling|workflow partition)( |$)`
with the same test/race options reported `11 Passed | 0 Failed | 0 Pending | 3246 Skipped`
in 89.526 seconds, retaining actual disjoint/exhaustive partition discovery.

The historical runner reported `selftest: 218 passed, 0 failed, 0 skipped` and
the optional-pack runner reported `optional-packs: 3 passed, 0 failed`. Final
private-tree `go vet ./...` exited zero and the qualified
`golangci-lint run --config packs/go/.golangci.yml ./...` reported `0 issues.`
Shellcheck, shell syntax, Ginkgo dialect and shared-adapter checks exited zero.
The explicit private native copy gate reported
`copy-manifest-check: every native initializer copy input is safe and git-tracked`.
The configured citation hook intentionally skips without a prefix; a separate
local bounds check resolves the changed documentation citations.

Correctness and security reviewers re-ran their reproduced failures against
fresh private builds and reported no remaining findings. Tests/evidence review
retained actual adapter, child-start, group-absence, oracle and private-token
witnesses. No paid harness ran. Receipts are under the ignored
`.factory/qualification/r3-runners/` directory; hosted checks, their review
responses and merge remain pending. Full `make check` was not run locally.

Decision 148 hosted qualification correction (2026-11-03 UTC): run
[41591918079](https://github.com/anoop2811/software-factory-template/actions/runs/41591918079)
exposed fixture portability errors that the serial local run did not reveal.
The mock scoring criterion invoked the existing Bash golden adapter through
`/bin/sh`; Ubuntu's shell rejected its Bash substitution. Invoke that adapter
through its declared interpreter and retain the new POSIX runner invocation
criteria. The bootstrap witness also recorded unrelated subsidiary Bash
startups, overwriting the intended launcher arguments on macOS. Restrict the
witness to the exact owned launcher and `eval run` arguments, preserving its
real-process evidence. Neither correction changes production behavior or
relaxes scoring, custody or process-exit assertions. Independently investigate
the remaining macOS compiler-cancellation failure before deciding its remedy.

Decision 148 fixture custody refinement: the hosted review identified that the
test binary's detached-child mode accepted its private argv marker without
checking the fixture environment. Require an absolute readiness path under the
explicit private temporary directory and a working directory within that owner
before writing or spawning. Exercise refusals in the existing receipt criterion.
Pre-readiness child failures already have an owning kill/wait path; additionally,
retain and report the fixture directory if cleanup cannot recover a valid child
identity after handoff. Do not signal an unproven PID or weaken the immediate
live-child evidence. These safeguards apply only to the test helper.

Decision 148 bare-script owner correction: independent review reproduced
`sh mock.sh` finding the runner through PATH while leaving `$0` bare. From a
foreign working directory the adapter then executed that directory's unrelated
factory. Refuse a bare operand without a caller-local regular readable script
before resolving any parent; retain local bare invocation and explicit paths,
including ordinary direct PATH execution. Do not attempt a second PATH search
with potentially different shell semantics. Independently require every runner
to refuse the ambiguous form without executing an unrelated factory.

Decision 148 compiler shutdown correction: the macOS job returned an ownership
error with the separately grouped compiler still present. An independent private
probe reproduced the same failure by adding 80 ms of scheduling delay before
each cleanup sleep: the outer controller exhausted its existing two-second
cooperative grace while the source launcher was still polling before escalation.
Reduce process creation inside that loop: probe a present group with the Bash
builtin directly, capturing diagnostics only after failure, and use five 100 ms
TERM polls and ten 100 ms KILL polls. This retains the nominal half-second and
one-second phase allowances while reducing sleep launches by 80 percent. Keep
absence/error classification, admission, child reap, conventional signal status
and uncertain-build retention intact. Do not enlarge the global grace or task
timeout. Require independent delayed-cleanup RED/GREEN plus the existing source
signal and nested cancellation regressions before accepting this correction.

Decision 148 truncated receipt correction: independent review refuted the
suggested false oracle pass on stderr overflow, but reproduced a narrower
custody failure. A custom controller emitted a valid uncertainty receipt after
16 MiB of diagnostics and exited normally; capture overflow suppressed the
oracle yet the evaluator published zero and deleted work still used by the
controller's detached child. Treat an external runner's output-limit result as
incomplete nested-ownership evidence: return an error, preserve and identify its
private work, and publish no score. Keep native direct-harness output handling
and ordinary custom nonzero scoring unchanged. Record this explicit EX-002
difference and require an independent overflow/retention regression before code.

Decision 148 Bash witness clarification: an independent comparison of system
Bash 3.2 and the locally preferred Bash showed that Bash 3.2 reads BASH_ENV before
assigning the script's `$0` and positional operands. Filtering at startup alone
therefore misses the intended launcher on that host. Install a private DEBUG
witness which records only after the actual owned launcher and `eval run`
operands become visible, then disables itself. Exercise the system Bash in this
fixture and preserve the later unrelated-startup negative control. Apply the
same actual-execution identity check to the private delayed-cleanup injection.
A missing delay marker is a fixture failure, not evidence of a runtime defect;
rerun its RED against the committed launcher before claiming that regression.

Decision 148 cold-fixture startup allowance: the two-worker source qualification
recorded the delayed fixture returning a one-second timeout before any compiler
PID/handshake existed; the ordinary cold case in the same run completed cleanup.
Allow three seconds of task execution only in the cold-compiler fixtures so the
instrumented source startup can reach the process whose cleanup is under test.
Keep their live-start witness, injected scheduling cost, eight-second completion
bound and actual PID/group absence assertions. Production timeouts and the
outer two-second shutdown grace stay unchanged, as do the other one-second
runner fixtures. Re-establish the old-launcher cleanup failure at this allowance
before accepting the corrected-launcher result; a pre-start timeout cannot stand
in for either RED or GREEN ownership evidence.

Decision 148 corrected local qualification (2026-11-03 UTC): in a private clone
with the qualified Go-compatible quality tools and the healthy local historical
Python 3.12.0 on PATH, `FACTORY_CLI_TEST_RACE=1 GOTOOLCHAIN=local make
go-runtime-source-check GO_RUNTIME_TEST_TIMEOUT=25m
GO_RUNTIME_TEST_GROUP=source-entrypoints GO_RUNTIME_TEST_PROCS=2
GO_RUNTIME_REPORT_DIR=../ci-make-source-qualified` exited zero. Its output was
`Ran 54 of 3258 Specs in 118.188 seconds` and
`54 Passed | 0 Failed | 0 Pending | 3204 Skipped`. Lint reported `0 issues.`,
gosec reported `Issues : 0`, and govulncheck reported zero vulnerabilities
affecting the code; it separately listed ten module-only, uncalled findings.
This is the source group, not an assertion that every Make group ran locally.

In a separate private clone, the command
`FACTORY_CLI_TEST_RACE=1 go test -race ./acceptance -run '^TestAcceptance$'
-count=1 -timeout=10m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance Native orchestration eval( |$)'
-ginkgo.fail-on-empty -ginkgo.json-report=../ci-native-eval-final.json -v`
reported `Ran 38 of 3258 Specs in 29.432 seconds` and
`38 Passed | 0 Failed | 0 Pending | 3220 Skipped`.

The source report retains the actual delayed five-poll witness, absent compiler
PID/group before fixture cleanup, and complete 16,777,327-byte overflow emission
with a live detached child, retained work and no oracle/results. Independent
correctness/security probes reproduced those outcomes and preserved ordinary
custom exit-1/125 scoring. The test reviewer independently parsed the final
two-worker report. Raw receipts are under
`.factory/qualification/r3-runners/ci-make-source-qualified/` and
`ci-native-eval-final.json`; fresh hosted checks/review and merge remain pending.

Decision 148 portable delay injection: the Linux source job on `272d3cb` passed
53 criteria but did not observe the delayed-cleanup marker. An isolated real
TERM-handler probe showed Bash 3.2 exposing the handler's sleep through DEBUG,
while Bash 5.3 exposed the interrupted `wait` instead. Replace only this private
delay mechanism with checked source-copy injection: require one
`source_stop_build` body and exactly two standalone sleep statements within it,
then prepend the owned 80 ms delay and witness without depending on their sleep
duration. Keep production code, startup allowance, outer grace and all process
assertions unchanged. Re-establish old-source RED and corrected-source GREEN
with this portable fixture; do not add a production test switch.

Decision 148 fixture group authority: the next review noted that cancellation
cleanup could replace its previously observed group with a different current
group for the recorded PID. Restrict cleanup to the originally admitted group;
after observed closure, do not acquire new signal authority by probing that PID
again. Missing or changed identity retains and reports the fixture instead.
Qualify refusal with a separately owned foreign-group witness. This is bounded
fixture hardening, not a claim to eliminate every POSIX PID-reuse race or a new
platform-specific process-identity implementation.

Decision 148 portable-fixture qualification (2026-11-03 UTC): the checked
injection observed the old launcher leave its compiler alive under both system
Bash 3.2 and Bash 5.3. Corrected-source runs passed with an actual five-poll delay
witness and PID/group absence before fixture cleanup under both interpreters.
An independent two-child probe reproduced the old cleanup targeting group B
despite recording group A; the actual new helper rejects that mismatch, preserves
B, still stops A, and returns settled state only after observed closure.

The same private source Make command above, with
`GO_RUNTIME_REPORT_DIR="$PWD/../ci-portable-source-qualified"`, exited zero:
`Ran 54 of 3258 Specs in 133.301 seconds` and
`54 Passed | 0 Failed | 0 Pending | 3204 Skipped`. Lint and gosec each reported
zero issues, and govulncheck reported zero vulnerabilities affecting the code.
The unchanged census/partition test had already passed all eleven criteria in
103.687 seconds. Evidence is retained under
`.factory/qualification/r3-runners/ci-portable-source-qualified/`,
`portable-cold-{system,bash5}-{red,green}.json` in the private source clones,
and `custody-current-probe.go`. The fresh hosted Linux/macOS run remains required.

Decision 148 adapter refusal receipt: the next hosted review identified a
pre-bootstrap gap. Independent probes across all five adapters with missing,
non-executable or broken-interpreter owners all ran an always-passing oracle and
published score 1, despite invoking no factory runtime. Install the same narrow
failure receipt at the adapter's exit boundary before owner/path checks. Emit it
only on a nonzero refusal with a valid per-attempt token; successful exec replaces
the shell and leaves reporting to the factory/native owner. Preserve each direct
shell status and ordinary custom-runner exit semantics rather than reserving
126/127 or another code. This shell transport must remain standalone because its
purpose is to report that the owning runtime could not be entered. Independently
qualify pre-exec refusals, invalid-token silence and literal successful handoff.

Decision 148 portable handoff correction, before implementation: shell probes
showed that failed `exec` bypasses EXIT traps in system Bash 3.2 and Bash 5,
although Dash runs them. Replace the proposed exit-only reporting with a private
`handoff-pending` receipt emitted before every adapter check and a terminal
`completed` receipt from the native runner's successful return decision. Ordered
completion closes only the currently pending handoff; failures are sticky and
ownership uncertainty dominates. An unmatched handoff skips the oracle and scores
the attempt as failed. Existing uncertainty and output-limit handling still retain
work and abort. Initialize native receipt state to uncertainty until an explicit
normal outcome is known, so a panic cannot acknowledge success through a default
zero return value. Untokened output/status and ordinary custom-runner nonzero
scoring remain unchanged. This requires no extra supervisor or shell dependency.
The independent shell probes are retained in
`.factory/qualification/r3-runners/exit-transport-qa5h3e5l/results.json` and
`exec-trap-probe.c4jIqmgi/`; ADR 0133 defines the final protocol and test boundaries.

Decision 148 token alias correction, before implementation: local implementation
review observed that a caller-exported `_factory_token=caller-value` retained
its export attribute when the adapter assigned the private token to it. The real
fake Claude CLI received the token under that alias even though native execution
removed the canonical variable. Render directly from the guarded canonical
variable instead of allocating a shell alias. Extend the existing token-removal
criterion to prove the caller's alias value survives unchanged and the private
token does not reach the CLI. The actual witness is retained in
`.factory/qualification/r3-runners/adapter-token-export.PmpvRzbb/witness`.

Decision 148 hosted fixture readiness correction, before code: the `025ec53`
macOS base job passed 2970 criteria and failed the manual-loop SIGINT criterion
at `strconv.Atoi("")`. The fixture waited for file existence, but shell output
redirection creates the PID file before `printf` publishes its contents. Wait
within the existing readiness deadline for a complete valid positive PID before
assigning signal authority; retain the live-child observation and all subsequent
interruption, checkpoint and cleanup assertions. Reproduce the empty-file
publication window independently before accepting the correction. No production
loop behavior or timeout allowance changes. Hosted evidence:
https://github.com/anoop2811/software-factory-template/actions/runs/41662711832/job/126010712599
and `.factory/qualification/r3-runners/ci-macos-base-025ec53.log`.

Decision 148 handoff qualification: independent discovery now finds 3260 total
criteria, 56 source criteria and 28 evaluation-runner criteria. The three focused
criteria first failed on the old implementation: missing owner scored 1, pending
handoff scored two passes, and normal native completion emitted no receipt.
The initial corrected run passed all three in 82.227 seconds. The additional
exported-alias assertion then failed against the actual CLI environment, before
passing in 7.613 seconds after direct canonical-variable rendering.

The private source Make command recorded above, using
`GO_RUNTIME_REPORT_DIR="$PWD/../adapter-handoff-source-qualified"`, reported
`Ran 56 of 3260 Specs in 151.507 seconds` and
`56 Passed | 0 Failed | 0 Pending | 3204 Skipped` under two-worker race execution.
The separate private command
`FACTORY_CLI_TEST_RACE=1 GOTOOLCHAIN=local go test -race ./acceptance
-run '^TestAcceptance$' -count=1 -timeout=10m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance (Native orchestration eval|Go source
qualification (scheduling|workflow partition))( |$)' -ginkgo.fail-on-empty
-ginkgo.json-report=../handoff-native-partition.json -v`
exited zero with `49 Passed | 0 Failed | 0 Pending | 3211 Skipped` in
190.487 seconds. Independent shell/runtime probes passed 155/155 cases across
four shells: 60 owner refusals, 60 direct token/alias controls, 15 ordered receipt
cases and 20 actual nested evaluations. These cover real oracle omission,
unchanged ordinary custom exits and retained uncertain ownership.

The manual-loop readiness regression with a private 300 ms publication delay
first reproduced both SIGINT and SIGTERM failures at `strconv.Atoi("")` in
4.056 seconds. Separate cleanup receipts observed both owned groups absent.
The actual final-tree command with the same race acceptance options and
`-timeout=5m -ginkgo.focus='^Go factory command acceptance G2 manual loop process
signals( |$)|^G2 manual loop process signals( |$)'`
reported `2 Passed | 0 Failed | 0 Pending | 3258 Skipped` in 2.727 seconds.
This is focused qualification, not a claim that the entire base suite ran locally.

The controlled manual-loop GREEN retained that same publication delay and passed
both signal cases in 3.535 seconds. The complete source Make command exited zero;
lint reported `0 issues.`, gosec reported `Issues : 0`, and govulncheck reported
zero vulnerabilities affecting the code (ten module-only uncalled findings).
Reports are retained under `.factory/qualification/r3-runners/`, including
`adapter-handoff-source-qualified/`, `handoff-native-partition.json`,
`handoff-manual-final.json` and `ci-manual-readiness/manual-readiness-green.json`.
The current hosted head still has the previously reproduced manual readiness
failure; fresh hosted qualification of this correction remains required.

Decision 148 bare-path fixture portability (2026-11-04 UTC), before code:
Linux source CI on `cd0c42b` passed 55 criteria and failed the new bare-path
receipt case. Independent probes across all five adapters showed Dash refusing
the bare script operand before opening the PATH-resident adapter; no adapter
receipt can exist when the adapter never runs. Bash enters that same adapter and
reaches its explicit ambiguous-owner refusal. Exercise this particular PATH-search
scenario with explicit `/bin/bash` in both the outer fixture and its direct
token/status controls. Keep ordinary direct and explicit `/bin/sh` coverage for
the other owner modes. Preserve all score/oracle, token, literal-output and status
assertions; change no production code, command contract, timeout or criterion
count. Evidence: `ci-linux-source-cd0c42b.log` and
`bare-shell-entry-5_b5wrjz/results.json` under the private qualification directory.
Use the same explicit Bash interpreter for the existing caller-local and foreign
bare-operand transport controls, so Linux must exercise the adapter's own guard
instead of satisfying refusal through Dash's earlier script-open error. Direct
and explicit POSIX-shell transport coverage remains in the surrounding matrix.

Decision 148 portability qualification: the private Dash reproduction failed at
the same bare-path oracle assertion (`0 Passed | 1 Failed` in 6.641 seconds).
The corrected five transport entries and owner-refusal criterion passed
`6 Passed | 0 Failed | 0 Pending | 3254 Skipped` in 40.894 seconds. The same
source Make command recorded above, now using
`GO_RUNTIME_REPORT_DIR="$PWD/../adapter-bare-shell-source-qualified"`, reported
`Ran 56 of 3260 Specs in 145.012 seconds` and
`56 Passed | 0 Failed | 0 Pending | 3204 Skipped`. The criterion count and
production bytes are unchanged; the direct and POSIX-shell matrices still run.
The enclosing Make command exited zero; configured lint reported `0 issues.`,
gosec reported `Issues : 0`, and govulncheck reported zero vulnerabilities
affecting the code. Focused evidence used the race acceptance command with
`-timeout=5m -ginkgo.focus='^Go factory command acceptance Go source runtime
entrypoints evaluation runner adapters (reports adapter refusals|transports
literal operands)' -ginkgo.fail-on-empty`, recorded in
`adapter-bare-shell-green.log` and its JSON report. Independent test review read
the final two-worker report and all thirty owner-refusal witnesses.

## Decision 149 (2026-11-04 UTC): route source structural evaluation to Go

PR #164 is merged at `9b7ef1f`; its tree matches the qualified `9c60eff`
head. Continue R3 with only the structural-evaluation boundary described in
[ADR 0134](adr/0134-go-source-structural-evaluation.md). Record this design
before implementation. Reuse the existing native owner and the established
physical-source adapter; preserve the caller's harness wiring, explicit probe
roles, private config, streams and status. Keep Make and pack consumer paths.

The template selftest job currently executes `make eval` before its Go setup
and locked module acquisition. Move those existing prerequisites before native
source use without changing action versions, job topology or worker counts.
Independent outside-in source criteria must observe RED before the adapter
changes, then exercise actual native routing, real gates, owner refusals and
consumer commands. Existing native structural acceptance remains the detailed
semantic proof. No model calls, product dependencies, public release defaults
or paused PR #162 performance work are added. Qualification is pending.

Decision 149 focused qualification: the independent author ran
`FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 go test -race
./acceptance -run '^TestAcceptance$' -count=1 -timeout=7m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance Go source runtime entrypoints
structural evaluation adapter ' -ginkgo.fail-on-empty
-ginkgo.json-report=../structural-full-red.json -v` in the private pre-change
source checkout. The old script and workflow reported
`0 Passed | 7 Failed | 0 Pending | 3260 Skipped` in 4.288 seconds.
Failures exercised owner transport/refusal, absent source compilation, missing
native Make/pack handoffs and prerequisites ordered after source execution.

The same command against the final adapter and tests, with report
`../structural-final-green.json`, reported
`7 Passed | 0 Failed | 0 Pending | 3260 Skipped` in 9.635 seconds.
The first attempted GREEN exposed a fixture setup error: Go's VCS status
refreshed `.git/index` because the new test omitted existing source-fixture Git
isolation. Reusing the complete established environment preserves the original
snapshot assertions, including the index. No production change or custody
exclusion was made for this fixture correction. Independent native discovery
found 3267 total criteria and 63 in the exact source Make family.

The root's separate existing-native command used the same race acceptance
options, `-timeout=5m` and
`-ginkgo.focus='^Go factory command acceptance Native orchestration eval
(distinguishes missing structural adapters|evaluates caller project inputs.*structural|probes the real denial hook)'`.
It reported `7 Passed | 0 Failed | 0 Pending | 3253 Skipped` in 8.178 seconds
before adding the new source criteria. In the private qualification checkout,
`make eval` then reported `harness-structural-eval: PASS` for all three harnesses.
The historical `./scripts/selftest/run.sh` reported
`selftest: 218 passed, 0 failed, 0 skipped` with local Python 3.12.0 on PATH.
All evidence is under `.factory/qualification/r3-structural/`; these local
results do not assert a hosted run, live harness observation or release readiness.

Decision 149 quality follow-up, before the fixture correction: the full private
source Make run passed all 63 source criteria in 155.851 seconds, then stopped
at configured lint with G703 on the new test's `os.Lstat(config)`. That path
comes from the observed child, after a Gomega assertion constrains its parent.
Keep the parent assertion and prove cleanup by enumerating the known fixture
temporary directory and checking the basename is absent. Avoid a filesystem
lookup through child-provided path data; do not exclude the assertion, suppress
the rule or change production behavior. Re-run the seven affected criteria and
configured quality gates; hosted checks must qualify the final commit.

Decision 149 final local qualification: the source command was
`FACTORY_AGENT_ROLE=refactorer FACTORY_CLI_TEST_RACE=1 GOTOOLCHAIN=local
make go-runtime-source-check GO_RUNTIME_TEST_TIMEOUT=25m
GO_RUNTIME_TEST_GROUP=source-entrypoints GO_RUNTIME_TEST_PROCS=2
GO_RUNTIME_REPORT_DIR="$PWD/../source-qualified"` in the private qualification
checkout, with the qualified Go-compatible tools and local historical Python
3.12.0 on PATH. It reported
`63 Passed | 0 Failed | 0 Pending | 3204 Skipped` in 155.851 seconds under race,
then exited at the lint finding recorded above. After changing only that cleanup
assertion, the same focused seven-criterion race command with report
`../structural-cleanup-green.json` passed all seven in 11.477 seconds.
`GOTOOLCHAIN=local golangci-lint run --config packs/go/.golangci.yml ./...`
then reported `0 issues.`; `gosec ./...` reported `Issues : 0` and
`govulncheck ./...` reported zero vulnerabilities affecting the code (ten
module-only uncalled findings). These quality commands exited zero separately;
this does not assert a second enclosing Make run.

The separate race acceptance command, using `-timeout=5m`, report
`../partition.json` and focus
`^Go factory command acceptance Go source qualification (scheduling|workflow partition)( |$)`,
reported `11 Passed | 0 Failed | 0 Pending | 3256 Skipped` in 118.343 seconds.
It discovers the actual complete/disjoint groups rather than deriving the total
from the edited expectation. Bash syntax, Shellcheck and pinned actionlint
exited zero. Independent correctness/security/tests review found no retained
defects; real private consumer probes also passed without Go or Python on PATH.
The final small assertion change received separate independent test review.
Hosted checks, review responses and human merge remain outstanding.

Decision 149 hosted compiler-selection correction, before code: Linux source
CI on `4468fd4` passed 62 criteria and failed the new compilation criterion:
`go.mod requires go >= 1.27.3 (running go 1.26.10; GOTOOLCHAIN=local)`.
The fixture put jq's system directory before the already selected source
compiler. Preserve the source helper's compiler-first PATH when adding probe
utilities, and reproduce the ordering defect with a controlled wrong-compiler
decoy. Keep offline compilation, private source custody and all role assertions.
No production runtime, toolchain pin, timeout or criterion count changes.
Evidence: job 126392510463 in run 41774788233 and
`.factory/qualification/r3-structural/ci-linux-source-4468fd4.log`.

The completed advisory review also requests explicit invalid/missing-harness
source assertions and faithful pack-step shell execution. Add those checks to
the existing source criteria, retaining the canonical native status-2 usage
contract. Evaluate other advisory claims against the complete helper and owner
sources before accepting changes; incomplete review fragments do not establish
that the real evaluator is a stub or that a cited file is absent.

Decision 149 pack-shell qualification: the four current pack workflows declare
no workflow/job shell default or step shell. GitHub's authoritative
[workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#jobsjob_idstepsshell),
fetched 2026-11-04 UTC, specifies `bash -e {0}` for this Linux/macOS case;
explicit Bash adds `pipefail`. Execute the extracted step as a private script
with those default flags and assert the relevant shell overrides remain absent,
instead of silently testing stricter flags. This changes only the consumer test.

Decision 149 fixture HOME refinement, before code: keep the private project
HOME for compilation and subsequent real-gate probes. Query the already selected
evaluator Go tool for its effective `GOCACHE` and `GOMODCACHE`, pass those two
absolute cache paths explicitly, and disable user Go env-file loading with
`GOENV=off`. This retains intentional shared compiler/module caches and offline
compilation while narrowing the fixture's access to user configuration. It is
an isolation improvement, not evidence that the old test modified user files.

Decision 149 review-correction evidence: a private project-tool `go` decoy
reproduced the wrong selection with status 83 under the old PATH ordering
(`0 Passed | 1 Failed` in 1.851 seconds). The decoy stays in the existing
criterion. With source compiler precedence restored, explicit cache paths and
private HOME, the seven-criterion race command above with report
`../structural-review-green.json` reported
`7 Passed | 0 Failed | 0 Pending | 3260 Skipped` in 9.348 seconds.
It also exercised missing/invalid harness arguments through direct and explicit
Bash adapters and the four extracted pack steps using default shell semantics.
Configured `golangci-lint run --config packs/go/.golangci.yml ./...` reported
`0 issues.`. There is no new criterion or production-code change. Fresh full
source and hosted qualification of this fixture correction remain pending.

## Decision 150 (2026-11-04 UTC): group source review execution and lane administration

The user approved completing the remaining R3 boundaries sequentially in
cohesive groups. Start from merged PR #165 (`aec8d12`), not the paused performance
branch. The target delivery groups are review execution/lane, configuration and
role/budget readers, remaining shared helpers, check orchestration, budget,
loop/shared Python retirement, and public selftest/historical-test separation.
Each group includes its consumers, fixture custody, checks and review before
merge; the inventory counts are not effort estimates or release percentages.

Adopt [ADR 0135](adr/0135-go-source-review-entrypoints.md). Keep the two public
review script paths as physical-owner adapters to the existing Go commands.
Qualify the shipped direct-script workflow step as well as ordinary source
invocation. Preserve native request privacy, explicit-client selection,
no-fallback failure, opt-in lane management and workflow ownership. No runtime
rewrite, dependency pin, paid request or public release activation is intended.

Retain old transport assertions as isolated development-only evidence with
explicit revision and dependencies. `git diff
f3a0b6520917e104883cc89b123d7244fa0c46a7 HEAD -- scripts/adversarial-review.sh
scripts/lib/config.sh scripts/factory-review-lane.sh` returned no output on the
new branch before edits. That identity is source custody, not executed behavior.
Independent source RED/GREEN, historical results, native checks, review and
hosted qualification are outstanding and will be recorded separately.

Decision 150 custody refinement, before the correction: independent review
identified that overwriting config/color at the optional-pack fixture root
would also freeze current policy dependencies. Keep those root libraries current;
require their bytes to equal the declared historical review dependency revision
before running this mixed fixture. A later reader/helper conversion must isolate
its historical consumers explicitly instead of silently inheriting changed
bytes. The primary general runner already has a separate historical template
and keeps its current gate subjects outside it.

Decision 150 source-consumer prerequisite correction, before code: independent
execution of the shipped compatibility step passed with the historical engine
but failed after source delegation, both without Go and with Go 1.27.3 plus
empty module caches (`module lookup disabled by GOPROXY=off`). The original
consumer test supplied a compiled owner and did not establish cold source
preparation. This is a current consumer regression, not a provider failure.

When no explicit review client is selected, classify only the canonical factory
source layout using its module identity and source-bootstrap inputs. For that
layout, provision Go from its go.mod, acquire locked modules, reject lockfile
changes, and run the actual source owner's help command before exposing review
credentials. Then retain the same single-request adapter invocation. Do not
compile an adopter application, alter explicit-client selection, enable batches
implicitly, or add a compiler dependency to installed projects. Installed
workflows retain their existing obligation to provision a trusted runtime.
Qualify the extracted preparation and review steps using an actual private
source launcher and fresh module cache, with an immutable local module proxy
and private HTTP/GitHub services. Observe missing preparation fail first.

Reuse the repository's pinned actions/setup-go v7.0.0 commit `b7ad1da` (official
release dated 2026-07-16). Its
[action definition](https://raw.githubusercontent.com/actions/setup-go/b7ad1dad31e06c5925ef5d2fc7ad053ef454303e/action.yml)
and [release](https://github.com/actions/setup-go/releases/tag/v7.0.0), fetched
2026-11-04 UTC, confirm go-version-file and cache inputs and the existing pin.
This adds no toolchain version pin and no new runtime dependency.

The preparation action receives an explicit empty token input; provider and
GitHub write tokens remain scoped to the review steps. Preserve safe failure
reporting across the old shell and native diagnostics by accepting the exact
existing failure categories with or without their final period. This is not
permission to publish arbitrary stderr or provider bodies.

The old R16 workflow fixture equates compiler-free adopters with the absence
of any setup-go text anywhere in the generated template. Source-only preparation
makes that implementation predicate obsolete. Replace that one predicate with
independent behavioral source/adopter/installed/explicit-client classification
and prerequisite qualification; retain its other active/generated client and
credential wiring assertions. Record this partial native replacement separately
from the retained historical provider-engine assertions.

Decision 150 fixture PATH correction, before code: security review found the
cold-source workflow test placed its fake-gh directory after `/usr/bin`.
A hosted runner's real gh could therefore replace the private GitHub fixture.
Prepend the dedicated fake-tool directory, which contains no Go executable,
while retaining the qualified compiler before jq's directory. Keep all provider
and GitHub traffic local and independently exercise the ordering defect.

Decision 150 local evidence: independent source qualification ran
`FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 go test -race
./acceptance -run '^TestAcceptance$' -count=1 -timeout=5m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance Go source runtime entrypoints review adapters '
-ginkgo.fail-on-empty -ginkgo.json-report=../review-full-red.json -v`
in the private `r3-review/spec-source` checkout. The old bodies reported
`0 Passed | 7 Failed` in 2.812 seconds. The subsequent actual cold-source
negative control failed before HTTP with missing modules; the controlled
ambient-gh negative control reported status 84 and
`unexpected ambient GitHub client` in 4.549 seconds.

Final independent qualification used the same race options, `-timeout=7m`, focus
`^Go factory command acceptance (Go source runtime entrypoints review adapters|Adversarial review large payload boundary|Budgeted review workflow security and publication) `
and report `../review-final-qualified.json`. It reported
`23 Passed | 0 Failed | 0 Pending | 3252 Skipped` in 21.885 seconds: eight new
source criteria, six retained payload criteria and nine existing workflow
security criteria. This includes actual fresh module-cache preparation through
a local file proxy, real source compilation, private HTTP/GitHub services and
failure publication. Separate existing-native acceptance with the same race
options, `-timeout=10m` and focus
`^Go factory command acceptance (Native orchestration review|Native Go review-lane)`
reported `80 Passed | 0 Failed` in 33.812 seconds before the new source criteria.

The final enclosing command in private `r3-review/qualification-source` was
`FACTORY_AGENT_ROLE=refactorer FACTORY_CLI_TEST_RACE=1 GOTOOLCHAIN=local
make go-runtime-source-check GO_RUNTIME_TEST_TIMEOUT=25m
GO_RUNTIME_TEST_GROUP=source-entrypoints GO_RUNTIME_TEST_PROCS=2
GO_RUNTIME_REPORT_DIR="$PWD/../source-final"`, with qualified Go/quality tools
and historical Python 3.12.0 on PATH. It exited zero:
`71 Passed | 0 Failed | 0 Pending | 3204 Skipped` in 174.006 seconds under race;
configured lint reported `0 issues.`, gosec `Issues : 0`, and govulncheck
`No vulnerabilities found.` for code reachable from this module.
The complete/disjoint partition criterion, run under race with focus
`^Go factory command acceptance Go source qualification scheduling executes disjoint feature partitions while retaining every source quality stage$`,
passed against all 3275 discovered identities in 73.972 seconds. An earlier
mistyped focus failed explicitly under fail-on-empty and is not qualification.

Historical commands ran privately with local Python 3.12.0 on PATH:
`bash scripts/selftest/adversarial-review.sh` reported
`adversarial-review: 53 passed, 0 failed`; `bash scripts/selftest/run.sh` reported
`selftest: 218 passed, 0 failed, 0 skipped`; and
`bash scripts/selftest/optional-packs.sh` reported
`optional-packs: 3 passed, 0 failed`. The changed-library negative control
exited 1 with `isolate changed historical review dependency:
scripts/lib/config.sh` before the unmodified optional fixture passed.

Independent correctness/security/tests review closed the optional-policy
freezing, source preparation and fake-gh PATH findings. A separate adapter
probe passed 90 transport/refusal cases. Bash syntax and Shellcheck exited zero;
`go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12 -ignore
'unexpected key "cache-mode" for "job" section'
packs/review-lane/review-pr.yml` exited zero with no output. Artifacts are under
`.factory/qualification/r3-review/`. Hosted checks and human review/merge remain
pending; these results do not close a release gate.

Decision 150 hosted fixture correction, before code: PR #166's Linux budget job
on `e58cb12` passed 31 criteria and timed out after 60 seconds in its historical
installer criterion. The budget, loop and Java installer fixture materializers
replace the dispatcher/init/doctor bodies but still copied the newly native
review-lane adapter. A historical dispatcher must receive its corresponding
historical review commands, rather than route back through a current adapter.
Extend those three existing immutable dependency lists with both review script
paths. Their bodies and config/color dependencies are byte-identical between
the existing `1754de23` fixture revision and the declared `f3a0b65` review oracle
(`git diff` over those four paths returned no output). Keep every assertion and
existing timeout; qualify the complete affected budget, loop and Java suites.
This corrects test custody, not native controller behavior or timeout limits.

Decision 150 review follow-up, before code: strengthen the existing source
refusal criterion with non-executable owners and explicit PATH, caller, home
and runtime-override decoys. No refusal may invoke an alternate owner. Compare
shell failure status with the same platform's absolute-exec reference rather
than invent a portable numeric exit status. Exercise an intentional fallback
mutation before qualifying the current adapters; retain the criterion census.
Rename only human-facing single-request review headings and failure text to
"Compatibility" because that route now also executes the native source owner.
Preserve the existing legacy mode, report schema and step selectors as public
compatibility contracts. Update the historical workflow wording assertion and
qualify actual generated-workflow publication.

Decision 150 historical upgrade assertion correction, before code: hosted Linux
qualification exposed an overbroad old-byte assertion at
`acceptance/obsolete_cache_retirement_test.go:298`. It included the review
workflow and metrics template, although the independent obsolete-cache oracle
excludes those two required, still-owned assets. The observed workflow digest
matches the candidate template; forward replacement is required behavior.
Preserve the candidate change and every unowned/unknown cache check. Assert the
two active assets equal the candidate image after upgrade, and the complete
original cache snapshot after rollback. Keep historical 58-row journal,
manifest and receipt checks unchanged. No installation runtime change or
frozen candidate is warranted.

Decision 150 cold-cache fixture provisioning, before code: the Linux source
job's ordinary test build does not download modules used only on other
platforms. Its evaluator cache therefore lacked the locked mousetrap module,
and could not serve as a complete local proxy for `go mod download`. Add an
explicit source-entrypoints-only locked-module setup step before qualification,
with a go.mod/go.sum mutation check. The test then copies the exact required
module versions' proxy artifacts into a private immutable proxy and reports a
clear setup precondition for missing artifacts. Keep the consumer module cache
empty and all behavioral acquisition local; never omit a platform-specific
requirement, silently use the public network in the test, or assume a warm
developer cache. Qualify a deliberately incomplete private proxy before the
complete proxy. This CI setup change requires review as a protected path.

Decision 150 proxy refinement, before code: qualification showed that copying
only root requirements misses earlier transitive go.mod metadata required by
Go's module graph (Cobra's go-md2man dependency). Use the qualified Go tool to
materialize that graph in a separate private staging cache through a file-only
proxy backed by the explicitly provisioned evaluator cache. Copy only the
locked go.mod/go.sum into the staging module and reject changes. Its completed
download cache becomes the private proxy for a second, initially empty consumer
cache. Keep both fixture preparation and behavioral acquisition offline, clear
private-module bypass settings, and qualify an incomplete proxy negative
control. This avoids maintaining a second module graph resolver in test code.

Decision 150 corrective evidence: private complete historical reruns of
`bash scripts/selftest/budget.sh`, `bash scripts/selftest/loop.sh`,
`bash scripts/selftest/java-build-tool.sh` and
`bash scripts/selftest/adversarial-review.sh` reported, respectively,
`32 passed, 0 failed`, `40 passed, 0 failed`, `6 passed, 0 failed` and
`adversarial-review: 53 passed, 0 failed`. All registrations and timeouts remain.

The independent author ran the same focused 23-criterion race command recorded
above with report `../review-followup-qualified.json`: it reported
`23 Passed | 0 Failed | 0 Pending | 3252 Skipped` in 23.344 seconds.
The source test SHA256 is
`27ba83bf02b663d904326c6e2d3ff49d6e39234a019abe2a799ca3bedfa8b499`.
An intentional fallback first failed the new decoy assertion; deleting the
private staged proxy's mousetrap metadata then failed actual preparation in
2.134 seconds before any provider request. The enclosing criterion succeeds
through a proxy path containing spaces, with its separate consumer cache cold.

The cache preservation/upgrade/rollback criterion ran privately under
`FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 GOTOOLCHAIN=local
go test -race ./acceptance -run '^TestAcceptance$' -count=1 -timeout=10m
-ginkgo.no-color -ginkgo.focus='preserves unowned equal-looking leftovers and replays the original minimal transaction generation$'
-ginkgo.fail-on-empty -ginkgo.json-report=../historical-cache-corrected.json -v`.
It reported `1 Passed | 0 Failed | 0 Pending | 3274 Skipped` in 193.165 seconds,
including exact original cache restoration and historical transaction evidence.
An earlier over-anchored focus failed on empty selection; the first corrected
assertion also exposed a fixture target-name mismatch, corrected before this
successful run. Neither failed invocation is qualification evidence.

Independent correctness, security and test reviewers inspected the final
corrective bytes and retained no findings. Pinned actionlint on both changed
workflows exited zero; configured golangci-lint reported `0 issues.`.
The initial hosted adversarial job completed both batches and all 16 files in
95 seconds; completion is review coverage, not approval. Its findings require
individual replies, and the corrected head still requires hosted qualification
and human review of the protected CI setup change before merge.

Final enclosing corrective qualification ran the same private
`FACTORY_AGENT_ROLE=refactorer FACTORY_CLI_TEST_RACE=1 GOTOOLCHAIN=local
make go-runtime-source-check GO_RUNTIME_TEST_TIMEOUT=25m
GO_RUNTIME_TEST_GROUP=source-entrypoints GO_RUNTIME_TEST_PROCS=2`
with report directory `r3-review/source-corrected`. It exited zero:
`71 Passed | 0 Failed | 0 Pending | 3204 Skipped` in 165.368 seconds;
configured lint `0 issues.`, gosec `Issues : 0`, and govulncheck
`Your code is affected by 0 vulnerabilities.`. These results qualify the
corrections locally and do not substitute for the corrected hosted head.

Decision 150 scheduler fixture correction, before code: the corrected hosted
Linux source and historical jobs passed 71 and 19 criteria. The base job exposed
one existing workflow-preservation assertion that permits only the original
number of setup steps. The approved source-only module preparation adds one
step in the installation matrix. Extend that evaluator with the explicit new
setup contract: present once, only for source-entrypoints, before qualification,
locked module acquisition followed by the lockfile guard. Keep every original
setup, matrix, platform, ordering and discovery assertion; exercise the added
step through the controlled scheduler fixture rather than merely increasing
its allowed count. Qualify the complete scheduling/workflow group before push.

Decision 150 scheduler evidence: the unchanged old criterion failed locally
with ten actual steps versus nine expected (`0 Passed | 1 Failed`, 5.681s).
The corrected complete group ran in private `r3-review/scheduler-source` using
`FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 go test -race
./acceptance -run '^TestAcceptance$' -count=1 -timeout=6m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance Go source qualification (scheduling|workflow partition) '
-ginkgo.fail-on-empty -ginkgo.json-report=../review-scheduler-qualified.json -v`.
It reported `11 Passed | 0 Failed | 0 Pending | 3264 Skipped` in 115.039 seconds,
including source-only warm/cold preparation and download/lockfile failure stops.
The criterion census is unchanged. Configured golangci-lint reported
`0 issues.`; independent correctness and test review retained no findings.
This correction changes only the evaluator and decision log, not runtime or CI
behavior. The full corrected hosted head still needs qualification before merge.

Decision 150 review-test hygiene, before code: the third hosted review identified
two useful evaluator improvements without a runtime defect. Require exactly
one collected preparation step before executing it, and bind its shell-policy
check to that actual preparation command rather than an English name substring.
Keep the existing shell contract, source/adopter classification, credential
ordering and complete workflow execution. No product behavior or test census
changes are needed for these two corrections.

Decision 150 bounded credential-order coverage, before code: security review
found no current leak, but the existing ordering assertion examines only step
environment values. Extend that same assertion to string-valued action inputs
and run-script text, where Actions expressions can also pass credentials.
Keep this an evaluator for the shipped workflow rather than a new general
expression scanner. Observe a private pre-preparation credential-input mutation
fail, then qualify the unchanged credential-free preparation. Correct the
explicit-client citation from the blank ADR line 86 to its contract at line 87.

Decision 150 final review-test evidence: the independent author ran the focused
23-criterion race command above in private `r3-review/review-hygiene-source`
with report `../review-hygiene-qualified.json`. It reported
`23 Passed | 0 Failed | 0 Pending | 3252 Skipped` in 22.660 seconds; configured
golangci-lint reported `0 issues.`. The qualified source-test SHA256 is
`0fec4c9a1b39a3af330516bc5c8bea11af54748d7a5a099f4849197c586e3cfb`.
Private negative controls rejected a credential in a checkout action input,
a credential in the existing client-selection script, and an explicit shell
override after renaming preparation. The retained combined boundary report
reported `0 Passed | 2 Failed` in 1.850 seconds. The prior name-based assertion
accepted the renamed-shell mutation; the corrected assertion rejected it.
Independent security and test reviewers inspected these artifacts and closed
the minor findings. An independent Bash 3.2/5.3 probe also passed all 92
PATH/direct/Bash/source/alias/refusal controls, refuting the claimed no-slash
owner-resolution defect. No runtime change or new criterion was introduced.

Decision 150 merge observation: `gh pr view 166 --json state,mergedAt,mergeCommit,headRefOid,statusCheckRollup`
on 2026-11-05 UTC returned `MERGED`, merge
`5fabe9c701c75c5e37c95277da036c1f6673ed14`, head
`74cb382f47d266406a07c051d31606d4eef0e498` and all 32 checks `SUCCESS`.
The unchanged macOS local-upgrade rerun passed; its first attempt hit two
process watchdogs and the suite deadline. The cause remains unproven and no
timeout correction is claimed. The latest advisory review completed 21 files,
48 fragments and both batches in 126 seconds; every finding received a reply.
Copilot was unable to review because of quota. R3 is now 16/32 merged paths.

## Decision 151 (2026-11-05 UTC): native source configuration and role boundaries

The user requested the next grouped R3 delivery after merging PR #166. Adopt
[ADR 0136](adr/0136-go-source-configuration-entrypoints.md) before implementation.
Convert the direct migration command and config, roles and budget-config
libraries together, reusing the existing Go owners and canonical shell plan
adapters. A shared source-only transport selects the physical Bash checkout;
inert readers do not invoke a runtime while sourced. POSIX role callers use an
explicit absolute runtime or resolve the caller Git repository lazily. Existing
budget source-time exports remain intentional and guarded.

Current gate/proof fixtures receive the actual bridge asset closure and private
native owner; historical controller fixtures receive their immutable matching
reader/migration dependencies. This keeps live policy current without compiling
the operator's primary checkout or retaining a runtime fallback. Preserve
installed generation and historical recipe identities. Independent source
acceptance is written and observed failing before production changes. Scope is
four inventory paths, plus necessary fixture and source-proof dependencies;
other helper/controller groups, release activation and paused PR #162 are out
of scope. Implementation and checks are pending, not completion evidence.

Decision 151 fixture custody refinement, before edits: the broad development
selftest will assemble a private copy of current gate/library bytes with one
privately built native owner, separate from its immutable historical command
tree. This avoids rebuilding the source launcher for every configuration read
while retaining the actual current gates. Individual live migration/local-hook
fixtures receive the same canonical source bridge closure. Optional-pack tests
retain local Git object custody so the runner can materialize its own frozen
tree; their absent-pack and deliberately broken-gate assertions stay unchanged.
Budget/loop subset constructors and transition fixtures explicitly freeze only
the matching reader dependencies while preserving their intended controller
and transition subjects. No existing assertion or timeout is removed.

Decision 151 initial RED: the independent test author ran
`FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 go test -race
./acceptance -run '^TestAcceptance$' -count=1 -timeout=4m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance Go source runtime entrypoints configuration adapters '
-ginkgo.fail-on-empty -ginkgo.json-report=../config-initial-red.json -v`
in private `r3-config/spec-source` against unchanged production. It reported
`0 Passed | 1 Failed` in 2.333 seconds: the old migration interpreted an empty
operand and returned 2 instead of forwarding it to the selected native owner
and preserving its status 63. This observed boundary failure permits production
implementation; the complete new and affected suites remain pending.

Decision 151 source validation closure, before edits: include the new source
transport in Make's source-file admission and Bash syntax checks and Template
CI's explicit syntax/Shellcheck lists. Existing runner settings, versions and
timeouts remain unchanged. The initializer copy inventory is a different
contract and does not copy generic runtime/shell files; do not change that
inventory or immutable recipes. The small `.github/workflows/ci.yml` validation
addition is protected and requires human review before merge.

Decision 151 evaluator isolation correction, before edits: the first current
source run passed seven of eight new criteria. Its actual compiler case used
the adopter as HOME, so Go telemetry changed the otherwise unchanged dry-run
snapshot. Move compiler HOME to a private sibling, retaining exact owner/caller
snapshots. Structural gate probes now legitimately invoke their native owner
for configuration as well as evaluation: keep the exact evaluation argument
receipt and separately require the real configuration calls, rather than
mistaking those additional calls for argument corruption.

Decision 151 source boundary review corrections, before edits: an independent
probe showed a caller `cd` function intercepting library loading and returning
77; a caller `pwd` function similarly returned 78. Qualify Bash loader/transport
path operations as builtins so ordinary interactive wrappers cannot add effects
or corrupt captured roots. A separate true-Dash probe with inherited fake
BASH_VERSION/BASH_SOURCE values selected Bash syntax and failed with `Bad substitution`.
Require actual Bash builtin capability without launching a child merely to
source the inert role library. Add bounded negative controls for these exact
cases; retain the POSIX selection and no-fallback contract.

Decision 151 capability refinement, before edits: a leading empty PATH component
can make `command -v builtin` report a cwd executable as the bare name. Extend
the inert-source criterion with that decoy and use actual builtin-type
classification rather than name equality. This is the same capability boundary,
not a new behavior or criterion count.

Decision 151 proof-fixture race exit correction, before edits: source gate
fixtures now execute native configuration subprocesses but their exact child
environment lacks the `GORACE=atexit_sleep_ms=0` setting already used by other
native fixtures. The official [race detector options](https://go.dev/doc/articles/race_detector#Options),
fetched 2026-11-05 UTC, document a default 1000 ms exit sleep. An observed
subprocess probe against the same private race-built candidate's `--help`
returned status 0, 1905 stdout bytes and no stderr in 1.360 seconds by default
and 0.015 seconds with that setting. Add it only to this exact test environment;
retain race instrumentation, assertions, child ownership and timeout values.
The currently running old-fixture group is diagnostic, not final qualification.

Decision 151 extends that same test-only exit setting to the current
configuration observer and hook-existence fixture: both formerly called only
Bash and now launch the private race-built configuration owner. Their exact
environments also lack the setting. Preserve every assertion and execution
deadline; this removes repeated detector exit sleeps from newly native fixture
calls, not race checking or synchronization from product code.

Decision 151 actual structural caller closure, before correction: the expanded
current-fixture run passed 133 of 134 criteria, including all eight new config
criteria and EX001. Its real-source structural criterion copied the new reader
closure into the caller but omitted that caller's native owner; the real denial
gate exited 127. Supply a private caller wrapper delegating to the exact
`factory-go` produced by that criterion's real source compilation before gate
execution. Preserve its actual compile and all three harness gate assertions;
do not replace the positive source case with a precompiled setup shortcut.

Decision 151 inert-state evaluator correction, before edits: independent test
review demonstrated that an intermediate false predicate in the new shell
state-check `&&` chain was followed by a successful printf under `set -e`.
Make any failed predicate explicitly exit nonzero and observe a private sourced
IFS mutation fail before requalifying unchanged production. Preserve every
existing state comparison and the eight-criterion census.

Decision 151 bounded qualification evidence: private historical/current
development commands ran with the qualified Go/Python paths and explicit
`FACTORY_AGENT_ROLE=spec-writer`: `bash scripts/selftest/run.sh` reported
`selftest: 218 passed, 0 failed, 0 skipped`; `bash scripts/selftest/optional-packs.sh`
reported `optional-packs: 3 passed, 0 failed`; `bash scripts/selftest/budget.sh`
reported `budget: 32 passed, 0 failed`; `bash scripts/selftest/loop.sh` reported
`loop: 40 passed, 0 failed`; `bash scripts/selftest/java-build-tool.sh` reported
`java-build-tool: 6 passed, 0 failed`. Each exited zero. The first general run
refused to overwrite its disposable copied shell launcher with Go output; the
fixture removes only that owned temporary target before building, then passed.
Historical config/roles/budget readers and migration bytes compared equal
between the two declared immutable fixture revisions via `git diff` (no output).

The independent expanded current configuration/structural race run used
`FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 go test -race
./acceptance -run '^TestAcceptance$' -count=1 -timeout=7m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance (Go source runtime entrypoints (configuration adapters|structural evaluation adapter)|EX001 )'
-ginkgo.fail-on-empty -ginkgo.json-report=../config-final-fixtures-green.json -v`.
It reported `134 Passed | 0 Failed | 0 Pending | 3149 Skipped` in 123.719 seconds.
After strengthening the inert-state predicate, the same command restricted to
the configuration-adapter family, timeout 3m and report
`../config-final-eight-green.json`, reported `8 Passed | 0 Failed` in 10.797
seconds. The exact final source-test SHA256 is
`db26f4e91140ce301af28dfc0c14342dafe2d9b7fb84ee22119a1e1d6e8b3d3f`.
Negative controls observed the original source bodies fail seven of eight
criteria, the caller-wrapper/spoofed-shell cases fail two criteria, the cwd
builtin decoy fail one, and the sourced IFS mutation fail with status 96.

Separate private commands used `FACTORY_AGENT_ROLE=spec-writer
FACTORY_CLI_TEST_RACE=1 GOTOOLCHAIN=local go test -race ./acceptance
-run '^TestAcceptance$' -count=1 -timeout=15m -ginkgo.no-color
-ginkgo.fail-on-empty -v` with explicit focused reports. Focus
`(Go source gate proof|Recovery discovery exclusion|Runtime transition|Installed hook-existence library)`
reported `88 Passed | 0 Failed` in 120.236 seconds; the first alternative matched
no source-proof names, so that claim is limited to the other three families.
Focus `(Native source selftest gate proofs|Recovery discovery (active|citation|physical|literal))`
with report `../source-proofs-corrected.json` reported `71 Passed | 0 Failed` in
274.139 seconds. Its earlier diagnostic run was deliberately interrupted after
23 passes while the default race exit sleeps accumulated; that interrupted run
is not qualification evidence. All deadlines remain unchanged.

Independent correctness/security/tests review retained no findings after the
two shell-boundary fixes and state-evaluator correction. A separate transport
probe passed 27/27 controls across Bash 3.2, Bash 5 and Dash. Source/installed
ownership and current/historical fixture separation were reviewed separately.
Configured lint in the test author's private clone reported `0 issues.`;
final enclosing source/semantic qualification and hosted checks remain pending.

Decision 151 enclosing-source fixture correction, before edits: the final source
run passed 78 of 79 criteria. The actual local initialization journey constructs
an immutable predecessor tree and overlays current Go code but omitted the
current configuration-library closure. Its source selftest therefore could not
open the newly required source transport. Reuse the existing current-library
fixture copier for all three readers and four canonical bridge files; preserve
the actual initialization, source proof, installed proof and upgrade assertions.
Do not change the initializer copy inventory or installed recipe dependencies.
The separate native configuration/helper/scheduling run passed all 355 criteria
in 666.739 seconds with race instrumentation and unchanged deadlines.

Decision 151 final local qualification: in the private checkout,
`FACTORY_AGENT_ROLE=refactorer FACTORY_CLI_TEST_RACE=1 GOTOOLCHAIN=local make
go-runtime-source-check GO_RUNTIME_TEST_TIMEOUT=25m
GO_RUNTIME_TEST_GROUP=source-entrypoints GO_RUNTIME_TEST_PROCS=2
GO_RUNTIME_REPORT_DIR=../source-corrected` reported
`79 Passed | 0 Failed | 0 Pending | 3204 Skipped` in 179.800 seconds and exited
zero. The report directory was supplied as its absolute local path. The same
target completed formatting, dialect enforcement, vet, a private build,
`golangci-lint` (`0 issues.`), `gosec` (`Issues : 0`) and `govulncheck`
(`No vulnerabilities found.` for reachable code; module-only advisories remain).
The exact real-init journey independently passed 1/1 in 57.178 seconds before
that enclosing run, with all initialization, source/installed proof and upgrade
assertions retained.

The separate 355-case command used the same private checkout, explicit
spec-writer role and race settings: `go test -race ./acceptance -run
'^TestAcceptance$' -count=1 -timeout=15m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance (Native Go config migration|Native orchestration helpers|G1 (private read-only reader bridge|reader protocol and filesystem boundaries|sourceable candidate reader shim|configuration export plans|sourceable configuration export|candidate configuration writes)|Go source qualification (scheduling|workflow partition)|Installed hook-existence library and invocation modes) '
-ginkgo.fail-on-empty -ginkgo.json-report=../native-semantic-final.json -v`.
Output: `355 Passed | 0 Failed | 0 Pending | 2928 Skipped`, exit zero.

All script Shellcheck and citation/shared-script/hook-existence/copy-manifest/
gate-instrumentation/wiki/workflow checks exited zero in that private checkout.
`git diff --check` produced no output. The primary `factory-go`, operator
`.opencode/package.json` and `.tool-versions` retained their recorded hashes.
Hosted CI, hosted review and human review of protected paths remain pending;
local completion does not count this group as merged or release-ready.

Decision 151 hosted fixture corrections, before edits: PR #167's Linux selftest
passed 52 of 53 historical review criteria. Its repository-configuration check
still sourced the primary current reader inside `env -i`, causing the native
source launcher to compile without HOME/GOPATH/GOMODCACHE. Give that one current
reader a complete private bridge tree and private compiled owner, built during
fixture setup with the already provisioned offline module cache. Keep the
historical HTTP script and every request assertion unchanged; never compile or
replace the operator's primary runtime as a test side effect.

The model review also correctly identified that two optional-pack dependency
guards were removed despite the broad assertion-retention wording. Their old
current-equals-historical comparison is no longer the required invariant: current
native readers intentionally differ from the frozen controller inputs. Replace
it explicitly with comparisons requiring the live config/color fixture bytes to
match current source before every case, and observe a historical substitution
fail that guard. Historical materialization remains owned by the runner's
separate immutable tree. All three optional-pack outcome checks stay unchanged.

Decision 151 macOS source-fixture correction, before edits: the runner-refusal
criterion failed after 5.241 seconds with empty stdout, before the golden
evaluator's banner. Hosted setup selected `/opt/homebrew/bin/git`, but that
criterion constructed PATH from only its runner directory and `/usr/bin:/bin`,
therefore selecting Apple's different Git. The artifact contains no diagnostic
that establishes the underlying five-second failure's cause. Pin the evaluator's
resolved Git in this fixture, record actual selection, and exercise a negative
control for falling back to the old PATH. Keep every refusal/oracle assertion
and the product's discovery deadline unchanged. This corrects a demonstrated
tool-selection mismatch, not a proven operating-system delay.

Decision 151 correction evidence: private `bash
scripts/selftest/adversarial-review.sh` reported `53 passed, 0 failed` and
`bash scripts/selftest/optional-packs.sh` reported `3 passed, 0 failed`, both
exit zero. An injected historical config reader in the optional live fixture
exited 1 with `preserve current policy dependency: scripts/lib/config.sh`.
The independent old runner criterion passed while a transparent evaluator-Git
witness recorded zero calls. The strengthened selection assertion then failed
against the old PATH (0/1 in 0.910 seconds), reporting `/usr/bin/git` instead of
the private qualified path. After correction, `FACTORY_AGENT_ROLE=spec-writer
FACTORY_CLI_TEST_RACE=1 go test -race ./acceptance -run '^TestAcceptance$'
-count=1 -timeout=3m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance Go source runtime entrypoints evaluation runner adapters reports adapter refusals before bootstrap without running the golden oracle$'
-ginkgo.fail-on-empty -ginkgo.json-report=../runner-qualified-git-green.json -v`
reported `1 Passed | 0 Failed` in 35.328 seconds, including all 30 harness/mode
combinations and their unchanged oracle assertions. Configured Go lint reported
`0 issues.`; Shellcheck for both changed shell fixtures and `git diff --check`
exited zero. These bounded corrections do not alter the 3283-criterion census.


Decision 151 merge observation: PR #167 merged on 2026-11-06 UTC as
`9f40f28219d2ea73cf69d86da470d7e763447953`. Its final head `4df37aa` passed all
32 hosted checks, including 79/79 macOS source criteria and 53/53 historical
review fixtures. Both model-review rounds received per-finding responses; the
final review covered all 30 files and 59 fragments in four minutes. Copilot
could not review because of account quota. These are recorded hosted results,
not a new test run. R3 now has 20/32 merged paths (62.5%).

## Decision 152 (2026-11-06 UTC): route source shared helpers through Go

Before implementation, adopt [ADR 0137](adr/0137-go-source-shared-helpers.md) for
R3 group 3: events, timing, color and hooksPath. Reuse existing native helper
semantics and canonical plan validation. Bash loaders keep physical source
ownership; inert POSIX forwarders resolve an explicit runtime or caller Git
owner at invocation. True POSIX color needs an explicit source root outside Git
to load the canonical palette interpreter without inventing another parser.
Ordinary Bash and installed users need no new configuration. Retain the
installer's own pre-handoff elapsed-time fallback instead of sourcing selected
source code while refreshing its cache. Update current fixture closures and
explicit historical dependencies before counting the group complete. Independent
outside-in RED/GREEN, review and hosted checks remain required.

Decision 152 review correction, before edits: the first seven source criteria
passed, but an independent Dash probe observed that sourcing color after timing
changed duration ownership from the caller Git runtime to the explicit color
source root. The canonical helper file defines all public helpers, so their
transport must preserve each operation's existing owner contract regardless of
source order. Limit the POSIX color source-root fallback to palette/action-box
requests; other helper requests retain explicit-runtime/caller-Git selection.
Extend the existing POSIX criterion with both source orders and the non-color
families before changing production. The canonical interpreter and installed
recipe bytes remain unchanged.

Decision 152 independent qualification: the seven new criteria first reported
`1 Passed | 6 Failed` against the old bodies; the inert-loading control already
passed. The source-order extension then reported `0 Passed | 1 Failed`, and the
file-alias negative control returned zero where refusal requires two. Final
`FACTORY_AGENT_ROLE=spec-writer FACTORY_CLI_TEST_RACE=1 go test -race
./acceptance -run '^TestAcceptance$' -count=1 -timeout=3m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance Go source runtime entrypoints shared helper adapters '
-ginkgo.fail-on-empty -ginkgo.json-report=../helpers-final-green.json -v`
reported `7 Passed | 0 Failed` in 10.232 seconds. A separate focus combining
these helpers, structural evaluation and the actual source-init journey reported
`15 Passed | 0 Failed` in 108.311 seconds. The actual disjoint-partition criterion
passed in 59.030 seconds and counted 3290 total / 86 source criteria.

In disposable qualification trees, `go test -race ./acceptance -run
'^TestAcceptance$' -count=1 -timeout=6m -ginkgo.no-color
-ginkgo.focus='^Go factory command acceptance (Native orchestration helpers|Runtime transition source delivery)( |$)'
-ginkgo.fail-on-empty -ginkgo.json-report=../native-helpers-transition.json`
passed 38 criteria. Historical/current scripts retained their assertions:
`bash scripts/selftest/run.sh` reported `218 passed, 0 failed, 0 skipped`;
`bash scripts/selftest/adversarial-review.sh` reported `53 passed, 0 failed`;
`bash scripts/selftest/optional-packs.sh` reported `3 passed, 0 failed`;
`bash scripts/selftest/java-build-tool.sh` reported `6 passed, 0 failed`;
`bash scripts/selftest/budget.sh` reported `32 passed, 0 failed`; and
`bash scripts/selftest/loop.sh` reported `40 passed, 0 failed`. Configured
Go lint reported `0 issues.`; warning-level shellcheck exited zero.

The first enclosing four-worker source race run passed 85/86. An unchanged
evaluation-runner cancellation criterion hit its five-second readiness wait;
its cleanup record showed the evaluator had already completed with a one-second
task timeout before the fake CLI wrote a ready receipt. That fixture does not
load these helper libraries. An unchanged isolated rerun reported
`1 Passed | 0 Failed` in 4.128 seconds. The original startup delay's cause remains
unproven; no product or test deadline was changed. Independent reviews confirmed
the POSIX source-order correction and final alias coverage; no findings remain
in those review lenses. Enclosing rerun and hosted results are recorded separately.

The second enclosing four-worker run reproduced the same 85/86 readiness
failure with the same completed one-second-cap result and no fake-CLI ready
receipt. The isolated pass does not establish four-worker reliability. Evaluate
the existing two-worker configuration separately; do not describe this as a
resolved timeout or change product deadlines without evidence.

Decision 152 two-worker enclosing evidence: in the private qualification checkout,
`FACTORY_CLI_TEST_RACE=1 GORACE=atexit_sleep_ms=0 GOTOOLCHAIN=local make
go-runtime-source-check GO_RUNTIME_TEST_GROUP=source-entrypoints
GO_RUNTIME_TEST_PROCS=2 GO_RUNTIME_TEST_TIMEOUT=25m` exited zero. It reported
`86 Passed | 0 Failed` in 152.412 seconds, `0 issues.` from configured lint,
`Issues : 0` from gosec, and zero reachable vulnerabilities from govulncheck.
The vulnerability scan separately reported ten module-only advisories in code
not called by this project; the command exited zero. This run does not establish
four-worker reliability or replace the retained failure records.

Decision 152 qualification-fixture correction, before edits: an independent
private probe inserted a 1.5-second native-owner startup delay. A one-second task
budget expired before readiness; the existing three-second startup allowance
admitted the real child, then bounded its timeout, observed child absence and
kept the oracle uncalled. The delayed wrapper precedes native acknowledgement,
so its one-second result reported uncertainty rather than the local suite's
completed-cap classification. It demonstrates the fixture's startup assumption,
not the operating-system cause of the original delay. Extend the existing
three-second startup allowance to native-owned runner timeout cases as well as
cold source compilers. Retain the five-second readiness wait, eight-second
completion bound, twenty-second outer context, parent-cancellation budget and
every ownership/no-retry/no-oracle assertion. This changes a test-owned task
input; no runtime deadline or cleanup behavior changes. Require the complete
default four-worker source gate after this bounded correction.

Decision 152 final local enclosing evidence: after the fixture correction,
`FACTORY_CLI_TEST_RACE=1 GORACE=atexit_sleep_ms=0 GOTOOLCHAIN=local make
go-runtime-source-check GO_RUNTIME_TEST_GROUP=source-entrypoints
GO_RUNTIME_TEST_TIMEOUT=25m` selected the default four workers and exited zero:
`86 Passed | 0 Failed` in 132.680 seconds. Configured lint reported `0 issues.`,
gosec reported `Issues : 0`, and govulncheck reported zero reachable
vulnerabilities (the same ten module-only advisories). Both focused nested
cancellation criteria also passed in 10.247 seconds. Independent final readback
confirmed the unchanged deadlines and ownership assertions; no review findings
remain. Hosted qualification and human review remain required before merge.

Decision 152 hosted-review clarification: the first advisory review completed
all 21 files and 27 fragments in one batch (6 minutes 37 seconds of job time).
Both hosted source-platform jobs passed. Review item m5 correctly highlights
the bootstrap formatter's missing hour form, although it emits minutes/seconds,
not raw seconds. Record the deliberate display difference in ADR 0137 and the
cutover ledger. A private copy of the actual `elapsed_since` function with a
fixed 3840-second clock printed `64m 0s`; no runtime changes are needed.

During local custody readback, an explicit test-edit enforcement invocation from
the primary checkout had rebuilt its ignored operator binary through a native
configuration read before the spec-writer allowance. Restore only the exact
pre-task hash and recorded executable mode from the existing operator backup;
readback matched both. Lesson 152 records this process mistake and its provenance.
Subsequent enforcement qualification also belongs in disposable source trees.

Decision 152 source-loader review correction, before code: the reported
zsh/mksh capability case is outside the tested Bash/system-sh/Dash dialects, and
the supported non-Bash forged-metadata probes pass. Independent inspection did
find that actual Bash can inherit `BASH_SOURCE` as an exported scalar, losing
native source-array authority. Bash 3 then resolves an empty prefix; Bash 5
retains the scalar's text. Require native indexed-array metadata before physical
path selection in all seven source libraries, with explicit status-two refusal
except quiet no-op event logging. Also remove temporary loader definitions on
both success and failure. Keep runtime-required private functions. ADR 0137
records the contract; independent malformed-metadata and loader-lifetime RED
must precede implementation, followed by the source and configuration checks.

Decision 152 review-correction evidence: the extended seven helper criteria
first reported four passed and three failed against the previous implementation.
After the metadata and loader-lifetime changes, the independent helper plus
configuration focus passed 15/15 (21.062 seconds of spec time). Independent
transport probes passed 42 scalar-metadata cases, 14 successful-load cleanup
cases, 14 symlink-refusal cleanup cases, three POSIX refusal-cleanup cases and
one later POSIX resolver invocation; no findings remained in that review scope.
In the disposable qualification checkout,
`FACTORY_CLI_TEST_RACE=1 GORACE=atexit_sleep_ms=0 GOTOOLCHAIN=local make go-runtime-source-check GO_RUNTIME_TEST_GROUP=source-entrypoints GO_RUNTIME_TEST_TIMEOUT=25m`
reported `86 Passed | 0 Failed` in 129.248 seconds with four workers and exited
zero after quality checks. Lint and gosec reported zero issues; govulncheck
reported zero reachable vulnerabilities and ten module-only advisories.
Repeated `bash scripts/selftest/run.sh`, `bash scripts/selftest/adversarial-review.sh`
and `bash scripts/selftest/optional-packs.sh` reported 218, 53 and three passed
respectively, with zero failed. These local results do not replace hosted
qualification of the correction commit or human review before merge.

## Decision 153 (2026-11-06 UTC): route source check orchestration through Go

PR #168 merged as `b0b71509664c1952ddd090c2fdf282fa59c37879`. Its final
head `4c11db4` passed all 32 hosted checks. The final adversarial review covered
25 files and 34 fragments in 2m44s; both rounds received per-finding responses.
Copilot could not review because of account quota. An unchanged targeted Linux
base retry passed 2981 criteria after an initial bootstrap-refusal timeout;
six focused refusal cases and 20 private Bash/Dash repetitions passed, but the
original hosted timeout cause remains unproven. These are recorded prior results.

Before code, adopt ADR 0138 for the next one-path group. Delegate direct source
pre-push orchestration to the existing native check owner, preserving literal
transport, actual Git stdin, project/role selection and stage semantics. Keep
the documented copied source Git-hook form distinct from physical source-owner
selection. Retain immutable native oracles and pin the four historical template
materializers' pre-push dependency to their existing entrypoint revision.

Keep generated installed recipe bytes unchanged. Record their pre-existing
copied-hook root mismatch and stale initializer copy advice as an explicit R4
release obligation, rather than folding a generation migration into this source
cutover. Require independent RED/GREEN, bounded source/native and affected
historical checks, source census, review and hosted qualification before merge.

Decision 153 root-selection refinement before implementation: native check
lexically joins relative REPO_ROOT but resolves an absolute value as supplied.
A raw physical shell cd can therefore select the wrong runtime for relative
`alias/..`. Independent path-only Go/Bash probes covered 64 cases on each of
system and Homebrew Bash: 44 matched and 20 were shell refusals for selectors
Go normalized to valid paths, with no admitted wrong target in either matrix.
Use logical traversal for relative copied roots, physical for absolute roots,
and retain conservative shell refusal for canceled missing/dangling/file
components. Preserve raw caller environment. ADR 0138 states the distinction;
independent source criteria must witness it rather than infer global parity.

Decision 153 Bash identity refinement before implementation: private Bash 3/5
probes showed that `bash script-name` can execute the first readable PATH file,
even without its executable bit, while leaving `$0` bare; executable-only lookup
can select a different file. Reuse the seven source libraries' qualified native
indexed-array declaration guard before reading BASH_SOURCE[0], rather than
implementing Bash's lookup algorithm. Inherited scalar metadata refuses before
owner execution. ADR 0138 records this narrower authority and independent
bare/PATH/refusal coverage; the earlier executable-identity wording is superseded.

Decision 153 independent initial evidence: the seven new source criteria failed
against the unchanged source controller (0/7 passed, 11.885 seconds). Actual dry
discovery selected 93 of 3297 criteria. The unchanged native orchestration check
focus separately passed 19/19 in 33.291 seconds in a disposable checkout.
Implementation and actual source GREEN qualification remain pending.

Decision 153 final-review correction before code: the seven source criteria first
passed (18.193 seconds), then independent review reproduced a project-identity
mismatch for a Git-discovered repository whose name ends in a newline. The
copied adapter retains the path, while native check's TrimRight removes the
pathname newline and can validate a sibling directory. Correct the Go owner's
Git-root parser to remove only one output delimiter, preserving valid path bytes.
Add an independent actual-native regression with a distinguishable sibling and
observe RED before this single-boundary correction. Do not rewrite stages or
installed recipes. ADR 0138 records the required owner/project agreement.

Decision 153 independent correction evidence: the actual-native newline
regression first selected the correct runtime but called the non-newline
sibling's gate (wrong_runtime_called=false, wrong_gate_called=true), failing
in 4.885 seconds. After the single-delimiter correction, the source-check plus
native-check focus reported `26 Passed | 0 Failed` in 50.987 seconds, with both
wrong-target witnesses false. Configured Go lint reported `0 issues.`. The
partition criterion passed separately (1/1, 50.287 seconds); discovery remains
93 source / 3297 total criteria. Full enclosing and hosted qualification remain
pending. Independent test/custody review found no further actionable findings.

Decision 153 enclosing local qualification: in a disposable complete checkout,
`FACTORY_CLI_TEST_RACE=1 GORACE=atexit_sleep_ms=0 GOTOOLCHAIN=local make go-runtime-source-check GO_RUNTIME_TEST_GROUP=source-entrypoints GO_RUNTIME_TEST_TIMEOUT=25m`
reported `93 Passed | 0 Failed` in 162.503 seconds with four workers and exited
zero after quality checks. Lint reported `0 issues.`, gosec reported `Issues : 0`,
and govulncheck reported no called-code vulnerabilities, with ten module-only
advisories. Independent production and fixture reviews have no remaining
actionable findings. Hosted checks and human review remain separate requirements.

Affected historical qualification in the same disposable checkout:
`bash scripts/selftest/run.sh`, `bash scripts/selftest/optional-packs.sh`,
`bash scripts/selftest/java-build-tool.sh`, `bash scripts/selftest/budget.sh`
and `bash scripts/selftest/loop.sh` reported 218, 3, 6, 32 and 40 passed
respectively, each with zero failed. No historical assertions or deadlines changed.
The primary operator binary's hash and executable mode, and unrelated user files,
matched the pre-task custody record after these checks.

## Decision 154 (2026-11-06 UTC): route the source budget command through Go

PR #169 merged as `b9dfdba5979ba120843eb10689e90debe6245dc4`. Its final head
`b90171f` passed all 32 hosted checks. Linux and macOS source jobs each passed
93 criteria. The advisory review completed 14 files and 17 fragments in 1m50s;
all five findings were independently checked and answered, with no actionable
finding remaining. Copilot could not review because of quota. These are recorded
prior results, not checks rerun by this documentation change.

Before code, adopt ADR 0139 for R3 group 5. Delegate the direct source budget
path to the existing native configured command, retaining physical source-owner
selection and literal caller transport. Preserve admission, model routing,
private accounting and process ownership through their existing Go owners.
Retain the 32 historical budget registrations with explicit immutable fixture
custody rather than deleting them or inferring parity from test counts. Keep
installed recipes unchanged and defer shared Python removal to the loop group.
Require independent source RED/GREEN, affected historical/native checks, actual
source census, enclosing qualification and review before merge.

Decision 154 custody refinement before fixture changes: independent Git object
comparison found both budget/loop wrappers and all four Python modules identical
at existing fixture revision `1754de2`, inventory revision `f3a0b65` and merged
`b9dfdba`. Reuse the existing full immutable revision rather than introduce a new
oracle identity. Pin these dependencies in affected full/subset materializers;
delivery assertions compare against explicit historical input bytes, retaining
the same installation and repair obligations. Keep current policy subjects current.

Decision 154 signal correction before code: independent probes used an actual
privately compiled factory and fake Claude child after stdin/PID readiness.
SIGHUP terminated the native parent with status -1 while the child remained
running and its reservation stayed active. The SIGTERM control exited 130,
reaped the child and recorded interruption. The legacy budget controller handles
SIGHUP. Extend the existing configured-command cancellation context to include
hangup, reusing its cleanup/accounting path. Require independent RED/GREEN and
retain the existing interrupt/termination checks; ADR 0139 records this bounded
parity correction before the direct source path changes owner.

Decision 154 shared-signal scope: the legacy loop invokes the same budget
execution helpers for models and checks, so hangup handling also belongs in the
shared native configured-command context. Add one existing public-loop matrix
entry for SIGHUP with checkpoint/accounting/child-exit assertions; the direct
loop source conversion remains group 6. Independent actual-native budget HUP
RED observed parent status -1, a live acknowledged child and active/running
accounting (one failed criterion, 2.038 seconds) before the Go correction.

Decision 154 independent source/native evidence: the initial seven-criterion
run produced six intended source-dispatch failures and one invalid task-name
fixture failure. The author corrected that input before observing the separate
native budget HUP failure above. The added public loop HUP entry also failed
after child readiness (parent -1 instead of 2, 2.527 seconds). After the adapter
and shared notification correction, the race focus for the seven source budget
criteria and 29 public native criteria reported `36 Passed | 0 Failed` in
74.595 seconds. Budget INT/TERM/HUP returned 130 with the acknowledged child
gone and completed/interrupted accounting; loop HUP returned 2 with its stopped,
interrupted checkpoint. The independently executed disjoint-partition criterion
reported `1 Passed | 0 Failed` in 60.607 seconds. Actual discovery found 3305
total criteria, 100 source and 2997 base, with other partitions unchanged.
Enclosing local and hosted qualification remain separate requirements.

Decision 154 broader local evidence: the budget/configuration/transition race
focus reported `345 Passed | 0 Failed` in 314.592 seconds using the CI-pinned
Python 3.12.14 interpreter. An earlier 274-criterion baseline used local Python
3.12.0 and reported four existing attached-help parser mismatches; no parser
expectations or production behavior changed to accommodate that interpreter.
Post-adapter `bash scripts/selftest/run.sh`, `optional-packs.sh`,
`java-build-tool.sh`, `budget.sh` and `loop.sh` under `scripts/selftest/`
reported 218, 3, 6, 32 and 40 passed respectively, each with zero failed.
Independent review found no surviving production or fixture finding. Budget
B01-B32 custody is now locally qualified as retained historical evidence.

The first enclosing four-worker source run reported 98 passed and two failed
in 216.789 seconds. Unchanged compiler INT readiness and cold evaluation-runner
readiness cases exceeded their existing 3/5-second observation bounds. Neither
case invokes the configured budget/loop cancellation owner. Both passed unchanged
in an isolated race focus (2/2, 10.930 seconds). The original cause remains
unproven; no deadline/assertion changes or timing correction are claimed. An
unchanged full source rerun is required before publishing this candidate.

Decision 154 final local qualification: the unchanged four-worker source rerun
reported `100 Passed | 0 Failed` in 198.292 seconds. The enclosing Make target
then stopped on two test-only switch-style lint findings. After equivalent tagged
switch rewrites, configured `golangci-lint run --config packs/go/.golangci.yml ./...`
reported `0 issues.` and the affected source-budget/transition-delivery race
focus reported `10 Passed | 0 Failed` in 24.692 seconds. Assertions and deadlines
are unchanged. The remaining configured `gosec ./...` and `govulncheck ./...`
checks exited zero: zero gosec issues and no called-code vulnerabilities, with
ten module-only advisories. Local source acceptance, affected follow-up and
quality components are complete; hosted exact-commit checks and human review
remain required before merge.

Decision 154 hosted-review clarification before edits: the first advisory review
completed all 16 files and 25 fragments in 2m23s. Clarify ADR 0139's existing
final-component refusal as applying to the executable budget adapter itself;
the selected checkout's factory remains its trusted owner. Improve the new loop
checkpoint assertion's diagnostics with checked JSON object/array assertions,
preserving all state expectations and deadlines. This is a test-only diagnostic
change, not a runtime behavior change. Verify the other advisory claims against
complete fixture inputs, citations and executable-command contracts before reply.

Decision 154 review-diagnostic evidence: the unchanged five public cancellation
cases with checked checkpoint shapes reported `5 Passed | 0 Failed` under race
in 7.326 seconds. Configured lint reported `0 issues.`. The first hosted source
macOS partition reported 99/100: the existing cold-compiler cancellation case
observed both the admitted compiler PID and group absent before fixture cleanup,
but the public evaluator returned status 1 with retained work. This differs from
the earlier local readiness failure. Preserve the failing report and investigate
the nested ownership decision before claiming a correction or rerunning CI.

Decision 154 diagnostic refinement before code: ten instrumented private repeats
of the unchanged cold criterion completed (twenty ordinary/delayed compiler runs)
without reproducing the hosted ownership refusal. The complete parallel source
run is still in progress. Preserve native ownership errors at the golden boundary
and emit only their existing bounded safe diagnostic fields, with independent
refusal/privacy coverage. Do not expose arbitrary error strings or runner output,
and do not relax signal/ownership/deadline rules based on an unproven hypothesis.
ADR 0139 records this diagnostic correction; the hosted cause remains open.

Decision 154 independent startup correction before test changes: the instrumented
parallel source run again observed two three-second compiler readiness failures
before signaling; releasing the fixture then produced successful compiler and
launcher completion. Use the existing ten-second fixture deadline for startup
while reserving its unchanged two-second post-signal interval. First observe a
controlled four-second startup-delay RED, then preserve the original cancellation
and ownership assertions. This corrects a fixture startup assumption, not the
separate hosted outer ownership refusal. ADR 0139 records both boundaries.

Decision 154 instrumented parallel evidence: `make go-runtime-source-check
GO_RUNTIME_TEST_GROUP=source-entrypoints GO_RUNTIME_TEST_PROCS=4` selected 100
criteria and reported `98 Passed | 2 Failed` in 185.217 seconds. Both cold compiler
modes passed, bringing the diagnostic attempts to twenty-two actual cancellations
without reproducing the hosted ownership refusal. The two failures were startup
readiness (TERM and healthy completion), with successful launcher exit after
fixture release. No cooperative ownership-policy change is justified by these
observations; retain the existing strict policy and add actionable diagnostics.

Decision 154 correction evidence: the controlled four-second startup witness
failed before signaling under the old three-second readiness bound (one failed
criterion, 6.442 seconds), then the nine-criterion source focus reported
`9 Passed | 0 Failed` in 39.439 seconds with the reserved fixture deadline.
Delayed INT readiness took 5.466 seconds; the unchanged two-second post-signal
window passed with status 130, compiler absence and unchanged source. The real
forced-cooperation witness first failed because the public error omitted its
recorded PID/cleanup facts. After preserving typed errors, both timeout and parent
cancellation retained work and status 1 while reporting bounded cooperation
evidence without private runner stderr or its generated token.

Decision 154 final follow-up qualification: the complete four-worker source Make
command exited zero with `100 Passed | 0 Failed` in 186.235 seconds, configured
lint `0 issues.`, gosec zero issues and govulncheck no called-code vulnerabilities
(ten module-only advisories). During that run, independent review moved the
private stderr poison before readiness; the final ordering separately passed the
nine-criterion race focus above, the formatter privacy criterion (1/1), and
configured lint. The enclosing acceptance registrations remain 3305/source 100.
Independent review found no surviving follow-up finding. Exact-head hosted
qualification remains required; the original ownership-refusal cause is unproven.

Decision 154 second advisory review before correction: exact-head coverage
completed all 21 files/34 fragments. Independent review confirmed a test cleanup
gap: early assertion failure before child identity parsing bypasses child cleanup,
and a cleanup assertion can abort parent joining. ADR 0139 now requires bounded
cooperative parent termination, validated fixture identity recovery, child/group
absence and retained uncertain fixtures on this failure path. Qualify an actual
early-exit witness before correcting the helper. Other sourcing/privacy/schema/
mode-restoration claims are being checked against complete source and evidence.

Decision 154 cleanup RED: the early-return control acknowledged the real harness
while leaving normal-body child/group fields zero. Existing cleanup reaped the
parent with status -1 but left the independently observed child/group alive; the
criterion failed its ESRCH assertion in 4.002 seconds. The control's separate
witness cleanup then terminated and observed absence of that exact owned group.
This establishes the reviewed test failure-path defect before helper correction.

Decision 154 cleanup GREEN: final-source budget race qualification reported
`7 Passed | 0 Failed` in 13.627 seconds and configured lint reported `0 issues.`.
The early-return parent exited 130 and its independently observed child/group
were absent; all original native/source INT/TERM/HUP checks remained intact.
Independent review found no surviving finding; only the source-budget fixture
changed. Four private Bash 3/5 sourcing probes also refuted wrong-owner dispatch:
each selected the physical owner, returned its status 63 and never called the
foreign owner. Both hosted source partitions passed on a393b78 before this final
fixture correction; exact final-head checks remain required.


## Decision 155 (2026-11-06 UTC): close source loop routing and retire Python runtime modules

PR #170 merged as `9b194645c34ed116863d8f245916e19eddfa7d0b` on
2026-11-06 UTC. Its final head `ec21909` passed all 32 hosted checks, including
100/100 macOS source criteria. The final advisory review covered 21 files and
34 fragments in under two minutes; all findings received evidence-based replies
and no inline threads remained unresolved. Copilot could not review because of
quota. These are recorded prior results, not new qualification for this group.
The original intermittent outer ownership-refusal cause remains unconfirmed.

Adopt [ADR 0140](adr/0140-go-source-loop-and-python-retirement.md) before code.
Replace the remaining source loop Python dispatch with the existing native owner,
then remove the four active Python runtime modules and their current initializer
input entries. Preserve historical installation recipes and adopter ownership/
backup rules. Give every remaining test consumer explicit immutable fixture
custody, retain L01-L40 and all prior assertions, and update disappearing spec
references to stable acceptance evidence. Require independent outside-in RED/GREEN,
affected historical/native qualification, current reference audit, source gate,
independent review and exact-head hosted checks before merge. R3 is 26/32 merged;
this group counts as 31/32 only after qualification and merge. Public selftest
remains group 7, followed by the separate R4-R7 release obligations.

Decision 155 fixture refinement before edits: the existing historical initializer
component compiles current initcmd against the shared current input inventory,
while its complete artifact comparison and transition-delivery checks deliberately
expect legacy Python assets. Retain its former inventory through a test-only
Go build overlay of the identified immutable inventory at `1754de23`; keep engine
code and all assertions current. The actual candidate remains unmodified and
requires separate current inventory/copy/initialization retirement evidence.
ADR 0140 records this bounded historical-driver exception before implementation.

Decision 155 initial source RED: four independent criteria ran against unchanged
merged production and reported `0 Passed | 4 Failed` in 2.412 seconds. The real
loop wrapper reached poisoned legacy helpers (status 97) instead of the selected
owner/explicit refusal/compiler status; retirement observed active Python files.
This establishes the adapter boundary before replacement. Current copy-gate
behavior with those files absent is qualified separately before inventory edits.

Decision 155 current-inventory RED before deletion: the actual candidate
`helper copies` returned 1 with `COPY-MANIFEST FAIL: required initializer input
"scripts/lib/budget.py": file does not exist` after the four Python modules were
removed from a private current source fixture. The independent criterion failed
in 2.498 seconds; this establishes the current inventory dependency separately
from source-file absence. Remove those four current required inputs while keeping
the historical component overlay and frozen installation recipes separate.

Decision 155 historical qualification after active module deletion: private
`FACTORY_AGENT_ROLE=spec-writer bash scripts/selftest/run.sh`,
`optional-packs.sh`, `java-build-tool.sh`, `budget.sh` and `loop.sh` (all under
`scripts/selftest/`) reported respectively `218 passed, 0 failed, 0 skipped`,
`3 passed, 0 failed`, `6 passed, 0 failed`, `32 passed, 0 failed` and
`40 passed, 0 failed`. The registered budget/loop function ASTs are unchanged
(32/32 and 40/40). Qualification used the existing CI-pinned Python 3.12.14
for these isolated historical tools. L01-L40 custody is locally qualified;
current source routing, enclosing gate and hosted checks remain separate.

Private `go test -race ./internal/initcmd ./internal/initinventory
./internal/copymanifest ./internal/installation -count=1 -timeout=5m
-ginkgo.fail-on-empty` exited zero: initcmd `ok` (6.707s), installation `ok`
(3.284s); initinventory/copymanifest have no package-local test files. Their
actual source-input behavior is exercised by the independent copy/init criteria.

Decision 155 source qualification: the combined budget/loop race focus reported
`14 Passed | 0 Failed` in 38.522 seconds. The seven loop criteria cover physical
transport/refusals, failed compilation/no fallback, current inventory retirement,
real source compilation/read-only/manual resume, all three bounded harnesses with
shared accounting/no paid retry, and acknowledged INT/TERM/HUP cleanup. Earlier
functional attempts exposed fixture assumptions (untracked tool/prompt inputs,
empty-status outcome, plan operands, Bash availability and flat-config quoting);
only fixture inputs/expectations were corrected against existing contracts. No
loop engine, production deadline or ownership rule changed. Enclosing source,
historical initializer/transition and exact-head hosted qualification remain open.

Decision 155 discovery and review: actual Ginkgo dry discovery found 3312 total
criteria and 107 in the source partition; base remains 2997. Update the existing
disjoint/exhaustive partition assertions to those measured values. Configured
`golangci-lint run --config packs/go/.golangci.yml ./...` reported `0 issues.`.
Independent production and test-custody reviews retained no actionable findings;
they checked the six production paths, immutable closure, inventory-only overlay,
unchanged historical assertions and independent current initialization proof.
The enclosing source gate and affected historical-init/transition qualification
are still running and must be recorded separately before completion.

Decision 155 hosted recovery correction before edits: Linux base qualification
reported `2979 Passed | 3 Failed`; all three failures are the existing interrupted
recovery Python admission probe importing bare `runtime_transition` through the
current source `scripts/lib` directory. That import was missed by the earlier
filename-focused audit. Retain its shared/exclusive pending-barrier checks using
the same immutable transition module in a separate private oracle directory,
without changing the observed adopter tree. Extend the audit to bare and dynamic
imports. Reproduce the three failures, then run the affected recovery/publication
criteria and review the correction; production retirement remains unchanged.

Decision 155 recovery-import evidence: the exact three killed-owner criteria
first failed with `ModuleNotFoundError: No module named 'runtime_transition'`
in 4.724 seconds. After the private pinned-module correction, the interrupted
recovery/live-publication/Python-transition focus reported `63 Passed | 0 Failed`
in 36.722 seconds. Independent review confirmed the embedded Python program and
all registered recovery bodies are unchanged. A full tracked bare-import and
dynamic-loader audit found no other current-tree retired-module consumer; the
remaining loaders resolve through identified immutable fixtures. Exact-head
hosted qualification remains required.

Decision 155 compiler cancellation correction before edits: the final-head macOS
source job ran 105/107 criteria successfully. The held unadmitted-child criterion
reached TERM but returned only after release; the delayed cold-compiler criterion
returned typed pipe-drain uncertainty while the compiler remained present. Both
unchanged criteria and ten private diagnostic repetitions each passed locally;
the exact hosted blocking instruction remains unknown. Do not infer an infinite
wait or change child identity authority from those observations.

Reduce the repeated process-start cost in the existing bounded cleanup: poll
child terminal status five times at 100 ms instead of twenty-five at 20 ms,
preserving the nominal half-second allowance and jobs-based terminal proof.
Take a final terminal observation after the fifth sleep so late completion
inside that allowance remains eligible for reap.
For caller cancellation only, allow one 100 ms TERM/INT/HUP poll before force;
ordinary completion/EXIT cleanup retains five polls. This gives compiler signal
handlers a brief cleanup opportunity while reserving more of the unchanged outer
two-second cooperative allowance for force, reap and capture drainage. Preserve
the KILL phase, borrowed-group exclusion, mapped caller statuses, status-125
uncertainty and retained evidence. Run independent delayed-scheduling regressions
under the original caller deadlines against preserved pre-fix source before
accepting GREEN on the correction, then qualify the
entire source partition and exact-head CI. Controlled delays prove the narrower
latency property; they do not retrospectively establish the hosted root cause.

Decision 155 cancellation evidence: the delayed-scheduling focus against preserved
`0f67caa` reported `1 Passed | 2 Failed`, reproducing late held-child return and
pipe-drain uncertainty under controlled cost. The corrected focus reported
`3 Passed | 0 Failed`. A separate mutation removing the final reap observation
failed its actual-child handshake criterion. The enclosing command
`make go-runtime-source-check GO_RUNTIME_TEST_GROUP=source-entrypoints
GO_RUNTIME_TEST_PROCS=2 GO_RUNTIME_TEST_TIMEOUT=15m` exited zero and reported
`109 Passed | 0 Failed`; configured lint reported `0 issues.`, gosec zero issues,
and govulncheck zero called-code vulnerabilities. Actual discovery is 3314 total,
109 source and 2997 base; the partition census criterion passed independently.
A combined local focus also encountered a pre-readiness timeout in the new cold
subcase; its retained fixture and failure report remain separate evidence, not
a successful run or an established shutdown diagnosis. The complete source gate
subsequently passed that case with unchanged assertions. Exact-head hosted CI
and review remain required.

## Decision 156 (2026-11-07 UTC): separate native public selftest from development regressions

PR #171 merged as `ebdaa1071f1bf301993c5dd9619abb2d436fd925` after all 32
final hosted checks passed on `118f0b5be6488d8d09a88c0dad74da0a64151a4d`.
Those are recorded prior results, not new qualification of this group. R3 now
has 31/32 merged paths (96.875%); public source selftest remains.

Before implementation, adopt [ADR 0141](adr/0141-go-source-public-selftest.md).
Route public `scripts/selftest/run.sh` through the existing source launcher and
native fourteen-gate proof. Move its complete broader controller to
`scripts/selftest/development.sh`, preserving assertions and immutable historical
dependencies. Retain 21 current-development and 13 historical F families with
explicit custody; no family is declared replaced merely by native gate counts.
Keep `make selftest` public. This repository's configured check selects the
development runner, so existing `make check` and diff-aware checks retain it;
adopter configuration and installed inventories remain separate. CI runs both
contracts explicitly. Independent outside-in tests, full retained development
qualification, reference audit and review precede completion. R4-R7 remain open.

Decision 156 independent RED evidence: the five transport/refusal/gate/Make
criteria reported `0 Passed | 5 Failed` against the previous public runner;
the separate actual-source criterion reported `0 Passed | 1 Failed`. The old
runner selected historical/configuration behavior instead of the requested
native boundary, and Make recorded public/public instead of public/development.
Both reports preserve their failures in private qualification artifacts.

Decision 156 retained coverage: in a complete private checkout,
`bash scripts/selftest/development.sh` reported
`selftest: 218 passed, 0 failed, 0 skipped`;
`bash scripts/selftest/optional-packs.sh` reported
`optional-packs: 3 passed, 0 failed`; and
`bash scripts/selftest/java-build-tool.sh` reported
`java-build-tool: 6 passed, 0 failed`. These use the existing qualified Python
3.12.14 only for isolated historical tools. Read-only custody comparison found
the moved 1,344-line controller identical after its three self-path substitutions,
including all 180 literal check sites. The optional-pack AST is unchanged apart
from the selected runner path. Independent review and refutation retained no
actionable findings after correcting stale source-compilation guidance.
Native focused/enclosing qualification and exact-head hosted checks remain open.

Decision 156 enclosing evidence: the private command
`make go-runtime-source-check GO_RUNTIME_TEST_GROUP=source-entrypoints
GO_RUNTIME_TEST_PROCS=2 GO_RUNTIME_TEST_TIMEOUT=15m` exited zero and reported
`115 Passed | 0 Failed` in 411.986 seconds. Configured lint reported `0 issues.`,
gosec zero issues, and govulncheck zero called-code vulnerabilities. The separate
`go test -race ./acceptance -count=1 -timeout=6m -ginkgo.focus='Native source
selftest gate proofs' -ginkgo.fail-on-empty -ginkgo.no-color` reported `ok`
in 318.254 seconds. Independent partition qualification passed its one criterion
and confirmed 3320 total, 115 source and 2997 base criteria.

An exploratory combined fourteen-criterion invocation exhausted its eight-minute
outer Go timeout during final partition discovery, without an earlier assertion
failure or a completed report. Preserve that failed run separately; it is not
claimed green. The completed enclosing source gate, native family and separate
partition run provide their respective evidence without extending production or
per-case deadlines. All execution used private checkouts; the operator binary and
unrelated local files retain their original hashes and modes. Exact-head hosted
qualification and merge remain required before the final R3 path is complete.

## Decision 157 (2026-11-07 UTC): qualify installed full-check hook setup without changing frozen recipes

PR #172 merged at `2026-11-07T19:08:39Z` as
`44032eac08dc47eab67ffc13cdd1119254bd1366`. Final head `06908cf` passed all 32
hosted checks, including 115/115 source criteria on Linux and macOS. Adversarial
review completed 19 files and 38 fragments in 100 seconds; all findings received
responses. Copilot had insufficient quota. These are recorded prior results,
not new runs. R3's finite inventory is complete at 32/32; R4-R7 remain open.

Before implementation, adopt [ADR 0142](adr/0142-installed-full-check-hook-setup.md).
The installed adapter remains valid in place but is not a relocatable Git hook.
Replace the initializer's copying advice with a documented, opt-in user-owned
hook that executes the worktree's `./factory check` under Git's pre-push contract.
Use Git-resolved paths, preserve existing hooks/settings and avoid automatic
chaining or writes to shared hook directories. Correct doctor's guidance so
tracked-hook selection is not confused with the presence or behavior of a
custom/default hook. Keep native stage orchestration, generated adapters, frozen
recipes and package CI unchanged. Independently reproduce the old copy failure,
exercise real installed pushes and preserve existing-hook custody. This is the
first bounded R4 obligation, not completion of the integrated release rehearsal.

Decision 157 local evidence: independent advice RED reported 1 passed / 5 failed.
A real installed-copy diagnostic observed `.git/factory` missing, Git status 1
and no remote ref. The initial broad run had 58 passes / 8 failures: seven frozen
doctor warnings and an incomplete linked-worktree fixture. ADR 0142 records the
bounded oracle correction and actual linked-worktree installation before rerun.
Final focused race qualification recorded 15 passed / zero failed criteria in 155.332s;
separate exhaustive/disjoint partition qualification passed and measured 3323
criteria, including 101 installation and unchanged 115 source / 2997 base.
Independent review and refutation retained no actionable findings. Enclosing
and exact-head hosted checks remain open; these local results do not close R4.

Decision 157 hosted follow-up: the first Linux local-init and default-init jobs
each passed their ten criteria, then staticcheck QF1003 rejected the new doctor's
test-only conditional chain. Use an equivalent tagged switch; no behavior or
deadline changes. In the private checkout, `golangci-lint run --config
packs/go/.golangci.yml ./...` printed `0 issues.`; the four hook-state criteria
passed under race (`ok github.com/anoop2811/software-factory-template/acceptance
6.281s`). All five initial advisory findings were independently checked and
answered with their fixture/contract context; no actionable finding survived.

Decision 157 second review: the remote-ref probe did omit the push fixture's
Git-config isolation. A disposable bare repository with a private global
`safe.bareRepository=explicit` setting reproduced status 128 without isolation
and status 0 with it. Pass the existing environment to that probe as specified
in ADR 0142. Configured lint printed `0 issues.`; the real installed default/custom
push criterion passed (`ok github.com/anoop2811/software-factory-template/acceptance
100.482s`). The other five comments were resolved by inspecting their complete
fixtures and installed asset contracts. Final-head hosted qualification remains
required. The superseded local enclosing attempt was deliberately interrupted
after 57 passes; it is not a completed installation-gate result.

Decision 157 installation follow-up: hosted Linux qualification at `8966a59`
reported 100 passed / one failed. The failure was an old retained-original
control using `.githooks/pre-push`, whose comment bytes now legitimately require
replacement. Both actual recovery and completed replay succeeded before the
control's identity assertion failed. Adopt ADR 0142's retained-control refinement
before editing the test: use the unchanged required `templates/metrics.html`
copy, assert equal before/after images and fresh forward-recovery retention, and
preserve all custody and stale-replay checks. The original proposal classifies a
recognized copy as `replace`; retention is a recovery decision. Qualification
must use the current committed image rather than an older
snapshot with partial overlays. No runtime behavior or deadline changes.

Decision 157 recovery-control evidence: in a complete private checkout at
`8966a59` with the test correction overlaid, `go test -race ./acceptance -run
TestAcceptance -count=1 -timeout=15m -ginkgo.focus='^Go factory command acceptance
Whole installation upgrade semantic consumer retains one pending installation
after native interruption and recovers with fresh consent' -ginkgo.fail-on-empty`
reported `ok github.com/anoop2811/software-factory-template/acceptance 213.617s`.
The JSON receipt records both forward and reverse SIGKILL criteria passing in
212.378s. Independent review retained no actionable findings and confirmed that
the original physical-custody, old-receipt and stale-replay assertions remain.
`golangci-lint run --config packs/go/.golangci.yml ./...` printed `0 issues.`
Final-head hosted qualification remains separate.

## Decision 158 (2026-11-07 UTC): authenticate disposable CI checkout preparation

PR #173 merged at `2026-11-07T23:09:10Z` as
`d05d99d67d496caaf5f3c2310eefd1b503315cdf`. Final head `0c813fb` passed all
32 [checks](https://github.com/anoop2811/software-factory-template/pull/173/checks);
adversarial review covered 20 files and 32 fragments in 85 seconds, and
[all findings received responses](https://github.com/anoop2811/software-factory-template/pull/173#issuecomment-6712558607).
Copilot had insufficient quota. One macOS
local-upgrade job first exceeded an existing helper watchdog after installation;
the unchanged failed-job rerun passed 11/11 criteria. No permanent timing fix or
root cause is claimed. These are prior observed results, not new execution.
R3 remains complete at 32/32; R4-R7 remain open.

Before implementation, adopt [ADR 0143](adr/0143-ci-checkout-preparation.md).
An explicit native `ci prepare` command will authenticate exact origin and host
release images, recognize clean tracked public assets, and reconstruct complete
private host custody in a declared disposable checkout. Reuse native acquisition,
projection, root exclusion and confined publication; preserve installed admission
and normal upgrade/backup behavior. Avoid adjacent backup cruft for authenticated
clean originals already retained in Git. Leave installer/workflow integration
and migration rehearsal for separate bounded R4 changes. Qualification is pending.

Decision 158 initial qualification: in a complete private checkout at `d05d99d`,
the independent public-command criterion failed with `factory: unknown command
'ci' (try: factory help)`: zero passed, one failed in 2.144 seconds. This is the
required RED result, not a completed implementation result. Contract review also
identified that representative ignore probes cannot prove every selected private
asset is ignored; ADR 0143 now requires an exhaustive selection-derived check
and an independent selective-ignore negative control before completion.

Decision 158 implementation qualification: the actual packaged-init/commit/clone
RED run failed all four initial criteria at the absent CI command. The first
implemented run passed three and exposed an unsupported combination of Git's
literal-pathspec option with `check-ignore`; an actual Git probe reproduced
status 128. Use NUL stdin without that option for this inherently literal command.
The complete focused run then passed seven of nine criteria in 209.738 seconds,
including installed selftest/check, submodule controls, selected-owner handoff
and acknowledged cancellation. Two fixture preconditions required correction:
reopen the ignored `.factory/` ancestor before testing a selective exception, and
include the required Decision reference in the foreign-origin projection commit.
Keep both failed receipts. Final focused and enclosing qualification remain open.

Independent review additionally reproduced executable Git helpers during read-only
inspection. CI now hardens each separately inspected submodule and uses the same
policy during finalization, preserving frozen recipes. Shared initializer and
installation package race tests reported `ok` in 6.325s and 2.902s respectively;
the release command package has no unit tests. Its behavior is qualified through
the compiled public acceptance boundary. No deadline or quality gate was relaxed.

Decision 158 expanded focused run: nine of seventeen criteria passed in 278.725s.
Eight CI criteria, including actionable interrupted-publication guidance, and the
exhaustive partition criterion passed. Seven help comparisons placed the new CI
line at a different position; the cross-platform full check correctly required
the fixture's referenced decision log. Adopt ADR 0143's bounded fixture refinement
before those corrections. Production code and deadlines are unchanged; the
corrected focused criteria and enclosing/hosted qualification remain pending.

Decision 158 corrected focused qualification: all eight previously failing
criteria passed in 103.566 seconds (`go test -race ./acceptance -run
TestAcceptance -count=1 -timeout=15m` with the cross-platform CI and help-alias
focus; package output `ok .../acceptance 104.836s`). Together with the earlier
eight CI passes and partition pass, this covers all nine new CI criteria and
seven existing help aliases; it is not a new all-seventeen run. Configured
`golangci-lint run --config packs/go/.golangci.yml ./...` reported `0 issues.`
Hosted source-entrypoint failures also compared against that same misplaced
help entry. Their separate focused regression and final-head CI remain open.

Decision 158 hosted qualification exposed a second independent registry still
expecting only the original four release-handoff groups and 44 criteria. Adopt
the explicit three-group CI registration in ADR 0143 before correcting that
test boundary; retain exact identity, ownership and priority checks, plus the
existing real scheduler negative control. The four source-entrypoint regressions
now passed their focused race run (report 18.543s, package `ok .../acceptance
19.864s`). No production behavior or deadline changed.

Decision 158 scheduler correction passed its focused race criterion in 27.796s
(package `ok .../acceptance 29.035s`), including the original real two-worker
eight-case proof and the deliberately failing removed-priority control. Independent
review found no surviving defect in the exact three-group registration. The
unchanged 53-case enclosing run and final-head hosted checks remain separate.

Decision 158 model review of `0803ad2` completed 19/19 files and 29/29 fragments
in 142 seconds ([report](https://github.com/anoop2811/software-factory-template/pull/174#issuecomment-6714879185)).
Before the review follow-up, adopt ADR 0143's explicit trusted
executable examples and specific fixed-text argument diagnostics. Status two,
strict validation and zero acquisition on malformed arguments remain unchanged.
Private-custody witness and other model findings remain under independent review.

Decision 158 independent review retained a test-coverage gap: the public-path
witness excludes `.factory/`, and installed validation checks declared assets,
not unrelated extra private entries. Adopt ADR 0143's exact private-tree witness
before strengthening the two existing success criteria. This closes the proof
gap without changing publication policy or the nine-criterion census.

Decision 158 review-refinement qualification: the public diagnostic criterion
first failed with the generic reason (0/1 in 1.955s), before the one-line formatter
change. The diagnostic and both complete private-tree success criteria then
passed their focused race run (3/3 in 117.230s; package `ok .../acceptance
118.507s`). Configured lint reported `0 issues.` Independent review found no
remaining issue in these changes. The CI census is still 9/53/3332; final-head
hosted checks remain pending.

## Decision 159 (2026-11-08 UTC): settle an owned bootstrap timer despite a lost TERM

PR #174 head `613bc89` passed both hosted 53-case handoff suites, but its Linux
base run timed out in the unchanged literal-argument bootstrap criterion after
125.184 seconds. The unchanged focused criterion passed locally, as did ten
isolated offline Linux ARM64 attempts. No incident cause was established by
those passes; retain the failed receipt.

Independent investigation then reproduced a distinct concrete stop defect in
the actual extracted watchdog on Linux Dash: TERM returned success but the
recorded timer survived and exited naturally after 1002 ms. Private KILL controls
settled it promptly on Dash and Bash. Adopt the owned-timer correction and
independent public-installer regression in [ADR 0124](adr/0124-ordinary-authenticated-go-installer-bootstrap.md)
before code. Change only timer teardown, preserving all native-command signals,
ownership checks and deadlines. This is a blocking CI correction in the current
bounded delivery, not a new feature or an assertion that the exact hosted trigger
has been proven. Qualification remains pending.

Decision 159 refinement before the replacement implementation: the direct KILL
candidate passed its regression but independent review demonstrated a late trap
requesting that numeric signal after the timer had been reaped. Do not publish
that candidate. Adopt ADR 0124's private FIFO control channel and existing Bash
builtin timed read, eliminating external timer children and numeric watcher
cancellation. Bash 3 and Bash 5 probes confirmed queued stop, ordinary timeout
and cancellation during escalation; their timeout statuses differ. Preserve
native-command signal policy and numeric deadlines. Superseded test receipts
remain evidence of the investigation, not acceptance of the rejected design.

Decision 159 replacement qualification: the public scheduling controls passed
2/2 criteria across twelve shell/stage combinations, including queued stop,
late joined cancellation, live HUP, closed watcher descriptor and cancellation
during setup/publication. The safe invalid-numeric-signal control then failed its
intended assertion; the observer suppressed delivery. Final `go test -race
./acceptance -run TestAcceptance -count=1 -timeout=8m` with the ordinary-bootstrap,
candidate-watchdog and partition focus reported `ok .../acceptance 214.199s`:
12/12 criteria passed in 212.792s. Actual discovery is 3333 total, 2998 base,
53 handoff and 115 source-entrypoint criteria. Configured `golangci-lint run
--config packs/go/.golangci.yml ./...` reported `0 issues.`

Independent final Bash 3 and Linux Dash/Bash 5 controls passed queued stop,
read-diagnostic failure, closed descriptor, scoped-open failure and literal-argv
preservation. Private shell syntax and warning-level ShellCheck passed. Independent
review found no surviving correction defect. No acquisition or cleanup deadline
was increased. New-head hosted qualification remains separate from these local
receipts and from the earlier all-green `613bc89` retry.

Decision 159 model-review follow-up: private Bash 3 and Dash probes confirmed
that refusing a scoped control descriptor left its stop flag armed. Scope
unwinding restored the caller's FD 9, and later cleanup wrote `stop` there.
Adopt ADR 0124's validation-before-authority rule before the two assignment
changes and public refusal regression. The separate function-entry flag remains
before validation: redirection failure does not enter the function at all.
The old claim that its wrapper guard is unreachable is refuted; the restored
descriptor write is a reproduced defect. New qualification remains pending.

Decision 159 refusal qualification: the public installer first failed the
caller-FD9 preservation assertion on `a98d45d` (0/1 in 1.224s, status 125 but
caller bytes overwritten). With authority assigned after validation, the focused
watchdog and candidate-cancellation race run passed 2/2 in 8.199s (`go test -race
./acceptance -run TestAcceptance -count=1 -timeout=8m`, package output
`ok .../acceptance 9.418s`). This includes the new refusal control on both shells
and the prior twelve scheduling cases. Configured lint again reported `0 issues.`
Independent Bash 3/Dash helper controls also passed both acquisition and cleanup
refusals, with the caller descriptor unchanged. The earlier twelve-criterion
bootstrap/partition result remains separate; this change adds no criterion.

## Decision 160 (2026-11-08 UTC): bootstrap native CI preparation through the installer

The user merged PR #174 and authorized the next bounded R4 step. GitHub reports
merge `b5d5d4ca6a25fa4f9bb860ec4e49584045c627f1` at 2026-11-08T15:44:37Z;
its tree matches the reviewed head. Native `factory ci prepare` is now available
in source, but a fresh job cannot execute its missing ignored runtime to prepare
itself. Adopt [ADR 0144](adr/0144-ci-installer-bootstrap.md) before code.

Add a literal leading `ci` installer route with strict pre-acquisition parsing,
then reuse authenticated host acquisition and forward original argv to the
selected native owner. Require explicit release, origin and disposable-checkout
consent; preserve exact semver, stdout/stdin/status, and the existing watchdog
ownership boundary. Clear inherited private bridge dispatch only for this new
public route. Native reauthentication, admission and publication remain unchanged.

Independent shell/native source review identified the stable parser's narrower
grammar and the inherited bridge-protocol diversion before implementation. Keep
this bootstrap distinct from generated and existing-workflow integration, which
remain later bounded PRs. Independent public RED, real compiled journey,
cancellation, review and final-head CI are pending; no release gate is declared
complete by this decision alone.

Decision 160 independent surface RED: the three new installer criteria failed
against the unchanged merged installer in 2.677s (package 4.035s). CI help returned
two, literal transport returned two instead of the selected owner's 37, and an
authentication-failure request hit the old init/upgrade-only routing gate before
acquisition. The private baseline is retained for the real-project RED. Production
implementation is now permitted; real journey, cancellation and GREEN remain open.

Decision 160 real-project RED: the actual packaged initializer, public-project
commit and private-free Git clone succeeded, then the old installer rejected
`ci prepare` at the init/upgrade-only gate. The composed cancellation criterion
also failed its installer-help prerequisite before launching an ownership probe.
Both criteria failed in 49.476s (package 50.813s); actual discovery is 3338 total.
Together with the three surface failures this establishes all five independent
RED criteria. Qualification of the implementation remains pending.

Decision 160 first implementation run passed four criteria in 67.473s. The real
installer preparation, installed selftest, successful check and application exit
23 all succeeded; its trace assertion alone expected three verifications instead
of the observed four. Independent source review identified staging's existing
confined-snapshot authentication as the fourth. Adopt ADR 0144's exact trace
refinement before correcting that test oracle. The composed cancellation passed;
runtime authentication and deadlines remain unchanged. Final GREEN is pending.

Decision 160 corrected qualification: the five installer criteria plus actual
partition and worker-registry checks passed 7/7 in 141.339s. The private race run
used `go test -race ./acceptance -run TestAcceptance -count=1 -timeout=8m` with
those seven explicit criterion names; package output was
`ok github.com/anoop2811/software-factory-template/acceptance 143.405s`.
Configured `golangci-lint run --config packs/go/.golangci.yml ./...` reported
`0 issues.` Discovery confirms 3338 total and 58 release-handoff criteria;
the other partitions and original real scheduler negative control are preserved.

Independent parser differential checked 506 cases on each of Bash 3, Dash and
Bash 5 against the exact native parser: zero mismatches and empty stderr. Private
syntax/ShellCheck and custody probes passed. Independent production/test reviews
have no surviving findings. Shared bootstrap/cancellation regression and exact-head
hosted CI remain separate pending checks; no release readiness claim is made.

## Decision 161 (2026-11-09 UTC): render explicit installed-factory CI workflows

The user merged PR #175 and continued the R4 release plan. GitHub reports merge
`9467b34d611bb62de7f8dfe8000404eb026f1dbe` at 2026-11-09T20:20:39Z; its
tree matches reviewed head `9ca2fe06f225062cd96f6885a84b20644b7d687b`.
Adopt [ADR 0145](adr/0145-installed-ci-workflow-rendering.md) before code.

Add an explicit native stdout workflow renderer with independently supplied exact
release, origin and trusted installer revision. The generated ordinary GitHub job
uses a pinned checkout action, read-only permissions, authenticated preparation,
explicit application-setup placement and installed checks for all three harnesses.
Rendering itself performs no acquisition, model call or workflow publication.

Independent contract discovery found that initializer workflow publication may
back up and replace existing files, while ordinary upgrade preserves them. Also,
generic source CI includes unshipped development tests and pack jobs each need
their own runtime. Keep automatic creation/reconciliation separate; do not claim
that adding a rendered workflow silently repairs those existing jobs. Preserve
frozen recipes, current command contracts, test deadlines and user changes.
Independent RED, actual generated-job qualification and final-head CI remain open.

Decision 161 contract review clarified concurrency before implementation: GitHub
can replace pending runs in a shared group even without active-run cancellation.
Use PR-number groups only for PRs and unique run-ID groups for other events.
Dynamic default-branch event filtering leaves existing `origin/main` range-gate
semantics unchanged; document that boundary rather than implying broader support.

Decision 161 independent surface RED against unchanged `9467b34`: the new public
help criterion failed 0/1 in 2.034s (package 3.158s). `ci workflow --help` returned
two with `unknown CI operation` instead of zero. Production implementation may
now begin; the independent evaluator retains the baseline for remaining RED
criteria. Full generated-job and final-head qualification remain pending.

Decision 161 remaining independent RED: all five workflow criteria failed on the
unchanged baseline's missing operation in 40.476s (package 41.658s), after the real
packaged-init/commit/clone fixture succeeded. Actual discovery is 3343 criteria.
The first implementation run passed four of five in 59.936s; the complete generated
job reached real `make check-drift` and failed Claude adapter drift. Preserve this
gate and diagnose the actual diff before changing fixture preparation or code.
The earlier simplified drift target would not have detected this boundary.

Decision 161 drift diagnosis: the one-case diagnostic failed in 57.301s and
retained a diff showing only Claude allow-array ordering changes, with permission
membership and deny rules unchanged. This follows OpenCode serialization and is
not caused by the fixture's protected-path configuration. Follow the initializer's
documented adapter-sync step before the fixture's initial Git commit and prove
its second sync is byte-stable. Never repair the cloned checkout before checking.
ADR 0145 records this prepared-project qualification boundary; first-init ordering
reconciliation remains open for automatic R4 integration.

Decision 161 prepared-project qualification passed all five criteria in 76.559s.
In the private spec checkout, `go test -race ./acceptance -run TestAcceptance
-count=1 -timeout=6m '-ginkgo.label-filter=handoff-ci-workflow-surface ||
handoff-ci-workflow-project' -ginkgo.no-color -ginkgo.fail-on-empty` with a JSON
report produced `ok github.com/anoop2811/software-factory-template/acceptance
77.689s`. Existing child deadlines and qualified race settings were retained.
The actual report's rendered YAML passed actionlint v1.7.12 (exit zero).
`golangci-lint run --config packs/go/.golangci.yml ./...` reported `0 issues.`;
`go vet ./...` exited zero. Independent review has no surviving findings.
Existing preparation/help/scheduler regression and exact-head hosted CI remain
pending; neither untouched initialization nor release readiness is claimed.

## Decision 162 (2026-11-10 UTC): initialize ordinary installed-factory CI

The user merged PR #176 and requested the next task. GitHub reports merge
`6b8f08c820c347a9c9d12c4afd00b3f7e6aca547`; its tree matches reviewed head
`3b818205d840e55ba3e1168c2094c80b4b39dc97`. Adopt
[ADR 0146](adr/0146-initialized-installed-ci.md) before production code.

Authenticated new-project initialization will publish one ordinary installed CI
workflow with explicit release provenance, selected application-pack setup and
preserved application workflows. Local-source init must not invent an official
downloadable release. Omit newly copied development jobs without deleting user
jobs. Fix first-sync stability by preserving semantic OpenCode permission order,
not by adding a repair sync. Existing-project reconciliation, privileged review
bootstrap and integrated release rehearsal remain open. Independent RED,
implementation, generated-job qualification and exact-head CI are pending.

Decision 162 independent synchronization RED: against unchanged `6b8f08c`,
`go test -race ./acceptance -run TestAcceptance -count=1 -timeout=4m
-ginkgo.focus='Native orchestration sync ordered policy'` failed its one new
criterion in 3.259s (package 5.062s). The retained report shows recursively
reordered root, agent and non-Bash permission subtrees. This establishes the
ordering defect; synchronization implementation may begin. Automatic-workflow
RED and complete init-to-CI qualification remain pending.

Decision 162 independent initializer RED: the actual authenticated packaged
initializer exited zero against unchanged `6b8f08c`, but the new ordinary-CI
criterion failed because `.github/workflows/factory.yml` did not exist. The
one-criterion race run failed in 50.209s; its retained JSON/log record the real
initialization before the missing-file assertion. Automatic-workflow production
implementation may begin. Preservation, local-source policy and complete emitted
job qualification remain pending.

Decision 162 review refinement: independent correctness/security review found
one shared candidate-tag compatibility gap and a workflow-linter compatibility
gap. Source verification confirms literal authenticated candidate tags can be
valid for init but invalid for strict CI preparation. Preserve initialization and
report omitted CI for those tags. The actual actionlint v1.7.12 invocation against
the existing review template returned the unsupported `cache-mode` diagnostic;
reuse only the existing exact diagnostic exclusion, retaining an unrelated-error
negative control. ADR 0146 records both refinements before their corrections.

Decision 162 remaining baseline RED: all four new packaged-init criteria failed
against unchanged `6b8f08c` in 115.170s. The report independently records missing
ordinary workflow publication, replacement of an existing pack workflow, missing
local-source CI guidance and missing committed workflow at the clone boundary.
The evaluator now overlays the production change for GREEN; the review-discovered
noncanonical-tag case requires its own observed failure before correction.

Decision 162 candidate-tag RED: the actual packaged `candidate-r4` initialized
successfully but emitted an unusable ordinary workflow and lacked eligibility
guidance; the independent criterion failed in 82.896s. The correction preserves
candidate initialization and shares strict canonical eligibility with preparation.

Decision 162 first composed run: all three preceding init/preservation/eligibility
criteria and ordered synchronization passed. The real cloned workflow's healthy
check, three structural evaluations, mock evaluation and deliberate failing check
all behaved as required. Its final Vitest call count expected two but observed
three: two from the unchanged healthy Makefile/configured command, one from the
deliberately failed request. Adopt ADR 0146's exact per-request oracle correction.
The manual eight-minute aggregate then expired during the partition proof, with
no child timeout. Separate integration and metadata receipts remain required;
no production or hosted deadline is being increased.

Decision 162 separate scheduler/ordering qualification passed 3/3 in 97.320s.
Actual discovery is 3348 criteria: 2999 base and 67 release-handoff criteria; all
other partitions and the original positive/removed-priority scheduler controls
remain intact. Existing default-init and synchronization regression also passed
48 criteria under race instrumentation (`go test -race ./acceptance -run
TestAcceptance -count=1 -timeout=8m -ginkgo.focus='Go default packaged initialization|Native orchestration sync'`),
with package output `ok github.com/anoop2811/software-factory-template/acceptance
389.356s`. The corrected four-case integration receipt is still pending.

Decision 162 final independent integration qualification passed 4/4 in 474.836s.
The private race command was `go test -race ./acceptance -run TestAcceptance
-count=1 -timeout=15m '-ginkgo.focus=Whole installation upgrade release candidate handoff initialized CI'
-ginkgo.no-color -ginkgo.fail-on-empty`, with the three qualified child race
settings and a retained JSON report. Package output was
`ok github.com/anoop2811/software-factory-template/acceptance 476.166s`.
All 13 actual initialized YAML variants passed actionlint v1.7.12; configured Go
lint reported `0 issues.` and `go vet ./...` exited zero. Independent review has
no surviving findings. Runtime/child/CI deadlines are unchanged. Exact-head hosted
CI, existing-workflow/review-lane integration and release rehearsal are separate.

Decision 162 hosted adversarial review completed all 24 files and 41 fragments
in two batches at head `2cec81f`, with a 63-second job duration. Full-source
verification refuted the conditional injection/nil/publication and test claims
using the actual validators, guarded callers and unchanged pack contracts.
Clarify ADR 0146's archive-checksum scope while retaining the existing application
package-manager pins. No runtime change or additional dependency is warranted by
those findings. Copilot reported insufficient quota; no Copilot approval is claimed.

Decision 162 hosted default-init correction: job `129626683230` in run
`42754790623` reports five missing selected-runtime marker assertions. Successful
initialization output is present. The fixture's first-string replacement now
targets the earlier local-only notice added by eligibility refinement. Adopt
ADR 0146's unique success-function anchor, retaining all owner-selection assertions
and production behavior. The prior 48-case regression receipt predates that
refinement; rerun the affected default-init group on the final source.

Decision 162 separate hosted observation: Linux base job `129626683277` also
failed the unchanged bootstrap setup-cancellation control. Its JSON artifact
`13735612314` identifies `bootstrap_timer_stop_test.go:261`: a late-discovered
verifier PID still answered signal-zero after one second, while outer-group
absence had passed. The receipt lacks that PID's process state; it does not
establish the cause. Prior retained Linux runs passed this assertion, and the
installer/control bytes match the base revision. Preserve this evidence and
observe the next required hosted run without changing bootstrap deadlines or
claiming the marker correction resolves this separate failure.

Decision 162 fixture correction qualification: the exact anchored default-init
group passed 10/10 under race instrumentation, package output
`ok github.com/anoop2811/software-factory-template/acceptance 400.229s`.
The indirectly affected ordinary-installer initializer criterion also passed,
package output `ok github.com/anoop2811/software-factory-template/acceptance 138.730s`.
ADR 0146 records the command and scope. Independent review found the original
selected-runtime proof unchanged; no production or deadline edits were needed.

Decision 162 repeated bootstrap observation: final-head run `42757321071` job
`129634746391` passed the corrected ordinary initializer but again failed the
unchanged setup-cancellation verifier-PID assertion. Stop diagnostic reruns.
ADR 0124 now specifies independent reproduction of the inner supervisor's
unprotected verifier-spawn/PID-publication interval and guarded cancellation
semantics. This is a prerequisite CI correction within the current delivery,
not evidence that initialized CI caused the bootstrap defect. Observe RED before
production correction; retain existing cleanup bounds and signal outcomes.

Decision 162 independent diagnostic RED: the exact current inner Bash wrapper,
with a scheduling gate between job creation and PID assignment, exited 143 while
its admitted verifier remained live (`PPID=1`, group equal to the child PID,
state `S`). Handler-entry instrumentation observed an empty child variable.
This local Bash 3 observation establishes the publication race; it does not infer
process state missing from the hosted receipts. The diagnostic released and
joined its owned work. A real-installer Ginkgo regression must fail before the
production guard is introduced.

Decision 162 real-installer regression RED: the existing watchdog criterion,
extended with a controlled verifier-publication schedule, failed 0/1 in 3.802s
against unchanged `bc5a4dd` production. The installer joined with status 143 while
verifier PID/group 84028 remained live with parent 1 and state `S`. The fixture
observed the actual cancellation handler before releasing publication; its original
verifier-absence assertion failed. Owned-channel cleanup completed without a
secondary failure. Introduce the bounded inner publication guard specified above;
the evaluator retains the failed JSON/log receipts before testing GREEN.

Decision 162 separate macOS observation: job `129634747132`, artifact
`13737410145`, timed out in the forward local-recovery case while awaiting
publisher admission. The test-owned 90-second command deadline expired during
`native-gate-proof`; neither admission nor durable READY was observed, and the
caller was reaped. The reverse case subsequently admitted after approximately
48.86 seconds and passed. Recovery/preflight/native-proof code and this test's
deadline are unchanged from the base revision. Retain the failed evidence and
both unchanged criteria for the next required hosted qualification; the slower
underlying operation is not established and no timeout increase follows.

Decision 162 source qualification capacity: macOS handoff artifact `13737696021`
records aggregate suite expiry after 1451.321 seconds, with the two interrupted
specs running only 9.217 and 14.502 seconds. The new four-case initialized-CI group
passed in 370.188 seconds. Main and prior PR 176 receipts passed the original 63
with only approximately 172 and 45 seconds of spare allowance. Adopt ADR 0146's
disjoint initialized-CI partition on both platforms, retaining all identities,
failure propagation, concurrency bounds and original deadlines. Independent
partition/discovery tests must fail before wiring is changed; no criterion is
removed to make the job fit.

Decision 162 initialized-CI worker policy: use one Ginkgo process for its single
ordered group, preserving other partition policies and all execution bounds.
Extra processes cannot subdivide the shared fixture and would add setup work.

Decision 162 guarded verifier qualification: the independent full installer family
passed 12/12 on macOS (package `206.312s`) and final Linux (package `87.732s`).
After test-only lint corrections the final focused controls passed 2/2 (package
`15.288s`); configured Go lint reported `0 issues.`. ADR 0124 records the command,
controlled RED and scope. All prior bounds and criterion identities remain;
independent review found no surviving guard or scheduling-oracle defect.
Disposable Linux setup attempts lacking writable caches or historical jq were
retained separately and do not count as completed qualification. Owned processes,
container and derived image were confirmed absent afterward.

Decision 162 independent partition RED: 12 existing scheduling/workflow/worker
criteria ran against unchanged `bc5a4dd` wiring, with three passing and nine failing
(package `44.556s`). Failures expose handoff co-selection, the absent workflow
matrix group and ten rather than eleven all/default partitions. Discovery remains
3348. Wire the separately specified partition and one-process policy, preserving
the original priority controls; the evaluator retains the failed reports.

Decision 162 partition GREEN: all 12 independent scheduling/workflow/worker
criteria passed, package output
`ok github.com/anoop2811/software-factory-template/acceptance 188.471s`.
ADR 0146 records the command. Actual discovery is 3348 with 2999 base, 63 handoff
and four initialized-CI criteria, retaining every other count and the original
removed-priority negative control. Configured lint reported `0 issues.`; source
workflow actionlint and Make/shell syntax checks exited zero. No production
behavior, child deadline, aggregate allowance or criterion was dropped for this
partition correction. Both new hosted partitions still require final-head runs.

## Decision 163 (2026-11-10 UTC): preview existing-project CI migration

PR #177 merged as `8f2c6ae27f47a1ddbffc76cc10bdceffd424f2c4`. Its final
reviewed head `c4739a298a9957f66bb21bb5f3f125e3d7ea223d` passed all 34 hosted
checks; adversarial run `42762503831` covered 32/32 files and 82/82 fragments
in two batches, with a 3m39s job duration. No unresolved inline threads remained.
Copilot had exhausted its quota; no Copilot approval is claimed.

Adopt [ADR 0147](adr/0147-installed-ci-migration-preview.md) before implementation.
Extend ordinary upgrade preview with a clearly informational finite CI projection,
recognizing exact independently qualified old workflow bytes and preserving
customizations. Do not add these project files to runtime admission or CI
preparation's control selection. The next bounded change will compose proven
workflow rows into backup, activation, recovery and retention; this change alone
does not apply CI migration or complete R4. Keep current consent and transactional
semantics unchanged. Independent RED must precede production changes.

Decision 163 independent public RED: with unchanged production, the actual
authenticated ordinary preview returned status zero but lacked `ci_workflow`.
The private race command `go test -race -count=1 -timeout=15m ./acceptance
-ginkgo.focus="initialized CI migration preview adds a separate authenticated JSON"
-ginkgo.fail-on-empty -ginkgo.no-color -ginkgo.succinct` reported
`Ran 1 of 3350 Specs in 97.991 seconds` and
`FAIL! -- 0 Passed | 1 Failed | 0 Pending | 3349 Skipped`.
Retain its JSON/log receipts before production implementation. The first attempt
stopped on the fixture's unborn Git HEAD, before the feature assertion; that
setup failure is not feature RED. The fixture now creates its baseline commit
before observing unchanged HEAD/index/project state.

Decision 163 independent scheduling qualification: actual discovery passed with
3350 criteria, including six initialized-CI criteria and every previous identity.
The race command focused on `executes disjoint feature partitions while retaining
every source quality stage` reported package `78.968s`. The separate race command
focused on `executes one and two actual workers with exact-once reports and
propagates a real worker failure` reported package `36.369s`. Both used
`go test -race -count=1 -timeout=10m ./acceptance -ginkgo.fail-on-empty
-ginkgo.no-color` with retained JSON reports. The original removed-priority
negative control remains intact. These receipts qualify the test registration,
not the still-pending preview implementation.

Decision 163 independent review found the same dot-path projection defect in
both lenses: the reused general substitution helper normalizes a dot protected
path, while each immutable Bash initializer preserves it in the mutation target.
ADR 0147 records the exact distinction and separate regression/negative control.
Keep frozen core projection behavior unchanged. Also keep current target settings
separate from historical overrides, and report absent selection/path keys as
unknown rather than inventing an empty configuration.

Decision 163 final local qualification: 41 internal CI-preview criteria passed
under race instrumentation (`10.376s`), both actual public-preview criteria passed
(`123.188s`), and the affected existing ordinary-preview regression passed
(`110.734s`). ADR 0147 records exact commands, outputs, retained reports and
limitations. Repository-wide configured lint reported `0 issues.` and vet exited
zero. Independent correctness/security verification and deterministic finding
deduplication left no survivors. Transactional workflow migration is still a
separate pending boundary; this informational report never enters consent or
the installed-runtime descriptor. Hosted checks remain required on the PR head.

Decision 163 hosted review at `631d706` completed 17/17 files, 25/25 fragments
and 2/2 batches in 2m19s. Adopt ADR 0147's literal historical-renderer golden to
strengthen the independent oracle. Verify other contextual/speculative findings
against full source and actual qualification receipts before replying; review
coverage alone is not approval. Copilot reported exhausted quota.

Decision 163 review follow-up: add the actual immutable renderer's 6446-byte
golden and a deliberate-byte negative control. Full-source verification also
identified the missing historical flat-scalar roundtrip; its independent
regression failed before the historical-only guard. Final internal qualification
passed 42 criteria under race instrumentation (`13.049s`). ADR 0147 records
capture provenance, exact commands and limits. Remaining contextual review
claims were checked against full source; the public/scheduler behavior and its
earlier passing receipts are unchanged. Reply on the PR after publishing this
review correction; fresh hosted checks still belong to the new head.

Decision 163 refreshed hosted review at `0f2c5b9` completed 18/18 files and
26/26 fragments in two batches in 2m10s. Full-source verification retained two
concrete findings: empty historical version values reached by substitution, and
embedded apostrophes in generic flat scalars. Independent positive/negative
controls failed before the minimal corrections. Final internal race qualification
passed 44 criteria (`14.293s`), configured lint reported `0 issues.`, and vet
exited zero. ADR 0147 records scope and evidence. Other contextual claims were
refuted against callers, frozen sources and actual discovery; publish their
verification summary in the PR discussion. Fresh hosted checks remain required.

## Decision 165 (2026-11-11 UTC): permit truthful compiler provenance across security patches

While qualifying the separate, unmerged Decision 164 CI migration, the configured
default-upgrade target passed fourteen behavioral criteria but failed its
vulnerability scan on `GO-2026-6859` in Go 1.27.3. The official Go release history
and vulnerability database, fetched 2026-11-11 UTC, identify Go 1.27.4 released
2026-11-10 as the correction. Do not suppress that gate or mix this prerequisite
with the project-CI transaction boundary.

Adopt [ADR 0149](adr/0149-compiler-provenance-and-security-patches.md) before code.
Pin current producers to Go 1.27.4 while validating compiler provenance separately
from exact requested artifact identity. Share strict metadata decoding and retain
all authentication, digest, inventory and frozen-generation controls. Explicitly
qualify historical setup with its genuine Go 1.27.3 compiler. Already published
experimental readers require the existing fresh authenticated installer route;
new code cannot retroactively change their old metadata equality check. Stable
v0.1.6 migration and public default activation remain separate release concerns.

## Decision 164 (2026-11-11 UTC): transact installed CI migration

PR #178 merged as `24712604cbe98dc2df087b73910141defb68f745`. Its head
`440157803221cbd7ec660de5116dddb4f7dda57c` reached 34/34 successful hosted checks.
The macOS default-upgrade job passed its unchanged-source second attempt after
an installed wiki-lint proof timeout in the first attempt; this is not evidence
of a permanent timeout correction. Adversarial run `42856588131` completed all
18 files and 26 fragments in two batches in 1m41s. Findings received full-source
verification and replies; no unresolved inline threads remained at merge.

Adopt [ADR 0148](adr/0148-transactional-installed-ci-migration.md) before code.
Include the finite workflow projection in the existing installation transaction
and consent, with ignored inert before-images, interrupted recovery, rollback
and later-release retention. Keep project workflows outside runtime admission
and preserve frozen runtime recipes. Unknown/customized selected workflows block
automatic combined migration; unrelated application workflows remain untouched.
Independent RED precedes implementation. Review bootstrap and the integrated
adopter rehearsal remain separate R4 boundaries.

Decision 164 independent public RED: before production edits, the private race
command `go test -race -count=1 -timeout=15m ./acceptance
-ginkgo.focus="initialized CI migration transaction migrates exact legacy"
-ginkgo.fail-on-empty -ginkgo.no-color` reached the authenticated preview and
observed `apply_supported: false` where the new contract requires true. The
retained report contains `Ran 1 of 3351 Specs in 107.263 seconds` and
`FAIL! -- 0 Passed | 1 Failed | 0 Pending | 3350 Skipped`; package output is
`108.935s`. This establishes the missing public integration before implementation;
the remaining apply/recovery/retention assertions still require qualification.

Decision 164 local qualification: all 83 installation and two presentation
criteria passed under race instrumentation. Actual public migration, backup,
rollback, forward/reverse interruption and retention behavior passed across
focused runs. ADR 0148 records commands, failures, corrected evaluator assumptions
and evidence limits. The original combined CI group exhausted its 25-minute
allowance; split its fifteen migration criteria from the six existing initialized
criteria with the same worker/time limits. Eleven actual scheduler/worker controls
and the workflow-matrix criterion passed after an independent partition RED.
Full split-group qualification remains pending. The fourteen existing upgrade
criteria passed, but their later security scan found newly published
`GO-2026-6859` in Go 1.27.3. Handle the corrected compiler and historical bundle
compatibility as a separately bounded prerequisite; do not suppress the scan or
claim the complete source gate passed.

Decision 164 integration follow-up (2026-11-12 UTC): PR #179 merged as
`64cd29f9e29a3f5bc3340b29877f41a2432d293f` after all 34 hosted checks passed.
Resume the saved CI transaction on that security prerequisite. Keep the current
Go 1.27.4 producer and truthful historical Go 1.27.3 fixtures. Provision the
historical compiler for the new CI-migration partition as well as historical
recipe qualification. Preserve both additions in the independent discovery
census and rerun the transaction boundary on this combined source. Do not infer
release readiness from the earlier Go 1.27.3 behavioral evidence.

Decision 164 handoff qualification follow-up (2026-11-12 UTC): run
`43259987561` passed Linux and macOS CI migration, but the macOS handoff suite
exhausted its shared 25-minute budget. Remove unused cross-boundary fixture setup
and separate the nineteen CI-checkout criteria from the forty-four original
handoff criteria, as recorded in ADR 0148. Preserve all 3459 acceptance criteria,
the existing worker/time limits, genuine initializer evidence and failure
propagation. Six other macOS jobs never acquired runners; their GitHub annotations
report hosted ARM64 capacity constraints, rather than assertion failures.

Decision 164 local-source qualification follow-up (2026-11-12 UTC): the split
handoff and CI-checkout gates passed on both platforms at `6d64d6d`. A separate
macOS local-upgrade case exceeded its 90-second command watchdog while other
compilation/proof work shared that runner. Isolate the two Go predecessor cases
on one worker, omit their unused legacy setup, and retain the nine ordinary and
two recovery cases in their existing boundaries. ADR 0148 records unchanged
deadlines, exact coverage and improved diagnostics; individual stage timings and
any broader production packaging optimization are not claimed by this decision.

## Decision 166 (2026-11-12 UTC): bound uncertain source compiler-group observations

Adopt [ADR 0150](adr/0150-bounded-source-group-reobservation.md) before code.
PR #180's source-entrypoint job returned ownership refusal 125; fifty diagnostic
replays did not reproduce it, so the native errno remains unidentified. Permit
bounded read-only re-observation after an initially unknown group probe, with
cleanup allowed only after confirmed absence and terminal-child reaping. Never
signal from this uncertainty path; persistent uncertainty, a later present group
or an unproved terminal child must preserve private evidence and refuse. Require
independent transient/persistent/present and real-child controls, preserving the
existing publication guards and all current acceptance criteria.

Decision 164 disposable-checkout qualification follow-up (2026-11-13 UTC):
the macOS release-CI snapshot in run `43320430957` observed a disappearing
`.git/objects/maintenance.lock`. Configure the disposable initialized project
and its clones to disable automatic maintenance before commit/fetch. ADR 0148
records the evidence and scope. Keep complete `.git` snapshots and all refusal
assertions; do not mask filesystem errors or change adopter Git configuration.

Decision 164 local-recovery qualification follow-up (2026-11-13 UTC): job
`131658583440` failed while producing predecessor archives, before recovery
began. Preserve the 90-second setup deadline and reuse the existing supervised
native image producer for these sequential recovery fixtures. ADR 0148 records
the source-only setup owner, immutable-image reuse, fresh genuine adopters,
required ownership checks and limits on the timing evidence. Production packaging
and the actual interruption/recovery assertions remain outside this fixture fix.

Decision 164 foreign-origin fixture follow-up (2026-11-13 UTC): macOS job
`131658583983` exhausted a direct race-evaluator packaging context while
preparing its foreign-origin archive. ADR 0148 records reuse of the supervised
native producer with an explicit target and no cross-target cache reuse. Preserve
the 90-second context, actual cross compilation and all reprojection assertions.

Decision 164 base-job qualification follow-up (2026-11-13 UTC): macOS job
`131658583119` completed its selected tests but exhausted the 30-minute job
budget at the final quality stages. ADR 0148 records separate explicit package
and base-acceptance selections for CI, preserving combined local selections,
coverage, failure behavior and all existing time/resource limits. Require
independent executable selection and workflow evidence before publication.

Decision 164 source-entrypoint fixture follow-up (2026-11-13 UTC): macOS job
`131658583969` exposed five pre-evaluation preparation refusals and a separate
native local-installer watchdog. ADR 0148 records deterministic non-Git discovery
for the evaluator fixtures, isolated scheduling of the real native journey, and
cooperative watchdog diagnostics/retention. Preserve tested public paths and
deadlines; the hosted stage cost and underlying host Git cause remain unmeasured.

Decision 164 historical-writer and retention qualification follow-up
(2026-11-13 UTC): final macOS handoff job `131658584067` exposed frozen
Bash writer setup timeouts and an exhausted authenticated-retention schedule.
ADR 0148 records the existing nested-upgrade guard only for historical marker
preparation, preserved initial/restored gate proof, shared cooperative fixture
ownership, and independent 26/18 handoff/retention selections. Retain all
criteria, native journeys and time/resource limits; qualify the new scheduling
controls independently before relying on hosted timing.

## Decision 167 (2026-11-13 UTC): qualify CI as one execution system

Adopt [ADR 0151](adr/0151-reliable-ci-qualification.md) before code after the
user requested a comprehensive correction to recurring PR #180 CI failures.
Run global checks and compile acceptance once per platform, then validate and
execute exact-run cached binaries with explicit suite budgets. Complete the
analogous fixture-production and non-Git corrections, independently qualify
subprocess ownership, and preserve the full scenario union. Keep free-host
resource limits and existing deadlines; do not infer complete reliability from
targeted passes or unmeasured scheduling estimates. Final-head platform results
and review closure remain mandatory before human merge.

Decision 167 interruption-fixture review follow-up (2026-11-13 UTC): the
complete seven-batch review of checkpoint `8f8bbe8` exposed a test-only ownership
race. A concurrent `Cmd.Wait` could reap the transaction owner before a later
numeric PID or process-group signal. Preserve the direct child unreaped until
all interruption and cleanup signals are complete, then irreversibly begin its
single bounded wait. Use non-reaping terminal observation for prompt early-exit
diagnostics. A channel poll or process-liveness snapshot is not an identity
reservation. Cover early exit, stopped interruption, cancellation and repeated
cleanup independently; keep the genuine publication/recovery assertions and
all existing operation deadlines. No PID reuse or collateral signal was observed;
this correction follows the verified source-level race, not a claimed incident.

Decision 167 local-upgrade fixture-owner isolation (2026-11-13 UTC): hosted run
`43426935557` passed 31 of 32 Go jobs. The remaining macOS local-upgrade case
reached the selected transaction and exhausted its 90-second call allowance;
cooperative cancellation confirmed exit and retained recovery inputs. The nine
criteria's two concurrent fixture owners accumulated 1,468.916 seconds, while
earlier successful runs accumulated 1,487.235 and 1,553.701 seconds. Neither a
single 25-minute serial job nor unchanged overlapping owners has adequate
measured headroom. Give the existing two predecessor-integrity criteria their
own `local-upgrade-predecessor` consumer and keep the seven routing/compiler
criteria in `local-upgrade`; run both with one worker. Preserve every exact
criterion, real compiler invocation, public installed local-upgrade path and
existing deadline. This removes observed workload overlap without asserting
unmeasured CPU contention or a particular internal transaction bottleneck.

Decision 167 held-source-child review follow-up (2026-11-13 UTC): full-source
verification of checkpoint `cb79827` exposed release-before-resume and concurrent
launcher signal/reap hazards in a source uncertainty fixture. ADR 0151 records
reuse of the child-identity owner with explicit direct-process signaling,
terminal-only joining, signal-before-release ordering and conservative retention
of every borrowed input. Preserve the borrowed process group, existing CI group
semantics and deadlines. Clarify ADR 0148's public-command boundary and update
its current census to 3468; keep historical qualification receipts unchanged.

Decision 167 source-fixture family audit (2026-11-13 UTC): the same bounded
source-file review identified four additional cancellation/compiler/background
fixture paths with concurrent wait and late numeric signaling. Extend the shared
direct-owner correction across all five affected paths in one change, with
scenario-specific release ordering and unchanged product assertions. ADR 0151
records the complete audit scope; no cross-repository process rewrite is implied.

Decision 167 local-recovery diagnosis (2026-11-13 UTC): macOS job
`131973875574` failed before publisher admission in both already sequential
recovery entries. ADR 0151 records coarse test-fixture phase diagnostics and
actual child build metadata, preserving the original invoker and all operation
bounds. A race-enabled evaluator does not imply its compiled child uses race
instrumentation; do not change invocation or authority checks on that assumption.

## Decision 168 (2026-11-13 UTC): separate local recovery qualification budgets

Adopt [ADR 0152](adr/0152-phase-bounded-local-recovery-qualification.md) before
implementation. Measured legitimate acquisition and preflight leave inadequate
margin in the two recovery criteria's old ninety-second test watchdog. Use
120-second preview/admission allowances, the unchanged sixty-second publication
allowance and one non-resettable 180-second outer command context. Preserve
all runtime limits, original public routes, transaction authority and actual
durable recovery assertions. Independent real-child controls must reject missing
receipts, early exit and discarded outer bounds before hosted qualification.

Decision 167 final review precision (2026-11-13 UTC): complete-source review of
checkpoint `c9471b9` found no new behavioral defect. Correct exact pinned-module
line pointers, narrow the recovery supersession wording, remove a duplicate
source citation and describe the private helper copy precisely. Use exact
environment-key comparison in the workflow fixture. These changes preserve
all command behavior, budgets, criterion identities and process assertions.

## Decision 169 (2026-11-13 UTC): bootstrap an authenticated standalone review client

After human merge of PR #180 as 2a860fc0, adopt
[ADR 0153](adr/0153-authenticated-review-client-bootstrap.md) before code.
Add a native/installer CI operation that exports the exact authenticated host
review executable into new private disposable scratch, binding both release tag
and expected source revision. Reuse acquisition, ownership and publication;
never execute project code, compile a client or expose provider credentials as
part of preparation. Preserve default single-request provider compatibility and
the separate explicit batch opt-in. Keep this PR to the bootstrap boundary; the
dependent workflow/owned-migration integration will pin its reviewed merged
installer commit. Both and the integrated adopter rehearsal remain under R4;
R4-R7 are the fixed remaining release gates, not a PR-count percentage.

## Decision 170 (2026-11-14 UTC): integrate installed review workflow migration

After human merge of PR #181 as 3794e6cc, adopt
[ADR 0154](adr/0154-installed-review-workflow-migration.md) before code.
Pin that reviewed installer for generated installed single-request review and
require matching committed release identity, successful acquisition and a valid
receipt before execution. Preserve explicit batch opt-in and provider/cost
choices. Migrate exact predecessor-owned enabled workflows in the existing
installation backup/recovery transaction, preserving off/absent lanes, customized
conflicts and schema-1 journal replay. This integration and the subsequent
integrated rehearsal remain R4 work; the remaining release gates do not change.

## Decision 171 (2026-11-14 UTC): rebalance source qualification within existing jobs

After PR #182's macOS base partition reached its 25-minute bound, adopt
[ADR 0155](adr/0155-rebalance-source-qualification.md) before code.
Move the twelve existing scheduling, worker-execution and workflow-partition
controls into the smaller existing source-entrypoints partition. Preserve all
3495 criteria, sixteen partitions, worker counts, assertions and deadlines.
Require independent selector failures before the Make correction and complete
base/source qualification afterward. Measured workload supports the regrouping;
the failed report does not establish an individual stuck test. This is current
CI qualification work, not an additional release gate or an adopter change.

## Decision 172 (2026-11-15 UTC): rehearse the integrated installed adopter journey

After human merge of PR #182 as 8772e919, adopt
[ADR 0156](adr/0156-integrated-adopter-rehearsal.md) before implementation.
Join genuine fresh initialization and supported v0.1.6 upgrade to committed
clean-checkout ordinary CI and opt-in review using the real pinned installer
and packaged native owners. Keep external transport/provider fixtures explicit,
observe preservation and ignored retirement, and retain existing independent
rollback/interruption/retention proofs. Qualify the documented full-check hook
on disposable topic pushes. R4-R7 remain the fixed release gates; source
rehearsal does not imply published RC4 qualification, adopter acceptance or
stable activation. Keep primary checkout on the task branch and user files intact.

## Decision 173 (2026-11-15 UTC): publish and qualify the fourth Go release candidate

After human merge of PR #183 as
`509d4bbc01743fa3900247273d082171e1bf3a18`, begin R5 preflight from this base.
Its tree is identical to reviewed head
`678f3a13dee941f94de0474e7cba9c64d9c2bd72`, whose checks passed 46/46.
RC4 must use a post-correction merge commit with its own passing checks.
R4's fresh/v0.1.6 journeys passed on Linux/macOS. The separate Go-to-Go
watchdog failure/passing repeat remain in PR #183; the cause is unproven.

Reuse the existing attested release pipeline and
[ADR 0107](adr/0107-published-release-qualification.md): native builds on Linux
amd64/arm64 and macOS amd64/arm64, authentication of twelve subjects, publication
of complete assets, then real installer/init/migration/rollback/recovery
qualification. Keep Ubuntu 24.04 and macOS 15 as the approved native floors.
Record actual source, harness, OS, asset digests, scenario counts and failures.
Publication is not a passing qualification. Preserve the tag and signed assets
if a failure requires a later correction; do not silently replace them.

Create a prerelease with explicit `--latest=false`; v0.1.6 held the Latest designation at that milestone.
Use the already reviewed Go 1.27.4 toolchain without changing dependencies.
The [official Go release history](https://go.dev/doc/devel/release), fetched
2026-11-15, confirms Go 1.27.4 was released 2026-11-10. The
[GitHub CLI release contract](https://cli.github.com/manual/gh_release_create),
fetched the same date, supports an exact `--target` source commit and separate
prerelease/latest selection. The user authorized this next release-plan task
after merging R4. R6 adopter pilot and R7 stable activation remain separate;
this decision does not claim either complete or switch the public default.

Decision 173 pre-publication inspection found the live interruption evaluator
still starts a concurrent `Cmd.Wait` before later numeric PID/group signals
(`acceptance/published_release_test.go:508`). Two independent source reviewers
confirmed that a child can be reaped between the durable witness and SIGSTOP,
or before deferred cleanup signals. This is an evaluator defect, not an
observed customer incident or a defect in the signed migration runtime.

Before cutting RC4, reuse the already qualified `ciInterruptionOwner` from
[ADR 0151](adr/0151-reliable-ci-qualification.md): reserve the direct child until
all signaling closes, observe exit without reaping, and use its sole bounded
termination/wait result for both normal interruption and cleanup. Retain the
five-minute operation deadline, three-minute journal observation, five-second
stopped-state observation, applying/runtime-row/pending checks, exact stopped
journal bytes, authenticated image identities and all five live scenarios.
Keep the correction confined to the evaluator; do not change the product,
release workflow, signature policy or scenario breadth. Qualify the existing
owner controls plus the tagged evaluator and have the correction reviewed and
merged before selecting the final RC4 source commit. The source revision above
is the starting reviewed candidate, not a claim that RC4 has been published.

Use regular output captures and the existing guarded fixture-directory cleanup
for the authenticated release root as well. An uncertain join or signal result
must retain the project, captures and borrowed authenticated inputs; a hold
cannot protect a directory still owned by unconditional `GinkgoT().TempDir`
cleanup. Successful ownership settlement continues normal temporary cleanup.

The same evaluator's ordinary `publishedExecute` helper supplies a raw group
kill callback to `exec.CommandContext`. Inspection of the pinned Go 1.27.4
`os/exec` source confirms `Cmd.Wait` reaps before joining the context watcher;
that custom callback can therefore signal after reap near its deadline. Apply
the same existing owner to this helper with `AwaitExit`, preserving its
three-minute command deadline, literal exit status and forbidden-tool checks.
Use regular captures and retain all borrowed fixture roots on unconfirmed
termination. No new process supervisor, runtime behavior or public API is needed.

Decision 173 hosted follow-up (2026-11-16 UTC): PR #184's first final-head run
passed 45 checks but failed the existing reverse obsolete-cache interruption
case. The retained `obsolete-cache.actual-interruption` receipt from
[run 43775569321](https://github.com/anoop2811/software-factory-template/actions/runs/43775569321/job/133002624455)
records exit 2 and `fatal error: all goroutines are asleep - deadlock!` at the
injected `independentObsoleteBoundary` nil-channel receive. This private
evaluator uses the raw CLI's background context, so `ctx.Done()` is nil; the
runtime can exit before the test sends its required SIGTERM. The readiness
receipt had recorded an actual saved applying journal and one retired row.

Correct this evaluator boundary before merge: use a real pollable blocked input
that remains alive without a cancellable context, and closes on cancellation
when one is supplied. Preserve default SIGTERM behavior and never resume the
transaction after an unexpected unblock. Use the existing direct-child owner
for this interruption family so observation does not reap before signals and
cleanup closes signaling before the sole wait. Retain regular captures and
borrowed fixture roots if settlement is uncertain. Preserve the 90-second
operation, 60-second readiness and 10-second signal-join bounds, actual durable
receipt, SIGTERM exit assertion, group absence, both recovery directions and
all original-byte/compiler-isolation assertions. The hosted deadlock is the
observed failure; run both unchanged recovery scenarios after correction.
Keep this correction in test-only source and the existing R5 PR, with no
production hooks, time-limit increases, retries or new release gate.

Decision 173 additional hosted evidence (2026-11-16 UTC): the final-head Linux
base run at `b8b15e4` failed the existing bootstrap watcher setup cancellation
criterion in
[job 133046685278](https://github.com/anoop2811/software-factory-template/actions/runs/43789776871/job/133046685278).
Its retained report records no join within five seconds and a verifier still
blocked on the private API gate. It also records a real Go race: failure
diagnostics read `bytes.Buffer` while the command writer is still active.
The earlier watcher PID and unset exit status in that receipt are not late
process observations. The initial local unchanged focused run passed; it does
not explain the hosted overrun.

Before changing installer behavior, replace the watcher evaluator's asynchronous
buffer captures with regular fixture-owned files and record private trace
observations at the existing cancellation, watcher-join and supervisor-cleanup
boundaries, including late process states before releasing either fixture gate.
Preserve all stage schedules, signal/absence assertions, five-second join and
existing cleanup limits. Keep traces confined to the patched disposable
installer fixture. The diagnostic race is confirmed; the original missing join
remains unexplained until a trace or controlled reproduction identifies it.

Decision 173 installed-review fixture follow-up (2026-11-16 UTC): the same
head's macOS base report records two review journeys failing before any provider
request, with `cannot prepare review configuration`. This is the independent
five-second Git-discovery boundary in `commandenv.Base`, before the configured
HTTP timeout. The fixture's isolated PATH selects `/usr/bin/git`; the hosted
native evaluator records a different resolved Git. The receipt cannot distinguish
a nested discovery timeout from residual-process refusal, so neither the host
launcher's delay nor its cause is claimed proven.

Apply ADR 0151's existing deterministic non-Git boundary only to
`installedReviewSetup`: reuse `orchestrationNonGitDiscovery` in its private tools
directory. Its deliberately non-Git working directory does not test Git identity
or source-build metadata. The actual emitted workflow, compiled public client,
configuration fallback, HTTP requests, three providers, compiler poisons, failure
redaction and both five-second deadlines remain unchanged. Real Git remains in
the separate integrated fresh/migrated rehearsal. Do not add a new Git wrapper,
relax a deadline or claim to repair the unrelated host-Git implementation.
The existing strict helper rejects unexpected Git argv and returns the ordinary
non-Git status only for the exact discovery command.

Provenance: macOS base
[job 133046685349](https://github.com/anoop2811/software-factory-template/actions/runs/43789776871/job/133046685349),
`installed-review.provider-failure` and `release-handoff.resolved-git` receipts;
fixture policy at docs/adr/0151-reliable-ci-qualification.md:115 and workflow
criteria at docs/adr/0154-installed-review-workflow-migration.md:93.

Decision 173 traced cancellation follow-up (2026-11-16 UTC): current-head
`a790a39` macOS base
[job 133060910843](https://github.com/anoop2811/software-factory-template/actions/runs/43794289841/job/133060910843)
passed all seven installed-review criteria but reproduced the setup cancellation
join failure under `/bin/dash`. The new trace shows the first watchdog joining
with status zero, then cleanup arming its reaper while the Bash supervisor and
its separate verifier group remain alive. The supervisor records startup but no
cancellation-handler entry before the five-second observation. This localizes
the missing join beyond watcher settlement; it does not by itself prove when
the one-shot TERM was delivered or consumed.

Before changing production, use a controlled private scheduling boundary around
the asynchronous supervisor wrapper and trap installation to reproduce any lost
startup cancellation. Preserve actual public installer execution, native signal
delivery, literal argv, the blocked verifier, no-publication assertions and the
existing limits. Do not weaken the five-second join or add blind retries.
Keep test authors separate from any production correction; record the observed
failing boundary before selecting the smallest fix for the proven behavior.

The same head's independent macOS local-Go-upgrade job 133060911017 timed out
the versioned predecessor's apply at 90.494 seconds, with confirmed exit and
ownership settlement. Its selected-worker marker proves entry to
`Capability.Complete` after building, staging and materialization; recovery output
proves durable transaction evidence, but no completion substep or phase timing
was retained. The sibling local-image case passed. Earlier successful applies
do not identify the cause of this timeout.

Before altering behavior, retain a failure-only snapshot of the fixture's real
journal phase, row/check status and pending presence before cleanup. Register it
before the cooperative helper, whose internal deadline assertion prevents later
caller diagnostics. Permit the existing private timing hooks to run through an
explicit diagnostics-only control that cannot activate admission or the two-row
pause. Preserve actual compilation, upgrade/reverse assertions and the 90-second
operation limit. Keep these observations in evaluator evidence; no production
deadline, cache shortcut or new release gate follows from an unexplained timeout.

Decision 173 startup-cancellation finding (2026-11-16 UTC): controlled native
macOS TERM immediately before exec and immediately before Bash trap installation
both terminated the supervisor. A separate owned-child Linux ptrace experiment
with Debian Dash 0.5.12-2 then exposed the earlier fork/reset boundary. The tracer
held the child at its real fork stop, let its parent execute native kill with
status zero, observed SIGTERM's actual delivery stop and sender PID, and forwarded
that signal unchanged. With no inherited TERM handler the child died from TERM;
with the parent's caught TERM handler it survived and executed Bash. Both cases
settled all owned children. This is a demonstrated Linux mechanism consistent
with the hosted trace, not proof of the exact macOS instruction timing.

Dash's forkreset removes inherited trap actions; an earlier caught signal can
subsequently be cleared without executing the removed action. Sources fetched
2026-11-16: https://github.com/herbertx/dash/blob/v0.5.12/src/trap.c and
https://man7.org/linux/man-pages/man2/ptrace.2.html. The isolated diagnostic source
and receipts are retained under `.factory/rc4-evidence/linux-watchdog/` as
`dash-fork-signal.go` and `dash-fork-signal.log`; they are not shipped dependencies
or native-floor qualification.

Make cancellation survive this boundary using a private acquisition-directory
marker written before the parent's TERM and checked by the supervisor after its
real handlers are installed, before admitting the verifier. Keep the existing
admission guard for cancellation during spawn/PID publication. Marker errors
must retain evidence and fail closed, never report successful cleanup. Preserve
literal argv, original exit status, existing limits and normal private-directory
retirement; this introduces no persistent user file or additional dependency.

An independent portable regression may model the proven caught-and-cleared
signal at the private pre-exec boundary, while still delivering actual native
TERM and requiring its receiver witness. Label that controlled fault explicitly;
do not present it as an unmodified macOS fork-level reproduction. Observe its
failure before production changes, then require original startup/publication,
watcher, no-admission and cleanup assertions after correction. Production and
test authors remain separate; the actual kernel-level Linux control remains
additional mechanism evidence.

Use an initialized private control record and atomic same-directory replacement
for its cancellation state. A presence-only check cannot reliably distinguish
absence from a metadata/read failure; an in-place overwrite can expose a partial
record. The supervisor must refuse unreadable or invalid control data before
admission. A failed parent publication sets retention and ultimately status 125,
even if its later child settlement succeeds. Keep publication I/O catchable in
POSIX shells; do not use a failing redirection on a special builtin as the error
boundary. This private control is retired with its existing acquisition directory.

Independent portable RED observed before production edits: `go test -race
-count=1 -timeout=3m -v ./acceptance -ginkgo.focus='retains cancellation before
verifier admission when a startup wrapper catches and clears TERM before exec'
-ginkgo.fail-on-empty -ginkgo.no-color` reported `Ran 1 of 3502 Specs in 6.966
seconds`, `0 Passed | 1 Failed`. The real native kill returned zero and its
receiver wrote `TERM`, yet verifier PID 44636 was admitted; the explicit
no-admission assertion failed. The report/log are retained as
`watchdog-consumed-term-red` in `.factory/rc4-evidence/`. This is the labeled
portable fault model, additional to the Linux kernel-level observation above.

The publication-failure contract is explicit refusal with status 125 and retained
acquisition evidence. If cancellation publication fails and the native TERM is
also caught and cleared, the old ready record can still admit the trusted
verifier. Do not claim settled ownership or successful cancellation in that
compound case. Its evaluator must account for and settle any remaining verifier,
prove that no downloaded owner executes, and retain the refusal evidence. This
does not strengthen the existing cleanup-infrastructure-failure contract into a
two-way admission protocol; see
docs/adr/0124-ordinary-authenticated-go-installer-bootstrap.md:261.

The diagnostic-only local Go predecessor run then passed both existing entries:
`go test -race -count=1 -timeout=15m -v ./acceptance
-ginkgo.focus='^Go factory command acceptance Go explicit local source upgrade
upgrades an exact Go predecessor and restores its original native identity'
-ginkgo.fail-on-empty -ginkgo.no-color` reported `Ran 2 of 3502 Specs in 455.251
seconds`, `2 Passed | 0 Failed`. Versioned/local apply took 67.202/68.112 seconds;
reverse took 31.190/31.713 seconds, all with confirmed exit and ownership. Their
preflight phases took 12.846/14.469 seconds. These successful local observations
do not explain or close the hosted 90-second timeout. The phase diagnostics stay
enabled for the next hosted run without changing that operation limit.

The new record-error controls ran with `go test -race -count=1 -timeout=5m -v
./acceptance -ginkgo.focus='refuses admission control publication or input
failures|retains cancellation publication failure' -ginkgo.fail-on-empty
-ginkgo.no-color`: `Ran 7 of 3509 Specs in 7.407 seconds`, `7 Passed | 0 Failed`.
Both native shells exercised actual filesystem/record errors. In the compound
fault each admitted trusted verifier was observed and settled by its test gate;
the installer returned 125, retained its cache and never executed the downloaded
owner. This is refusal evidence, not successful cancellation.

Independent race-enabled Ginkgo dry-run reports measured 3509 total criteria and
3109 in the exact Make base selection, with the remaining 400 excluded there.
Update the three live census expectations for the eight new bootstrap criteria;
all other partition counts and identity-union checks remain unchanged. Reports
are `.factory/rc4-evidence/pr184-census-all.json` and `pr184-census-base.json`.

The complete affected bootstrap families then ran with `go test -race -count=1
-timeout=10m -v ./acceptance -ginkgo.focus='^Go factory command acceptance
Authenticated (candidate shell bootstrap|ordinary Go installer bootstrap)'
-ginkgo.fail-on-empty -ginkgo.no-color`: `35 Passed | 0 Failed` in 263.258 seconds.
The ten startup/watcher/record-error criteria also passed on Linux arm64 in
11.152 seconds using the existing official Go 1.27.4 Bookworm diagnostic image.
The actual source-partition integration criterion passed in 143.645 seconds;
its exhaustive union assertions were executed, not only its dry-run census.

Private Go test overlays then demonstrated behavioral negative controls without
changing tracked source. Removing retained evidence after initial publication
failure made both corresponding criteria fail their actual directory assertion;
bypassing record rejection made all four malformed/unavailable cases fail on
actual status 0 instead of 125. The six-case run failed 6/6 in 7.010 seconds.
Separately forgetting cancelled-publication retention made the compound control
fail on actual status 143 instead of 125 (1/1 in 2.024 seconds), after its native
TERM receiver witness. Neither run failed on fixture-anchor checks or compilation.
The overlays and JSON reports are under
`.factory/rc4-evidence/admission-negative-controls/`; the tracked installer and
test hashes still match the preceding positive runs.

## Decision 174 (2026-11-16 UTC): pin installed reviews to the merged cancellation correction

The user merged PR #184 and requested the next bounded R5 step. GitHub records
the merge at 2026-11-16T05:20:58Z as
`959ebbc2a661fe7911f2770b1c5746b54c287249`; its tree
`09425d0a5283e192fd8b2d96a4d8c4768df8f7da` equals reviewed head
`c1f87507de77f1decf066015022ca2a9d59b997c`. That head completed all 46 checks;
all 49 notes across five model reviews received replies. The final model review
covered 13 files and 55 fragments in 2m58s. The Intel bundle's initial missing-Go
provisioning failure and passing single-job rerun remain disclosed in PR #184.

Update only the current installed-review template's immutable installer URL from
`3794e6cc8fa66eb02504e753b0ad11955f5cf85a` to that merged correction. This carries
Decision 173's startup-cancellation control into fresh and migrated opted-in
review workflows. Preserve selection, authentication, receipts, credentials,
provider/model/budget choices, the explicit batch opt-in and all deadlines.

Update the independent current-pin expectation before production and observe
the existing workflow criterion fail on the old download URL. Qualify the public
raw URL against the merged Git blob, then run the actual generated workflow and
the fresh/migrated integrated consumers. Keep immutable predecessor revisions,
closed renderer recipes and historical receipts unchanged: migration must still
recognize the original workflow and restore its exact bytes on rollback.
This is a template-data update, not a new renderer or ownership schema.

Separate test/spec and production authors. Use the existing Ginkgo/Gomega
criteria, workflow lint and affected migration checks, followed by independent
review and final-head CI. No additional criterion, CI job, dependency, release
tag or public installer default is required. Source conversion remains 32/32;
R5 publication/native qualification, R6 pilot and R7 stable activation remain
the same three release gates. Select the final RC4 source only after this pin
update is reviewed and merged.

## Decision 175 (2026-11-17 UTC): qualify the published candidate in the adopter pilot

PR #186 merged as `50b76e2816645ddcc37089607a24ffc4b3141d0d` after all
46 final-head checks passed. R5 published `v0.2.0-rc.4` from
`c51e0ae520839076c7245f2de7e396e4c3e546fe`; its twenty live criterion
executions passed across the four approved native targets. The user requested
the next task, R6. R7 stable activation remains separate.

Reuse Decision 111's isolated representative Go/TypeScript adopter, with its
unchanged product revision retained in private evidence. First preview the actual
older customized installation and preserve any ownership blockers. Separately
initialize the supported v0.1.6 predecessor around identical application code;
do not mislabel that fixture as migration of the unsupported original checkout.

Use the actual RC4 public installer, GitHub release assets and attestation policy.
Record exact source/asset identities, original and final file/mode/Git snapshots,
preview/apply results, private ignored legacy recovery, preserved configuration
and application code, normal product checks and three harness boundaries.
Exercise generated CI from a clean disposable checkout, a development/check
failure and recovery cycle, and supported rollback/interrupted recovery. Use
dedicated temporary services, explicit no-model checks and existing qualified
toolchains. Do not copy application credentials or publish private adopter code.

Retain detailed adopter evidence locally and a concise public report describing
commands, outcomes, limitations and cleanup. Reuse already-qualified behavior;
if a real defect appears, establish independent outside-in Ginkgo/Gomega evidence
before a bounded production correction. Do not alter signed candidate assets,
weaken ownership checks or add release gates to manufacture success.

Q5's proposed exit is completed current-candidate pilot evidence and explicit
operator acceptance, without a fixed calendar wait. The evidence period/exit
criteria question has been presented to the operator; it remains pending until
answered. Execution is authorized, but R6 completion is not inferred from that
authorization or from automated checks alone. No stable default changes here.

## Decision 176 (2026-11-17 UTC): keep failed rollback preparation recoverable

The published RC4 adopter pilot completed a supported upgrade, all installed
project checks, doctor and the three structural harness evaluations. A deliberately
unavailable legacy Python prerequisite then exposed a completed-rollback defect:
fresh reverse health failed before publication, but preflight had already changed
the previously committed journal to `checking`. Retrying rollback required a
committed forward journal, while interrupted recovery required a pending marker
that had not yet been created. Application files were not reversed; supported
rollback/recovery of that transaction was stranded. Independent review confirmed
the same ordering risk for an interrupted reverse preflight.

Correct this transaction boundary before closing R6. Preserve the committed
installation evidence or establish durable, recoverable preparation custody
before replacing it. A settled preflight failure must permit a fresh supported
retry after prerequisites are restored, possibly through explicit recovery.
A crash during preparation must also have a supported recovery path. Preserve
uncertain-child ownership and fail-closed admission; never erase evidence, invent
a pending marker or restore journal bytes manually to make the pilot pass.

Use independent outside-in Ginkgo/Gomega regressions for a completed predecessor
upgrade followed by failed and interrupted reverse preparation. Assert unchanged
application/selected installation files before reversal and recovery/retry through
the public CLI. Reuse the existing filesystem and process-custody primitives.
This is a bounded rollback-preparation correction, with no new dependency or
change to immutable published RC4 assets. Source-test success is not published
candidate qualification.

The pilot also found omitted ignore coverage for the private transition lock when
an adopter has a customized `.gitignore`. Keep that separate bounded correction
within R6 after this PR is resolved. Existing nested application CI setup remains
operator-owned, as it was in v0.1.6. R6 and R7 remain the two release gates.

PR #187 qualification follow-up, 2026-11-18 UTC. The Linux source-entrypoint
job reported 3,512 discovered criteria against an expected 3,509. Its three new
rollback cases belong to installation, bringing that partition from 101 to 104.
Use the sum of the independently specified partition sizes as the expected
total and continue checking every partition and the exact union of identities.

The same job's first worker replay reported four passing fixture specs in 5ms
and a Ginkgo duration of 68s, past the 60s replay deadline. Build the pinned
runner and its race-enabled disposable fixture before starting the proof clock.
Retain the actual Make-selected source invocation, its deadline, worker PID
receipts, failure controls and both report formats. The preparatory build must
also finish within a finite limit. See [the Linux run](https://github.com/anoop2811/software-factory-template/actions/runs/44333263665/job/134911781276).

The macOS versioned Go predecessor's read-only preview exhausted the same
90-second watchdog in [the first run](https://github.com/anoop2811/software-factory-template/actions/runs/44333263665/job/134911781398)
and [the repeat](https://github.com/anoop2811/software-factory-template/actions/runs/44435799303/job/135266743601).
Both reached the selected and predecessor source identities; neither reached
apply. The identical criterion passed locally. The logs do not isolate which
operation consumed the remaining time. For the versioned and local Go
predecessor previews, reuse ADR 0152's 120-second preview allowance for these
same two source acquisitions. Record actual preview duration even on failure.
Keep the real builds, input identities, snapshot checks and existing deadlines
for mutations, rollback, compilation, suites and CI jobs.

## Decision 177 (2026-11-19 UTC): keep the transition lock private across adopter upgrades

The published RC4 pilot found that an adopter's customized root `.gitignore`
left `.factory/runtime-transition.lock` addable after a supported v0.1.6
upgrade. The lock coordinates local processes and persists between commands.
Keep its inode in place and add an ignore rule for that exact root path when
installing the Go runtime. Preserve existing ignore-file content, unrelated
paths and the Git index. If the lock is tracked or the augmented rules still
leave it visible, refuse the installation. Fresh installations and upgrades must
agree on the rule.

Exercise the upgrade with real Git and a customized v0.1.6 project. Check the
resulting lock, preservation of the operator's rules, and an unrelated addable
file. Keep historical installation recipe recognition and published release
assets intact. The adopter rerun and operator acceptance remain part of R6.

The tracked-file check must recognize another index spelling of the same lock
on a case-insensitive volume. Preserve distinct application files on volumes
that distinguish those spellings. Keep the merged ignore file within the
existing installation read limit so a subsequent upgrade or rollback can read
the file the installer wrote.

The historical upgrade and rollback checks require byte-for-byte preservation
when the project's root rules already ignore the lock. On upgrade, reuse that
coverage and add the explicit root rule only when needed. A machine-local Git
exclude is insufficient for a new checkout. Prove the pre-existing private
backup and runtime rules before writing a lock-only change. A rejected backup
must leave the adopter's original ignore file intact.

Evaluate the proposed root file in its actual line order, including any nested
project rules that affect the private paths. A missing rule appended at the end
can supersede an earlier root negation. Reuse a root rule for the lock only if
the lowercase lock remains ignored on both case-sensitive and case-insensitive
checkouts. A conflicting project rule must be reported before editing the file.

## Decision 178 (2026-11-20 UTC): promote the qualified Go factory to stable

Publish v0.2.0 from the merged adopter pilot at
`5d6dbb0e0a0ef32113f200ef80cb7578bfb92f4c`. The operator approved the stable
release and Latest designation after merging PR #189. v0.1.6 stayed Latest
during signing. All four native targets passed the published qualification, and the signed
installer ran in a fresh project and the v0.1.6 adopter pilot before GitHub
marked v0.2.0 Latest on 2026-11-20. Use the same exact stable tag as the public
installer default. Preserve explicit historical release selection and require
a reviewed migration digest and quiescence to activate the Go installation.

## Decision 179 (2026-11-20 UTC): ground the public homepage in the stable release

Describe shipped capabilities using the v0.2.0 CLI, tagged implementation and
published qualification reports. Use the signed adopter exercise only for its
observed fixture and platform. Show exact-version setup and migration commands
that work independently of the hosted installer default. Label roadmap proposals
as planned. Apply the same evidence standard to the terminal example, metadata,
language packs, role controls, cost claims and analytics preference text.

Use a responsive editorial layout with system typefaces and an interactive
qualification graphic. Every tile represents one of the five passing scenarios
per native target. Keep the CLI output, target selector, evidence and install
commands readable without JavaScript. The site uses text assets for its design
so the existing review lane can cover the entire change under ADR 0100.

The homepage should answer the adopter’s first question: what would I otherwise
have to assemble by hand? Lead with project setup, language packs, harness roles,
CI and upgrades, then show where checks, usage reports and optional model runs
fit. Link readers to maintained guides for operating v0.2.0 and to immutable
release artifacts for evidence. Update current instructions across the repository
while retaining the dates, baselines and results of historical decisions and pilots.
At release cutover, match the page title, social metadata, structured version,
install examples and qualification links to the newly published artifacts.
Describe the metrics log’s actual fields: hooks supply the reason text, so a
custom hook can place sensitive data there. The metrics command sends no events.
Record the packaged prereq limitation observed with Go-pack initialization: a
two-part generated minimum fails comparison, and an explicit three-part project
minimum allows the same checker to compare the installed toolchain.

Post-publication audit, 2026-11-22. Pin the Go tag in the quick start so copies
of the installer from different revisions select the same release. The v0.1.6
handoff omits Go preview flags when it invokes the legacy updater. Direct readers
of the signed scaffold to the maintained command and upgrade guides. Document
the installed check runner’s actual commit range and use a nonrecursive product
test command in configuration examples. Only promise recovery arguments in a
report when the controller can establish the inputs and direction for a preview.
The initialized scaffold contains only part of the upstream documentation.
For guides and project files absent from that scaffold, use links to the
maintained factory repository. A corrected scaffold belongs in a new release:
installed Go projects record the exact predecessor revision and the upgrader
checks it when it reacquires the published predecessor.

## Decision 180 (2026-11-23 UTC): ship corrected onboarding in v0.2.1

Publish the corrected scaffold and guides under a new patch tag. Existing
installations record the exact source revision and authenticate it again during
upgrade. Keep the original v0.2.0 tag and assets available for that lookup.
Select v0.2.1 in the patch installer and native controller. Keep v0.2.0 as the
minimum stable Go release and preserve exact tag overrides.

Keep the v0.2.0 pilot and platform reports attributed to their original tag.
Before making the patch Latest, qualify the published assets for fresh setup,
both supported Bash predecessors, rollback and recovery across the four native
targets. Also exercise an upgrade from an installed public v0.2.0 image,
including preview, confirmation, preserved project files and post-upgrade checks.
Publish the GitHub Release with Latest disabled to start signing. Deploy the
homepage and installer from main only after the published patch checks pass.

In the macOS budget acceptance job, the child PID marker became visible before
its contents were written. Publish the test marker by renaming a complete
sibling file so a reader can treat its presence as the child-ready signal.

## Decision 181 (2026-11-23 UTC): preserve file ownership across interrupted recovery

The macOS CI migration job observed a forward interruption with a published
adapter, then a second interruption during reverse recovery. The next preview
reported the genuine candidate adapter as unowned. A staged-file receipt can
prove publication before the transaction records the installed inode. Starting
another recovery must carry the freshly qualified active identity into its own
durable intent before preparing a replacement. Keep refusing an equal-content
file at a different inode. For an older recovery journal, use a surviving
prepared identity only when it matches a freshly qualified side of the
transition. Absence of sufficient identity evidence still requires reconciliation.
[CI failure](https://github.com/anoop2811/software-factory-template/actions/runs/45107131014/job/137473530766)

The separate local-source macOS job took about 82 seconds to enter the selected
worker. Preflight was still running at the 90-second deadline. The supervisor
returned after 91.4 seconds, before a journal or pending marker existed. The next example encountered the first example's
retained timing control. For the two healthy Go-predecessor source upgrades,
bound the complete confirmation with the existing 180-second qualification
allowance for commands rebuilding both images. Give each adopter its own
private timing control while keeping exclusive creation and conservative
retention. Rollback, runtime, compiler, suite and job limits keep their
existing values.
[Local-upgrade failure](https://github.com/anoop2811/software-factory-template/actions/runs/45107131014/job/137473530802)

## Decision 182 (2026-11-23 UTC): publish a homepage link-preview image

Publish a version-independent, 1200 × 627 PNG beside the website assets. Link
to its absolute HTTPS URL in the initial HTML so a social crawler can fetch
the artwork without executing JavaScript. Keep the SVG as the source. Render
the PNG in the GitHub Pages build and check the exported size, format and HTML
metadata before publication. Pull requests exercise the same build. Only the
upstream repository publishes from main. Select GitHub Actions as the Pages
publishing source when adopting this workflow and run it on main. The artifact
retains the existing static root, including the installer and custom domain.
[LinkedIn website sharing requirements](https://www.linkedin.com/help/linkedin/answer/a521928)
and [GitHub Pages publishing](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages)

## Decision 183 (2026-11-24 UTC): draft a portable task context and skills contract

Record the proposed contract for the P1 roadmap item in
[Spec 003](../specs/003-task-context-and-skills.md). Teams keep their own spec
formats and procedures. A versioned, declarative catalog can refer to local
files or materialized exports from another system. Preview and local search
have no model cost. The proposed factory-managed delivery path binds a run to
the reviewed context. This decision commissions the draft. Design approval,
implementation and acceptance evidence are separate milestones.

For work tracked across product and engineering tools, let the project's exporter own record types,
field choices and relationship mappings. It emits ordinary v1 sources and a bounded request for one
ticket. This preserves team terminology and upstream citations while keeping credentials and tracker
synchronization outside the runtime. Qualify this boundary with both Aha!–Jira mapping patterns, a
custom Jira type and a Linear example in [Spec 003](../specs/003-task-context-and-skills.md#work-item-mappings).

Prioritize one usable, digest-bound Codex handoff before expanding retrieval. Qualify generated
Markdown catalogs on the factory's lessons and decisions, and measure developer outcomes with a
paired golden task. Bind optional skill audiences to the launcher's actual role. Preserve private loop
storage and native skill ownership. The next bounded loop integration can reuse the delivery contract;
the separate memory proposal owns writing, superseding and exporting reviewed records.

Draft refinement, 2026-11-25 UTC. A work order can pass through several roles before a reviewer
sees its PR. Spec 003 must let the reviewer trace each role's context to its own invocation,
including an unconfirmed delivery. Keep task approval, test results and permission to publish
separate from that evidence. Propose one bounded work order through to a draft PR as the first
[graph-engineering pilot](FEATURE_ROADMAP.md#work-order-pilot). Its controller can reuse the budget
and loop contracts. Spec 003 can earn acceptance using independent managed invocations.

## Decision 184 (2026-11-25 UTC): surface reachable Go advisories early in qualification

Five completed Go qualification runs on PR #193 reported the same reachable advisory through the
review client's proxy configuration. Use the first patched `golang.org/x/net` release, v0.57.0,
and its required module versions. Run the existing pinned vulnerability scanner once per source
qualification, after input validation and before vet, race tests, build and lint. A new advisory can
affect an unchanged module graph. A documentation-only diff must still receive a fresh scan.
[Go advisory](https://pkg.go.dev/vuln/GO-2026-5026) · [Linux and macOS qualification](https://github.com/anoop2811/software-factory-template/actions/runs/45678749638)

During local race-enabled package qualification, the captured-PATH test reached its one-second
deadline while checking the probe's working directory. Exercise this success case with the
documented ten-second Git probe allowance. Separate cancellation tests cover early termination.
[Loop probe contract](adr/0073-go-loop-fingerprint-foundation.md#private-resource-qualification)

The first downstream run with the patched dependencies exposed a stale test fixture. Pair current
Go source with its current `go.mod` and `go.sum` when overlaying it on historical scaffold data.
For tests that actually build historical binaries, provision the modules from each fixture's
immutable revision before running acceptance. Keep those locks in a temporary directory, check
their contents after download, and preserve the historical compiler assignments and offline probes.
The shipping runtime continues to build and scan with its own locks.
[Cold-cache source failure](https://github.com/anoop2811/software-factory-template/actions/runs/45683204871/job/139451292848)

One macOS historical loop run reported an unexpected role sequence without recording the sequence
or the reason the controller stopped. Eighty isolated repetitions on macOS did not reproduce it.
Keep the frozen controller and the single-attempt contract. Require exit 2, the attempt-limit
checkpoint, one failed check, the expected roles and the preserved edit. On failure, record
the observed state and a reason category while keeping prompt and subprocess text out of CI logs.
[Historical loop run](https://github.com/anoop2811/software-factory-template/actions/runs/45685414009/job/139456594923)

## Decision 185 (2026-11-26 UTC): deliver explicit whole-file context preview first

Implement [Spec 003](../specs/003-task-context-and-skills.md#8-api-contract) in independently
reviewable changes. The first exposes `factory context preview --file PATH` with repeatable files,
human or JSON output, and an optional `--max-bytes`. Read the selected worktree locally and produce
the same v1 consent digest that a file-only request will produce. Retain selection order in the
request, and include identical files once in the payload. Use Go's standard RFC 8785 canonicalizer.

Use a 32 KiB default and a 1 MiB maximum for the canonical payload. Bound raw input separately to
1 MiB per file, 4 MiB across distinct files, and 128 selections including repeats. Limit failure
diagnostics to 1 KiB including the newline. Apply the worktree privacy and file-identity rules to
the first public reader. A blocked selection emits no partial preview.

The next boundaries are file-only request documents with line ranges, then explicitly selected
catalog skills with role checks. The 20% milestone requires all three changes and their acceptance
evidence. Managed harness delivery follows separately.

## Decision 186 (2026-12-03 UTC): preview saved file selections and line ranges

Continue [Spec 003](../specs/003-task-context-and-skills.md#7-data-model) with
`context preview --request PATH`. Read the versioned JSON document under the same Git
eligibility, text and file-identity rules as a selected source. Bound the document to
1 MiB and the selected source files to the existing 4 MiB aggregate. The document owns
its byte cap. Refuse an explicit CLI cap or file selection alongside it.

Normalize both input forms to one request, preserving selection order, explicit line
ranges and any declared factory role in the digest. A citation hashes the full file
even when the selected text covers a single line. Catalogs with entries, named
selections and search require later slices. Track proposed MCP sync, agentgateway
and kagent work in the [capability roadmap](FEATURE_ROADMAP.md#mcp-and-tool-follow-ups)
after the current spec.

## Decision 187 (2026-12-04 UTC): preview explicitly selected catalog skills

Complete the first [Spec 003 acceptance milestone](../specs/003-task-context-and-skills.md#12-success-metrics)
through the existing saved-request command. Resolve each `skill` by its case-sensitive
qualified ID. Check the declared audience against the request role before opening
selected bodies. Read only explicitly selected files and procedures, preserving front
matter, literal commands and original line endings. Manual handoff uses the printed
citations and distinguishes source evidence from procedures subject to the user's task.

Read up to 128 explicitly named local catalogs with at most 1,024 entries across them.
Use the same Git eligibility and file-identity checks as for selected sources. Allow
1 MiB per catalog and 4 MiB in total for catalog files, separately from source bytes.
Validate declaration shape and uniqueness across the loaded catalogs. The consent
digest binds each selected declaration once, with its qualified ID, sorted by ID.
Keep separate payload items for source evidence and procedure text, and merge
citations for skill aliases selecting the same path and range.

The next milestone binds delivery to a Codex budget run. Skill discovery, catalog
generation, named source selection and search belong to the later catalog milestone.

## Decision 188 (2026-12-05 UTC): bind a budgeted Codex run to an approved context preview

Accept `--context-request` and `--expect-context` together on `budget run`.
The [40% milestone](../specs/003-task-context-and-skills.md#12-success-metrics)
covers Codex. Use the ordinary preview reader in the same physical worktree as
the budget run. After read-only budget admission, match the requested role and
preview digest before native preflight or reservation. Retain the canonical
payload in memory, append it once after the task and fixed evidence guidance,
and pass the complete task through the existing native role framing and byte limit.
Recheck the checkout identity across native preflight, admission and PID
publication before releasing stdin.

On reservation, add only `context_digest`, `context_payload_bytes` and
`context_delivery` to that run's ledger row. Start at `unconfirmed`. Finalization
may record `written` only on observing a successful write of the complete native
input to the child's pipe. An exited child, including one returning success,
does not establish a complete write. An interrupted parent leaves conservative
evidence. Existing runs without context retain their input and record format.

## Decision 189 (2026-12-05 UTC): inspect local catalogs before selecting context

Add two offline commands from [Spec 003 §8](../specs/003-task-context-and-skills.md#8-api-contract).
Both take one or more explicit, repeatable `--catalog` paths. Use the preview
decoder and its shared limits, duplicate checks and worktree rules. Publish
output only once all inputs for that operation have passed.

`context skills` prints qualified IDs in bytewise order, with description,
scope (default `.`), declared body path and allowed roles (default all). Read
only catalog metadata. Bound the complete printable listing at 4 MiB, including
escaped characters and repeated namespace prefixes. An empty listing succeeds.

`context validate` checks every declaration and reads each distinct source
file under the existing per-file and 4 MiB total source limits. Check inclusive
ranges and compare any pin to the SHA-256 of the exact excerpt, preserving line
endings. Keep the number of simultaneously open files bounded for large catalogs.
Skill instructions load only on explicit selection. Summary bindings are checked
when summary selection is implemented. Report a stale pin by qualified ID.
Neither command reserves a budget or contacts a harness. Catalog inspection is
one part of the 60% milestone. Merged implementation stands at 40%.

## Decision 190 (2026-12-06 UTC): preview original sources by qualified catalog ID

Accept `{"source":"namespace:id"}` in a saved context request. Resolve the
original source from the explicitly named local catalogs. A named source takes
its path and inclusive range from its declaration. Verify its optional range
pin against the exact excerpt bytes through the same rule as catalog validation.
Return the qualified ID, worktree path, resolved range, full-file SHA-256 and
any declared upstream reference and revision with the excerpt as source evidence.

Follow [Spec 003 §7](../specs/003-task-context-and-skills.md#7-data-model).
Keep request and citation order, retain the direct-file citation and each
distinct named citation when they select the same source extent, and apply the
payload cap after accounting for those citations. Bind the complete selected
declaration, including any supplied summary metadata, into the preview digest.
Require deferred summary line numbers to fit the exact integer range for
[I-JSON interchange](https://www.rfc-editor.org/rfc/rfc7493#section-2.2) so
canonicalization cannot round distinct line numbers to the same digest input.
The original is the default. An explicit `use_summary: false` normalizes to
the default. Requesting a summary waits for the separately specified summary
milestone. Read only selected bodies. The existing Codex budget run reuses this
preview and checks consent before reservation. Search and live tracker access
are outside this change.

## Decision 191 (2026-12-06 UTC): generate source catalogs from Markdown headings

Let teams index existing Markdown by passing a namespace, a heading level and
explicit worktree-relative paths. Follow [Spec 003 §7](../specs/003-task-context-and-skills.md#markdown-catalog-producer).
Use [goldmark v2.1.16](https://github.com/yuin/goldmark/releases/tag/v2.1.16),
released November 11 under the [MIT license](https://github.com/yuin/goldmark/blob/v2.1.16/LICENSE),
to recognize CommonMark block structure. Use original bytes for titles and
range hashes. A root ATX or Setext heading of equal or higher rank closes a
section. Only an ATX heading at the requested level creates an entry. A selected
empty title fails because a v1 catalog requires a nonempty description.

Reuse the context reader's file eligibility, 1 MiB per-file limit and 4 MiB
aggregate limit. Accept up to 1,024 distinct explicit paths and 1,024 entries.
Reject duplicate normalized paths. Emit the complete canonical catalog only
after it fits the reader's 1 MiB limit and every source passes. On duplicate
titles report both lines so the author can rename one heading or write a v1
catalog by hand with distinct IDs. Keep the existing duplicate-path diagnostic
for catalog validation and saved requests. The files and the catalog stay local.
Ranked retrieval and the measurement of query results belong to the next part
of the 60% milestone.

## Decision 192 (2026-12-06 UTC): search scoped local catalog sources in saved requests

Implement [Spec 003 FR5 and FR6](../specs/003-task-context-and-skills.md#fr5)
at the existing preview and consent boundaries. Rank in-scope sources by the
number of distinct query words matched in their qualified ID, description and
tags. Break ties by qualified ID. Use Unicode letters and digits and simple
case folding. Match the consuming directory by path component. The default
scope is the worktree root. Preserve the exact query in the consent digest.

Admit required material first. Inspect at most 64 matching source declarations
per request, including explicit matches. Refuse broader queries before reading
candidate bodies, and bound the total qualified candidate ID bytes to 4 MiB.
Use tracked files for optional material, preserving the existing explicit-file
policy. Charge source reads once per path against the existing 4 MiB allowance.
Show each optional admission or omission with its rank, qualified ID and reason.
An explicitly selected ID keeps its existing representation and reason.
Retain additional citations only when they fit the exact canonical payload cap.
Report an empty search in preview and block empty managed delivery before reservation.
Local search requires no service or model calls.

## Decision 193 (2026-12-09 UTC): publish offline schemas for context producers

Ship standalone request and catalog schemas in the source tree, as specified
in [Spec 003 §8](../specs/003-task-context-and-skills.md#8-api-contract).
Use [JSON Schema Draft 2020-12](https://json-schema.org/draft/2020-12).
Each file resolves its references internally so an exporter or editor can
load just the schema it needs. The schemas describe the v1 interchange,
including summary declarations. The current CLI can deliver original sources;
requesting a summary remains a later milestone.

Check field names, types, selector variants, array counts and numeric limits
offline. Use the factory CLI for worktree eligibility, ordered ranges, resolved
IDs, content pins, role compatibility and canonical payload size. Exercise a
real request and catalog together as well as structurally invalid examples.
Use the [Apache-2.0 Go validator v6.0.3](https://github.com/santhosh-tekuri/jsonschema/releases/tag/v6.0.3)
(released August 6, 2026) in the factory's acceptance suite. The production
binary and generated projects need no schema-validation dependency.


## Decision 194 (2026-12-12 UTC): export a linked Aha! feature and Jira epic offline

Implement the first [AC9 work-item profile](../specs/003-task-context-and-skills.md#work-item-mappings)
as a standalone Go example in the source distribution. The team supplies a local snapshot,
an ordered single-link mapping and the assigned ticket ID. Each mapping step names the
source instance, catalog namespace, native type and selected text field. Follow explicit
record links and preserve the upstream revision in each citation. Emit one pinned excerpt
per selected record, two ordinary catalogs and a request. Publish into a fresh
`exports/` directory and refuse an existing destination. Keep tracker dependencies
and credentials outside the factory CLI.

Track BMAD planning and a read-only story handoff as optional follow-ups to the current
tracker examples. Evaluate them against existing scope, budget and provenance controls.

## Decision 195 (2026-12-12 UTC): patch current builds while preserving historical compiler evidence

Build current factory artifacts with Go 1.27.5 and use x/net v0.64.0 in the
review client. Migration qualification retains the original Go 1.27.3 and
1.27.4 compilers for their respective predecessors. The advisory, affected
jobs and compiler checks are recorded in [ADR 0157](adr/0157-go-compiler-security-patch.md).

## Decision 196 (2026-12-12 UTC): export a Jira story and its direct Aha! counterpart

For the second [AC9 profile](../specs/003-task-context-and-skills.md#work-item-mappings),
let a link step name an earlier selection using a one-based `from_step`. The default
remains the preceding selection. The assigned ticket supplies both its direct
Feature link and its parent Epic link. The Epic supplies its own Aha! counterpart.
Match the assigned Jira record's stable `type_id` in the configured instance and keep the snapshot's
native display label in the excerpt. Existing profiles can continue matching by
label. All links in this example are required and resolved by instance and record ID.

## Decision 197 (2026-12-12 UTC): preview a Linear issue with optional project context

Use the existing [offline tracker exporter](../examples/context/tracker-export/README.md)
for the third [AC9 profile](../specs/003-task-context-and-skills.md#work-item-mappings).
Select the assigned Issue, then its Project and the Project's Initiative when linked.
A profile may mark a link step `optional: true`. A missing link or an empty target
list skips that step and its descendants. Independent steps retain their declared
one-based `from_step` positions. A present link still requires one eligible target
in the configured instance. The assigned ticket is always required.

## Decision 198 (2026-12-13 UTC): qualify context retrieval on the factory corpus

Use the merged Linear profile revision `5af8ceffc2035b2469867d64e48d870c9f2ac0da`
as the immutable corpus for [Spec 003 AC10](../specs/003-task-context-and-skills.md#markdown-catalog-producer).
Run the candidate CLI in a disposable Git checkout. Generate separate catalogs for
level-one lesson headings and level-two decisions. Search both catalogs together
with a 4,096-byte payload cap. Check the citations for lesson 001 and Decision 47,
then move a section and require fresh evidence before it can be selected again.
Keep the generated catalogs and edited sources inside the disposable checkout.

At that revision, the CLI generated 188 lesson entries and 192 decision entries.
Reversing the lesson arguments produced byte-identical output. The one-file
decision catalog also reproduced byte for byte. Searching both catalogs yielded
the following results, with the expected passage ranked first in each case.

| Query | Included, in order | Payload bytes | Candidates omitted for `byte_limit` |
|---|---|---:|---|
| Verification Contract | [Lesson 001](https://github.com/anoop2811/software-factory-template/blob/5af8ceffc2035b2469867d64e48d870c9f2ac0da/memory/lessons/001-verification-contract.md#L1-L29), lesson 037 | 3,754 | Decisions 110, 53, 47, 183 and lessons 007, 034, 115 |
| bounded repair loops | [Decision 47](https://github.com/anoop2811/software-factory-template/blob/5af8ceffc2035b2469867d64e48d870c9f2ac0da/docs/DECISION_LOG.md#L1712-L1762) | 3,578 | Decisions 75, 103, 74, 99, 66, 65 and lessons 007, 032 |

Prepending one blank line to lesson 001 left the old range in bounds. Catalog
validation and required preview exited 2 with `stale range pin`. Optional search
omitted the lesson with `stale_range`. Regeneration restored its original ID
and passage at lines 2–30. The regenerated entry kept the passage hash.
Its preview citation carried the new whole-file hash, and the consent digest changed.

To repeat the rehearsal from a source checkout containing the pinned commit, run
`go test -race -count=1 -v ./acceptance -ginkgo.focus='Factory context corpus rehearsal' -ginkgo.fail-on-empty`.

## Decision 199 (2026-12-14 UTC): deliver approved task context through Claude Code

Extend the existing managed `budget run` path to Claude Code. Use the same
preview digest, role check, evidence framing, reservation order and delivery
receipt as Codex. Pass the approved bytes once on standard input. The Claude
adapter continues to select the role with `--agent` and its existing permission
mode. Apply the factory's [16 MiB native input limit](adr/0068-go-native-harness-execution.md)
to the complete framed task before reserving an attempt.

Qualify the boundary with a recording CLI and synthetic responses, including
refusals before launch. Count Claude as the second of three managed adapters
when those checks pass. OpenCode remains the final adapter for the
[80% milestone](../specs/003-task-context-and-skills.md#12-success-metrics).

## Decision 200 (2026-12-14 UTC): use the source-preview allowance for installed upgrade admission

The [macOS qualification run](https://github.com/anoop2811/software-factory-template/actions/runs/49219141517/job/151419277202)
reported both source revisions, then the test watchdog killed the installed
upgrade preview after 93.3 seconds. The test had yet to acquire its competing
reader lease. The log does not identify which preparation step consumed the time.

Use the [existing 120-second preview allowance](adr/0152-phase-bounded-local-recovery-qualification.md#phase-policy)
for this two-image dry run and record its elapsed time. Invoke the adopter's
installed `factory` executable for this case. The later lease, publication and
pending-barrier checks keep their existing deadlines and assertions.

## Decision 201 (2026-12-14 UTC): deliver approved task context through OpenCode

Use the existing OpenCode budget adapter to deliver approved context on standard
input. Preserve the selected root agent and its permissions. The budget runner
checks the requested role and preview digest, frames the approved bytes once,
and checks the total input size before reserving an attempt. Record whether
the complete frame reached the native input pipe.

Before admission, inspect the installed version and the requested agent as
structured JSON with empty input in the run's worktree. Accept a stable 1.x CLI
and a matching agent name in primary or all mode. OpenCode 1.18.23 can otherwise fall back to its
default agent. OpenCode 2.5.1 can reuse a running service, and even its
standalone service starts in a separate process session. Managed context on
2.x needs a way to confirm the lifetime of the service receiving the material.
The manual preview handoff remains available. See the tagged
[v1 role selection](https://github.com/anomalyco/opencode/blob/v1.18.23/packages/opencode/src/cli/cmd/run.ts#L595-L618)
and [v2 standalone launch](https://github.com/anomalyco/opencode/blob/v2.5.1/packages/cli-rs/crates/service/src/standalone.rs#L44-L73).

Qualify OpenCode alongside Claude Code and Codex with the same recording-CLI
cases for framing, consent, roles, budgets, the 16 MiB factory input limit and
early pipe closure. This is the [80% milestone](../specs/003-task-context-and-skills.md#12-success-metrics).

## Decision 202 (2026-12-17 UTC): select source-bound summaries in managed context

Honor `use_summary: true` on a named source. Check the current qualified ID,
path, resolved line range, full-file SHA-256 and optional upstream reference
and revision against the producer's `summary.for`. Include the original
citation and the summary file's own citation with the summary text. The same
file checks and shared read allowance apply to both. Reuse this preview for
budgeted delivery so a change to either input invalidates prior approval.

An explicit summary takes precedence over a search match for its ID.
Refuse conflicting explicit choices for one ID. Merge repeated representations
of the same summary file while retaining the distinct original citations.
Original selection and search alone continue to use the original excerpt.
This implements [FR9](../specs/003-task-context-and-skills.md#fr9).
The 100% milestone also requires installation, adoption and evaluation evidence.

## Decision 203 (2026-12-18 UTC): exercise task context from installed adopter projects

Run the public project launcher after fresh initialization and after upgrading
a genuine v0.1.6 installation. Reuse the existing packaged adopter journeys
so CI can exercise context without building another release image. Use a Git
worktree with project-owned inputs and exercise the installed context commands
from a subdirectory. Check the opt-in budget boundary with a recording harness
and preserve the existing migration and rollback evidence.

Record a separate local upgrade rehearsal for a v0.2.1 predecessor. Identify
the selected candidate and predecessor revisions, how each was installed, and
what the commands actually observed. This qualifies the installed-entrypoint
and existing-adopter portions of the [Spec 003 milestone](../specs/003-task-context-and-skills.md#12-success-metrics).
The multi-team rehearsal and paired evaluation have separate acceptance criteria.

**Published predecessor rehearsal, 2026-12-18, darwin/arm64.** In a disposable
project, `sh install.sh init "$project" --ref v0.2.1 --pack none` used the
[published v0.2.1 bootstrap](https://github.com/anoop2811/software-factory-template/releases/tag/v0.2.1).
The installed descriptor identified revision `b642fde6e1581d6818ac759b6108f501bc83efb8`.
The project launcher returned `unknown command 'context'` before upgrade.

Built an installation archive from clean revision `2286aca89aec82a3a523dd4860b0c10810df655e`
with `go run ./cmd/factory-package --source "$source" --revision "$revision" --target darwin/arm64 --output "$bundle" --installation`.
Ran `factory upgrade --installation` from the adopter worktree with the local
candidate archive and the original published predecessor archive, release
attestation and independently fetched GitHub trust roots. The dry run returned
zero conflicts and blockers. Applying its digest with `--confirm` and
`--quiescent` selected the candidate revision and retained one recovery set.

From the adopter's `team/` directory, `../factory context preview --file docs/refund.txt --json`
returned 206 payload bytes and digest `328b03ac859bc1c82a7ced94101057820f98ffa00b695520c12986eee954e988`
for `Refund` followed by LF. `shasum -a 256 -c` reported `docs/refund.txt: OK`
and `factory.yaml: OK`. Comparing `./factory budget report --json` from before
and after the upgrade with `cmp` exited 0. Both reports were 162 bytes and
contained zero runs, as expected for this project with budgeting disabled.
This observation covers one Apple Silicon installation of the development build.

**Packaged acceptance fixtures.** On darwin/arm64, the focused Ginkgo run
(`-ginkgo.focus='integrated adopter rehearsal'`) reported `2 Passed | 0 Failed`.
For the legacy journey, the fixture materialized v0.1.6 revision
`b71ecc32e07ecd87eb330ba8e497c86612f92acd` and ran its original
`bash scripts/factory-init.sh "$project" --pack none`. Both journeys used a
candidate packaged from fixture revision `a9270c42c103da60ac4b4e40cca0dd3caf9f968b`
with recording release and attestation services. The same reviewer request delivered 496 bytes with digest
`095510d5358b4432421ba740161589c4e5f33147f6c179c034a9f1efc5384fed` on each.
An edit to the selected skill blocked the recording Claude executable before a
budget record was created. Restoring the skill allowed delivery. A subsequent
run without context flags received only the adopter's original prompt. The
v0.1.6 journey also checked the four adopter-owned input files after rollback.

## Decision 204 (2026-12-18 UTC): rehearse a shared context selection across teams and harnesses

Use a disposable Git monorepo to exercise the cross-team handoff in
[Spec 003 §12](../specs/003-task-context-and-skills.md#12-success-metrics).
Give each team a different refund requirement under the same local catalog ID.
Select one team's requirement, a shared contract and a reviewer skill, then
carry one approved request and digest across the three recording harnesses.
Count the operator commands needed to switch harnesses after the first delivery
and compare the adopter's source material with its starting Git snapshot.
Keep fixture results and setup costs explicit. The paired evaluation and any
external-team pilot have separate evidence requirements.

**Internal rehearsal, 2026-12-18, darwin/arm64.** Built the CLI with
`go build -o "$demo/factory" ./cmd/factory` at factory revision
`322d3e59c7f9dfd6a991502468eeaaf6c6cf14a0`. The [example and commands](../examples/context/multi-team/README.md)
use the same eight project files as the disposable adopter tree
`3817bc3c028713ad4a5863e02992e74cf685609b`. In the rehearsal repository,
commit `d4e4abc7aaf365db8e5f6c0053fc77230c8860e0` recorded the four existing
source files. Commit `23ac88243b52bd5816880c6d961b279db69003ef` added the two
catalogs, request and task prompt. Comparing the four sources with their first
commit using `git diff --exit-code` exited 0 after the handoffs.

`context preview --request review.json --json` produced 1,082 payload bytes and
digest `36b5ca7389551e887aa64024f256194f813a4060e6b7e04d40c90631152d2c7f`.
It cited the Payments feature, the shared schema and the reviewer skill. A
control request selecting only `storefront:refund` returned a single 336-byte
payload citing `storefront/refund.md`. The Payments preview excluded that file.

The CLI ran with a private executable search path containing Git and recording
adapters. Keeping the `reviewer` role, task, request and digest fixed, the
operator switched from Codex to Claude Code with one further `budget run`
and to OpenCode with one more. All three captured inputs contained the approved
payload once. `budget report --session team-handoff --json` returned distinct
run IDs, each with delivery `written` and the approved digest. These are
internal fixture observations. Independent adopter usability and live model
quality are unmeasured.

The automated rehearsal snapshots the same final sample tree in one commit.
Its disposable budget configuration, control request and runtime receipts are
outside that tree.

## Decision 205 (2026-12-19 UTC): score an offline context pair using the golden-task runner

Run one refund task twice through the existing golden scorer's custom-runner
interface, in fresh Git worktrees with equivalent budgets. Both arms use the
same task, oracle, role, model and offline harness. Only the treatment sends an
approved context request. A separate disabled-budget control must launch zero
harness processes and contributes to neither arm's score.

Keep this source experiment outside the default golden tasks and baselines.
Publish a reproducible comparison with its input identities and receipts. A
mock can establish admission, delivery and scoring mechanics; live comparison
remains unmeasured. [Spec 003 success metrics](../specs/003-task-context-and-skills.md#12-success-metrics)

The [first experiment revision](https://github.com/anoop2811/software-factory-template/tree/c5bdddd3643b8a1cf226f99b11955007b5877e26/eval/experiments/context-pair)
ran twice on macOS arm64 with factory sources from
`92442252e232ba57320344a25fd2b11fd93d587c` and experiment task tree
`a226fd473463d663d24b1fca0c8a385c2bd87895`. Both reports had comparison ID
`54c8a7aad1525f204804fdeb21bac64d31faa663cacf96a7c876c8788f24ed1b`.
That ID covers the factory executable, runner, client, inputs and limits for
this build. The baseline passed 0/1 and the treatment passed 1/1. At $100
the submitted answers were `manual` and `automatic`, respectively. The
excerpt was 70 bytes, with 265 bytes in the serialized payload. The disabled
control returned 2 with zero client starts, probes or scored attempts.

Each invocation now reserves a new external receipt directory before running
Git or the factory. A repeated path leaves the first attempt's evidence intact.
Changes to the fixture yield a new comparison ID. The [reproduction command](../eval/experiments/context-pair/README.md#reproduce-the-comparison) prints the ID for the current build.

Together with the installed and multi-team rehearsals, this passes the fifth
of the five source milestones in the approved spec. The source roadmap reaches
100% on merge. Release and live model quality have separate evidence.

## Decision 206 (2026-12-20 UTC): release task context and skills as v0.3.0

Package the five accepted [Spec 003 milestones](../specs/003-task-context-and-skills.md#12-success-metrics)
in the next minor release. The installer and Go controller select v0.3.0.
Keep v0.2.0 as the minimum stable Go target and preserve historical release
tags and evidence. Update the homepage, packaged README and CLI guide together.
Describe local catalog search, role-scoped skills, source-bound summaries and
digest-checked delivery. The shipped CLI reads local data. Tracker exporters,
schemas and the offline experiment are available in the tagged source.

Use the reviewed release revision for the published GitHub Release. Keep
v0.2.1 as Latest through signing and four-target qualification. Exercise a
signed v0.2.1 project upgrade with a project-owned file and a local context
preview before promoting v0.3.0. Tag the human-reviewed revision while the
cutover PR is open. Merge its website and installer defaults only after the
published assets pass qualification and the signed upgrade rehearsal.
The offline paired result measures delivery and
scoring; it supplies no live model quality estimate.

### Published v0.3.0 evidence

On 2026-12-20 UTC, [run 50665633943](https://github.com/anoop2811/software-factory-template/actions/runs/50665633943)
passed five scenarios on each of Ubuntu 24.04.5 LTS and macOS 15.8.3, on both
amd64 and arm64. Use these [platform reports](https://github.com/anoop2811/software-factory-template/releases/download/v0.3.0/factory-qualification-v0.3.0-50665633943.tar.gz)
for the homepage matrix. The [separate macOS arm64 rehearsal](https://github.com/anoop2811/software-factory-template/releases/tag/v0.3.0)
covered a fresh Go project and a signed v0.2.1 upgrade. The 103-file pilot
belongs to v0.2.0. Keep each release's claims with its own evidence.

## Decision 207 (2026-12-20 UTC): inspect managed activity in a local Factory Console

Anoop requested a task-first view of the work shared by multiple coding
harnesses. After v0.3.0, start with read-only observation of the existing
budget and loop stores. [Spec 004](../specs/004-factory-console.md) adopts
the proposal's separation of local observations, human handoff and remote
readiness. The downloaded verified-changes draft used a provisional number.
Its independent check plans and remote policy decisions remain separate work.

Serve embedded assets on a temporary loopback port only while the user runs
`factory ui`. Print a private per-launch URL. Require its capability and exact
host on every request. Read validated local metadata on demand, never a raw
ledger, shell transcript, command, prompt or answer. Allow no mutations,
outbound services, background installation or model calls. A checkpoint is
a recorded state, not a process probe or a decision to merge. Keep the
existing metrics report, CLI admission, state formats and upgrade paths.

After the first walkthrough, lead with the recommended action, reason and
inspection command. Let developers switch between session and harness
swimlanes and choose a light or dark appearance. Copy only commands built
from validated identifiers. Keep execution in the user's terminal.

If one history becomes unreadable, warn across the board. Keep the other
history's classifications and inspection commands usable. Show partial
coverage on cards without inferring failure from missing information.

Keep the selected task during search, but hide its inspection action when
the task is filtered out. A developer looking at one result should never
be offered a command for a different, invisible task. Clearing the query
restores the prior selection unless the developer chose another card.

After the walkthrough, keep the board and selected task together. Separate
immediate decisions from a Usage view of local history. Count invocations
independently from tasks and manual checks. Show elapsed agent time, outcomes,
repeat attempts within a role, reported input and output tokens and estimate
coverage. Never add loop time to invocation time, count a role change as a
retry, infer spend from tokens or treat a finished invocation as a passed test.
Use only the existing snapshot. No analytics collector or third-party runtime.

## Decision 208 (2026-12-20 UTC): opt in to local SQLite usage history

The maintainer requested durable telemetry without changing budget admission,
recovery or loop state. Extend [Spec 004](../specs/004-factory-console.md)
with `factory ui --history`. Keep plain `ui` non-creating. The optional recorder
imports validated ended invocations at startup and periodically while serving.
HTTP requests only read the latest result. A recorder failure leaves the live
view and command execution independent. No provider, account or daemon.

Use one row per invocation ID digest, retaining 90 UTC start dates including
today. Exclude prompts, paths, task and session IDs, raw invocation IDs,
context contents and model names. Preserve missing estimates as NULL.
The daily report includes time, outcomes and cost coverage. It is independent
of the live ledger totals and never authorizes a run.

Use the [Go SQLite driver v0.39.0](https://github.com/ncruces/go-sqlite3/releases/tag/v0.39.0)
(released 2026-12-09, MIT) with its [memory VFS](https://pkg.go.dev/github.com/ncruces/go-sqlite3/vfs/memdb).
The SQL engine operates on a bounded private snapshot, never on a path from
the checkout. Use the existing statefile lock and atomic publication for
the SQLite image. Keep the compiler-free installation and CGO-free build.
Check exact dependency notices before distribution. See the [SQLite safety
guidance](https://sqlite.org/security.html) for handling untrusted files.

The console rehearsal exposed a configuration leak in the development
self-test. A manual check inherits this repository's enabled review lane.
The historical pending-work fixture tests its own legacy file, so clear the
three competing caller values only inside that fixture's child process.
Preserve normal caller precedence and both positive and negative assertions.

## Decision 209 (2026-12-21 UTC) — make local usage history the default and show check evidence

The maintainer requested useful history even when the console is closed.
This supersedes Decision 208's opt-in and collection schedule. After a budget
run or bounded loop returns a record, make a time-limited best-effort import
outside the controller. Keep the console's periodic reconciliation, including
for older ledgers. Never change the command result or write on a browser GET.
Retain the read-only browser boundary. Use 90 UTC dates by default, allow
1–365 via FACTORY_HISTORY_DAYS, and disable SQLite for zero or invalid settings.
The console's --no-history applies to that process. Keep --history compatible.
Retain only standard token counts with independent coverage alongside the
previous usage fields. Preserve existing local histories across this change.

The status command cannot recover discarded check output. Expose recent
check outcomes, exit codes and durations from the checkpoint. Recognize a
small set of failure signals at capture time and store only fixed categories.
Withhold arbitrary output, paths and command strings because even short
excerpts can contain credentials. Never infer a missing cause or repeat a
check to reconstruct it. See [Spec 004](../specs/004-factory-console.md).

### Decision 209 clarification (2026-12-21 UTC)

During review of #217, separate the first SQLite sync from serving the
live board. A held writer lock must not hide the URL or block access to
checkpoints. Show pending, unavailable and stale data explicitly. Publish
a schema upgrade even when there are no rows to copy. Keep numeric validation
at the ledger boundary and bind validated measurements as SQLite numbers.

### Decision 209 clarification on partial evidence (2026-12-21 UTC)

Keep each recognized check even when individual measurements are missing.
Display a negative native exit code as its signal number. A supervisor timeout
establishes a deadline without matching any output. Preserve the original
checkpoint representation and apply these rules in the console projection.

## Decision 210 (2026-12-21 UTC) — run ordinary installer checks with default initialization

PR #217's [macOS base job](https://github.com/anoop2811/software-factory-template/actions/runs/50731066187/job/156546884806)
hit the 25-minute suite limit with one worker waiting for its peer. The
incomplete report does not identify a failing assertion. In [the preceding
successful run](https://github.com/anoop2811/software-factory-template/actions/runs/50721390707),
macOS base took 1,410 seconds. The ordinary installer family accounted for
315 combined worker-seconds. The current macOS default-init job took 5m36s.

Move the whole authenticated ordinary installer family, including its watcher
and cancellation cases, to default-init on both platforms. Use the same
anchored expression for selection and base exclusion in local and prepared
runs. Preserve all 3,600 identities across the existing 16 partitions, with
3,179 in base and 28 in default-init. Keep race checks, worker limits and
deadlines unchanged. This updates the placement described in
[ADR 0124](adr/0124-ordinary-authenticated-go-installer-bootstrap.md).

## Decision 211 (2026-12-21 UTC) — keep OpenCode dependency installation out of factory setup

A clean lockfile audit of the v0.3.0 OpenCode manifest on 2026-12-21
reported three high and three critical findings. Repeating the audit with
the plugin pinned to 1.18.23 and 1.19.6 produced the same counts. These
are dependency findings. They do not establish reachability in the hook.

Authenticated and local Go initializers must install the hook without
calling npm, writing an OpenCode package manifest, or replacing an existing
one. Keep the tracked private, dependency-free source manifest for the
copy-inventory proof and older readers. The frozen source compatibility
component retains its original contract. This supersedes the selected
runtime npm step in Decision 113 (see the npm boundary above) and keeps the installed
gate proof mandatory. No change to application pack tools or CI commands.

Use only runtime built-ins and local types in the adapter. Preserve the
shared denial script and role mapping. Upgrades retain project-owned files,
including manifests and locks. Document how to retire the old dependency
after reviewing local customizations. Do not remove arbitrary packages or
run a package manager on upgrade.

OpenCode can independently install its own SDK on startup. The [1.18.23
loader](https://github.com/anomalyco/opencode/blob/v1.18.23/packages/opencode/src/config/config.ts#L438-L450)
requests its version of the plugin, and the [package manager](https://github.com/anomalyco/opencode/blob/v1.18.23/packages/core/src/npm.ts#L139-L189)
checks project dependencies. Removing the factory's install step does
not remediate packages managed by that client.

Preserve an existing `.opencode/.gitignore` byte for byte during Go
initialization so local rules for private files survive. Seed the template
ignore file only when absent. Check the private, dependency-free source
manifest against the committed snapshot, since a running client can
rewrite the working copy.

## Decision 212 (2026-12-21 UTC) — qualify setup and reject inconclusive OpenCode checks

The first packaged setup preview with Decision 211 refused its own workflow.
Keep the historical initializer recipes and qualify one additional complete
generation, the lock-aware recipe with exactly the reviewed command, plan
and boundary files changed together. The renderer is identical. Reject mixed
generations and unknown files as before. See docs/adr/0147-installed-ci-migration-preview.md:63.

A cold source run on 2026-12-21 returned SIGTERM at 5004 ms after the
shared script had already printed DENIED. The adapter treated that as success.
Under specs/001-go-runtime-conversion.md:333, explicitly correct that behavior.
For OpenCode implementer edits and writes, only a successful check permits
the edit. Exit 2 remains a policy denial. A missing script, timeout, signal
or other failure blocks with a distinct diagnostic. Keep the existing behavior
for other roles. Never parse stderr for authorization. Exercise the actual
adapter with a controlled script in template CI, without installing npm
packages or calling a model. This supersedes the OpenCode implementer
fail-open exception in the hooks guide.

[OpenCode 1.18.23 hook definitions](https://github.com/anomalyco/opencode/blob/v1.18.23/packages/plugin/src/index.ts#L234-L278)
checked on 2026-12-21 place the agent on chat messages, arguments on the
before callback's output and on the after callback's input.

## Decision 213 (2026-12-21 UTC) — start repository reviews from trusted Template CI requests

GitHub blocked the [automatic review of PR 219](https://github.com/anoop2811/software-factory-template/actions/runs/50850189577)
before job startup. Preserve the public repository's event policy. For this
repository only, use the default branch's `workflow_run` listener on the
first request for Template CI, plus the existing manual PR dispatch on the
default branch. Do not wait for CI completion or charge for CI reruns.
The generated review lane has no guaranteed Template CI workflow and keeps
its separate contract. This changes the repository trigger in ADR-0052.

A one-minute resolver with only pull-request read access checks the event,
workflow path, repository and attempt before any privileged work. Treat
branch names as data. Resolve one open PR via the API, checking the same
repository on both sides, default target, valid base SHA and exact
triggering branch and head. The [PR 219 run](https://github.com/anoop2811/software-factory-template/actions/runs/50850197401)
returned an empty pull_requests list when inspected after merge. Do not
depend on that list, artifacts, logs, caches or code from the upstream job.
Manual dispatch must also resolve a valid open same-repository PR. Skip
ineligible automatic events. Fail closed on acquisition errors.

Pass only the PR number and the two PR SHAs to the review job. Scope
cancellation to an admitted PR. Check out only the trusted default branch
commit and require the Go client to recheck both SHAs. Keep the existing
provider limits, authenticated cache, coverage check and manual fallback.
Reserve 19 minutes for review within the 20-minute combined job budget.
The automatic path can only be observed after the listener lands on main.

Sources checked 2026-12-21: [GitHub workflow_run](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run),
[PR filters](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests)
and [event policy](https://docs.github.com/en/actions/reference/security/securely-using-pull_request_target#default-policy-for-pull_request_target).

Group cancellation by PR, base and head together. A late resolver for an
older revision must never cancel the newer review. Already started model
calls for different revisions can overlap and incur cost. The client checks
freshness before requesting a review and again before posting findings.
See [GitHub concurrency ordering](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency),
checked 2026-12-21.

If lookup runs but finds no eligible automatic match, record that the
review was skipped in the Actions job summary without printing PR data.
Automatic reruns remain excluded to avoid duplicate charges. Use a new
manual dispatch from the default branch for intentional retries.

Keep the trusted checkout separate from the PR comparison. Observed on
2026-12-21 through GitHub's REST API: [an open PR](https://api.github.com/repos/kubernetes/kubernetes/pulls/100600)
reported base cbe5e309 while [master](https://api.github.com/repos/kubernetes/kubernetes/commits/master)
was at 6554a3ac. Requiring equality can skip a valid review after the
default branch moves. Use the event's default-branch commit only for the
trusted reviewer and its cache namespace. Pass the validated PR base SHA
as a third data output for the Go client's exact comparison and the
PR/base/head cancellation group. Recheck both PR commits before spending
or publishing. Never use the PR comparison base for checkout.

Treat malformed API envelopes as lookup failures. Automatic lookup must
receive one array of PR objects and manual lookup one object. Only valid
list responses may report a benign no-match skip. Neither outcome grants
review access without an eligible identity.

Count the two repository admission cases in the base acceptance group.
The [source scheduling check](https://github.com/anoop2811/software-factory-template/actions/runs/50867418022/job/157007609942)
observed 3,602 cases against the old 3,600 total. Keep the exact group
counts, disjointness checks and complete coverage assertion.

## Decision 214 (2026-12-22 UTC) — preview the Console separately from the stable installer

Keep the homepage release links, installer commands, structured version and
qualification results on [v0.3.0](https://github.com/anoop2811/software-factory-template/releases/tag/v0.3.0)
until a new release passes its own checks. On 2026-12-22 UTC, GitHub's latest
release and the [tap revision](https://github.com/anoop2811/homebrew-tap/blob/7d24c0e88f3b6f13cec078d1f8e3144a2432c120/SOURCE_REVISION)
both identified v0.3.0. Explain that Homebrew installs a machine-wide CLI
and project updates still need an explicit upgrade.

Show the planned v0.4.0 [Console](../specs/004-factory-console.md) through
a self-contained example from the [installed pilot](CONSOLE_PILOT.md).
Use recorded outcomes and coverage, with no connection to a visitor's
checkout. Keep the source-only launch instructions separate from stable
setup and name the local history default before users try the preview.

Use warm ivory and ink blue across the homepage, favicon and share card.
Reserve vermilion for the primary install action and amber for highlights
on dark surfaces. Retain the editorial typography and release matrix.
Give installation, upgrade and source preview distinct
entrances. Group each setup path with its prerequisites and commands.
Keep all examples usable without JavaScript, including the pilot evidence.
Initialize optional controls independently so missing navigation or analytics
markup cannot disable setup commands.

## Decision 215 (2026-12-22 UTC) — bound two slow macOS acceptance operations separately

On the last [successful main run](https://github.com/anoop2811/software-factory-template/actions/runs/50930058582),
the macOS reports measured 88.72 seconds to produce the foreign image and
85.14 seconds to confirm an installed two-source upgrade. Both had a
90-second test deadline. In the next website PR, [foreign image setup](https://github.com/anoop2811/software-factory-template/actions/runs/50952633755/job/157298421622)
expired during compilation. The [installed confirmation](https://github.com/anoop2811/software-factory-template/actions/runs/50952633755/job/157298421499)
reported a timeout after 90.82 seconds with child exit confirmed.

Allow 120 seconds for the foreign image alone, including producer compilation
and packaging under one deadline. This narrowly supersedes the shared fixture
limit in [ADR 0151](adr/0151-reliable-ci-qualification.md). Apply the same
180-second confirmation allowance as the other [two-source upgrades](adr/0152-phase-bounded-local-recovery-qualification.md)
to the successful installed confirmation in Decision 200. Preserve the original
competing-reader refusal, pending barrier, compiler and cleanup checks. Skip launching
the packager if compilation used up the shared deadline. Keep all other
image, runtime, suite and job limits unchanged.

## Decision 216 (2026-12-22 UTC) — publish a complete verifier PID before cancellation

The [macOS bootstrap test](https://github.com/anoop2811/software-factory-template/actions/runs/50963762963/job/157334539463)
read an empty PID immediately after observing the file. Shell redirection can
create the file before the write. Have the TERM-resistant fixture publish
the PID by renaming a completed sibling file. Keep the existing readiness
and cancellation limits, exact PID parsing and child-reaping assertions.

## Decision 217 (2026-12-22 UTC) — give the public website a browser-local theme

Follow the system color scheme by default. Offer System, Light and Dark
in the masthead, including on small screens. Apply a valid override before
the first paint. Choosing System clears the override. Storage denial
must leave the selector usable for the current page. Without scripting,
CSS follows the device and the inactive picker stays hidden.

Keep the ivory and cobalt day palette. Use layered ink surfaces, pale blue
links and warm accents at night. Preserve the meaning of the Console labels
and the legibility of code, focus rings and selected platforms in both modes.
This preference is independent of analytics, the local Console and the
static social card.

## Decision 218 (2026-12-22 UTC) — release the local Factory Console as v0.4.0

Prepare v0.4.0 as the default in the installer and Go controller. Keep
v0.2.0 as the minimum stable Go target. Ship the [Console](../specs/004-factory-console.md),
local daily history and check diagnostics together. Document the 90-day
default and opt-out, and distinguish fresh OpenCode setup from upgrades
that preserve existing project hooks and dependencies.

Keep v0.3.0 as Latest and leave the public installer unchanged while this
PR is open. After CI and human review, tag the reviewed revision. Require
signed assets, all four native qualification jobs and a signed v0.3.0
upgrade, Console check and rollback before promotion and website cutover.
Keep prior qualification reports attached to their original version.
The Homebrew tap has its own review and publication step. Pin the installer
by commit and checksum in the packaged README so setup can be inspected
independently of the tap.

## Decision 219 (2026-12-22 UTC) — organize the public guide around developer tasks

For the v0.4.1 documentation work, give the website a single entry at
`/docs/`. Start with a reader's immediate choice of setup, upgrade or
diagnosis. Keep examples on the published v0.4.0 interface until a new
release qualifies. Show the command, what it changes, what to expect and
the next safe step. Keep full command contracts, security details and
operational procedures in the existing Markdown references.

Use stable section links, local search and the site's day and night themes.
Serve ordinary HTML from the existing Pages root. Allow all guides to be
read with JavaScript disabled. Keep searches in the browser. Avoid a second
publishing toolchain, analytics on searches or executable project actions.

Use the same type on the homepage and guide. Self-host the Latin DM Sans
and italic Newsreader webfonts with their SIL Open Font Licenses. Keep
system fallbacks and the local monospace stack. Use deep blue ink, cobalt
links and warm accents with distinct pale and night surfaces.

Stage the two webfonts only in the Pages output. Use fixed HTTPS URLs and
check the bytes against reviewed SHA-256 pins before including them. Keep
binary additions out of the text review lane. A temporary download outage
can fall back to system fonts. Reject a mismatched digest. Trigger the
website check for guide-only and sitemap changes too.

Keep the compact reading scale specific to the guide. Use a 1rem text base,
a 2.5rem page title (2rem on narrow screens), a single row for mobile
search and navigation when space permits, and shorter gaps between related
instructions. Keep code legible, preserve full commands and leave the
homepage type scale unchanged.

## Decision 220 (2026-12-23 UTC) — show the v0.4.0 release evidence

Link the homepage matrix and reports to the [published qualification run](https://github.com/anoop2811/software-factory-template/actions/runs/51222731292).
Each of the four native jobs passed five scenarios. Keep that matrix
separate from the [macOS arm64 rehearsal](https://github.com/anoop2811/software-factory-template/releases/tag/v0.4.0)
of a signed v0.3.0 upgrade, opening the Console and rolling back. Report
the inactive pre-push hook warning alongside the local results. Preserve
the previous release's reports at their original URLs.

### Review follow-up

Keep the checksum-checked shell examples in the README. Link to those
instructions from the site and guide, including for v0.1.6 migration.
Show project-local upgrade commands only for supported Go installations.

Treat the fonts as a pair. Stage both after both checks pass, or keep
the system stacks on a transfer failure. Newsreader's supplied italic
weight is 500. Use it on both pages without changing homepage sizes.
Let the shared focus indicator follow keyboard navigation into a guide.

Keep focus on form controls when typing slash. Move focus to the guide
heading on an explicit topic choice. Save the reading position before
switching guides so Back can restore it. Link v0.1.6 readers directly to the
migration steps. Surface a font transfer failure in Actions
as a warning annotation. Keep a digest mismatch fatal.

Scope position recovery to guide entries. Keep native scroll restoration
enabled for external links. When Back hides the focused article, return
keyboard focus to the reading area without moving the viewport.

## Decision 221 (2026-12-23 UTC) — teach adoption through one change

Give new projects, established teams keeping their CI, and developers who
want private Factory files distinct starting points. Explain where v0.4.0
writes before asking readers to run init. Use a separate clone without a
remote for local work, with a reviewed, path-limited patch for handoff.
A branch alone does not hide tracked changes. Never promise an in-place
no-write mode or a network boundary.

Carry one refund policy example from evidence through optional agent
limits, manual checking, inspection and review. Show a no-model route and
the effect of opting into an agent. Explain each command at the decision
it supports, with the CLI reference retaining the full flag contracts.
Keep the guide usable without client scripting.

During the rehearsal, a v0.4.0 Go initialization preserved the application's
workflow and changed CODEOWNERS, Makefile and .gitignore. A separate clone
let us move the generated workflow aside, run a failing then passing manual
check and return just the application change. Keep this evidence scoped to
that example. Guard the font build against writes in a source checkout.

## Decision 222 (2026-12-23 UTC) — let developers choose how much to adopt

Lead with a useful task before asking for a repository installation. Keep
the global command distinct from the installed project launcher. Organize
the guide around the work a developer needs to do, from clarifying an idea
through changing, checking and maintaining an existing application.

Distinguish a read-only context preview, personal checks with clone-local
exclusions, full setup in a separate clone and shared project setup.
Explain the Git and data boundaries of each. Never hide tracked changes,
recommend a blanket ignore rule or promise a private execution mode.

Observed in a disposable Git checkout on macOS arm64 with the published
v0.4.0 bootstrap: context preview read an application and a requirement
before initialization. A manual loop using a local factory.yaml recorded
a check in .factory/ and the Console displayed it. With both paths in
the clone's info/exclude, ordinary status stayed clean and status with
--ignored listed them. Ignored source files were ineligible for preview.

Remove the temporary preview example when its subshell exits. Explain
how to inspect an ignored input without defeating the ignore rule.
Retain a direct CLI reference link on the homepage for repeat visitors.
Guard delayed scroll restoration with the destination URL and saved
position so it does not depend on object identity.

Make the five role definitions and the read-only Factory Console visible
from the guide overview. Distinguish the client a developer uses from
the role they delegate. Follow one refund check into the Console and
describe the decision each view supports. Do not imply that every chat
appears on the board or that assigning a role launches a sequence.

Keep the published command list and the developer guide aligned. Explain
which protection runs during an edit, on push and in CI, then show how to
judge a change using the Verification Contract and local reports. Keep
advanced topics beside the relevant decision, including catalog reuse,
bounded repair, custom gates, evaluation and retention of lessons.

A tracked launcher alone does not prepare a new machine. In a disposable
clone of the public v0.4.0 launcher without its ignored runtime, invoking
it failed at .factory/bin/factory-runtime. The global context preview
still read the README and left the file inventory unchanged. Keep
ephemeral CI preparation separate from developer onboarding.

Keep the temporary refund exercise optional. Use ordinary task identifiers
across the guide and explain how to choose them. Show a range of jobs,
including onboarding, changing an API, diagnosing a failed test, managing
costs and reviewing a teammate’s patch. Keep the command map usable as
an independent entry point.

Use native fragment navigation for guide changes, preserving the entry's
scroll position with replaceState. In local WebKit, combining fragment
changes, pushState, Back and reload crashed even a minimal test page.
Keep the current article and navigation accessible without scripting.

Separate the v0.1.6 installer route from installed Go upgrade commands.
Show preview and confirmation as distinct steps. For interruption, keep
the recovery state intact and follow the installation-specific diagnostic.
A migration ID alone cannot determine which recovery direction is safe.

Keep the current topic URL when moving focus past navigation. The skip
link still targets the reading area without JavaScript. A stale fragment
with no target opens the overview. An incomplete article should not
disable search, keyboard navigation or copying for other guides.

## Decision 223 (2026-12-23 UTC) — restore an initialized clone without rewriting it

A developer runs the trusted global `factory setup` at the project root.
Authenticate the exact project release and check the public installation before
publishing only ignored private assets. Permit unrelated work in progress.
Reuse the confined preparation and activation boundary. Never run project
commands, enable hooks, switch versions or use disposable CI consent.
Validate the complete installed selection on repeat. Preserve partial state.

New launchers name the origin platform and explain missing runtime recovery.
For mixed teams authenticate both images, bind public files to the origin
and private assets to the host. Keep old launcher bytes and admission intact.
A legacy launcher pinned to another platform needs a team upgrade first.
See specs/005-developer-setup.md for the developer contract.

## Decision 224 (2026-12-24 UTC) — prepare v0.4.1 for developer onboarding

Select v0.4.1 for ordinary installer and controller init and upgrade together.
Keep the minimum at v0.2.0. A trusted global controller can restore an
initialized clone with `factory setup` using the project's exact release.
Changing the controller default must never upgrade a teammate's checkout.

Hold the public cutover until human review and CI pass on the release revision.
Publish that revision with Latest held at v0.4.0. Require all four native
qualification jobs, a signed v0.4.0 upgrade and rollback, and a clean clone
setup and repeat with the published v0.4.1 assets before promotion and merge.
Retain the last published results with their original version until measured.
The tap update has separate review. See specs/005-developer-setup.md:21.

## Decision 225 (2026-12-26 UTC) — qualify v0.4.2 before promoting clone setup

Supersede Decision 224 for promotion. The signed v0.4.1 release rejected
owner-only Git clones during additional macOS testing. Preserve that release
and keep v0.4.0 as Latest while preparing the ADR-0158 fix in v0.4.2.
Move the installer and Go controller together. Keep the minimum at v0.2.0.
A developer can update the global CLI without changing the project pin.

Require review and green CI on the candidate revision before publishing
without Latest. Check all four native targets, signed upgrades and rollback
from v0.4.0 and v0.4.1, and repeated setup on ordinary and owner-only clones.
Preserve the Git index, work in progress and tracked permissions. Keep refusing
group-writable paths. Publish measured results under their own release.
Hold the website, installer cutover and Latest for the promotion decision.
Review the Homebrew tap separately. See specs/005-developer-setup.md:36.

## Decision 226 (2026-12-26 UTC) — teach the first change before the command list

Explain the software factory practice before introducing the product.
Show how teams let agents do more work while keeping acceptance criteria,
checks and human review explicit. Cite first-party examples as independent
accounts. Use a shipping threshold to show why moving a test can hide a bug.
Distinguish a conditional edit hook from the project's behavior test and
the reviewer's judgment. Keep platform qualification in the evidence section.

Give newcomers a practice guide and a disposable manual exercise with the
released CLI. Explain what writes files, what needs a model, what can be
bypassed and when existing tools suffice. Keep setup routes and command
references available to returning readers. No change to runtime defaults.

Use a diagram to show a failed check returning to implementation before
human review. Keep it an illustrative example, separate from live Console
data. Provide a static reading path, reduced-motion behavior and manual
controls. Render diagrams with local HTML, CSS and SVG without a new service.

Keep the animated walkthrough in the guide. Link the homepage comparison
directly to a recipe for applying a rule in a real project. Distinguish the
behavior a test defines, the command that runs it and the role allowed to
edit it. Show how to probe the installed hook separately from recording a
manual check. Readers who already use TDD or BMAD can evaluate the additional
control without replacing their development process.

## Decision 227 (2026-12-27 UTC) — prioritize developer tasks and their user experience

Follow the maintainer's December 27 planning request. Sequence the 21 F items
by the problem a developer can solve. Pair all 15 UX items with their feature.
Keep E1–E6 together immediately afterwards, then adoption, evidence and
governance. Keep earlier shipped scope and research topics visible separately.
A scheduled release is a target. Only evidence changes completion or availability.

Start with a draft for F16, UX1 and UX2. A developer should be able to
inspect a project before adopting Factory, see the most important unknowns
and choose a safe next step. Preserve the installed doctor and Console behavior.
Never enable a sensitive operation ahead of its required safeguards.

For each capability, update the user guide, website and roadmap together.
Show what a user can do on the published release and label proposals explicitly.
Keep this check in the PR template. No runtime or permission changes here.

## Decision 228 (2026-12-28 UTC) — inspect project evidence before setup

Begin F16 with a text report from the trusted global CLI. Use directory
descriptors and metadata only, with no Git subprocess, file bodies, project
runtime, network, model, or history store. Require an ordinary checkout
with a local Git directory for this first slice. Refuse linked worktrees
without reading a pointer outside the checkout. Report static indicators,
never a readiness score or a test result. Keep a missing observation distinct
from a search that could not finish.

The scope and limits are in specs/006-project-readiness.md:65 and
specs/006-project-readiness.md:121. Client setup, JSON and the Console follow
in separate changes. The published v0.4.2 CLI is unchanged.

Decision 228 clarification after [review of the first milestone](https://github.com/anoop2811/software-factory-template/pull/232#issuecomment-8141463745).
Require Git-root admission before the timed evidence search. A caller can
interrupt either stage. A scan deadline leaves unexamined indicators unknown.
When several paths are inconclusive, use a consistent reason independent of
directory order. See the [inspection contract](../specs/006-project-readiness.md#inspection-scope-and-limits).

## Decision 229 (2026-12-28 UTC) — account for readiness coverage and bound CI image setup

[Linux](https://github.com/anoop2811/software-factory-template/actions/runs/52240770269/job/161551700196)
and [macOS](https://github.com/anoop2811/software-factory-template/actions/runs/52240770269/job/161551700260)
discovered 3,619 and 3,620 acceptance cases against the previous 3,605.
Pin the 14 common readiness cases and the macOS network guard separately
in the base partition. Check their origin files as well as the existing
disjoint union across all 16 partitions. Deriving expectations from the
same discovery result could conceal a deleted case.

In the [macOS release CI job](https://github.com/anoop2811/software-factory-template/actions/runs/52240770269/job/161551700276),
both workers reached bundle publication and exhausted the 90-second
fixture allowance within a second of each other. Neither had started
the checkout behavior under test. Allow up to 150 seconds for the native
checkout image on macOS only. Keep compilation and packaging under one
deadline, record the allowance alongside elapsed time, and preserve process
supervision, cleanup and independent checkouts. This narrowly supersedes
[ADR 0151](adr/0151-reliable-ci-qualification.md#consistent-fixture-boundaries)
for this fixture. Keep foreign-image setup, production timeouts, job and
suite limits, worker counts and behavioral checks unchanged.

Decision 229 follow-up. The updated source and release CI checks passed
on both platforms. The same first-image deadline then expired on both
macOS upgrade workers during runtime compilation on the
[first run](https://github.com/anoop2811/software-factory-template/actions/runs/52252254410/job/161587784511)
and [retry](https://github.com/anoop2811/software-factory-template/actions/runs/52252254410/job/161625770788).

Apply the 150-second macOS allowance at the shared native test-image
builder when it must compile the producer as well as build the image.
This replaces the checkout-only exception above. Reused producers retain
90 seconds. Linux, explicit cross-build allowances and all behavioral
deadlines are unchanged. Record elapsed time and budget even on setup failure.

## Decision 230 (2026-12-28 UTC) — separate project setup evidence from runtime health

Use the same bounded metadata scan for text and schema 1 JSON. Probe the
launcher, version pin, current and legacy configuration, local installation
record and three project client settings independently. A launcher, pin and
current config together suggest a shared checkout. With a local record,
point to the doctor guide. Without it, review clone setup first. A subset
or legacy config calls for inspection before setup. Never infer trust, a
valid runtime, loaded hooks or active clients from filenames. Client files
alone do not establish Factory adoption. See specs/006-project-readiness.md:40
and specs/006-project-readiness.md:91.

Rank unknown evidence first, then setup guidance, then test or CI reuse.
Prefer one test action when both a test and a workflow are present. Offer
an example behavior only when there is no other action. Keep the same
ordered findings, coverage, action explanations, impact and guide links
in both formats. Actions only ask the developer to inspect evidence.
The scan never follows a link, opens a candidate file or enters nested Git
checkouts. See specs/006-project-readiness.md:100. No Console changes here.

Decision 230 clarification. An excluded nested checkout makes a direct
path probe unknown. It cannot establish that the local record is absent.
Preserve definite conflicts even when another marker is unknown. Never
recommend a clone or installation path from inconclusive Factory evidence.
Include a reason on every finding and test both output modes under the
macOS network guard. See specs/006-project-readiness.md:43.

[Review follow-up](https://github.com/anoop2811/software-factory-template/pull/233#issuecomment-8157798977).
Give the network control and each report format an independent, cancellable
process deadline. Parse stdout alone. Distinguish reviewing guidance from
the effects of later setup, upgrade and doctor commands. Keep the first
suggestion explicit and test its position in both formats.

## Decision 231 (2026-12-28 UTC) — publish a complete Git child ID before signalling

The [macOS metrics cancellation case](https://github.com/anoop2811/software-factory-template/actions/runs/52343424808/job/161897960682)
read an empty file before the writer published its PID. Reuse the report
fixture's same-directory rename for both Git children. This applies
docs/adr/0148-transactional-installed-ci-migration.md:376 to the sibling test.
Keep the wait bounds, signals, exit status, child cleanup and no-publication
checks unchanged. No runtime behavior changes.

## Decision 232 (2026-12-29 UTC) — inspect project evidence in a private Console

Serve `factory ui --assess` as a separate mode on the existing loopback
server. Check the Git root before listening. Require the explicit standalone
flag, reject history options, and keep completion requests out of the inner
command. Reuse the capability URL, host and origin checks, no-store policy
and single-reader limit. Never start the history recorder or read activity
stores for this mode. See specs/006-project-readiness.md:55 and
specs/004-factory-console.md:44.

Each user-requested scan returns the same in-memory report as
`factory assess --json`. Keep the report order and show its first action,
the limits of that advice and expandable findings. Indicate an incomplete
scan separately from a failed refresh. Only explicit refreshes rescan.
Guide addresses are text for copying, so the page needs no external
requests. Keep other actions for the separate inbox milestone.
See specs/006-project-readiness.md:46 and specs/006-project-readiness.md:157.

Decision 232 clarification. Test the new mode between two ordinary Console
sessions with real history. On macOS, deny both outbound connections and
reads of the activity files, with controls proving the guard fires. Preserve
keyboard focus as well as expansion during delayed refreshes, and make
startup errors interruptible when stderr is full.

Decision 232 review. Accept the explicit true spelling of the overview
flag and keep false, duplicate and mixed invocations from starting history.
Reject hidden completion with the overview before Cobra can create a debug
file. Recheck the Git root on every scan, so losing it never serves new
evidence. Label any previous result and allow a retry after restoration.
Use the report category as a fallback heading for future groups.

Decision 232 source qualification. In the private compiler fixture, include
regular HTML, JS, CSS and notice files directly under the Console web
directory alongside the current Go sources. This keeps both views buildable
without a second list of asset names. Keep the baseline and the runtime
asset allowlist unchanged. See docs/adr/0126-go-source-launcher-and-direct-init-upgrade.md:56.

## Decision 233 (2026-12-29 UTC) — connect each recommended action to its evidence

Show the same one to three actions as the terminal in a numbered Console
inbox. Open the first on arrival. Keep ranking in Go. Add the associated
finding IDs to each action in the unreleased schema 1 report so the browser
can show the evidence without inferring policy from copy or file names.
Use the unknown findings for scan gaps, the Factory markers for setup, and
the test or workflow observations for reuse. Show both observations when
suggesting a first behavior. See specs/006-project-readiness.md:72.

Let readers return to the same action and previous filter by keyboard.
Keep guide copying local, distinguish inspection from the effects of a
later command, and persist no selection or task. Refresh from the same
private snapshot. Keep the last report labeled on a failed refresh.
See specs/006-project-readiness.md:60 and specs/006-project-readiness.md:158.

Decision 233 review. When a rescan removes the evidence view, return focus
to the visible filter. If clipboard access fails, expose a labeled, selectable
read-only address. Route delayed feedback only to the same surviving action.
Distinguish a missing installation record from an unavailable runtime.

Decision 233 review follow-up. Preserve a focused guide address and its
selection across a delayed refresh only for the same action and URL. Require
an explicit evidence slice at each Go call site. Keep the independent exact
checks for the supported evidence IDs. The inbox uses a single expanded
suggestion and a generic heading for an unfamiliar action.

## Decision 234 (2026-12-30 UTC) — preview test edits without running checkout code

Use a read-only evaluator for a single explicit role, tool, action and path.
Predict against the shipped matchers and root settings. Never infer a live
block from an adapter file or turn a prediction into an authorization.
Keep the actual hook authoritative. Model a bounded subset of POSIX patterns
without invoking a shell or expanding filenames. Return unknown when target
delivery or settings are uncertain. Share the same result with the future
Console. See specs/007-policy-explorer.md:39 and specs/007-policy-explorer.md:60.

Decision 234 review. Treat empty alternatives, repeated quantifiers, nonportable
character classes and collation syntax as uncertain. Go and the hook's system
grep can disagree on them. The proposed path never selects a file to open,
even when its spelling happens to equal the fixed configuration name.

Decision 234 PR review. Support standard POSIX character classes in the
portable subset. Evaluate action coverage first, then role, then settings
only for implementer edits and writes. Configuration overrides cannot add
an adapter matcher. Explain invalid requests without reflecting input.

## Decision 235 (2026-12-30 UTC) — compare proposed test edits in a private Console

Keep the activity board and metadata-only overview separate. A dedicated
`factory ui --policy` session shares the CLI evaluator, root admission
and loopback protections. Accept a bounded same-origin form body only at
the private preview route. No path in a URL, no history, no model call.
Keep one explicitly selected result in memory. Clear the current answer
on any input change and discard late responses. Never describe predictions
as live enforcement. See specs/007-policy-explorer.md:33 and
specs/007-policy-explorer.md:68.

Decision 235 browser check. WebKit and Firefox supplied a null Origin for
the initial same-origin POST under the document's no-referrer policy.
Send only the loopback origin as this request's referrer. Keep the full
private path out of referrers and continue to reject missing or null origins.

Decision 235 review. Expose boundary whitespace and invisible formatting
in the displayed filename without changing the evaluated string. Announce
comparison changes and preserve keyboard access to the next input.

Decision 235 PR review. Run the explorer script against delayed responses
in the existing Node CI job without installing packages. Keep DOM lookups
local to each script. Treat malformed requests as form errors and discard
any previous verdict while rereading settings, including on the same path.

## Decision 236 (2026-12-30 UTC) — report historical loop evidence without replay

Use a separate read-only command so inspection skips configured command
preparation and ambient checkout overrides. Select one validated local
record. Use the most recent check's own pre-execution snapshot and compare
it with the baseline. Never infer freshness or requirement coverage. Keep
the original loop checkpoint format, status output and Console behavior.
Project a fixed set of fields and omit selectors, commands and free text.
See specs/008-verification-evidence.md:25 and specs/008-verification-evidence.md:44.

Decision 236 review. Reject contradictory roles, clients, baseline identities
and completion codes for the selected check. Preserve the Console distinction
between an active child and a retained process after a run stops.

Decision 236 PR review. A launch failure cannot supply a child exit code.
Preserve timeout and interruption outcomes independently of a racing child
exit. Keep help standalone as in the policy preview so an invalid selector
never turns into a successful request. Test malformed history at the CLI
boundary and compare each labeled line with the structured result.

## Decision 237 (2026-12-30 UTC) — publish complete metrics browser test markers

The macOS fallback browser case read an empty PID in
[the acceptance run](https://github.com/anoop2811/software-factory-template/actions/runs/52793806084/job/163421819769).
Delaying the fixture between opening and printing reproduced the same parse
error. Write the PID and arguments to an adjacent temporary file, then
rename it into place. Preserve the three-second wait, literal argument
checks and production behavior.

## Decision 238 (2026-12-31 UTC) — link a task reference and change counts to each check

For specs/008-verification-evidence.md:36, let the developer opt in when
starting a manual or bounded loop. Retain the same requirement ID on resume.
Record the ID and Git status counts on the check itself. Observe status
between the loop's two fingerprint reads. An unavailable summary stays
unknown and cannot turn a failed check into a pass. Keep raw paths, content
and ticket lookups out of the report.

Only an explicit comparison in a trusted checkout may probe Git at report
time. Reuse the loop's stable pre-check HEAD and source identity. A match
covers those two values alone. Never infer coverage, staging equivalence,
current CI results or integrity of local history. The default reader still
runs no commands. Old records cannot acquire a requirement retrospectively.

Git's [porcelain v1 format](https://git-scm.com/docs/git-status#_porcelain_format_version_1)
(accessed 2026-12-31 UTC) supplies the two status columns and NUL-delimited
paths. Disable rename detection and count staged, unstaged and untracked
entries separately, excluding Factory runtime state.

Decision 238 review. Require the original reference on every prior check
before resuming a bound record. A normal nonzero status result can leave
counts unavailable. Supervisor errors must still stop execution under
docs/adr/0093-runtime-transition-guard.md:119. Search only absolute PATH
directories for the optional comparison. Keep the native default if unset.

Decision 238 PR review. The optional status probe timing out caused a
handoff even with confirmed cleanup. Permit unavailable counts only for
that local timeout while the loop context is live. Keep cancellation,
uncertain ownership and required fingerprint probes fail-closed. Omit
attribution without a usable pre-check identity. An interrupted run before
its first check remains subject to the existing manual resume rules.

Decision 238 second review. Capture status in the loop's Git environment
to agree with the source enumeration in docs/adr/0073-go-loop-fingerprint-foundation.md:64.
Compare separately against the ordinary checkout. Preserve failure guidance
on drift, and show the outcome before any optional details.

## Decision 239 (2027-01-02 UTC) — compare recorded checks on the task board

For specs/008-verification-evidence.md:39, extend the private board's existing
five-observation window. Reuse the CLI's attribution, outcome and binding
validation. A questionable entry occupies an unknown slot so an older pass
cannot take its place. Skip known invocation and review records. Never use
the final loop snapshot as the identity of an earlier check.

Let a developer keep one observation while selecting a retry or another
task. Label both sides with the session and task. Compare complete recorded
identities before shortening them for display. Keep the comparison in page
memory and clear it when the kept record's window changes or disappears.
Missing counts are unknown. No Git probe, file diff, raw output, new store,
approval or agent request. Use the existing local snapshot and keyboard
controls. Exercise the comparison logic in the existing Node selftest job.

Decision 239 review. Invalidate a comparison if either side's window
changes. Keep a terminal success with a missing or conflicting observation
in Needs you. A task with only agent invocations has no recorded checks.

Decision 239 PR review. Include the one-based ledger position of the
newest displayed observation in the private snapshot. Appending another
identical result must invalidate an old comparison even when the five
visible slots look unchanged. Ignore trailing reviews and invocations.
No paths, free text or digest of private fields enter the selection key.

Decision 239 fixture note. A local race run on 2027-01-02 UTC saw
`.git/objects/maintenance.lock` disappear while inspecting the disposable
loop checkout immediately after a commit. Disable background maintenance
only in that fixture before its first commit. Preserve the complete
before/after inspection, including the Git directory.
