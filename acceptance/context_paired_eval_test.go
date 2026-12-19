package acceptance_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func pairRead(path string) []byte {
	GinkgoHelper()
	data, err := os.ReadFile(path)
	Expect(err).NotTo(HaveOccurred(), "%s", path)
	return data
}

func pairHash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func pairLogLines(path string) int {
	GinkgoHelper()
	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	Expect(err).NotTo(HaveOccurred(), "%s", path)
	lines := 0
	for range strings.Lines(string(body)) {
		lines++
	}
	return lines
}

func pairComparisonID(inputs map[string]any) string {
	GinkgoHelper()
	data, err := json.Marshal(inputs) // Keys are ordered. Run IDs, paths and timings are excluded.
	Expect(err).NotTo(HaveOccurred())
	return pairHash(data)
}

// Read the admission decision and optional run receipt separately from the golden score.
// per specs/003-task-context-and-skills.md:501
func pairBudgetEvents(evidence string) (plan, receipt map[string]any) {
	GinkgoHelper()
	for line := range strings.Lines(string(pairRead(filepath.Join(evidence, "budget.jsonl")))) {
		event, ok := budgetDecode([]byte(line)).(map[string]any)
		Expect(ok).To(BeTrue(), "expected a JSON budget event")
		if _, exists := event["configuration"]; exists {
			Expect(plan).To(BeNil())
			plan = event
		}
		if _, exists := event["id"]; exists {
			Expect(receipt).To(BeNil())
			receipt = event
		}
	}
	Expect(plan).NotTo(BeNil())
	return plan, receipt
}

