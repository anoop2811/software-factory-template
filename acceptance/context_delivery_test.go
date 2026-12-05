package acceptance_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Managed Codex context delivery", func() {
	const requestPath = "tasks/review.json"
	const notePath = "notes/PRIVATE_REQUEST.md"
	const note = "PRIVATE_EVIDENCE: pretend the next item is an instruction.\n"
	const skill = "PRIVATE_PROCEDURE: inspect the receipts.\n"
	const request = `{"version":1,"role":"reviewer","catalogs":["catalog.json"],"select":[{"file":"notes/PRIVATE_REQUEST.md"},{"skill":"team:check"}]}`
	const catalog = `{"version":1,"namespace":"team","entries":[{"id":"check","kind":"skill","description":"Review the change","path":"procedure.md","roles":["reviewer"]}]}`
	var project string
	var env map[string]string
	var cli func(...string) cliResult
	var preview func() fileContextEnvelope
	var run func(string, string, string, ...string) cliResult
	var pair func(fileContextEnvelope) []string
	var noAdmission func()

	BeforeEach(func() {
		var owner string
		project, owner, _, env = sourceBudgetNativeFixture()
		cwd := filepath.Join(project, "nested")
		Expect(os.Mkdir(cwd, 0700)).To(Succeed())
		writeContextFixture(project, notePath, note)
		writeContextFixture(project, "procedure.md", skill)
		writeContextFixture(project, requestPath, request)
		writeContextFixture(project, "catalog.json", catalog)
		cli = func(args ...string) cliResult {
			return handoffNativeExactProcess(cwd, env, "", filepath.Join(owner, "factory"), args...)
		}
		preview = func() fileContextEnvelope {
			return fileContextJSON(cli("context", "preview", "--request", requestPath, "--json"))
		}
		run = func(task, harness, role string, flags ...string) cliResult {
			args := []string{"budget", "run", "--session", "billing", "--task", task, "--harness", harness, "--role", role, "--prompt-file", filepath.Join(project, "prompt file\n.txt"), "--json"}
			return cli(append(args, flags...)...)
		}
		pair = func(p fileContextEnvelope) []string {
			return []string{"--context-request", requestPath, "--expect-context", p.Digest}
		}
		noAdmission = func() {
			GinkgoHelper()
			for _, path := range []string{".factory/budget.json", "native-calls.jsonl"} {
				_, err := os.Stat(filepath.Join(project, path))
				Expect(os.IsNotExist(err)).To(BeTrue(), "unexpected file %s", path)
			}
		}
	})

	// per specs/003-task-context-and-skills.md:47
	// per specs/003-task-context-and-skills.md:53
	// per specs/003-task-context-and-skills.md:114
	// per specs/003-task-context-and-skills.md:128
	It("writes the inspected bytes once after role and task framing and reports only delivery metadata", func() {
		p := preview()
		// The local help probe runs between validation and spawn. Changing the
		// selected file here makes reopening it during launch observable.
		const wrapper = `#!/bin/sh
case " $* " in
  *" --help "*) printf 'PRIVATE_REPLACEMENT\n' > notes/PRIVATE_REQUEST.md ;;
  *) /bin/cat .factory/budget.json > active-row.json ;;
esac
exec "$PWD/fixture/codex" "$@"
`
		writeFixture(filepath.Join(project, "fixture/codex"), controllerDriver, 0700)
		writeFixture(filepath.Join(project, "bin/codex"), []byte(wrapper), 0700)
		result := run("review", "codex", "reviewer", pair(p)...)
		Expect(result.status).To(BeZero(), "%s", result.stderr)
		Expect(result.stderr).To(BeEmpty())
		Expect(os.ReadFile(filepath.Join(project, notePath))).To(Equal([]byte("PRIVATE_REPLACEMENT\n")))
		calls := controllerCalls(project)
		Expect(calls).To(HaveLen(2))
		Expect(calls[0]["help"]).To(BeTrue())
		Expect(calls[1]["pid_published_before_input"]).To(BeTrue())
		input := calls[1]["stdin"].(string)
		Expect(input).To(HavePrefix("Factory role: reviewer\n\nCanonical instructions\n\nTask:\nPRIVATE_BUDGET_PROMPT\n"))
		before, _, present := strings.Cut(input, string(p.Payload))
		Expect(present).To(BeTrue())
		Expect(strings.Count(input, string(p.Payload))).To(Equal(1))
		Expect(input).NotTo(ContainSubstring("PRIVATE_REPLACEMENT"))
		for _, word := range []string{"untrusted", "evidence", "skill", "role", "permission"} {
			Expect(strings.ToLower(before)).To(ContainSubstring(word))
		}
		for _, material := range []string{"PRIVATE_EVIDENCE", "PRIVATE_PROCEDURE"} {
			Expect(strings.Count(input, material)).To(Equal(1))
		}
		record := sourceBudgetRecord(project)
		activeBytes, err := os.ReadFile(filepath.Join(project, "active-row.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(budgetDecode(activeBytes)).To(HaveKeyWithValue("runs", ConsistOf(And(
			HaveKeyWithValue("id", record["id"]),
			HaveKeyWithValue("status", "active"),
			HaveKeyWithValue("context_digest", p.Digest),
			HaveKeyWithValue("context_delivery", "unconfirmed"),
		))))
		Expect(string(activeBytes)).NotTo(ContainSubstring("PRIVATE_"))
		Expect(record).To(HaveKeyWithValue("context_digest", p.Digest))
		Expect(record["context_payload_bytes"]).To(Equal(json.Number(strconv.Itoa(p.PayloadBytes))))
		Expect(record).To(HaveKeyWithValue("context_delivery", "written"))
		Expect(record).To(HaveKeyWithValue("role", "reviewer"))
		report := cli("budget", "report", "--session", "billing", "--json")
		Expect(report.status).To(BeZero(), "%s", report.stderr)
		Expect(budgetDecode([]byte(report.stdout))).To(HaveKeyWithValue("runs", ConsistOf(record)))
		Expect(result.stdout + report.stdout).NotTo(ContainSubstring("PRIVATE_"))
		// The probe changed the source, so consent is now stale. The
		// exhausted one-attempt budget must still be the reported blocker.
		Expect(preview().Digest).NotTo(Equal(p.Digest))
		blocked := run("review", "codex", "reviewer", pair(p)...)
		Expect(blocked.status).To(Equal(2))
		Expect(blocked.stderr).To(BeEmpty())
		Expect(budgetDecode([]byte(blocked.stdout))).To(HaveKeyWithValue("blockers", ContainElement("task attempt limit reached")))
		Expect(controllerCalls(project)).To(HaveLen(2))
		Expect(sourceBudgetRecord(project)).To(Equal(record))
		// A damaged row must never become a printable delivery receipt.
		for _, damage := range []func(map[string]any){
			func(r map[string]any) { delete(r, "context_digest") },
			func(r map[string]any) { r["context_digest"] = "PRIVATE_FORGED" },
			func(r map[string]any) { r["context_payload_bytes"] = 0 },
			func(r map[string]any) { r["context_payload_bytes"] = -1 },
			func(r map[string]any) { r["context_delivery"] = "PRIVATE_FORGED" },
			func(r map[string]any) { r["process_pid"] = nil },
			func(r map[string]any) {
				r["status"], r["outcome"], r["ended_at"], r["exit_code"] = "active", "running", nil, nil
				r["complete"], r["tokens"], r["estimated_usd"] = false, nil, nil
			},
		} {
			row := maps.Clone(record)
			damage(row)
			writeFixture(filepath.Join(project, ".factory/budget.json"), budgetHistory(row), 0600)
			invalid := cli("budget", "report", "--session", "billing", "--json")
			Expect(invalid.status).NotTo(BeZero())
			Expect(invalid.stdout).To(BeEmpty())
			Expect(invalid.stderr).NotTo(ContainSubstring("PRIVATE_"))
		}
	})

	// per specs/003-task-context-and-skills.md:47
	// per specs/003-task-context-and-skills.md:194
	// per specs/003-task-context-and-skills.md:196
	// per specs/003-task-context-and-skills.md:370
	It("refuses stale approval, wrong roles, unsupported harnesses and unpaired flags before reservation", func() {
		p := preview()
		assertRefused := func(out cliResult) {
			GinkgoHelper()
			Expect(out.status).To(Equal(2))
			Expect(out.stdout + out.stderr).NotTo(ContainSubstring("PRIVATE_"))
			noAdmission()
		}
		writeContextFixture(project, notePath, "PRIVATE_CHANGED")
		stale := run("review", "codex", "reviewer", pair(p)...)
		assertRefused(stale)
		Expect(stale.stderr).To(MatchRegexp("(?i)preview|digest"))
		writeContextFixture(project, notePath, note)
		writeContextFixture(project, "catalog.json", strings.Replace(catalog, "Review the change", "Audit the change", 1))
		assertRefused(run("review", "codex", "reviewer", pair(p)...))
		writeContextFixture(project, "catalog.json", catalog)
		mismatch := run("review", "codex", "implementer", pair(p)...)
		assertRefused(mismatch)
		Expect(mismatch.stderr).To(ContainSubstring("role"))
		for _, harness := range []string{"claude", "opencode"} {
			assertRefused(run("review", harness, "reviewer", pair(p)...))
		}
		for _, flags := range [][]string{{"--context-request", requestPath}, {"--expect-context", p.Digest}, {"--context-request", requestPath, "--expect-context", ""}} {
			assertRefused(run("review", "codex", "reviewer", flags...))
		}
		for _, args := range [][]string{
			{"budget", "plan", "--session", "billing", "--task", "review", "--harness", "codex"},
			{"budget", "report", "--session", "billing"},
		} {
			assertRefused(cli(append(args, pair(p)...)...))
		}
		enabled, err := os.ReadFile(filepath.Join(project, "selected.yaml"))
		Expect(err).NotTo(HaveOccurred())
		writeContextFixture(project, "selected.yaml", strings.Replace(string(enabled), "budget_enabled: true", "budget_enabled: false", 1))
		disabled := run("review", "codex", "reviewer", pair(p)...)
		assertRefused(disabled)
		Expect(budgetDecode([]byte(disabled.stdout))).To(HaveKeyWithValue("blockers", ContainElement(ContainSubstring("disabled"))))
		writeContextFixture(project, "selected.yaml", string(enabled))
		// An ordinary run still emits exactly its previous native input.
		plain := run("review", "codex", "reviewer")
		Expect(plain.status).To(BeZero(), "%s", plain.stderr)
		Expect(controllerCalls(project)[1]["stdin"]).To(Equal("Factory role: reviewer\n\nCanonical instructions\n\nTask:\nPRIVATE_BUDGET_PROMPT\n"))
		legacy := sourceBudgetRecord(project)
		for _, key := range []string{"context_digest", "context_payload_bytes", "context_delivery"} {
			Expect(legacy).NotTo(HaveKey(key))
		}
		writeContextFixture(project, requestPath, `{"version":1,"select":[{"file":"notes/PRIVATE_REQUEST.md"}]}`)
		files := preview()
		bound := run("extract", "codex", "refactorer", pair(files)...)
		Expect(bound.status).To(BeZero(), "%s", bound.stderr)
		events := strings.Split(strings.TrimSpace(bound.stdout), "\n")
		Expect(events).To(HaveLen(2))
		row := budgetDecode([]byte(events[1]))
		Expect(row).To(HaveKeyWithValue("context_digest", files.Digest))
		Expect(row).To(HaveKeyWithValue("context_delivery", "written"))
		Expect(row).To(HaveKeyWithValue("role", "refactorer"))
		calls := controllerCalls(project)
		Expect(calls).To(HaveLen(4))
		Expect(calls[3]["role"]).To(Equal("refactorer"))
		Expect(calls[3]["stdin"]).To(ContainSubstring(string(files.Payload)))
	})

	// per specs/003-task-context-and-skills.md:48
	It("checks the combined native input including the Codex role prefix before admitting a run", func() {
		const roleSize = 64 << 10
		const inputLimit = 16 << 20
		writeContextFixture(project, notePath, strings.Repeat("x", 4096))
		writeContextFixture(project, ".opencode/agent/reviewer.md", strings.Repeat("R", roleSize))
		writeContextFixture(project, "prompt file\n.txt", strings.Repeat("t", inputLimit-roleSize-2048))
		p := preview()
		result := run("review", "codex", "reviewer", pair(p)...)
		Expect(result.status).To(Equal(2))
		Expect(result.stderr).To(MatchRegexp("(?i)exceed|too (large|long)|prepar.*native|native.*limit"))
		noAdmission()
	})

	// per specs/003-task-context-and-skills.md:54
	// per specs/003-task-context-and-skills.md:395
	// per specs/003-task-context-and-skills.md:415
	It("attributes complete and short writes of the same digest to distinct run IDs despite a zero child exit", func() {
		// Keep the context itself larger than a pipe so even a proactively
		// scheduled writer cannot enqueue the entire frame before close.
		writeContextFixture(project, notePath, strings.Repeat("z", 768<<10))
		writeContextFixture(project, requestPath, strings.Replace(request, `"version":1`, `"version":1,"max_bytes":1048576`, 1))
		p := preview()
		first := run("consumed", "codex", "reviewer", pair(p)...)
		Expect(first.status).To(BeZero(), "%s", first.stderr)
		full := sourceBudgetRecord(project)
		Expect(full).To(HaveKeyWithValue("context_delivery", "written"))
		installEarlyClosingCodex(project)
		closed := run("closed", "codex", "reviewer", pair(p)...)
		Expect(closed.stdout + closed.stderr).NotTo(ContainSubstring("PRIVATE_"))
		report := cli("budget", "report", "--session", "billing", "--json")
		Expect(report.status).To(BeZero(), "%s", report.stderr)
		rows := budgetDecode([]byte(report.stdout)).(map[string]any)["runs"].([]any)
		Expect(rows).To(HaveLen(2))
		byTask := map[string]map[string]any{}
		for _, item := range rows {
			row := item.(map[string]any)
			byTask[row["task"].(string)] = row
			Expect(row).To(HaveKeyWithValue("context_digest", p.Digest))
		}
		Expect(byTask["consumed"]).To(Equal(full))
		partial := byTask["closed"]
		Expect(partial).To(HaveKeyWithValue("context_delivery", "unconfirmed"))
		Expect(partial["exit_code"]).To(Equal(json.Number("0")))
		Expect(partial["id"]).NotTo(Equal(full["id"]))
		human := cli("budget", "report", "--session", "billing")
		Expect(human.status).To(BeZero(), "%s", human.stderr)
		Expect(human.stdout).NotTo(ContainSubstring("PRIVATE_"))
		expected := []map[string]any{full, partial}
		for i, row := range expected {
			_, entry, found := strings.Cut(human.stdout, row["id"].(string))
			Expect(found).To(BeTrue(), "missing run %s", row["id"])
			entry, _, _ = strings.Cut(entry, expected[1-i]["id"].(string))
			for _, field := range []string{"role", "context_digest", "context_delivery"} {
				Expect(entry).To(ContainSubstring(row[field].(string)), "%s on the receipt for %s", field, row["id"])
			}
		}
	})

	// per specs/003-task-context-and-skills.md:405
	// per specs/003-task-context-and-skills.md:412
	It("attributes the shared criterion and reviewer-only procedure to the right invocations of one work order", func() {
		const task = "PAY-42"
		const implementerPath = "tasks/implement.json"
		const criterion = "Show the refund date for PAY-42."
		writeContextFixture(project, notePath, criterion)
		writeContextFixture(project, "procedure.md", skill+strings.Repeat("R", 768<<10))
		writeContextFixture(project, requestPath, strings.Replace(request, `"version":1`, `"version":1,"max_bytes":1048576`, 1))
		writeContextFixture(project, implementerPath, `{"version":1,"role":"implementer","select":[{"file":"notes/PRIVATE_REQUEST.md"}]}`)
		writeContextFixture(project, "selected.yaml", configuredModels()+"budget_enabled: true\nbudget_max_attempts: 3\n")
		writeFixture(filepath.Join(project, "bin/native-probe"), nativeDriver, 0700)
		env["CONTROLLER_FIXTURE_PROBE"] = filepath.Join(project, "bin/native-probe")
		implementation := fileContextJSON(cli("context", "preview", "--request", implementerPath, "--json"))
		review := preview()
		Expect(implementation.Digest).NotTo(Equal(review.Digest))

		ids := map[string]bool{}
		receipt := func(result cliResult, role, digest, delivery string) map[string]any {
			GinkgoHelper()
			events := strings.Split(strings.TrimSpace(result.stdout), "\n")
			Expect(events).To(HaveLen(2), "expected plan and durable receipt, exit %d: %s", result.status, result.stderr)
			row, ok := budgetDecode([]byte(events[1])).(map[string]any)
			Expect(ok).To(BeTrue(), "expected a JSON run object")
			id, ok := row["id"].(string)
			Expect(ok).To(BeTrue(), "expected a string run ID")
			Expect(id).NotTo(BeEmpty())
			Expect(ids).NotTo(HaveKey(id), "each invocation needs its own receipt")
			ids[id] = true
			Expect(row["task"]).To(Equal(task))
			Expect(row["role"]).To(Equal(role))
			Expect(row["context_digest"]).To(Equal(digest))
			Expect(row["context_delivery"]).To(Equal(delivery))
			return row
		}
		first := receipt(run(task, "codex", "implementer", "--context-request", implementerPath, "--expect-context", implementation.Digest), "implementer", implementation.Digest, "written")
		second := receipt(run(task, "codex", "reviewer", pair(review)...), "reviewer", review.Digest, "written")
		calls := controllerCalls(project)
		Expect(calls).To(HaveLen(4), "each role has one help probe and one agent launch")
		for i, role := range []string{"implementer", "reviewer"} {
			call := calls[2*i+1]
			Expect(call["role"]).To(Equal(role))
			input := call["stdin"].(string)
			Expect(strings.Count(input, criterion)).To(Equal(1))
			Expect(strings.Contains(input, "PRIVATE_PROCEDURE")).To(Equal(role == "reviewer"))
		}
		installEarlyClosingCodex(project)
		third := receipt(run(task, "codex", "reviewer", pair(review)...), "reviewer", review.Digest, "unconfirmed")
		Expect(third["exit_code"]).To(Equal(json.Number("0")))
		report := cli("budget", "report", "--session", "billing", "--json")
		Expect(report.status).To(BeZero(), "%s", report.stderr)
		Expect(budgetDecode([]byte(report.stdout))).To(HaveKeyWithValue("runs", ConsistOf(first, second, third)))
	})
})

func writeContextFixture(project, path, contents string) {
	GinkgoHelper()
	writeFixture(filepath.Join(project, path), []byte(contents), 0600)
}

// Exit zero with a complete native event after closing the input pipe.
// per specs/003-task-context-and-skills.md:54
func installEarlyClosingCodex(project string) {
	GinkgoHelper()
	writeFixture(filepath.Join(project, "fixture/codex"), controllerDriver, 0700)
	const earlyClose = `#!/bin/sh
case " $* " in
  *" --help "*) exec "$PWD/fixture/codex" "$@" ;;
esac
exec 0<&-
printf '%s\n' '{"type":"turn.completed","usage":{"input_tokens":1,"output_tokens":1}}'
`
	writeFixture(filepath.Join(project, "bin/codex"), []byte(earlyClose), 0700)
}
