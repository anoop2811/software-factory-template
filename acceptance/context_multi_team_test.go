package acceptance_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Disposable multi-team context rehearsal", func() {
	// per specs/003-task-context-and-skills.md:44
	// per specs/003-task-context-and-skills.md:48
	// per specs/003-task-context-and-skills.md:493
	// per specs/003-task-context-and-skills.md:511
	It("hands the same approved payments review to Codex, Claude Code and OpenCode", func() {
		project, owner, _, env := sourceBudgetNativeFixture()
		example := os.DirFS("../examples/context/multi-team/project")
		Expect(os.CopyFS(project, example)).To(Succeed())
		paths, err := fs.Glob(example, "*")
		Expect(err).NotTo(HaveOccurred())
		imageGit(project, append([]string{"add", "--force", "--"}, paths...)...)
		imageGit(project, "commit", "--quiet", "-m", "test: capture team-owned inputs")
		revision := imageGit(project, "rev-parse", "HEAD")
		writeContextFixture(project, "selected.yaml", configuredModels()+"budget_enabled: true\nbudget_max_attempts: 3\n")
		var commands [][]string
		cli := func(args ...string) cliResult {
			commands = append(commands, slices.Clone(args))
			return handoffNativeExactProcess(project, env, "", filepath.Join(owner, "factory"), args...)
		}
		preview := func(request string) fileContextEnvelope {
			return fileContextJSON(cli("context", "preview", "--request", request, "--json"))
		}
		type source struct{ id, path string }
		expectItems := func(p fileContextEnvelope, sources ...source) string {
			GinkgoHelper()
			items := searchItems(p).Items
			Expect(items).To(HaveLen(len(sources)))
			Expect(p.Included).To(HaveLen(len(items)))
			Expect(p.Omitted).To(BeEmpty())
			var citations []string
			for i, want := range sources {
				content, err := fs.ReadFile(example, want.path)
				Expect(err).NotTo(HaveOccurred())
				Expect(items[i].Text).To(Equal(string(content)), "%s", want.path)
				Expect(items[i].Citations).To(HaveLen(1))
				Expect(items[i].Citations[0].ID).To(Equal(want.id))
				Expect(items[i].Citations[0].Path).To(Equal(want.path))
				Expect(p.Included[i].Citations).To(HaveLen(1))
				citations = append(citations, string(p.Included[i].Citations[0]))
			}
			AddReportEntry(sources[0].id+".citations", citations, ReportEntryVisibilityAlways)
			return items[0].Text
		}
		approved := preview("review.json")
		// per docs/DECISION_LOG.md:9627
		Expect(approved.PayloadBytes).To(Equal(1082))
		Expect(approved.Digest).To(Equal("36b5ca7389551e887aa64024f256194f813a4060e6b7e04d40c90631152d2c7f"))
		payments := expectItems(approved, source{"payments:refund", "payments/refund.feature"}, source{"", "shared/refund.yaml"}, source{"payments:review", "handbook/review.md"})
		writeContextFixture(project, "counterpart.json", `{"version":1,"catalogs":["payments/catalog.json","storefront/catalog.json"],"select":[{"source":"storefront:refund"}]}`)
		storefront := expectItems(preview("counterpart.json"), source{"storefront:refund", "storefront/refund.md"})
		Expect(payments).NotTo(Equal(storefront), "two independent team requirements must have distinct evidence")

		const session, task = "multi-team", "refund-review"
		reviewFlags := []string{"--session", session, "--task", task, "--role", "reviewer", "--prompt-file", "prompt.txt", "--context-request", "review.json", "--expect-context", approved.Digest, "--json"}
		var receipts []map[string]any
		var ids []string
		var afterFirst int
		callsRead := 0
		for i, h := range []struct{ name, verb string }{{"codex", "exec"}, {"claude", "-p"}, {"opencode", "run"}} {
			result := cli(append([]string{"budget", "run", "--harness", h.name}, reviewFlags...)...)
			Expect(result.status).To(BeZero(), "%s: %s", h.name, result.stderr)
			if i == 0 {
				afterFirst = len(commands)
			}
			var runRows []map[string]any
			for line := range strings.Lines(result.stdout) {
				event, ok := budgetDecode([]byte(line)).(map[string]any)
				Expect(ok).To(BeTrue(), "expected a %s JSON event object", h.name)
				if _, hasID := event["id"]; hasID {
					runRows = append(runRows, event)
				}
			}
			Expect(runRows).To(HaveLen(1), "expected one %s receipt with a run ID", h.name)
			row := runRows[0]
			Expect(row).To(HaveKeyWithValue("harness", h.name))
			Expect(row).To(HaveKeyWithValue("role", "reviewer"))
			Expect(row).To(HaveKeyWithValue("task", task))
			Expect(row).To(HaveKeyWithValue("complete", true))
			Expect(row).To(HaveKeyWithValue("context_digest", approved.Digest))
			Expect(row).To(HaveKeyWithValue("context_delivery", "written"))
			Expect(row).To(HaveKeyWithValue("context_payload_bytes", json.Number(strconv.Itoa(approved.PayloadBytes))))
			id, ok := row["id"].(string)
			Expect(ok).To(BeTrue())
			Expect(id).NotTo(BeEmpty())
			Expect(ids).NotTo(ContainElement(id))
			ids, receipts = append(ids, id), append(receipts, row)

			calls := controllerCalls(project)
			var launches int
			for _, call := range calls[callsRead:] {
				if _, launched := call["pid"]; !launched {
					continue // Local capability probes do not run the task.
				}
				launches++
				Expect(call["pid"]).To(Equal(row["process_pid"]))
				Expect(call["argv"].([]any)[0]).To(Equal(h.verb))
				input := call["stdin"].(string)
				Expect(input).To(HaveSuffix(string(approved.Payload)))
				Expect(strings.Count(input, string(approved.Payload))).To(Equal(1))
			}
			Expect(launches).To(Equal(1), "actual %s task invocations", h.name)
			callsRead = len(calls)
		}
		switches := commands[afterFirst:]
		Expect(switches).To(HaveLen(2), "all factory commands between first delivery and the final report")
		for i, harness := range []string{"claude", "opencode"} {
			Expect(switches[i]).To(Equal(append([]string{"budget", "run", "--harness", harness}, reviewFlags...)))
		}
		report := cli("budget", "report", "--session", session, "--json")
		Expect(report.status).To(BeZero(), "%s", report.stderr)
		Expect(budgetDecode([]byte(report.stdout))).To(HaveKeyWithValue("runs", ConsistOf(receipts)))
		Expect(imageGit(project, "rev-parse", "HEAD")).To(Equal(revision))
		Expect(imageGit(project, append([]string{"status", "--porcelain", "--untracked-files=all", "--"}, paths...)...)).To(BeEmpty())
		AddReportEntry("multi-team.context", map[string]any{"digest": approved.Digest, "payload_bytes": approved.PayloadBytes,
			"switch_commands_after_first": len(switches), "switch_argv": switches, "run_ids": ids, "source_tree": strings.TrimSpace(imageGit(project, "rev-parse", "HEAD^{tree}"))}, ReportEntryVisibilityAlways)
	})
})
