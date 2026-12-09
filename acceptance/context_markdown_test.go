package acceptance_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Markdown context catalog generation", func() {
	var repo string
	var cli, generate func(...string) cliResult
	BeforeEach(func() {
		var bin string
		bin, repo = fixtureDirectories()
		writeFixture(filepath.Join(bin, "factory"), candidateBinary, 0700)
		imageGit(repo, "init", "--quiet")
		nested := filepath.Join(repo, "nested")
		Expect(os.Mkdir(nested, 0700)).To(Succeed())
		env := map[string]string{"PATH": os.Getenv("PATH"), "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GORACE": "atexit_sleep_ms=0"}
		cli = func(args ...string) cliResult {
			return handoffNativeExactProcess(nested, env, "", filepath.Join(bin, "factory"), args...)
		}
		generate = func(paths ...string) cliResult {
			return cli(append([]string{"context", "catalog", "markdown", "--namespace", "team", "--level", "2", "--"}, paths...)...)
		}
	})

	// per specs/003-task-context-and-skills.md:204
	// per specs/003-task-context-and-skills.md:209
	// per specs/003-task-context-and-skills.md:241
	It("emits canonical raw-title IDs and excerpt pins that validate and replay through required selection", func() {
		const path = "docs/pay.md"
		const section = "   ##\t *Crème* <ok> & \\#\t ###  \r\nkeep\r\n### Child\r\n\r\n"
		const firstID = "h-100836e0171a061786927c754849aa5fbce85e705ca9477e741a3b6fa9a73472"
		const secondID = "h-4f429e9306138d1e807052b1a80b4ac26069b5130bf78a20e1142c5fbf9282b5"
		content := strings.Join([]string{
			"> ## quoted", "", "- list", "  ## nested", "", "~~~", "## fenced", "~~~",
			"", "<div>", "## html", "</div>", "", "    ## indented", "", "",
		}, "\r\n") + section + "Setext boundary\r\n---------------\r\nunselected\r\n#\r\n## Final\r\neof"
		writeContextFixture(repo, path, content)
		result := generate("./" + path)
		Expect(result.status).To(BeZero(), "%s", result.stderr)
		Expect(result.stderr).To(BeEmpty())
		// Independently serialized UTF-8 JSON arrays and hashed raw CRLF bytes.
		const vector = `{"entries":[{"description":"Final","id":"` + firstID +
			`","kind":"source","lines":[24,25],"path":"docs/pay.md","range_sha256":"67a38daa0be098afabe69e09f0d91de95dc030d5113e4e788220db7ce12a2ddb"},` +
			`{"description":"*Crème* <ok> & \\#","id":"` + secondID +
			`","kind":"source","lines":[16,19],"path":"docs/pay.md","range_sha256":"268988ef7940912439b333025c2a5e7bc72c7c32a0e0365a0b5d554ac5ea1c54"}],"namespace":"team","version":1}`
		Expect(result.stdout).To(Equal(vector))
		writeContextFixture(repo, "catalog.json", result.stdout)
		validation := cli("context", "validate", "--catalog", "catalog.json")
		Expect(validation.status).To(BeZero(), "%s", validation.stderr)
		writeContextFixture(repo, "request.json", `{"version":1,"catalogs":["catalog.json"],"select":[{"source":"team:`+secondID+`"}]}`)
		preview := func() cliResult { return cli("context", "preview", "--request", "request.json", "--json") }
		selected := fileContextJSON(preview())
		Expect(selected.Included).To(HaveLen(1))
		Expect(selected.Included[0].Citations).To(HaveLen(1))
		Expect(string(selected.Included[0].Citations[0])).To(ContainSubstring("team:" + secondID))
		Expect(string(selected.Payload)).To(ContainSubstring(`keep\r\n### Child\r\n\r\n`))
		Expect(string(selected.Payload)).NotTo(ContainSubstring("unselected"))
		// per specs/003-task-context-and-skills.md:367
		writeContextFixture(repo, "duplicate.json", `{"version":1,"catalogs":["catalog.json","./catalog.json"],"select":[{"file":"docs/pay.md"}]}`)
		duplicateValidate := cli("context", "validate", "--catalog", "catalog.json", "--catalog", "./catalog.json")
		duplicatePreview := cli("context", "preview", "--request", "duplicate.json", "--json")
		for _, duplicate := range []cliResult{duplicateValidate, duplicatePreview} {
			fileContextRefusal(duplicate)
			Expect(duplicate.stderr).To(ContainSubstring(`duplicate catalog path "catalog.json"`))
		}
		writeContextFixture(repo, path, strings.Replace(content, "keep", "edit", 1))
		fileContextRefusal(cli("context", "validate", "--catalog", "catalog.json"))
		fileContextRefusal(preview())
	})

	// per specs/003-task-context-and-skills.md:52
	// per specs/003-task-context-and-skills.md:205
	// per specs/003-task-context-and-skills.md:212
	It("preserves section identity across moves and argument reordering while distinguishing renamed paths", func() {
		const title = "## Shared ##\n"
		const body = title + "body\n"
		writeContextFixture(repo, "a.md", body+"#\noutside\n")
		writeContextFixture(repo, "b.md", body+"## End\n")
		writeContextFixture(repo, "empty.md", "# Outer\n### Small\n")
		empty := generate("empty.md")
		Expect(empty).To(Equal(cliResult{`{"entries":[],"namespace":"team","version":1}`, "", 0}))
		first := generate("a.md", "b.md", "empty.md")
		Expect(first.status).To(BeZero(), "%s", first.stderr)
		Expect(generate("empty.md", "b.md", "a.md")).To(Equal(first))
		type entry struct {
			ID, Description, Path string
			Lines                 [2]int
			Pin                   string `json:"range_sha256"`
		}
		collect := func(result cliResult) map[string]entry {
			GinkgoHelper()
			Expect(result.status).To(BeZero(), "%s", result.stderr)
			var catalog struct{ Entries []entry }
			Expect(json.Unmarshal([]byte(result.stdout), &catalog)).To(Succeed())
			byPath := map[string]entry{}
			for _, e := range catalog.Entries {
				if e.Description == "Shared" {
					byPath[e.Path] = e
				}
			}
			return byPath
		}
		before := collect(first)
		Expect(before).To(HaveLen(2))
		a, b := before["a.md"], before["b.md"]
		Expect(a.Lines).To(Equal([2]int{1, 2}))
		Expect(b.Lines).To(Equal(a.Lines))
		Expect(a.ID).NotTo(Equal(b.ID))
		Expect(a.Pin).To(Equal(b.Pin))
		original := generate("a.md")
		Expect(original.status).To(BeZero())
		writeContextFixture(repo, "catalog.json", original.stdout)
		writeContextFixture(repo, "task.json", `{"version":1,"catalogs":["catalog.json"],"select":[{"source":"team:`+a.ID+`"}]}`)
		preview := func() cliResult { return cli("context", "preview", "--request", "task.json", "--json") }
		validate := func() cliResult { return cli("context", "validate", "--catalog", "catalog.json") }
		imageGit(repo, "add", "a.md")
		writeContextFixture(repo, "search.json", `{"version":1,"catalogs":["catalog.json"],"search":{"query":"shared"}}`)
		search := func() fileContextEnvelope {
			return fileContextJSON(cli("context", "preview", "--request", "search.json", "--json"))
		}
		writeContextFixture(repo, "a.md", body+"#\nedited outside\n")
		Expect(validate().status).To(BeZero())
		originalPreview := fileContextJSON(preview())
		Expect(string(originalPreview.Payload)).To(ContainSubstring(`"lines":[1,2]`))
		Expect(search().Payload).To(Equal(originalPreview.Payload))
		writeContextFixture(repo, "a.md", "# Outer\n\n"+body+"#\nedited outside\n")
		for _, refusal := range []cliResult{validate(), preview()} {
			fileContextRefusal(refusal)
			Expect(refusal.stderr).To(ContainSubstring("team:" + a.ID))
		}
		omitted := search()
		Expect(searchItems(omitted).Items).To(BeEmpty())
		Expect(searchOmissions(omitted)).To(Equal(map[string]string{"team:" + a.ID: "stale_range"}))
		regenerated := generate("a.md")
		moved := collect(regenerated)["a.md"]
		Expect(moved.ID).To(Equal(a.ID))
		Expect(moved.Pin).To(Equal(a.Pin))
		Expect(moved.Lines).To(Equal([2]int{3, 4}))
		writeContextFixture(repo, "catalog.json", regenerated.stdout)
		Expect(validate().status).To(BeZero())
		replayed := string(fileContextJSON(preview()).Payload)
		Expect(replayed).To(ContainSubstring(`"lines":[3,4]`))
		Expect(string(search().Payload)).To(Equal(replayed))
		Expect(replayed).To(ContainSubstring(`"text":"## Shared ##\nbody\n"`))
		writeContextFixture(repo, "renamed.md", "# Outer\n\n"+body)
		renamed := collect(generate("renamed.md"))["renamed.md"]
		Expect(renamed.ID).NotTo(Equal(moved.ID))
		Expect(renamed.Pin).To(Equal(moved.Pin))
	})

	// per specs/003-task-context-and-skills.md:143
	// per specs/003-task-context-and-skills.md:153
	// per specs/003-task-context-and-skills.md:209
	It("identifies duplicate lines within a file and refuses ineligible or ambiguous input before writing any catalog", func() {
		writeContextFixture(repo, "a.md", "## Good\n")
		Expect(generate("a.md").status).To(BeZero())
		const repeated = "bad.md"
		longTitle := strings.Repeat("label", 500)
		writeContextFixture(repo, repeated, "## "+longTitle+" ###\nSECRET_BODY\n\n## "+longTitle+"\n")
		duplicate := generate("a.md", repeated)
		fileContextRefusal(duplicate)
		Expect(duplicate.stderr).To(ContainSubstring(`duplicate heading at lines 1 and 4 in "bad.md"`))
		Expect(duplicate.stderr).To(ContainSubstring("hand-authored catalog"))
		Expect(duplicate.stderr).NotTo(ContainSubstring("SECRET_BODY"))
		writeContextFixture(repo, "blank.md", "## ##\n")
		blank := generate("a.md", "blank.md")
		fileContextRefusal(blank)
		Expect(blank.stderr).To(ContainSubstring(`empty heading at line 1 of "blank.md"`))
		// per specs/003-task-context-and-skills.md:241
		// A bare CR in a body is preserved; a heading following a bare CR
		// inside an LF-delimited line cannot begin a v1 source range.
		writeContextFixture(repo, "mixed.md", "## Mixed\r\nbody\rsecond\n# End\n")
		mixed := generate("mixed.md")
		Expect(mixed.status).To(BeZero(), "%s", mixed.stderr)
		Expect(mixed.stdout).To(ContainSubstring("bc60801ecdb2ea26463b16d56451e554d25410cd44818dad96ff7daa105a278d"))
		writeContextFixture(repo, "mixed.json", mixed.stdout)
		check := cli("context", "validate", "--catalog", "mixed.json")
		Expect(check.status).To(BeZero(), "%s", check.stderr)
		writeContextFixture(repo, "mixed.md", "## Mixed\r\nbody\r# End\n")
		fileContextRefusal(generate("mixed.md"))
		writeContextFixture(repo, ".gitignore", "secret.md\n")
		writeContextFixture(repo, "secret.md", "## SECRET_BODY\n")
		writeContextFixture(repo, ".factory/private.md", "## SECRET_BODY\n")
		Expect(os.Symlink("secret.md", filepath.Join(repo, "alias.md"))).To(Succeed())
		for _, bad := range []string{"./a.md", "secret.md", ".factory/private.md", "alias.md", "../secret.md", "absent.md"} {
			refused := generate("a.md", bad)
			fileContextRefusal(refused)
			Expect(refused.stderr).NotTo(ContainSubstring("SECRET_BODY"))
		}
		for _, bad := range [][]string{
			{"--namespace", "team", "--level", "2"}, {"--level", "2", "a.md"}, {"--namespace", "team", "a.md"},
			{"--namespace", "invalid:name", "--level", "2", "a.md"}, {"--namespace", "team", "--level", "7", "a.md"},
		} {
			fileContextRefusal(cli(append([]string{"context", "catalog", "markdown"}, bad...)...))
		}
	})

	// per specs/003-task-context-and-skills.md:144
	// per specs/003-task-context-and-skills.md:153
	// per specs/003-task-context-and-skills.md:216
	It("admits the maximum explicit file set and combined byte limit and refuses overflow across read batches", func() {
		const count = 1024
		const limit = 4 << 20
		const chunk = limit / count
		paths := make([]string, count)
		document := func(size int) string {
			const heading = "## Rule\n<!--"
			return heading + strings.Repeat("x", size-len(heading)-3) + "-->"
		}
		for i := range paths {
			paths[i] = fmt.Sprintf("lessons/%03d.md", i)
			writeContextFixture(repo, paths[i], document(chunk))
		}
		last := paths[count-1]
		const lastSize = limit - (count-1)*chunk
		writeContextFixture(repo, last, document(lastSize))
		atLimit := generate(paths...)
		Expect(atLimit.status).To(BeZero(), "%s", atLimit.stderr)
		Expect(strings.Count(atLimit.stdout, `"description":"Rule"`)).To(Equal(count))
		writeContextFixture(repo, "empty.md", "")
		fileContextRefusal(generate(append(paths, "empty.md")...))
		writeContextFixture(repo, last, document(lastSize+1))
		fileContextRefusal(generate(paths...))
		writeContextFixture(repo, last, document(1<<20))
		Expect(generate(last).status).To(BeZero())
		writeContextFixture(repo, last, document((1<<20)+1))
		fileContextRefusal(generate(last))
	})

	// per specs/003-task-context-and-skills.md:144
	// per specs/003-task-context-and-skills.md:153
	// per specs/003-task-context-and-skills.md:211
	It("admits the maximum consumable entry count and canonical catalog size, then refuses one more", func() {
		var sections strings.Builder
		for i := range 1024 {
			fmt.Fprintf(&sections, "## Section %04d\n", i)
		}
		writeContextFixture(repo, "many.md", sections.String())
		many := generate("many.md")
		Expect(many.status).To(BeZero(), "%s", many.stderr)
		Expect(strings.Count(many.stdout, `"kind":"source"`)).To(Equal(1024))
		writeContextFixture(repo, "many.md", sections.String()+"## Additional\n")
		fileContextRefusal(generate("many.md"))

		const limit = 1 << 20
		const heading = "## A"
		writeContextFixture(repo, "large.md", heading)
		control := generate("large.md")
		Expect(control.status).To(BeZero(), "%s", control.stderr)
		padded := heading + strings.Repeat("a", limit-len(control.stdout))
		writeContextFixture(repo, "large.md", padded)
		atLimit := generate("large.md")
		Expect(atLimit.status).To(BeZero(), "%s", atLimit.stderr)
		Expect(len(atLimit.stdout)).To(Equal(limit))
		writeContextFixture(repo, "catalog.json", atLimit.stdout)
		validation := cli("context", "validate", "--catalog", "catalog.json")
		Expect(validation.status).To(BeZero(), "%s", validation.stderr)
		writeContextFixture(repo, "large.md", padded+"a")
		fileContextRefusal(generate("large.md"))
	})
})
