package acceptance_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	skillText     = "---\r\nname: rehearsal\r\n---\r\nRead [linked](unselected.txt).\r\ntouch executed-marker\n"
	reviewEntry   = `{"id":"rehearse","kind":"skill","description":"Review release","path":"guide/SKILL.md","roles":["reviewer"],"origin":{"ref":"ops:guide","revision":"r2"}}`
	aliasEntry    = `{"id":"audit","kind":"skill","description":"Audit release","path":"guide/SKILL.md"}`
	sourceEntry   = `{"id":"ticket","kind":"source","description":"Ticket export","path":"missing.txt"}`
	summarySource = `{"id":"ticket","kind":"source","description":"Ticket export","path":"missing.txt",
		"summary":{"path":"missing-summary.md","for":{"id":"ops:ticket","path":"missing.txt","lines":[1,1],
		"sha256":"53cac814f776c9c4b85666d5569ecc2c0439ff9474a48a0d17e5f01728dee921","origin":null}}}`
	unopenedEntry = `{"id":"unused","kind":"skill","description":"Unused procedure","path":"absent.md"}`
	pickReview    = `{"skill":"ops:rehearse"}`
	pickAlias     = `{"skill":"ops:audit"}`
	pickFile      = `{"file":"guide/SKILL.md"}`
)

func skillCatalog(namespace string, entries ...string) string {
	return fmt.Sprintf(`{"version":1,"namespace":%q,"entries":[%s]}`, namespace, strings.Join(entries, ","))
}

