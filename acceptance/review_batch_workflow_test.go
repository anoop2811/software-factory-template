package acceptance_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

type ciReviewWorkflow struct {
	Name        string            `yaml:"name"`
	On          map[string]any    `yaml:"on"`
	Concurrency any               `yaml:"concurrency"`
	CacheMode   string            `yaml:"cache-mode"`
	Permissions map[string]string `yaml:"permissions"`
	Env         map[string]string `yaml:"env"`
	Jobs        map[string]struct {
		If          string            `yaml:"if"`
		Needs       string            `yaml:"needs"`
		Permissions map[string]string `yaml:"permissions"`
		Outputs     map[string]string `yaml:"outputs"`
		Concurrency struct {
			Group  string `yaml:"group"`
			Cancel bool   `yaml:"cancel-in-progress"`
		} `yaml:"concurrency"`
		CacheMode      string            `yaml:"cache-mode"`
		TimeoutMinutes int               `yaml:"timeout-minutes"`
		Env            map[string]string `yaml:"env"`
		Steps          []ciReviewStep    `yaml:"steps"`
	} `yaml:"jobs"`
}

type ciReviewStep struct {
	Name string            `yaml:"name"`
	ID   string            `yaml:"id"`
	Uses string            `yaml:"uses"`
	If   string            `yaml:"if"`
	Run  string            `yaml:"run"`
	Env  map[string]string `yaml:"env"`
	With map[string]any    `yaml:"with"`
}

func ciReviewLoadWorkflow(path string) ciReviewWorkflow {
	GinkgoHelper()
	data, err := os.ReadFile(filepath.Join("..", path))
	Expect(err).NotTo(HaveOccurred())
	var workflow ciReviewWorkflow
	Expect(yaml.Unmarshal(data, &workflow)).To(Succeed())
	return workflow
}

func ciReviewNativeStep(workflow ciReviewWorkflow) ciReviewStep {
	GinkgoHelper()
	for _, job := range workflow.Jobs {
		for _, step := range job.Steps {
			if step.ID == "review" {
				return step
			}
		}
	}
	Fail("missing independently identifiable native Review step")
	return ciReviewStep{}
}

const repositoryReviewPath = ".github/workflows/adversarial-review.yml"

func ciReviewWorkflowEntries() []TableEntry {
	return []TableEntry{Entry("repository", repositoryReviewPath), Entry("generated adopter", "packs/review-lane/review-pr.yml")}
}

