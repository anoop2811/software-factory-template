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

var _ = Describe("Explicit catalog source selection", func() {
	const sourcePath = "exports/ticket.txt"
	const requestPath = "tasks/review.json"
	const excerpt = "Show the refund date.\r\n"
	const content = "private header\r\n" + excerpt + "private footer"
	const pick = `{"source":"jira:PAY-42"}`
	const alias = `{"source":"team:PAY-42"}`
	const direct = `{"file":"exports/ticket.txt","lines":[2,2]}`

	var project, catalog string
	var cli func(...string) cliResult
	var preview func(int, ...string) cliResult
	BeforeEach(func() {
		var owner string
		var env map[string]string
		project, owner, _, env = sourceBudgetNativeFixture()
		writeContextFixture(project, sourcePath, content)
		sourceHash := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
		pin := fmt.Sprintf("%x", sha256.Sum256([]byte(excerpt)))
		entry := fmt.Sprintf(`{"id":"PAY-42","kind":"source","description":"Approved refund story","path":"exports/ticket.txt","lines":[2,2],"origin":{"ref":"jira:PAY-42","revision":"r1"},"range_sha256":"%s","summary":{"path":"absent-summary.md","for":{"id":"jira:PAY-42","path":"exports/ticket.txt","lines":[2,2],"sha256":"%s","origin":{"ref":"jira:PAY-42","revision":"r1"}}}}`, pin, sourceHash)
		catalog = skillCatalog("jira", entry, sourceEntry, unopenedEntry)
		writeContextFixture(project, "jira.json", catalog)
		writeContextFixture(project, "team.json", skillCatalog("team", `{"id":"PAY-42","kind":"source","description":"Team alias","path":"./exports/ticket.txt","lines":[2,2]}`))
		cli = func(args ...string) cliResult {
			return handoffNativeExactProcess(filepath.Join(project, "exports"), env, "", filepath.Join(owner, "factory"), args...)
		}
		preview = func(maxBytes int, picks ...string) cliResult {
			doc := fmt.Sprintf(`{"version":1,"catalogs":["jira.json","team.json"],"max_bytes":%d,"select":[%s]}`, maxBytes, strings.Join(picks, ","))
			writeContextFixture(project, requestPath, doc)
			return cli("context", "preview", "--request", requestPath, "--json")
		}
	})

	// per specs/003-task-context-and-skills.md:44
	// per specs/003-task-context-and-skills.md:99
	// per specs/003-task-context-and-skills.md:105
	// per specs/003-task-context-and-skills.md:296
	It("preserves direct and namespaced citations once each in request order within the exact cap", func() {
		fullHash := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
		fields := fmt.Sprintf(`"lines":[2,2],"path":"exports/ticket.txt","sha256":"%s"`, fullHash)
		citations := map[string]string{
			pick:   `{"id":"jira:PAY-42","origin":{"ref":"jira:PAY-42","revision":"r1"},` + fields + "}",
			alias:  `{"id":"team:PAY-42",` + fields + "}",
			direct: "{" + fields + "}",
		}
		for _, order := range [][]string{{pick, alias, direct}, {direct, alias, pick}} {
			picks := append(append([]string{}, order...), order...)
			p := fileContextJSON(preview(32768, picks...))
			want := fmt.Sprintf(`{"items":[{"kind":"source","representation":"original","text":"Show the refund date.\r\n","citations":[%s,%s,%s]}]}`, citations[order[0]], citations[order[1]], citations[order[2]])
			Expect(string(p.Payload)).To(MatchJSON(want))
			Expect(p.Payload).To(HaveLen(p.PayloadBytes))
			Expect(p.Included).To(HaveLen(1))
			Expect(p.Included[0].Reason).To(Equal("explicit"))
			Expect(p.Included[0].ItemIndex).To(BeZero())
			Expect(p.Included[0].Citations).To(HaveLen(3))
			for i, id := range order {
				Expect(string(p.Included[0].Citations[i])).To(MatchJSON(citations[id]))
			}
			Expect(p.Omitted).To(BeEmpty())
			Expect(fileContextJSON(preview(p.PayloadBytes, picks...)).Payload).To(Equal(p.Payload))
			fileContextRefusal(preview(p.PayloadBytes-1, picks...))
		}
		// The same local ID in a different namespace can point to a separate source.
		writeContextFixture(project, "team.json", skillCatalog("team", `{"id":"PAY-42","kind":"source","description":"Contract","path":"contract.md"}`))
		writeContextFixture(project, "contract.md", "API contract")
		both := fileContextJSON(preview(32768, alias, pick))
		Expect(both.Included).To(HaveLen(2))
		for i, id := range []string{"team:PAY-42", "jira:PAY-42"} {
			Expect(both.Included[i].ItemIndex).To(Equal(i))
			Expect(both.Included[i].Citations).To(HaveLen(1))
			Expect(string(both.Included[i].Citations[0])).To(ContainSubstring(id))
		}
		Expect(string(both.Payload)).To(ContainSubstring("API contract"))
	})

	// per specs/003-task-context-and-skills.md:187
	// per specs/003-task-context-and-skills.md:239
	// per specs/003-task-context-and-skills.md:304
	// per specs/003-task-context-and-skills.md:309
	It("binds the selected declaration and full source while leaving unrelated material unopened", func() {
		initial := fileContextJSON(preview(32768, pick))
		// Independently serialized §7 ASCII vector with the qualified declaration,
		// full summary locator and single cited original excerpt.
		Expect(initial.PayloadBytes).To(Equal(292))
		Expect(initial.Digest).To(Equal("575a78ee79445a503c19d8af7b6f1dacf72f2ad6d193c324552165e765acce91"))
		defaultPick := `{"source":"jira:PAY-42","use_summary":false}`
		Expect(fileContextJSON(preview(32768, defaultPick))).To(Equal(initial))
		// The metadata for the absent summary is still part of the declaration.
		for _, update := range []string{
			strings.Replace(catalog, "absent-summary.md", "other-summary.md", 1),
			strings.Replace(catalog, "Approved refund story", "Updated story", 1),
		} {
			writeContextFixture(project, "jira.json", update)
			changed := fileContextJSON(preview(32768, pick))
			Expect(changed.Payload).To(Equal(initial.Payload))
			Expect(changed.Digest).NotTo(Equal(initial.Digest))
		}
		// Only the summary's quoted locator changes. Canonical JSON numbers must
		// preserve the producer's integer identity even when the body is unopened.
		const locator = `"for":{"id":"jira:PAY-42","path":"exports/ticket.txt","lines":[2,`
		summaryEnd := func(end string) string {
			return strings.Replace(catalog, locator+"2]", locator+end+"]", 1)
		}
		writeContextFixture(project, "jira.json", summaryEnd("9007199254740991"))
		maxExact := fileContextJSON(preview(32768, pick))
		Expect(maxExact.Payload).To(Equal(initial.Payload))
		Expect(maxExact.Digest).NotTo(Equal(initial.Digest))
		for _, end := range []string{"9007199254740992", "9007199254740993"} {
			writeContextFixture(project, "jira.json", summaryEnd(end))
			fileContextRefusal(preview(32768, pick))
		}
		writeContextFixture(project, "jira.json", strings.Replace(catalog, "Ticket export", "Unrelated ticket", 1))
		writeContextFixture(project, "missing.txt", "private unselected body")
		Expect(fileContextJSON(preview(32768, pick))).To(Equal(initial))
		writeContextFixture(project, sourcePath, content+" updated outside the range")
		changed := fileContextJSON(preview(32768, pick))
		Expect(changed.Digest).NotTo(Equal(initial.Digest))
		Expect(string(changed.Payload)).To(ContainSubstring("Show the refund date."))
		writeContextFixture(project, sourcePath, strings.ReplaceAll(content, "\r\n", "\n"))
		stale := preview(32768, alias, pick)
		fileContextRefusal(stale)
		Expect(stale.stderr).To(ContainSubstring("jira:PAY-42"))
		Expect(stale.stderr).NotTo(ContainSubstring("private"))
	})

	// per specs/003-task-context-and-skills.md:49
	// per specs/003-task-context-and-skills.md:239
	It("refuses unresolved IDs, wrong kinds and ambiguous selection options before publishing excerpts", func() {
		Expect(fileContextJSON(preview(32768, pick)).Digest).NotTo(BeEmpty())
		for _, bad := range []string{
			`{"source":"PAY-42"}`, `{"source":"jira:pay-42"}`, `{"source":"none:PAY-42"}`,
			`{"source":"jira:unused"}`, `{"skill":"jira:PAY-42"}`, `{"source":null}`,
			`{"source":"jira:PAY-42","file":"exports/ticket.txt"}`, `{"source":"jira:PAY-42","skill":"jira:unused"}`,
			`{"source":"jira:PAY-42","lines":[1,1]}`, `{"source":"jira:PAY-42","use_summary":true}`,
			`{"source":"jira:PAY-42","use_summary":null}`, `{"source":"jira:PAY-42","use_summary":"false"}`,
			`{"file":"exports/ticket.txt","use_summary":false}`, `{"skill":"jira:unused","use_summary":false}`,
		} {
			// A preceding valid selection exercises duplicate-ID and partial-output paths.
			out := preview(32768, pick, bad)
			fileContextRefusal(out)
			Expect(out.stderr).NotTo(ContainSubstring(excerpt))
		}
	})

	// per specs/003-task-context-and-skills.md:47
	// per specs/003-task-context-and-skills.md:108
	It("refuses stale source consent before reservation then delivers the restored approved bytes to Codex", func() {
		p := fileContextJSON(preview(32768, pick))
		run := func() cliResult {
			return cli("budget", "run", "--session", "billing", "--task", "refund", "--harness", "codex", "--role", "reviewer",
				"--prompt-file", filepath.Join(project, "prompt file\n.txt"), "--context-request", requestPath, "--expect-context", p.Digest, "--json")
		}
		checkRefused := func() {
			GinkgoHelper()
			result := run()
			Expect(result.status).To(Equal(2))
			Expect(result.stdout + result.stderr).NotTo(ContainSubstring("private"))
			for _, path := range []string{".factory/budget.json", "native-calls.jsonl"} {
				_, err := os.Stat(filepath.Join(project, path))
				Expect(os.IsNotExist(err)).To(BeTrue(), "unexpected %s", path)
			}
		}
		writeContextFixture(project, sourcePath, "inserted\n"+content)
		checkRefused()
		writeContextFixture(project, sourcePath, content)
		writeContextFixture(project, "jira.json", strings.ReplaceAll(catalog, `"revision":"r1"`, `"revision":"r2"`))
		checkRefused()
		writeContextFixture(project, "jira.json", catalog)
		result := run()
		Expect(result.status).To(BeZero(), "%s", result.stderr)
		calls := controllerCalls(project)
		Expect(calls).To(HaveLen(2))
		input, ok := calls[1]["stdin"].(string)
		Expect(ok).To(BeTrue())
		Expect(strings.Count(input, string(p.Payload))).To(Equal(1))
		for _, unselected := range []string{"private header", "private footer", "absent-summary.md"} {
			Expect(input).NotTo(ContainSubstring(unselected))
		}
		record := sourceBudgetRecord(project)
		Expect(record).To(HaveKeyWithValue("context_digest", p.Digest))
		Expect(record).To(HaveKeyWithValue("context_delivery", "written"))
	})
})
