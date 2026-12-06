package acceptance_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Local context catalog inspection", func() {
	var repo, bin string
	var inspect func(string, ...string) cliResult
	BeforeEach(func() {
		bin, repo = fixtureDirectories()
		writeFixture(filepath.Join(bin, "factory"), candidateBinary, 0700)
		imageGit(repo, "init", "--quiet")
		nested := filepath.Join(repo, "nested")
		Expect(os.Mkdir(nested, 0700)).To(Succeed())
		env := map[string]string{"PATH": os.Getenv("PATH"), "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GORACE": "atexit_sleep_ms=0"}
		inspect = func(command string, catalogs ...string) cliResult {
			args := []string{"context", command}
			for _, catalog := range catalogs {
				args = append(args, "--catalog", catalog)
			}
			return handoffNativeExactProcess(nested, env, "", filepath.Join(bin, "factory"), args...)
		}
	})

	// per specs/003-task-context-and-skills.md:76
	// per specs/003-task-context-and-skills.md:199
	// per specs/003-task-context-and-skills.md:300
	// per docs/DECISION_LOG.md:9324
	It("lists only declared skill metadata in qualified ID order without opening bodies", func() {
		const skill = `{"id":"run","kind":"skill","description":"Plan\u001b[31m\u202e","scope":"services/payments/","path":"missing.md","roles":["reviewer"]}`
		writeContextFixture(repo, "team.json", skillCatalog("team", skill, sourceEntry))
		writeContextFixture(repo, "other.json", skillCatalog("team-one", aliasEntry))
		list := inspect("skills", "team.json", "other.json")
		Expect(list.status).To(BeZero(), "%s", list.stderr)
		Expect(list.stderr).To(BeEmpty())
		// The dash in team-one sorts before the colon in team:run.
		first, second, found := strings.Cut(list.stdout, "team:run")
		Expect(found).To(BeTrue())
		Expect(first).To(ContainSubstring("team-one:audit"))
		Expect(first).To(ContainSubstring("Audit release"))
		Expect(first).To(ContainSubstring("guide/SKILL.md"))
		Expect(first).To(MatchRegexp(`(?i)\ball\b|implementer`))
		Expect(first).To(MatchRegexp(`(?i)\bscope\W+\.(?:["\s,|]|$)`))
		for _, field := range []string{"Plan", "services/payments", "missing.md", "reviewer"} {
			Expect(second).To(ContainSubstring(field))
		}
		Expect(list.stdout).NotTo(ContainSubstring("team:ticket"))
		Expect(list.stdout).NotTo(ContainSubstring("\x1b"))
		Expect(list.stdout).NotTo(ContainSubstring("\u202e"))
		Expect(list.stdout).To(MatchRegexp(`(?i)\\(?:x1b|u001b)`))
		Expect(list.stdout).To(MatchRegexp(`(?i)\\u202e`))
		Expect(inspect("skills", "other.json", "team.json")).To(Equal(list))
		writeContextFixture(repo, "sources.json", skillCatalog("sourceonly", sourceEntry))
		Expect(inspect("skills", "sources.json")).To(Equal(cliResult{"No skills declared.\n", "", 0}))

		writeContextFixture(repo, "empty.json", skillCatalog("empty"))
		// other.json declares only a skill whose procedure file is absent.
		check := inspect("validate", "empty.json", "other.json")
		Expect(check.status).To(BeZero(), "%s", check.stderr)
		Expect(check.stdout).To(MatchRegexp(`\b2 catalog.*\b0 source binding`))
		Expect(check.stderr).To(BeEmpty())
	})

	// per specs/003-task-context-and-skills.md:52
	// per specs/003-task-context-and-skills.md:187
	// per specs/003-task-context-and-skills.md:367
	It("validates raw CRLF range bytes and names a stale qualified source without disclosing its text", func() {
		text := "header\r\nPRIVATE_SOURCE\r\nfooter"
		pin := fmt.Sprintf("%x", sha256.Sum256([]byte("PRIVATE_SOURCE\r\n")))
		entry := fmt.Sprintf(`{"id":"refund","kind":"source","description":"Refund policy","path":"policy.txt","lines":[2,2],"range_sha256":"%s"}`, pin)
		deferredSummary := strings.Replace(summarySource, "missing.txt", "policy.txt", 1)
		writeContextFixture(repo, "catalog.json", skillCatalog("payments", entry, unopenedEntry, deferredSummary))
		writeContextFixture(repo, "policy.txt", text)
		for _, contents := range []string{text, text + " revised", "new heading\r\nPRIVATE_SOURCE\r\nnew footer"} {
			writeContextFixture(repo, "policy.txt", contents)
			valid := inspect("validate", "catalog.json")
			Expect(valid.status).To(BeZero(), "%s", valid.stderr)
			Expect(valid.stdout + valid.stderr).NotTo(ContainSubstring("PRIVATE_SOURCE"))
		}
		for _, contents := range []string{"inserted\r\n" + text, strings.ReplaceAll(text, "\r\n", "\n")} {
			writeContextFixture(repo, "policy.txt", contents)
			stale := inspect("validate", "catalog.json")
			fileContextRefusal(stale)
			Expect(stale.stderr).To(ContainSubstring("payments:refund"))
			Expect(stale.stderr).NotTo(ContainSubstring("PRIVATE_SOURCE"))
		}
		// The valid and stale declarations cite the same raw bytes. Each pin still applies.
		writeContextFixture(repo, "policy.txt", text)
		staleAlias := strings.Replace(entry, `"refund"`, `"refund-alias"`, 1)
		staleAlias = strings.Replace(staleAlias, pin, strings.Repeat("0", 64), 1)
		writeContextFixture(repo, "catalog.json", skillCatalog("payments", entry, staleAlias))
		stale := inspect("validate", "catalog.json")
		fileContextRefusal(stale)
		Expect(stale.stderr).To(ContainSubstring("payments:refund-alias"))
		Expect(stale.stderr).NotTo(ContainSubstring("PRIVATE_SOURCE"))
		writeContextFixture(repo, "catalog.json", skillCatalog(strings.Repeat("t", 2048), staleAlias))
		longName := inspect("validate", "catalog.json")
		fileContextRefusal(longName)
		Expect(longName.stderr).To(ContainSubstring("refund-alias"))
		Expect(longName.stderr).To(ContainSubstring("tttt"))
		_, err := os.Stat(filepath.Join(repo, ".factory"))
		Expect(os.IsNotExist(err)).To(BeTrue())
	})

	// per specs/003-task-context-and-skills.md:49
	// per specs/003-task-context-and-skills.md:177
	// per specs/003-task-context-and-skills.md:367
	It("rejects invalid catalog sets atomically and distinguishes missing or ineligible source bindings from skill listing", func() {
		writeContextFixture(repo, "first.json", skillCatalog("ops", reviewEntry))
		for _, command := range []string{"skills", "validate"} {
			fileContextRefusal(inspect(command))
			fileContextRefusal(inspect(command, "first.json", "./first.json"))
			for _, invalidCatalog := range []string{
				skillCatalog("ops", aliasEntry),
				skillCatalog("other", aliasEntry, aliasEntry),
				skillCatalog("other", strings.Replace(aliasEntry, `"path"`, `"PRIVATE_TYPO"`, 1)),
				skillCatalog("other", strings.Replace(reviewEntry, `"reviewer"`, `"reviewer\u001b[31m"`, 1)),
			} {
				writeContextFixture(repo, "second.json", invalidCatalog)
				bad := inspect(command, "first.json", "second.json")
				fileContextRefusal(bad)
				Expect(bad.stderr).NotTo(ContainSubstring("PRIVATE_TYPO"))
				Expect(bad.stderr).NotTo(ContainSubstring("\x1b"))
			}
		}
		writeContextFixture(repo, ".gitignore", "ignored.txt\n")
		writeContextFixture(repo, "ignored.txt", "PRIVATE_REFERENCE\n")
		writeContextFixture(repo, "short.txt", "PRIVATE_REFERENCE\n")
		outOfRange := strings.Replace(sourceEntry, `"missing.txt"`, `"short.txt","lines":[1,2]`, 1)
		for _, entry := range []string{sourceEntry, strings.Replace(sourceEntry, "missing.txt", "ignored.txt", 1), outOfRange} {
			writeContextFixture(repo, "second.json", skillCatalog("other", entry))
			bad := inspect("validate", "first.json", "second.json")
			fileContextRefusal(bad)
			if entry == outOfRange {
				Expect(bad.stderr).To(ContainSubstring("other:ticket"))
			}
			Expect(bad.stderr).NotTo(ContainSubstring("PRIVATE_REFERENCE"))
			Expect(inspect("skills", "first.json", "second.json").status).To(BeZero())
		}
	})

	// per specs/003-task-context-and-skills.md:152
	// per docs/DECISION_LOG.md:9329
	It("admits a large catalog at the distinct source-byte boundary and refuses one extra byte", func() {
		const paths = 160
		const limit = 4 << 20
		const chunk = limit / paths
		const lastSize = limit - (paths-1)*chunk
		var entries []string
		for i := range paths {
			path := fmt.Sprintf("src/%03d.md", i)
			size := chunk
			if i == paths-1 {
				size = lastSize
			}
			writeContextFixture(repo, path, strings.Repeat("x", size))
			entries = append(entries, fmt.Sprintf(`{"id":"f%d","kind":"source","description":"Rule","path":%q}`, i, path))
		}
		entries = append(entries, `{"id":"alias","kind":"source","description":"Alias","path":"./src/000.md"}`)
		writeContextFixture(repo, "team.json", skillCatalog("team", entries[:paths/2]...))
		writeContextFixture(repo, "shared.json", skillCatalog("shared", entries[paths/2:]...))
		valid := inspect("validate", "team.json", "shared.json")
		Expect(valid.status).To(BeZero(), "%s", valid.stderr)
		writeContextFixture(repo, fmt.Sprintf("src/%03d.md", paths-1), strings.Repeat("x", lastSize+1))
		fileContextRefusal(inspect("validate", "team.json", "shared.json"))
	})

	// per specs/003-task-context-and-skills.md:153
	// per docs/DECISION_LOG.md:9326
	It("bounds the complete printable listing at the final byte and emits no prefix on overflow", func() {
		const limit = 4 << 20
		namespace := strings.Repeat("x", 65000)
		var entries []string
		for i := range 64 {
			entries = append(entries, fmt.Sprintf(`{"id":"s%d","kind":"skill","description":"Check","path":"a.md"}`, i))
		}
		writeContextFixture(repo, "large.json", skillCatalog(namespace, entries...))
		control := inspect("skills", "large.json")
		Expect(control.status).To(BeZero(), "%s", control.stderr)
		padding := limit - len(control.stdout)
		Expect(padding).To(BeNumerically(">", 0))
		Expect(padding).To(BeNumerically("<", 1<<20))
		entries[0] = strings.Replace(entries[0], "Check", "Check"+strings.Repeat("p", padding), 1)
		writeContextFixture(repo, "large.json", skillCatalog(namespace, entries...))
		atLimit := inspect("skills", "large.json")
		Expect(atLimit.status).To(BeZero(), "%s", atLimit.stderr)
		Expect(len(atLimit.stdout)).To(Equal(limit))
		entries[0] = strings.Replace(entries[0], "Check", "Checks", 1)
		writeContextFixture(repo, "large.json", skillCatalog(namespace, entries...))
		fileContextRefusal(inspect("skills", "large.json"))
	})
})