var _ = Describe("Budgeted review workflow security and publication", func() {
	// per docs/adr/0112-bounded-parallel-review.md:79
	// per docs/adr/0112-bounded-parallel-review.md:94
	DescribeTable("bounds hosted execution and grants cache write access only to the trusted review job", func(path string) {
		workflow := ciReviewLoadWorkflow(path)
		Expect(workflow.CacheMode).NotTo(BeElementOf("write", "write-only"), "write access must be scoped to the trusted review job")
		for name, job := range workflow.Jobs {
			if name != "review" {
				Expect(job.CacheMode).NotTo(BeElementOf("write", "write-only"))
				continue
			}
			Expect(job.CacheMode).To(Equal("write"))
			Expect(job.TimeoutMinutes).To(BeNumerically(">", 0))
			Expect(job.TimeoutMinutes).To(BeNumerically("<=", 20))
		}
		review := ciReviewNativeStep(workflow)
		for _, key := range []string{"REVIEW_PARALLELISM", "REVIEW_BATCH_TIMEOUT_SECONDS"} {
			Expect(review.Env[key]).To(ContainSubstring("vars." + key))
		}
		Expect(review.Env["REVIEW_TIMEOUT_SECONDS"]).To(ContainSubstring("'1080'"))
	}, ciReviewWorkflowEntries())
	// per docs/adr/0100-batched-review.md:112
	// per docs/adr/0100-batched-review.md:116
	It("publishes a safe legacy timeout reason without copying private provider stderr", func() {
		workflow := ciReviewLoadWorkflow("packs/review-lane/review-pr.yml")
		var script string
		for _, step := range workflow.Jobs["review"].Steps {
			if strings.Contains(strings.ToLower(step.Name), "review legacy") {
				script = step.Run
			}
		}
		Expect(script).NotTo(BeEmpty())
		for _, expectedBase := range []string{ciReviewBase, ""} {
			root := GinkgoT().TempDir()
			metadata := `{"head":{"sha":"` + ciReviewHead + `","repo":{"full_name":"fixture/project"}},"base":{"sha":"` + ciReviewBase + `","ref":"main","repo":{"full_name":"fixture/project"}}}`
			writeFixture(filepath.Join(root, "metadata.json"), []byte(metadata), 0600)
			writeFixture(filepath.Join(root, "tools/gh"), []byte("#!/bin/sh\ncase \"$*\" in\n*--body-file*) while [ \"$1\" != --body-file ]; do shift; done; cat \"$2\" > \"$CAPTURE_COMMENT\" ;;\n*Accept:*) printf 'fixture diff\\n' ;;\n*) cat \"$FIXTURE_METADATA\" ;;\nesac\n"), 0700)
			writeFixture(filepath.Join(root, "scripts/adversarial-review.sh"), []byte("#!/bin/sh\nprintf 'adversarial-review: request timed out.\\nPRIVATE_PROVIDER_ERROR PRIVATE_API_KEY\\n' >&2\nexit 1\n"), 0700)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "bash", "-e", "-c", script) // #nosec G204 G702 -- reviewed legacy workflow step with inert test-owned gh/reviewer; no model or PR code.
			cmd.Dir = root
			comment := filepath.Join(root, "posted-comment")
			cmd.Env = []string{"PATH=" + filepath.Join(root, "tools") + string(os.PathListSeparator) + os.Getenv("PATH"), "PR=7", "REPO=fixture/project", "EXPECTED_BASE=" + expectedBase, "EXPECTED_HEAD=" + ciReviewHead, "DEFAULT_BRANCH=main", "RUNNER_TEMP=" + root, "MAX_DIFF_BYTES=200000", "REVIEW_API_KEY=PRIVATE_API_KEY", "FIXTURE_METADATA=" + filepath.Join(root, "metadata.json"), "CAPTURE_COMMENT=" + comment}
			output, err := cmd.CombinedOutput()
			Expect(ctx.Err()).NotTo(HaveOccurred(), "legacy fixture watchdog: %s", output)
			var exit *exec.ExitError
			Expect(errors.As(err, &exit)).To(BeTrue(), "%s", output)
			Expect(exit.ExitCode()).To(Equal(1))
			body, err := os.ReadFile(comment)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(body)).NotTo(ContainSubstring("PRIVATE_"))
			Expect(string(body)).To(ContainSubstring("timed out"))
		}
	})
	// per docs/adr/0100-batched-review.md:83
	// per docs/adr/0100-batched-review.md:117
	// per docs/DECISION_LOG.md:9902
	DescribeTable("keeps executable checkout trusted and scopes credentials to review steps", func(path string) {
		workflow := ciReviewLoadWorkflow(path)
		Expect(workflow.On).To(HaveKey("workflow_dispatch"))
		permissions := workflow.Permissions
		if path == repositoryReviewPath {
			permissions = workflow.Jobs["review"].Permissions
		} else {
			Expect(workflow.On).To(HaveKey("pull_request_target"))
		}
		Expect(permissions).To(Equal(map[string]string{"contents": "read", "pull-requests": "write", "checks": "write"}))
		for _, value := range workflow.Env {
			Expect(value).NotTo(ContainSubstring("secrets."))
		}
		checkouts := 0
		for name, job := range workflow.Jobs {
			if path != repositoryReviewPath {
				Expect(job.If).To(And(ContainSubstring("head.repo.full_name == github.repository"), ContainSubstring("base.ref == github.event.repository.default_branch"), ContainSubstring("workflow_dispatch"), ContainSubstring("github.ref")))
				Expect(job.Env["EXPECTED_BASE"]).To(Equal("${{ github.event.pull_request.base.sha }}"))
			}
			for _, value := range job.Env {
				Expect(value).NotTo(ContainSubstring("secrets."))
			}
			for _, step := range job.Steps {
				if strings.HasPrefix(step.Uses, "actions/checkout@") {
					checkouts++
					ref, ok := step.With["ref"].(string)
					Expect(ok).To(BeTrue())
					if path == repositoryReviewPath {
						Expect(name).To(Equal("review"))
						Expect(ref).To(Equal("${{ github.sha }}"))
					} else {
						Expect(ref).To(And(ContainSubstring("github.event.pull_request.base.sha"), ContainSubstring("github.sha")))
					}
					Expect(ref).NotTo(ContainSubstring("head"))
					Expect(step.With["persist-credentials"]).To(BeFalse())
				}
				if step.ID != "review" && !strings.Contains(strings.ToLower(step.Name), "review legacy") {
					for key, value := range step.Env {
						// Official acquisition may authenticate GitHub, but never the model provider.
						// per docs/adr/0154-installed-review-workflow-migration.md:29
						if step.ID == "installed-client" && key == "GH_TOKEN" {
							Expect(value).To(Equal("${{ secrets.GITHUB_TOKEN }}"))
							continue
						}
						if name == "resolve" && step.ID == "lookup" && key == "GH_TOKEN" {
							Expect(value).To(BeElementOf("${{ secrets.GITHUB_TOKEN }}", "${{ github.token }}"))
							continue
						}
						Expect(value).NotTo(ContainSubstring("secrets."), "secret unexpectedly exposed to %s", step.Name)
					}
				}
			}
		}
		Expect(checkouts).To(Equal(1))
	}, ciReviewWorkflowEntries())
	// per docs/adr/0100-batched-review.md:103
	// per docs/adr/0100-batched-review.md:112
	DescribeTable("passes revision and artifact arguments literally to the shared native adapter", func(path string) {
		step := ciReviewNativeStep(ciReviewLoadWorkflow(path))
		for _, exitCode := range []string{"0", "37"} {
			temp, err := os.MkdirTemp("", "review workflow with spaces ")
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(os.RemoveAll, temp)
			client := filepath.Join(temp, "literal client")
			argsFile := filepath.Join(temp, "literal-args")
			bridgeFile := filepath.Join(temp, "bridge-env")
			writeFixture(client, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$RECORD_ARGS\"\nprintf '%s' \"${FACTORY_BRIDGE_PROTOCOL-unset}\" > \"$RECORD_BRIDGE\"\nexit \"$RECORD_EXIT\"\n"), 0700)
			cmd := exec.Command("bash", "-e", "-c", step.Run) // #nosec G204 G702 -- reviewed workflow step under an inert test-owned recording client; no model or PR content executes.
			cmd.Dir = temp
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "PR=7", "REPO=fixture/project", "EXPECTED_BASE=" + ciReviewBase, "EXPECTED_HEAD=" + ciReviewHead, "RUNNER_TEMP=" + temp, "REVIEW_GO_CLIENT=" + client, "RECORD_ARGS=" + argsFile, "RECORD_BRIDGE=" + bridgeFile, "RECORD_EXIT=" + exitCode, "FACTORY_BRIDGE_PROTOCOL=1"}
			Expect(cmd.Start()).To(Succeed())
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			var runErr error
			select {
			case runErr = <-done:
			case <-time.After(3 * time.Second):
				_ = cmd.Process.Kill()
				<-done
				Fail("workflow adapter invocation exceeded fixture watchdog")
			}
			if exitCode == "0" {
				Expect(runErr).NotTo(HaveOccurred())
			} else {
				var exit *exec.ExitError
				Expect(errors.As(runErr, &exit)).To(BeTrue())
				Expect(exit.ExitCode()).To(Equal(37))
			}
			data, err := os.ReadFile(argsFile)
			Expect(err).NotTo(HaveOccurred())
			args := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
			Expect(args[:2]).To(Equal([]string{"review-batch", "github"}))
			values := map[string]string{}
			Expect(len(args) % 2).To(BeZero())
			for i := 2; i < len(args); i += 2 {
				values[args[i]] = args[i+1]
			}
			Expect(values).To(Equal(map[string]string{"--pr": "7", "--repository": "fixture/project", "--expected-base": ciReviewBase, "--expected-head": ciReviewHead, "--output": filepath.Join(temp, "factory-review-output"), "--cache": filepath.Join(temp, "factory-review-cache")}))
			bridge, err := os.ReadFile(bridgeFile)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(bridge)).To(BeEmpty(), "public batch adapter must not inherit the legacy bridge protocol")
		}
	}, ciReviewWorkflowEntries())
	// per docs/adr/0100-batched-review.md:85
	DescribeTable("retains findings on failure and restores only dedicated completed-batch cache artifacts", func(path string) {
		workflow := ciReviewLoadWorkflow(path)
		artifacts, restores, saves := 0, 0, 0
		for _, job := range workflow.Jobs {
			for _, step := range job.Steps {
				if strings.HasPrefix(step.Uses, "actions/upload-artifact@") {
					artifacts++
					Expect(step.If).To(ContainSubstring("always()"))
					paths, ok := step.With["path"].(string)
					Expect(ok).To(BeTrue())
					Expect(paths).To(And(ContainSubstring("report.json"), ContainSubstring("review.md")))
				}
				if strings.HasPrefix(step.Uses, "actions/cache/restore@") {
					restores++
					Expect(step.With["path"]).To(ContainSubstring("factory-review-cache"))
					Expect(step.With["key"]).To(ContainSubstring("factory-review-v1"))
				}
				if strings.HasPrefix(step.Uses, "actions/cache/save@") {
					saves++
					Expect(step.If).To(ContainSubstring("always()"))
					Expect(step.With["path"]).To(ContainSubstring("factory-review-cache"))
				}
			}
		}
		Expect(artifacts).To(Equal(1))
		Expect(restores).To(Equal(1))
		Expect(saves).To(Equal(1))
	}, ciReviewWorkflowEntries())
})