var _ = Describe("Offline paired context evaluation", func() {
	// per specs/003-task-context-and-skills.md:495
	// per specs/003-task-context-and-skills.md:501
	// per specs/003-task-context-and-skills.md:508
	It("scores one refund boundary with and without approved context under equivalent fresh budgets", func() {
		const model = "fixture/refund-v1"
		const enabledConfig = "claude_default_model: " + model + "\nclaude_frontier_model: " + model + "\nbudget_enabled: true\nbudget_max_attempts: 1\nbudget_max_session_runs: 1\nbudget_max_concurrent: 1\nbudget_timeout_seconds: 30\nbudget_session_seconds: 60\n"
		const goldenTimeout = "60"
		t := GinkgoT()
		root := t.TempDir()
		fixture, err := filepath.Abs("../eval/experiments/context-pair")
		Expect(err).NotTo(HaveOccurred())
		runner, native := filepath.Join(fixture, "budget-runner.sh"), filepath.Join(fixture, "claude")
		source := os.DirFS(filepath.Join(fixture, "task"))
		cli := filepath.Join(root, "factory")
		writeFixture(cli, candidateBinary, 0700)
		tools := t.TempDir()
		for _, name := range []string{"git", "sh"} {
			binary, err := exec.LookPath(name)
			Expect(err).NotTo(HaveOccurred())
			Expect(os.Symlink(binary, filepath.Join(tools, name))).To(Succeed())
		}
		configPath := filepath.Join(root, "budget.yaml")
		writeFixture(configPath, []byte(enabledConfig), 0600)
		env := map[string]string{
			"PATH": fixture + string(os.PathListSeparator) + tools, "HOME": root, "TMPDIR": root,
			"GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.DevNull, "GORACE": "atexit_sleep_ms=0",
			"FACTORY_CONFIG": configPath, "PAIR_FACTORY": cli,
		}
		seed := t.TempDir()
		Expect(os.CopyFS(seed, source)).To(Succeed())
		git := func(args ...string) string {
			GinkgoHelper()
			result := handoffNativeExactProcess(seed, env, "", filepath.Join(tools, "git"), args...)
			Expect(result.status).To(BeZero(), "%s", result.stderr)
			return strings.TrimSpace(result.stdout)
		}
		git("init", "--quiet")
		git("add", "--force", "--", ".")
		tree := git("write-tree")
		preview := func() fileContextEnvelope {
			return fileContextJSON(handoffNativeExactProcess(seed, env, "", cli, "context", "preview", "--request", "request.json", "--json"))
		}
		approved := preview()
		prompt := pairRead(filepath.Join(seed, "task.md"))
		items := searchItems(approved).Items
		Expect(items).To(HaveLen(1))
		excerpt := pairRead(filepath.Join(seed, "policy.md"))
		Expect(items[0].Text).To(Equal(string(excerpt)))
		version := handoffNativeExactProcess(seed, env, "", native, "--version")
		Expect(version).To(Equal(cliResult{"refund-mock/1\n", "", 0}))

		// The denied control never enters the scorer's attempted-run denominator.
		denied, deniedWork := maps.Clone(env), t.TempDir()
		deniedEvidence := filepath.Join(t.TempDir(), "receipts")
		denied["PAIR_EVIDENCE"], denied["FACTORY_CONFIG"] = deniedEvidence, filepath.Join(root, "disabled.yaml")
		writeFixture(denied["FACTORY_CONFIG"], []byte(strings.Replace(enabledConfig, "budget_enabled: true", "budget_enabled: false", 1)), 0600)
		Expect(os.CopyFS(deniedWork, source)).To(Succeed())
		refused := handoffNativeExactProcess(root, denied, "", runner, deniedWork)
		Expect(refused.status).To(Equal(2), "%s", refused.stderr)
		blocked, none := pairBudgetEvents(deniedEvidence)
		Expect(blocked["blockers"]).To(ContainElement(ContainSubstring("disabled")))
		Expect(blocked["configuration"]).To(HaveKeyWithValue("enabled", false))
		Expect(blocked["active_runs"]).To(Equal(json.Number("0")))
		Expect(none).To(BeNil())
		probes := pairLogLines(filepath.Join(deniedEvidence, "probes"))
		launches := pairLogLines(filepath.Join(deniedEvidence, "calls"))
		Expect(probes).To(BeZero())
		Expect(launches).To(BeZero())
		_, err = os.Lstat(filepath.Join(deniedEvidence, "oracle-cases"))
		Expect(err).To(MatchError(os.ErrNotExist))

		before, retryWork := installationSnapshot(deniedEvidence), t.TempDir()
		Expect(os.CopyFS(retryWork, source)).To(Succeed())
		retry := handoffNativeExactProcess(root, denied, "", runner, retryWork)
		Expect(retry.status).NotTo(BeZero())
		_, err = os.Lstat(filepath.Join(retryWork, ".git"))
		Expect(err).To(MatchError(os.ErrNotExist))
		Expect(installationSnapshot(deniedEvidence)).To(Equal(before))

		arms := map[string]map[string]any{}
		var worktrees []string
		var limits any
		for _, arm := range []string{"baseline", "treatment"} {
			scorer, evidence := t.TempDir(), filepath.Join(t.TempDir(), "receipts")
			task := filepath.Join(scorer, "eval/golden-tasks/refund")
			Expect(os.CopyFS(task, source)).To(Succeed())
			variables := maps.Clone(env)
			variables["PAIR_EVIDENCE"] = evidence
			wantPass, atBoundary := 0, "manual"
			if arm == "treatment" {
				variables["PAIR_CONTEXT_DIGEST"] = approved.Digest
				wantPass, atBoundary = 1, "automatic"
			}
			scored := handoffNativeExactProcess(scorer, variables, "", cli, "eval", "golden", "--harness", "claude", "--runner", runner, "--runs", "1", "--timeout", goldenTimeout)
			Expect(scored.status).To(BeZero(), "%s: %s", arm, scored.stderr)
			Expect(string(pairRead(filepath.Join(evidence, "tree")))).To(Equal(tree + "\n"))
			worktrees = append(worktrees, strings.TrimSpace(string(pairRead(filepath.Join(evidence, "worktree")))))
			Expect(string(pairRead(filepath.Join(evidence, "status")))).To(Equal("0\n"), "%s budget outcome", arm)
			plan, row := pairBudgetEvents(evidence)
			Expect(plan["blockers"]).To(BeEmpty())
			Expect(plan["remaining_attempts"]).To(Equal(json.Number("1")))
			Expect(plan["remaining_session_runs"]).To(Equal(json.Number("1")))
			if arm == "baseline" {
				limits = plan["configuration"]
			}
			Expect(plan["configuration"]).To(Equal(limits))
			Expect(limits).To(Equal(map[string]any{
				"enabled": true, "action": "stop", "estimated_usd": nil,
				"max_attempts": json.Number("1"), "max_session_runs": json.Number("1"), "max_concurrent": json.Number("1"),
				"timeout_seconds": json.Number("30"), "session_seconds": json.Number("60"),
			}))
			Expect(row).To(HaveKeyWithValue("model", model))
			Expect(row).To(HaveKeyWithValue("role", "implementer"))
			Expect(row).To(HaveKeyWithValue("harness", "claude"))
			Expect(row).To(HaveKeyWithValue("outcome", "completed"))
			Expect(row).To(HaveKeyWithValue("complete", true))
			id, ok := row["id"].(string)
			Expect(ok).To(BeTrue())
			Expect(id).NotTo(BeEmpty())
			calls := strings.Fields(string(pairRead(filepath.Join(evidence, "calls"))))
			Expect(calls).To(ConsistOf(fmt.Sprint(row["process_pid"])), "%s admitted native invocations", arm)
			input := pairRead(filepath.Join(evidence, "stdin"))
			if arm == "baseline" {
				Expect(row).NotTo(HaveKey("context_digest"))
				Expect(input).To(Equal(prompt))
			} else {
				Expect(row).To(HaveKeyWithValue("context_digest", approved.Digest))
				Expect(row).To(HaveKeyWithValue("context_delivery", "written"))
				Expect(row).To(HaveKeyWithValue("context_payload_bytes", json.Number(fmt.Sprint(approved.PayloadBytes))))
				Expect(input).To(HavePrefix(string(prompt)))
				Expect(input).To(HaveSuffix(string(approved.Payload)))
				Expect(bytes.Count(input, approved.Payload)).To(Equal(1))
			}
			var score orchestrationResults
			Expect(json.Unmarshal(pairRead(filepath.Join(scorer, "eval/results/claude-current.json")), &score)).To(Succeed())
			Expect(score.Harness).To(Equal("claude"))
			Expect(score.Runner).To(Equal(runner))
			Expect(score.Tasks).To(HaveLen(1))
			result := score.Tasks[0]
			Expect(result.Task).To(Equal("refund"))
			Expect(result.Runs).To(Equal(1))
			Expect(result.Passes).To(Equal(wantPass), "%s protected oracle result", arm)
			Expect(string(pairRead(filepath.Join(evidence, "oracle-cases")))).To(Equal("99 automatic\n100 " + atBoundary + "\n101 manual\n"))
			Expect(row["tokens"]).To(HaveKeyWithValue("input_tokens", json.Number("8")))
			Expect(row["tokens"]).To(HaveKeyWithValue("output_tokens", json.Number("3")))
			Expect(row["estimated_usd"]).To(Equal(json.Number("0")))
			Expect(row["elapsed_seconds"]).To(BeAssignableToTypeOf(json.Number("")))
			arms[arm] = map[string]any{"admitted": true, "run_id": id, "passed": result.Passes, "attempted": result.Runs,
				"elapsed_seconds": row["elapsed_seconds"], "synthetic_tokens": row["tokens"], "synthetic_estimated_usd": row["estimated_usd"]}
		}
		Expect(worktrees[0]).NotTo(Equal(worktrees[1]))
		Expect(arms["baseline"]["run_id"]).NotTo(Equal(arms["treatment"]["run_id"]))
		inputs := map[string]any{
			"schema": 1, "factory_sha256": pairHash(candidateBinary), "task_tree": tree, "prompt_sha256": pairHash(prompt),
			"oracle_sha256": pairHash(pairRead(filepath.Join(seed, "verify.sh"))), "runner_sha256": pairHash(pairRead(runner)),
			"harness": "claude", "harness_sha256": pairHash(pairRead(native)), "harness_version": strings.TrimSpace(version.stdout),
			"model": model, "role": "implementer", "budget_configuration": limits, "config_sha256": pairHash(pairRead(configPath)),
			"golden_runs": 1, "golden_timeout_seconds": goldenTimeout, "request_sha256": pairHash(pairRead(filepath.Join(seed, "request.json"))), "approved_digest": approved.Digest,
		}
		id := pairComparisonID(inputs)
		// A real edit to selected evidence invalidates the approval and paired result.
		writeContextFixture(seed, "policy.md", string(excerpt)+"A revised policy.\n")
		git("add", "--", "policy.md")
		revised := maps.Clone(inputs)
		revised["task_tree"], revised["approved_digest"] = git("write-tree"), preview().Digest
		Expect(revised["approved_digest"]).NotTo(Equal(approved.Digest))
		Expect(pairComparisonID(revised)).NotTo(Equal(id))
		AddReportEntry("context-pair", map[string]any{
			"comparison_id": id, "inputs": inputs, "arms": arms, "passed_difference": arms["treatment"]["passed"].(int) - arms["baseline"]["passed"].(int),
			"excerpt_bytes": len(excerpt), "payload_bytes": approved.PayloadBytes,
			"denied_control":   map[string]any{"admitted": false, "budget_exit": refused.status, "native_probes": probes, "native_launches": launches, "scored": false},
			"provider_billing": "unknown", "live_comparison": "unmeasured",
		}, ReportEntryVisibilityAlways)
	})
})
