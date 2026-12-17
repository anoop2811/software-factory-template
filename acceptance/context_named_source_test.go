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

var _ = Describe("Explicit catalog source selection", func() {
	const sourcePath = "exports/ticket.txt"
	const requestPath = "tasks/review.json"
	const excerpt = "Show the refund date.\r\n"
	const content = "private header\r\n" + excerpt + "private footer"
	const pick = `{"source":"jira:PAY-42"}`
	const summaryPick = `{"source":"jira:PAY-42","use_summary":true}`
	const summaryPath = "absent-summary.md"
	const summaryText = "Refund decision summary.\n"
	const alias = `{"source":"team:PAY-42"}`
	const direct = `{"file":"exports/ticket.txt","lines":[2,2]}`

	var project, catalog string
	var cli func(...string) cliResult
	var preview func(int, ...string) cliResult
	var searchPreview func(int, string, ...string) cliResult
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
		searchPreview = func(maxBytes int, query string, picks ...string) cliResult {
			var search string
			if query != "" {
				search = fmt.Sprintf(`"search":{"query":%q},`, query)
			}
			doc := fmt.Sprintf(`{"version":1,"catalogs":["jira.json","team.json"],"max_bytes":%d,%s"select":[%s]}`, maxBytes, search, strings.Join(picks, ","))
			writeContextFixture(project, requestPath, doc)
			return cli("context", "preview", "--request", requestPath, "--json")
		}
		preview = func(maxBytes int, picks ...string) cliResult { return searchPreview(maxBytes, "", picks...) }
	})

	// per specs/003-task-context-and-skills.md:50
	// per specs/003-task-context-and-skills.md:131
	// per specs/003-task-context-and-skills.md:296
	It("opts in to a source-bound summary with original and summary citations", func() {
		writeContextFixture(project, summaryPath, summaryText)
		imageGit(project, "add", sourcePath)
		original := fileContextJSON(preview(32768, pick))
		Expect(searchItems(original).Items[0].Text).To(Equal(excerpt))
		const query = "Approved"
		Expect(fileContextJSON(searchPreview(32768, query)).Payload).To(Equal(original.Payload))

		summary := fileContextJSON(preview(32768, summaryPick))
		var body struct {
			Items []struct {
				Kind, Representation, Text string
				Citations                  []json.RawMessage
			}
		}
		Expect(json.Unmarshal(summary.Payload, &body)).To(Succeed())
		Expect(body.Items).To(HaveLen(1))
		item := body.Items[0]
		Expect(item.Kind).To(Equal("source"))
		Expect(item.Representation).To(Equal("summary"))
		Expect(item.Text).To(Equal(summaryText))
		originalCite := fmt.Sprintf(`{"id":"jira:PAY-42","path":%q,"lines":[2,2],"sha256":"%x","origin":{"ref":"jira:PAY-42","revision":"r1"}}`, sourcePath, sha256.Sum256([]byte(content)))
		summaryCite := fmt.Sprintf(`{"path":%q,"lines":[1,1],"sha256":"%x"}`, summaryPath, sha256.Sum256([]byte(summaryText)))
		Expect(item.Citations).To(ConsistOf(MatchJSON(originalCite), MatchJSON(summaryCite)))
		Expect(summary.Included).To(HaveLen(1))
		Expect(summary.Included[0].Citations).To(ConsistOf(MatchJSON(originalCite), MatchJSON(summaryCite)))
		Expect(summary.Payload).To(HaveLen(summary.PayloadBytes))
		Expect(summary.Digest).NotTo(Equal(original.Digest))
		human := cli("context", "preview", "--request", requestPath)
		Expect(human.status).To(BeZero(), "%s", human.stderr)
		Expect(human.stdout).To(ContainSubstring("Original source for summary (explicit): %q", sourcePath))
		Expect(human.stdout).To(ContainSubstring("Source summary (explicit): %q", summaryPath))
		Expect(strings.Count(human.stdout, strings.TrimSpace(summaryText))).To(Equal(1))
		for _, line := range strings.Split(content, "\r\n") {
			Expect(human.stdout).NotTo(ContainSubstring(line))
		}
		repeated := fileContextJSON(searchPreview(summary.PayloadBytes, query, summaryPick, summaryPick))
		Expect(repeated.Payload).To(Equal(summary.Payload))
		Expect(repeated.Omitted).To(BeEmpty())
		over := preview(summary.PayloadBytes-1, summaryPick)
		fileContextRefusal(over)
		Expect(over.stderr).To(ContainSubstring(fmt.Sprint(summary.PayloadBytes)))
		Expect(over.stderr).NotTo(ContainSubstring(summaryText))
		_, err := os.Stat(filepath.Join(project, "native-calls.jsonl"))
		Expect(os.IsNotExist(err)).To(BeTrue())
	})

	// per specs/003-task-context-and-skills.md:99
	// per specs/003-task-context-and-skills.md:133
	It("rejects contradictory explicit choices and charges distinct citations for summary aliases", func() {
		writeContextFixture(project, summaryPath, summaryText)
		for _, picks := range [][]string{{pick, summaryPick}, {summaryPick, pick}} {
			fileContextRefusal(preview(32768, picks...))
		}
		// Two independent exports reference one shared summary.
		team := strings.Replace(catalog, `"namespace":"jira"`, `"namespace":"team"`, 1)
		team = strings.Replace(team, `"id":"jira:PAY-42"`, `"id":"team:PAY-42"`, 1)
		writeContextFixture(project, "team.json", strings.ReplaceAll(team, sourcePath, "mirror.txt"))
		writeContextFixture(project, "mirror.txt", content)
		const teamSummary = `{"source":"team:PAY-42","use_summary":true}`
		for _, picks := range [][]string{{summaryPick, teamSummary}, {teamSummary, summaryPick}} {
			both := fileContextJSON(preview(32768, picks...))
			items := searchItems(both).Items
			Expect(items).To(HaveLen(1))
			Expect(items[0].Citations).To(ConsistOf(
				HaveField("ID", "jira:PAY-42"), HaveField("ID", "team:PAY-42"), HaveField("Path", summaryPath)))
			Expect(fileContextJSON(preview(both.PayloadBytes, picks...)).Payload).To(Equal(both.Payload))
			fileContextRefusal(preview(both.PayloadBytes-1, picks...))
		}
		// The same physical summary file can also serve as an original for another ID.
		writeContextFixture(project, "team.json", skillCatalog("team", searchSource("PAY-42", summaryPath, "team source")))
		separate := searchItems(fileContextJSON(preview(32768, summaryPick, alias))).Items
		Expect(separate).To(HaveLen(2))
		Expect(separate[0].Text).To(Equal(summaryText))
		Expect(separate[1].Text).To(Equal(summaryText))
		fileContextRefusal(preview(32768, teamSummary)) // the team source declares no summary
	})

	// per specs/003-task-context-and-skills.md:131
	// per specs/003-task-context-and-skills.md:182
	It("refuses stale qualified ID, path, range, origin and full-file bindings before exposing text", func() {
		writeContextFixture(project, summaryPath, summaryText)
		// Exercise the producer's binding independently of an optional excerpt pin.
		pin := fmt.Sprintf(`,"range_sha256":"%x"`, sha256.Sum256([]byte(excerpt)))
		catalog = strings.Replace(catalog, pin, "", 1)
		writeContextFixture(project, "jira.json", catalog)
		original := fileContextJSON(preview(32768, summaryPick))
		writeContextFixture(project, "mirror.txt", content)
		// Change one identity field while keeping the original file bytes identical.
		for _, change := range [][2]string{
			{`"id":"jira:PAY-42"`, `"id":"team:PAY-42"`},
			{`"path":"exports/ticket.txt"`, `"path":"mirror.txt"`},
			{`"lines":[2,2]`, `"lines":[1,1]`},
			{`"ref":"jira:PAY-42"`, `"ref":"jira:PAY-43"`},
			{`"revision":"r1"`, `"revision":"r2"`},
		} {
			changed := strings.Replace(catalog, change[0], change[1], 1)
			Expect(changed).NotTo(Equal(catalog))
			writeContextFixture(project, "jira.json", changed)
			out := preview(32768, summaryPick)
			fileContextRefusal(out)
			Expect(out.stderr).NotTo(ContainSubstring("Refund decision"))
			Expect(fileContextJSON(preview(32768, pick)).Included).To(HaveLen(1))
		}
		writeContextFixture(project, "jira.json", catalog)
		writeContextFixture(project, sourcePath, content+" changed outside excerpt")
		fileContextRefusal(preview(32768, summaryPick))
		writeContextFixture(project, sourcePath, content)
		Expect(fileContextJSON(preview(32768, summaryPick))).To(Equal(original))
	})

	// per specs/003-task-context-and-skills.md:121
	// per specs/003-task-context-and-skills.md:133
	It("applies private, ignored, linked and invalid-text exclusions to an explicitly requested summary", func() {
		secret := "PRIVATE-SUMMARY-CONTENTS"
		local := filepath.Join(project, summaryPath)
		outside := filepath.Join(GinkgoT().TempDir(), "private.txt")
		Expect(os.WriteFile(outside, []byte(secret), 0600)).To(Succeed())
		writeContextFixture(project, "protected.txt", secret)
		for _, makeSummary := range []func(){
			func() {}, // missing
			func() { Expect(os.Symlink(outside, local)).To(Succeed()) },
			func() { Expect(os.Link(filepath.Join(project, "protected.txt"), local)).To(Succeed()) },
			func() { writeContextFixture(project, summaryPath, secret+"\x00") },
			func() { writeContextFixture(project, summaryPath, secret+"\xff") },
			func() {
				writeContextFixture(project, ".gitignore", summaryPath+"\n")
				writeContextFixture(project, summaryPath, secret)
			},
			func() {
				writeContextFixture(project, ".factory/hidden.md", secret)
				writeContextFixture(project, "jira.json", strings.Replace(catalog, summaryPath, ".factory/hidden.md", 1))
			},
		} {
			makeSummary()
			result := preview(32768, summaryPick)
			fileContextRefusal(result)
			Expect(result.stderr).NotTo(ContainSubstring(secret))
			Expect(os.RemoveAll(local)).To(Succeed())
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
			`{"source":"jira:PAY-42","lines":[1,1]}`,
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
	// per specs/003-task-context-and-skills.md:131
	DescribeTable("refuses stale consent before reservation then delivers the restored approved bytes to Codex", func(selection string) {
		writeContextFixture(project, summaryPath, summaryText)
		p := fileContextJSON(preview(32768, selection))
		run := func() cliResult {
			return cli("budget", "run", "--session", "billing", "--task", "refund", "--harness", "codex", "--role", "reviewer",
				"--prompt-file", filepath.Join(project, "prompt file\n.txt"), "--context-request", requestPath, "--expect-context", p.Digest, "--json")
		}
		checkRefused := func() {
			GinkgoHelper()
			result := run()
			Expect(result.status).To(Equal(2))
			Expect(result.stdout + result.stderr).NotTo(ContainSubstring("private"))
			Expect(result.stdout + result.stderr).NotTo(ContainSubstring(summaryText))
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
		unselected := summaryText
		if selection == summaryPick {
			writeContextFixture(project, summaryPath, summaryText+"changed")
			checkRefused()
			writeContextFixture(project, summaryPath, summaryText)
			unselected = strings.TrimSpace(excerpt)
		}
		result := run()
		Expect(result.status).To(BeZero(), "%s", result.stderr)
		calls := controllerCalls(project)
		Expect(calls).To(HaveLen(2))
		input, ok := calls[1]["stdin"].(string)
		Expect(ok).To(BeTrue())
		Expect(strings.Count(input, string(p.Payload))).To(Equal(1))
		for _, secret := range []string{"private header", "private footer", strings.TrimSpace(unselected)} {
			Expect(input).NotTo(ContainSubstring(secret))
		}
		record := sourceBudgetRecord(project)
		Expect(record).To(HaveKeyWithValue("context_digest", p.Digest))
		Expect(record).To(HaveKeyWithValue("context_delivery", "written"))
		for _, material := range []string{strings.TrimSpace(summaryText), strings.TrimSpace(excerpt), sourcePath, summaryPath} {
			Expect(fmt.Sprint(record)).NotTo(ContainSubstring(material))
		}
	},
		Entry("for the original", pick),
		Entry("for the source-bound summary", summaryPick),
	)
})
