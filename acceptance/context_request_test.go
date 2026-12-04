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

var _ = Describe("Saved file context requests", func() {
	const requestPath = "tasks/refund.json"
	var bin, repo, cwd string
	var save func(string)
	var run func(string, ...string) cliResult

	BeforeEach(func() {
		bin, repo = fixtureDirectories()
		writeFixture(filepath.Join(bin, "factory"), candidateBinary, 0700)
		imageGit(repo, "init", "--quiet")
		cwd = filepath.Join(repo, "docs")
		writeFixture(filepath.Join(cwd, "refund.txt"), []byte("Refund\n"), 0600)
		save = func(body string) {
			writeFixture(filepath.Join(repo, requestPath), []byte(body), 0600)
		}
		run = func(path string, extra ...string) cliResult {
			args := []string{"context", "preview", "--request", path, "--json"}
			return invoke(bin, cwd, "factory", "", append(args, extra...)...)
		}
	})

	// per specs/003-task-context-and-skills.md:306
	// per specs/003-task-context-and-skills.md:316
	// per specs/003-task-context-and-skills.md:366
	// per docs/DECISION_LOG.md:9268
	It("reproduces direct-file consent from a subdirectory and honors the saved byte cap", func() {
		const shorthand = `{"version":1,"select":[{"file":"docs/refund.txt"}]}`
		save(shorthand)
		direct := invoke(bin, cwd, "factory", "", "context", "preview", "--file", "docs/refund.txt", "--json")
		saved := run(requestPath)
		Expect(fileContextJSON(saved).Digest).To(Equal(refundContextDigest))
		Expect(saved).To(Equal(direct))

		save(`{ "select": [{"file": "./docs/refund.txt"}], "max_bytes":32768, "catalogs":[], "version":1 }`)
		Expect(run(requestPath)).To(Equal(direct))
		padded := shorthand + strings.Repeat(" ", (1<<20)-len(shorthand))
		save(padded)
		Expect(run(requestPath)).To(Equal(direct))
		save(padded + " ")
		fileContextRefusal(run(requestPath))
		repeatedFiles := func(count int) string {
			const file = `{"file":"docs/refund.txt"}`
			return `{"version":1,"select":[` + strings.Repeat(file+",", count-1) + file + "]}"
		}
		save(repeatedFiles(128))
		many := fileContextJSON(run(requestPath))
		Expect(many.PayloadBytes).To(Equal(206))
		Expect(many.Included).To(HaveLen(1))
		save(repeatedFiles(129))
		fileContextRefusal(run(requestPath))
		withCap := func(limit int) string {
			return fmt.Sprintf(`{"version":1,"select":[{"file":"docs/refund.txt"}],"max_bytes":%d}`, limit)
		}
		save(withCap(206))
		exact := fileContextJSON(run(requestPath))
		Expect(exact.PayloadBytes).To(Equal(206))
		Expect(exact.Digest).NotTo(Equal(refundContextDigest))
		save(withCap(205))
		over := run(requestPath)
		fileContextRefusal(over)
		Expect(over.stderr).To(ContainSubstring("206"))
		Expect(over.stderr).NotTo(ContainSubstring("Refund"))
		save(withCap(0))
		zeroCap := run(requestPath)
		fileContextRefusal(zeroCap)
		Expect(zeroCap.stderr).To(ContainSubstring("max_bytes"))
		save(shorthand)
		fileContextRefusal(run(requestPath, "--file", "docs/refund.txt"))
		fileContextRefusal(run(requestPath, "--max-bytes", "32768"))
		fileContextRefusal(run("", "--file", "docs/refund.txt"))
	})

	// per specs/003-task-context-and-skills.md:99
	// per specs/003-task-context-and-skills.md:241
	// per specs/003-task-context-and-skills.md:311
	It("preserves ordered inclusive ranges, full-file hashes and role-specific consent", func() {
		writeFixture(filepath.Join(cwd, "rules.txt"), []byte("omit\r\n\r\nαβ\r\nfinish"), 0600)
		const request = `{"version":1,"role":"reviewer","select":[{"file":"docs/rules.txt","lines":[2,3]},{"file":"docs/rules.txt","lines":[4,4]},{"file":"docs/rules.txt","lines":[2,3]}]}`
		save(request)
		p := fileContextJSON(run(requestPath))
		Expect(p.PayloadBytes).To(Equal(401))
		Expect(p.Payload).To(HaveLen(p.PayloadBytes))
		Expect(p.Digest).To(Equal("f27d4e56b68992054a5c796523ed417e29210f3fa2f96d0c5eec88095781b9d4"))
		const sha = "2828be76ad6d6a1951fbd9404f5f1820c667492a6c8bafdd158eb8645fc7703c"
		expected := fmt.Sprintf(`{"items":[{"citations":[{"lines":[2,3],"path":"docs/rules.txt","sha256":"%s"}],"kind":"source","representation":"original","text":"\r\nαβ\r\n"},{"citations":[{"lines":[4,4],"path":"docs/rules.txt","sha256":"%s"}],"kind":"source","representation":"original","text":"finish"}]}`, sha, sha)
		Expect(string(p.Payload)).To(Equal(expected))
		Expect(p.Included).To(HaveLen(2))
		for i, entry := range p.Included {
			Expect(entry.ItemIndex).To(Equal(i))
			Expect(entry.Reason).To(Equal("explicit"))
		}
		save(strings.Replace(request, "reviewer", "implementer", 1))
		implementer := fileContextJSON(run(requestPath))
		Expect(implementer.Payload).To(Equal(p.Payload))
		Expect(implementer.Digest).NotTo(Equal(p.Digest))
		save(strings.Replace(request, `"version":1`, `"version":1,"max_bytes":400`, 1))
		over := run(requestPath)
		fileContextRefusal(over)
		Expect(over.stderr).To(MatchRegexp(`docs/rules\.txt[^;\n]*2[-–]3[^;\n]*\b197\b`))
		Expect(over.stderr).To(MatchRegexp(`docs/rules\.txt[^;\n]*4[-–]4[^;\n]*\b191\b`))
		// The file itself fits 25 bytes. Distinct overlapping excerpts require 26
		// bytes of text alone, before any JSON punctuation or escape sequences.
		save(`{"version":1,"max_bytes":25,"select":[{"file":"docs/rules.txt","lines":[1,3]},{"file":"docs/rules.txt","lines":[3,4]},{"file":"docs/rules.txt","lines":[1,3]}]}`)
		overlap := run(requestPath)
		fileContextRefusal(overlap)
		Expect(overlap.stderr).To(ContainSubstring("26 excerpt bytes before JSON framing"))
		Expect(overlap.stderr).To(MatchRegexp(`docs/rules\.txt[^;\n]*1[-–]3[^;\n]*\b14 excerpt bytes\b`))
		Expect(overlap.stderr).To(MatchRegexp(`docs/rules\.txt[^;\n]*3[-–]4[^;\n]*\b12 excerpt bytes\b`))
		Expect(overlap.stderr).NotTo(ContainSubstring("finish"))
		save(request)
		const edited = "changed first line\r\n\r\nαβ\r\nfinish"
		writeFixture(filepath.Join(cwd, "rules.txt"), []byte(edited), 0600)
		updated := fileContextJSON(run(requestPath))
		newHash := fmt.Sprintf("%x", sha256.Sum256([]byte(edited)))
		Expect(string(updated.Payload)).To(Equal(strings.ReplaceAll(expected, sha, newHash)))
		Expect(updated.Digest).NotTo(Equal(p.Digest))
	})

	// per specs/003-task-context-and-skills.md:49
	// per specs/003-task-context-and-skills.md:120
	// per specs/003-task-context-and-skills.md:239
	It("refuses malformed requests, invalid ranges and ineligible inputs without exposing their contents", func() {
		const sentinel = "material-only-in-file"
		writeFixture(filepath.Join(cwd, "private.txt"), []byte(sentinel+"\n"), 0600)
		writeFixture(filepath.Join(repo, "unsupported-catalog.json"), []byte(`{"version":2,"namespace":"fixture","entries":[]}`), 0600)
		const valid = `{"version":1,"select":[{"file":"docs/private.txt"}]}`
		save(valid)
		Expect(string(fileContextJSON(run(requestPath)).Payload)).To(ContainSubstring(sentinel))
		repeated := run(requestPath, "--request", requestPath)
		fileContextRefusal(repeated)
		Expect(repeated.stderr).To(ContainSubstring("request"))
		Expect(repeated.stderr).To(MatchRegexp(`\b(once|one|single)\b`))
		Expect(repeated.stderr).NotTo(ContainSubstring("--file"))
		Expect(repeated.stderr).NotTo(ContainSubstring("--max-bytes"))
		refuse := func(path string) {
			GinkgoHelper()
			result := run(path)
			fileContextRefusal(result)
			Expect(result.stderr).NotTo(ContainSubstring(sentinel))
		}
		for _, body := range []string{
			`{"version":2,"select":[{"file":"docs/private.txt"}]}`,
			`{"version":1,"\u0076ersion":1,"select":[{"file":"docs/private.txt"}]}`,
			`{"version":1,"select":[{"file":"docs/private.txt","file":"docs/refund.txt"}]}`,
			`{"version":1,"select":[{"file":"docs/private.txt","unexpected":"material-only-in-file"}]}`,
			`{"version":1,"Select":[{"file":"docs/private.txt"}]}`,
			`{"version":1,"role":"unrecognized","select":[{"file":"docs/private.txt"}]}`,
			`{"version":1,"catalogs":["unsupported-catalog.json"],"select":[{"file":"docs/private.txt"}]}`,
			`{"version":1,"select":[]}`,
			valid + " {}",
		} {
			save(body)
			By("rejecting an invalid document: " + body)
			refuse(requestPath)
		}
		for _, lines := range []string{"[0,1]", "[2,1]", "[1,2]", "[1]", "[1,1,1]", `["1",1]`, "[1.5,1]"} {
			// The selected file has exactly one line even though it ends in LF.
			save(fmt.Sprintf(`{"version":1,"select":[{"file":"docs/private.txt"},{"file":"docs/private.txt","lines":%s}]}`, lines))
			By("rejecting invalid lines " + lines)
			refuse(requestPath)
		}
		writeFixture(filepath.Join(repo, ".gitignore"), []byte("*.local\n"), 0600)
		writeFixture(filepath.Join(repo, "requests.local"), []byte(valid), 0600)
		writeFixture(filepath.Join(repo, ".factory", "request.json"), []byte(valid), 0600)
		save(valid)
		Expect(os.Symlink(requestPath, filepath.Join(repo, "link.json"))).To(Succeed())
		for _, path := range []string{"requests.local", ".factory/request.json", "link.json"} {
			By("rejecting ineligible request path " + path)
			refuse(path)
		}
		Expect(os.Link(filepath.Join(repo, requestPath), filepath.Join(repo, "hard.json"))).To(Succeed())
		refuse("hard.json")
		Expect(os.Remove(filepath.Join(repo, "hard.json"))).To(Succeed())
		for _, path := range []string{".factory/request.json", "requests.local", "link.json"} {
			save(fmt.Sprintf(`{"version":1,"select":[{"file":"docs/private.txt"},{"file":%q}]}`, path))
			refuse(requestPath)
		}
	})
})
