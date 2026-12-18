package acceptance_test

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	adopterNote    = "team/acceptance.md"
	adopterSkill   = "team/reviewer.md"
	adopterCatalog = "team/skills.json"
	adopterRequest = "team/request.json"
)

// These files belong to the adopter before migration. Neither the installer nor
// a context command creates or rewrites them. per specs/003-task-context-and-skills.md:62
func adopterContextInputs() map[string]string {
	return map[string]string{
		adopterNote:    "# Refunds\nKeep the receipt available.\n",
		adopterSkill:   "Compare the receipt before and after migration.\n",
		adopterCatalog: skillCatalog("team", `{"kind":"skill","id":"review","path":"team/reviewer.md","description":"Review the receipt","roles":["reviewer"]}`),
		adopterRequest: `{"version":1,"role":"reviewer","catalogs":["team/skills.json"],"select":[{"file":"team/acceptance.md"},{"skill":"team:review"}]}`,
	}
}

// Inspect the original installed project and deliver its approval on the
// prepared disposable checkout. Budget records never enter the rollback subject.
// per specs/003-task-context-and-skills.md:47
// per specs/003-task-context-and-skills.md:357
// per specs/003-task-context-and-skills.md:493
func integratedAdopterContext(f handoffBootstrapFixture, installed, checkout, label string) {
	GinkgoHelper()
	start := time.Now()
	env := maps.Clone(f.environment)
	run := func(root string, args ...string) cliResult {
		return handoffNativeExactProcess(filepath.Join(root, "team"), env, "", filepath.Join(root, "factory"), args...)
	}
	generated := run(installed, "context", "catalog", "markdown", "--namespace", "refunds", "--level", "1", "--", adopterNote)
	Expect(generated.status).To(BeZero(), "%s", generated.stderr)
	Expect(syncJSON(generated.stdout)).To(HaveKeyWithValue("entries", ConsistOf(HaveKeyWithValue("path", adopterNote))))
	const generatedPath = "team/generated.json"
	writeContextFixture(checkout, generatedPath, generated.stdout)
	valid := run(checkout, "context", "validate", "--catalog", generatedPath, "--catalog", adopterCatalog)
	Expect(valid.status).To(BeZero(), "%s", valid.stderr)
	listed := run(installed, "context", "skills", "--catalog", adopterCatalog)
	Expect(listed.status).To(BeZero(), "%s", listed.stderr)
	Expect(listed.stdout).To(ContainSubstring("team:review"))
	inputs := adopterContextInputs()
	approval := fileContextJSON(run(installed, "context", "preview", "--request", adopterRequest, "--json"))
	Expect(searchItems(approval).Items).To(HaveExactElements(HaveField("Text", inputs[adopterNote]), HaveField("Text", inputs[adopterSkill])))

	// Only this temporary runner can invoke the recording Claude substitute.
	// per specs/003-task-context-and-skills.md:48
	tools := GinkgoT().TempDir()
	writeFixture(filepath.Join(tools, "claude"), []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$HANDOFF_RECORD_DIR/context-calls"
if [ "$1" = "--help" ]; then printf '%s\n' '--print --output-format --agent --permission-mode --model'; exit 0; fi
/bin/cat > "$HANDOFF_RECORD_DIR/context-stdin"
printf '%s\n' '{"type":"result","subtype":"success","result":"reviewed","usage":{"input_tokens":3,"output_tokens":2,"cache_creation_input_tokens":0,"cache_read_input_tokens":0},"total_cost_usd":0}'
`), 0700)
	env["PATH"] = tools + string(os.PathListSeparator) + env["PATH"]
	budgetRun := func(task string, flags ...string) cliResult {
		args := []string{"budget", "run", "--harness", "claude", "--role", "reviewer", "--session", "adoption", "--task", task, "--prompt-file", filepath.Join(checkout, "application.txt"), "--json"}
		return run(checkout, append(args, flags...)...)
	}
	disabled := budgetRun("ordinary")
	Expect(disabled.status).To(Equal(2), "%+v", disabled)
	Expect(budgetDecode([]byte(disabled.stdout))).To(HaveKeyWithValue("blockers", ContainElement(ContainSubstring("disabled"))))
	config, err := os.ReadFile(filepath.Join(checkout, "factory.yaml"))
	Expect(err).NotTo(HaveOccurred())
	// The v0.1.6 adopter can opt in by adding the key to its preserved config.
	configText := strings.Replace(string(config), "\nbudget_enabled: false\n", "\n", 1)
	writeContextFixture(checkout, "factory.yaml", configText+"\nbudget_enabled: true\n")
	flags := []string{"--context-request", adopterRequest, "--expect-context", approval.Digest}
	writeContextFixture(checkout, adopterSkill, "Changed after approval.\n")
	stale := budgetRun("inspected", flags...)
	Expect(stale.status).To(Equal(2), "%+v", stale)
	Expect(stale.stderr).To(MatchRegexp("(?i)digest|preview"))
	for _, path := range []string{filepath.Join(f.records, "context-calls"), filepath.Join(checkout, ".factory/budget.json")} {
		_, err := os.Lstat(path)
		Expect(os.IsNotExist(err)).To(BeTrue(), "unexpected admission: %s", path)
	}
	writeContextFixture(checkout, adopterSkill, inputs[adopterSkill])
	managed := budgetRun("inspected", flags...)
	Expect(managed.status).To(BeZero(), "%+v", managed)
	captured, err := os.ReadFile(filepath.Join(f.records, "context-stdin"))
	Expect(err).NotTo(HaveOccurred())
	Expect(strings.Count(string(captured), string(approval.Payload))).To(Equal(1))
	row := sourceBudgetRecord(checkout)
	Expect(row).To(HaveKeyWithValue("complete", true))
	Expect(row).To(HaveKeyWithValue("context_digest", approval.Digest))
	Expect(row).To(HaveKeyWithValue("context_delivery", "written"))
	plain := budgetRun("ordinary")
	Expect(plain.status).To(BeZero(), "%+v", plain)
	Expect(os.ReadFile(filepath.Join(f.records, "context-stdin"))).To(Equal([]byte("application canary\n")))
	_, err = os.Stat(filepath.Join(installed, ".factory/budget.json"))
	Expect(os.IsNotExist(err)).To(BeTrue(), "the installation used for rollback must have no new ledger")
	AddReportEntry("integrated-adopter."+label+".context", map[string]any{"digest": approval.Digest, "payload_bytes": approval.PayloadBytes, "elapsed_seconds": time.Since(start).Seconds()}, ReportEntryVisibilityAlways)
}