var _ = Describe("Catalog skill preview", func() {
	var repo, bin string
	var put func(string, string)
	var request func(role string, limit int, catalogs []string, picks ...string) string
	var run func(document string, asJSON bool) cliResult
	BeforeEach(func() {
		bin, repo = fixtureDirectories()
		writeFixture(filepath.Join(bin, "factory"), candidateBinary, 0700)
		imageGit(repo, "init", "--quiet")
		put = func(path, data string) { writeFixture(filepath.Join(repo, path), []byte(data), 0600) }
		put("guide/SKILL.md", skillText)
		put("unselected.txt", "private material from the link")
		put("catalog.json", skillCatalog("ops", reviewEntry, aliasEntry, summarySource, unopenedEntry))
		request = func(role string, limit int, catalogs []string, picks ...string) string {
			names, err := json.Marshal(catalogs)
			Expect(err).NotTo(HaveOccurred())
			doc := fmt.Sprintf(`{"version":1,"catalogs":%s,"select":[%s],"max_bytes":%d`, names, strings.Join(picks, ","), limit)
			if role != "" {
				doc += fmt.Sprintf(`,"role":%q`, role)
			}
			return doc + "}"
		}
		run = func(document string, asJSON bool) cliResult {
			put("tasks/order.json", document)
			args := []string{"context", "preview", "--request", "tasks/order.json"}
			if asJSON {
				args = append(args, "--json")
			}
			return invoke(bin, filepath.Join(repo, "guide"), "factory", "", args...)
		}
	})
	catalogs := []string{"catalog.json"}

	// per specs/003-task-context-and-skills.md:76
	// per specs/003-task-context-and-skills.md:99
	// per specs/003-task-context-and-skills.md:309
	// per specs/003-task-context-and-skills.md:381
	It("preserves source and procedure identities, alias citations and role-aware handoff evidence", func() {
		doc := request("reviewer", 32768, catalogs, pickFile, pickReview, pickAlias, pickReview)
		p := fileContextJSON(run(doc, true))
		// Independent §7 vector: declarations contain ops:audit then ops:rehearse,
		// while the payload cites the two skills in request order.
		Expect(p.PayloadBytes).To(Equal(760))
		Expect(p.Digest).To(Equal("6e29ab77d5f911d98eadcc92b64379756e8021e45db21e3d2f5a59e6b710e79b"))
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(skillText)))
		body, err := json.Marshal(skillText)
		Expect(err).NotTo(HaveOccurred())
		want := fmt.Sprintf(`{"items":[
			{"kind":"source","representation":"original","text":%s,"citations":[{"path":"guide/SKILL.md","lines":[1,5],"sha256":"%s"}]},
			{"kind":"skill","representation":"original","text":%s,"citations":[{"path":"guide/SKILL.md","id":"ops:rehearse","origin":{"ref":"ops:guide","revision":"r2"},"lines":[1,5],"sha256":"%s"},{"path":"guide/SKILL.md","id":"ops:audit","lines":[1,5],"sha256":"%s"}]}
		]}`, body, hash, body, hash, hash)
		Expect(string(p.Payload)).To(MatchJSON(want))
		Expect(p.Payload).To(HaveLen(p.PayloadBytes))
		Expect(p.Omitted).To(BeEmpty())
		actualCitations := map[int][]json.RawMessage{}
		for _, entry := range p.Included {
			Expect(entry.Reason).To(Equal("explicit"))
			actualCitations[entry.ItemIndex] = append(actualCitations[entry.ItemIndex], entry.Citations...)
		}
		Expect(actualCitations[0]).To(HaveLen(1))
		Expect(actualCitations[1]).To(HaveLen(2))
		exact := request("reviewer", p.PayloadBytes, catalogs, pickFile, pickReview, pickAlias, pickReview)
		Expect(fileContextJSON(run(exact, true)).Payload).To(Equal(p.Payload))
		fileContextRefusal(run(request("reviewer", p.PayloadBytes-1, catalogs, pickFile, pickReview, pickAlias, pickReview), true))
		// Reordering declarations or editing unselected metadata leaves consent intact.
		put("catalog.json", skillCatalog("ops", strings.Replace(unopenedEntry, "Unused procedure", "New description", 1), sourceEntry, aliasEntry, reviewEntry))
		Expect(fileContextJSON(run(doc, true)).Digest).To(Equal(p.Digest))
		put("catalog.json", skillCatalog("ops", strings.Replace(reviewEntry, "Review release", "Rehearse upgrade", 1), aliasEntry, sourceEntry, unopenedEntry))
		changed := fileContextJSON(run(doc, true))
		Expect(changed.Payload).To(Equal(p.Payload))
		Expect(changed.Digest).NotTo(Equal(p.Digest))
		put("catalog.json", skillCatalog("ops", reviewEntry, aliasEntry, sourceEntry, unopenedEntry))
		Expect(fileContextJSON(run(request("reviewer", 32768, catalogs, pickFile, pickReview, pickReview, pickAlias), true)).Digest).NotTo(Equal(p.Digest))
		display := run(doc, false)
		Expect(display.status).To(BeZero(), "%s", display.stderr)
		for _, want := range []string{"source", "procedure", "ops:rehearse", "ops:audit", hash, p.Digest} {
			Expect(strings.ToLower(display.stdout)).To(ContainSubstring(want))
		}
		Expect(display.stdout).NotTo(ContainSubstring("private material from the link"))
		for _, directory := range []string{repo, filepath.Join(repo, "guide")} {
			_, err := os.Stat(filepath.Join(directory, "executed-marker"))
			Expect(os.IsNotExist(err)).To(BeTrue())
		}
	})

	// per specs/003-task-context-and-skills.md:49
	// per specs/003-task-context-and-skills.md:120
	// per specs/003-task-context-and-skills.md:177
	// per specs/003-task-context-and-skills.md:193
	It("enforces skill audiences and refuses ambiguous declarations and private bodies or catalogs", func() {
		preview := func(role string, picks ...string) cliResult {
			return run(request(role, 32768, catalogs, picks...), true)
		}
		fileContextJSON(preview("", pickAlias))
		refuse := func(result cliResult, wanted ...string) {
			GinkgoHelper()
			fileContextRefusal(result)
			Expect(result.stderr).NotTo(ContainSubstring("private material from the link"))
			Expect(result.stderr).NotTo(ContainSubstring("touch executed-marker"))
			for _, fragment := range wanted {
				Expect(result.stderr).To(ContainSubstring(fragment))
			}
		}
		refuse(preview("", pickReview), "ops:rehearse")
		refuse(preview("implementer", pickReview), "ops:rehearse")
		refuse(preview("unrecognized", pickReview), "ops:rehearse")
		refuse(preview("reviewer", `{"skill":"ops:ticket"}`), "ops:ticket", "source")
		refuse(preview("reviewer", `{"file":null,"skill":"ops:rehearse"}`))
		refuse(preview("reviewer", `{"skill":"ops:rehearse","lines":null}`))
		refuse(run(request("reviewer", 32768, []string{"catalog.json", "./catalog.json"}, pickReview), true))
		// Role refusal precedes inspection of the selected procedure body.
		put("catalog.json", skillCatalog("ops", strings.Replace(reviewEntry, "guide/SKILL.md", "unavailable.md", 1)))
		refuse(preview("implementer", pickReview), "role", "ops:rehearse")
		other := strings.Replace(reviewEntry, `"rehearse"`, `"implement"`, 1)
		other = strings.Replace(other, `"reviewer"`, `"implementer"`, 1)
		put("catalog.json", skillCatalog("ops", reviewEntry, other))
		refuse(preview("reviewer", pickReview, `{"skill":"ops:implement"}`), "ops:implement")
		missing := preview("reviewer", `{"skill":"ops:REHEARSE"}`)
		refuse(missing, "ops:REHEARSE")
		Expect(missing.stderr).To(MatchRegexp(`(?i)no skill declared|not (declared|found)|unknown|undeclared|missing`))
		put("duplicate.json", skillCatalog("ops", aliasEntry))
		refuse(run(request("reviewer", 32768, []string{"catalog.json", "duplicate.json"}, pickReview), true))
		for _, invalid := range []string{
			skillCatalog("ops", reviewEntry, reviewEntry),
			skillCatalog("ops", strings.Replace(reviewEntry, `["reviewer"]`, `null`, 1)),
			skillCatalog("ops", strings.Replace(reviewEntry, `["reviewer"]`, `[]`, 1)),
			skillCatalog("ops", strings.Replace(reviewEntry, `["reviewer"]`, `["reviewer","reviewer"]`, 1)),
			skillCatalog("ops", strings.Replace(reviewEntry, `["reviewer"]`, `["unknown"]`, 1)),
			skillCatalog("ops", strings.Replace(reviewEntry, `,"revision":"r2"`, "", 1)),
			skillCatalog("ops", reviewEntry, strings.Replace(sourceEntry, `"kind":"source"`, `"kind":"source","unknown":1`, 1)),
			skillCatalog("ops", reviewEntry, strings.Replace(summarySource, `,"origin":null`, "", 1)),
		} {
			put("catalog.json", invalid)
			refuse(preview("reviewer", pickReview))
		}
		put(".gitignore", "*.private\n")
		put("secret.private", "private material from the link")
		put(".factory/private.md", "private material from the link")
		for _, path := range []string{"secret.private", ".factory/private.md"} {
			put("catalog.json", skillCatalog("ops", strings.Replace(reviewEntry, "guide/SKILL.md", path, 1)))
			refuse(preview("reviewer", pickFile, pickReview))
		}
		put("catalog.private", skillCatalog("ops", reviewEntry))
		put(".factory/catalog.json", skillCatalog("ops", reviewEntry))
		Expect(os.Symlink("catalog.private", filepath.Join(repo, "catalog-link.json"))).To(Succeed())
		for _, path := range []string{"catalog.private", ".factory/catalog.json", "catalog-link.json"} {
			refuse(run(request("reviewer", 32768, []string{path}, pickReview), true))
		}
	})

	// per specs/003-task-context-and-skills.md:153
	// per docs/DECISION_LOG.md:9287
	It("bounds catalog metadata by file bytes, aggregate bytes, catalog count and entry count", func() {
		pad := func(catalog string, size int) string { return catalog + strings.Repeat(" ", size-len(catalog)) }
		onLimit := pad(skillCatalog("ops", reviewEntry), 1<<20)
		put("catalog.json", onLimit)
		fileContextJSON(run(request("reviewer", 32768, catalogs, pickReview), true))
		put("catalog.json", onLimit+" ")
		fileContextRefusal(run(request("reviewer", 32768, catalogs, pickReview), true))
		put("catalog.json", onLimit)
		paths := []string{"catalog.json"}
		for i := 1; i <= 3; i++ {
			path := fmt.Sprintf("large-%d.json", i)
			put(path, pad(skillCatalog(fmt.Sprintf("n%d", i)), 1<<20))
			paths = append(paths, path)
		}
		extra := skillCatalog("extra")
		put("extra.json", extra)
		paths = append(paths, "extra.json")
		last := pad(skillCatalog("n3"), (1<<20)-len(extra))
		put("large-3.json", last)
		fileContextJSON(run(request("reviewer", 32768, paths, pickReview), true))
		put("large-3.json", last+" ")
		fileContextRefusal(run(request("reviewer", 32768, paths, pickReview), true))
		put("catalog.json", skillCatalog("ops", reviewEntry))
		paths = []string{"catalog.json"}
		for i := 1; i <= 128; i++ {
			path := fmt.Sprintf("small-%d.json", i)
			put(path, skillCatalog(fmt.Sprintf("n%d", i)))
			paths = append(paths, path)
		}
		fileContextJSON(run(request("reviewer", 32768, paths[:128], pickReview), true))
		fileContextRefusal(run(request("reviewer", 32768, paths, pickReview), true))
		entries := make([]string, 1024)
		for i := range entries {
			entries[i] = strings.Replace(sourceEntry, `"ticket"`, fmt.Sprintf(`"s-%d"`, i), 1)
		}
		put("extra.json", skillCatalog("extra", entries[:1023]...))
		paths = []string{"catalog.json", "extra.json"}
		fileContextJSON(run(request("reviewer", 32768, paths, pickReview), true))
		put("extra.json", skillCatalog("extra", entries...))
		fileContextRefusal(run(request("reviewer", 32768, paths, pickReview), true))
	})
})