// per docs/DECISION_LOG.md:9886
// per docs/DECISION_LOG.md:9892
// per docs/DECISION_LOG.md:9902
var _ = Describe("Repository review admission", func() {
	// per docs/DECISION_LOG.md:9886
	// per docs/DECISION_LOG.md:9902
	// per docs/DECISION_LOG.md:9913
	// per docs/DECISION_LOG.md:9925
	It("admits only a fresh Template CI request or a default branch dispatch before granting write access", func() {
		producer := ciReviewLoadWorkflow(".github/workflows/ci.yml")
		Expect(producer.Name).To(Equal("Template CI"))
		Expect(producer.On).To(HaveKeyWithValue("pull_request", HaveKeyWithValue("branches", ContainElement("main"))))
		w := ciReviewLoadWorkflow(repositoryReviewPath)
		Expect(w.On).To(HaveLen(2))
		Expect(w.On).To(HaveKeyWithValue("workflow_run", map[string]any{"workflows": []any{"Template CI"}, "types": []any{"requested"}}))
		Expect(w.Permissions).To(BeEmpty())
		Expect(w.Concurrency).To(BeNil(), "ineligible events must not cancel running reviews")
		Expect(w.Jobs).To(HaveLen(2))
		resolve, review := w.Jobs["resolve"], w.Jobs["review"]
		Expect(resolve.Permissions).To(Equal(map[string]string{"pull-requests": "read"}))
		Expect(resolve.TimeoutMinutes).To(Equal(1))
		Expect(review.TimeoutMinutes).To(Equal(19))
		for _, guard := range []string{"github.ref", "github.event.repository.default_branch", "workflow_dispatch", "workflow_run.event == 'pull_request'", "workflow_run.head_repository.full_name == github.repository", "workflow_run.path == '.github/workflows/ci.yml'", "workflow_run.run_attempt == 1", "github.run_attempt == 1"} {
			Expect(resolve.If).To(ContainSubstring(guard))
		}
		Expect(resolve.Steps).To(HaveLen(1))
		step := resolve.Steps[0]
		Expect(step.ID).To(Equal("lookup"))
		Expect(step.Uses).To(BeEmpty())
		Expect(step.Run).NotTo(ContainSubstring("${{"), "untrusted data must enter through the environment")
		Expect(step.Env["SOURCE_BRANCH"]).To(Equal("${{ github.event.workflow_run.head_branch }}"))
		Expect(step.Env["SOURCE_SHA"]).To(Equal("${{ github.event.workflow_run.head_sha }}"))
		Expect(step.Env["DEFAULT_BRANCH"]).To(Equal("${{ github.event.repository.default_branch }}"))
		Expect(step.Env["MANUAL_PR"]).To(Equal("${{ inputs.pr }}"))
		Expect(resolve.Outputs).To(Equal(map[string]string{
			"pr": "${{ steps.lookup.outputs.pr }}", "sha": "${{ steps.lookup.outputs.sha }}", "base": "${{ steps.lookup.outputs.base }}",
		}))
		Expect(review.Needs).To(Equal("resolve"))
		Expect(review.If).To(ContainSubstring("needs.resolve.outputs.pr"))
		Expect(review.Env["PR"]).To(Equal("${{ needs.resolve.outputs.pr }}"))
		Expect(review.Env["EXPECTED_HEAD"]).To(Equal("${{ needs.resolve.outputs.sha }}"))
		Expect(review.Env["EXPECTED_BASE"]).To(Equal("${{ needs.resolve.outputs.base }}"))
		Expect(review.Concurrency.Group).To(Equal("adversarial-review-${{ needs.resolve.outputs.pr }}-${{ needs.resolve.outputs.base }}-${{ needs.resolve.outputs.sha }}"))
		Expect(review.Concurrency.Cancel).To(BeTrue())
	})

	// per docs/DECISION_LOG.md:9892
	// per docs/DECISION_LOG.md:9899
	// per docs/DECISION_LOG.md:9920
	// per docs/DECISION_LOG.md:9925
	// per docs/DECISION_LOG.md:9935
	It("resolves a unique live identity without executing branch data or trusting upstream PR lists", func() {
		job := ciReviewLoadWorkflow(repositoryReviewPath).Jobs["resolve"]
		Expect(job.Steps).To(HaveLen(1))
		const branch = "topic/$(touch${IFS}pwned)"
		const trustedSHA = "3333333333333333333333333333333333333333"
		type pull struct {
			number                                                    int
			state, headRepo, headBranch, headSHA, baseBranch, baseSHA string
		}
		response := func(change func(*pull)) string {
			p := pull{7, "open", "fixture/project", branch, ciReviewHead, "main", ciReviewBase}
			if change != nil {
				change(&p)
			}
			ref := func(repo, branch, sha string) map[string]any {
				return map[string]any{"ref": branch, "sha": sha, "repo": map[string]string{"full_name": repo}}
			}
			data, err := json.Marshal(map[string]any{"number": p.number, "state": p.state,
				"head": ref(p.headRepo, p.headBranch, p.headSHA), "base": ref("fixture/project", p.baseBranch, p.baseSHA)})
			Expect(err).NotTo(HaveOccurred())
			return string(data)
		}
		pr := response(nil)
		list := func(change func(*pull)) string { return "[" + response(change) + "]" }
		for _, tc := range []struct{ name, manual, response, outcome string }{
			{"automatic", "", list(nil), "admit"},
			{"manual", "7", pr, "admit"},
			{"empty", "", "[]", "skip"},
			{"ambiguous", "", "[" + pr + "," + response(func(p *pull) { p.number = 8 }) + "]", "skip"},
			{"fork", "", list(func(p *pull) { p.headRepo = "other/project" }), "skip"},
			{"stale head", "", list(func(p *pull) { p.headSHA = ciReviewBase }), "skip"},
			{"invalid base", "", list(func(p *pull) { p.baseSHA = "not-a-sha" }), "skip"},
			{"manual invalid base", "7", response(func(p *pull) { p.baseSHA = "not-a-sha" }), "error"},
			{"wrong branch", "", list(func(p *pull) { p.headBranch = "elsewhere" }), "skip"},
			{"wrong target", "", list(func(p *pull) { p.baseBranch = "feature" }), "skip"},
			{"closed", "", list(func(p *pull) { p.state = "closed" }), "skip"},
			{"bad dispatch", "7/merge", pr, "error"},
			{"API failure", "", "", "error"},
			{"automatic object", "", "{}", "error"},
			{"automatic null entry", "", "[null]", "error"},
			{"multiple documents", "", list(nil) + "\n[]", "error"},
			{"manual array", "7", "[]", "error"},
		} {
			By(tc.name)
			root := GinkgoT().TempDir()
			writeFixture(filepath.Join(root, "gh"), []byte(`#!/bin/sh
printf '%s\n' "$@" > args
[ -n "$RESPONSE" ] || exit 37
printf '%s\n' "$RESPONSE"
`), 0700)
			event, source, sha := "workflow_run", branch, ciReviewHead
			if tc.manual != "" {
				event, source, sha = "workflow_dispatch", "", ""
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			cmd := exec.CommandContext(ctx, "bash", "-eo", "pipefail", "-c", job.Steps[0].Run) // #nosec G204 G702 -- trusted resolver with test-owned gh and no credentials.
			cmd.Dir = root
			cmd.Env = []string{
				"PATH=" + root + ":" + os.Getenv("PATH"), "GITHUB_REPOSITORY=fixture/project",
				"GITHUB_REPOSITORY_OWNER=fixture", "GITHUB_SHA=" + trustedSHA,
				"GITHUB_OUTPUT=" + root + "/out", "RUNNER_TEMP=" + root,
				"GITHUB_STEP_SUMMARY=" + root + "/summary",
				"GITHUB_EVENT_NAME=" + event, "DEFAULT_BRANCH=main", "SOURCE_BRANCH=" + source,
				"SOURCE_SHA=" + sha, "MANUAL_PR=" + tc.manual, "RESPONSE=" + tc.response,
			}
			writeFixture(filepath.Join(root, "out"), nil, 0600)
			writeFixture(filepath.Join(root, "summary"), nil, 0600)
			log, err := cmd.CombinedOutput()
			cancel()
			if tc.outcome == "error" {
				Expect(err).To(HaveOccurred())
			} else {
				Expect(err).NotTo(HaveOccurred(), "%s", log)
			}
			Expect(filepath.Join(root, "pwned")).NotTo(BeAnExistingFile())
			out, readErr := os.ReadFile(filepath.Join(root, "out"))
			Expect(readErr).NotTo(HaveOccurred())
			if tc.outcome == "admit" {
				Expect(strings.Fields(string(out))).To(ConsistOf("pr=7", "sha="+ciReviewHead, "base="+ciReviewBase))
				args, readErr := os.ReadFile(filepath.Join(root, "args"))
				Expect(readErr).NotTo(HaveOccurred())
				if tc.manual == "" {
					Expect(string(args)).To(ContainSubstring("--method\nGET\n"))
					Expect(strings.Split(string(args), "\n")).To(ContainElements("repos/fixture/project/pulls", "state=open", "per_page=2", "head=fixture:"+branch, "base=main"))
				} else {
					Expect(string(args)).To(ContainSubstring("repos/fixture/project/pulls/7"))
				}
			} else {
				Expect(strings.TrimSpace(string(out))).To(BeEmpty())
			}
			summary, readErr := os.ReadFile(filepath.Join(root, "summary"))
			Expect(readErr).NotTo(HaveOccurred())
			if tc.outcome == "skip" {
				Expect(string(summary)).To(ContainSubstring("Review skipped"))
				Expect(string(summary)).NotTo(Or(ContainSubstring(branch), ContainSubstring(ciReviewHead), ContainSubstring(ciReviewBase), ContainSubstring(trustedSHA)))
			} else {
				Expect(string(summary)).NotTo(ContainSubstring("Review skipped"))
			}
		}
	})
})
