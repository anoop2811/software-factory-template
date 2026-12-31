package acceptance_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// specs/008-verification-evidence.md:76
var _ = Describe("Check requirement binding", func() {
	var bin, repo string
	run := func(action string, extra ...string) cliResult {
		GinkgoHelper()
		return publicCommand(bin, repo, "loop", append([]string{action, "--session", "s", "--task", "t", "--harness", "codex", "--json"}, extra...), nil)
	}
	report := func(compare bool, env ...string) map[string]any {
		GinkgoHelper()
		args := []string{"--session", "s", "--task", "t", "--json"}
		if compare {
			args = append(args, "--compare")
		}
		before := installationSnapshot(repo)
		got := publicCommand(bin, repo, "evidence", args, env)
		Expect(got.status).To(BeZero(), got.stderr)
		Expect(got.stderr + got.stdout).NotTo(ContainSubstring("PRIVATE"))
		Expect(installationSnapshot(repo)).To(Equal(before))
		return budgetDecode([]byte(got.stdout)).(map[string]any)
	}
	git := func(args ...string) {
		GinkgoHelper()
		out := loopProcess(repo, "git", args, nil)
		Expect(out.status).To(BeZero(), out.stderr)
	}
	setup := func() {
		GinkgoHelper()
		bin, _, repo = loopFixture()
		writeFixture(filepath.Join(repo, "factory.yaml"), []byte("check_command: true\n"), 0600)
		git("add", "factory.yaml")
		git("commit", "-qm", "base")
	}
	It("binds overlapping Git counts before a check and detects edits at the same commit", func() {
		setup()
		source := filepath.Join(repo, "source.txt")
		writeFixture(source, []byte("staged"), 0644)
		git("add", "source.txt")
		writeFixture(source, []byte("changed"), 0644)
		writeFixture(filepath.Join(repo, "PRIVATE name"), []byte("PRIVATE"), 0600)
		res := run("run", "--requirement", "SHIP-50")
		Expect(res.status).To(BeZero(), res.stderr)
		expected := map[string]any{"staged": json.Number("1"), "unstaged": json.Number("1"), "untracked": json.Number("1")}
		r := report(false, "PATH="+bin)
		Expect(r).To(HaveKeyWithValue("requirement", "SHIP-50"))
		Expect(r).To(HaveKeyWithValue("changes", expected))
		Expect(r).NotTo(HaveKey("comparison"))
		r = report(true)
		Expect(r["comparison"]).To(Equal("match"))
		Expect(r["unknowns"]).To(Equal([]any{"requirement coverage", "file diff"}))
		Expect(report(true, "PATH="+bin)["comparison"]).To(Equal("unavailable"))
		Expect(run("resume", "--requirement", "NEW-3").status).To(Equal(2))
		Expect(run("resume").status).To(BeZero())
		Expect(report(false)["requirement"]).To(Equal("SHIP-50"))
		writeFixture(source, []byte("edited later"), 0644)
		r = report(true)
		Expect(r["comparison"]).To(Equal("drift"))
		Expect(r["changes"]).To(Equal(expected))
		Expect(r["next_step"]).To(ContainSubstring("new task"))
		text := publicCommand(bin, repo, "evidence", []string{"--compare", "--session", "s", "--task", "t"}, nil)
		Expect(text.stdout).To(HavePrefix("Last recorded check: completed"))
		Expect(text.stdout).To(And(ContainSubstring("Requirement: SHIP-50"), ContainSubstring("1 staged, 1 unstaged, 1 untracked"), ContainSubstring("HEAD and source: drift")))
		Expect(text.stdout).NotTo(ContainSubstring("PRIVATE"))
		writeFixture(source, []byte("changed"), 0644)
		Expect(report(true)["comparison"]).To(Equal("match"))
		git("commit", "--allow-empty", "-qm", "later")
		r = report(true)
		Expect(r["comparison"]).To(Equal("drift"))
		Expect(r["changes"]).To(Equal(expected))
	})
	It("keeps the failed result independent of comparison and never backfills old records", func() {
		setup()
		writeFixture(filepath.Join(repo, "factory.yaml"), []byte("check_command: exit 7\n"), 0600)
		Expect(run("run").status).To(Equal(2))
		r := report(true)
		Expect(r["comparison"]).To(Equal("match"))
		Expect(r["outcome"]).To(Equal("failed"))
		Expect(r).NotTo(HaveKey("requirement"))
		Expect(r).NotTo(HaveKey("changes"))
		writeFixture(filepath.Join(repo, "git"), []byte("#!/bin/sh\n: > EXECUTED\nexit 1\n"), 0700)
		Expect(report(true, "PATH=.:")["comparison"]).To(Equal("unavailable"))
		drift := report(true)
		Expect(drift["comparison"]).To(Equal("drift"))
		Expect(drift["next_step"]).To(And(ContainSubstring("failure output"), ContainSubstring("new task")))
		file := filepath.Join(repo, ".factory", "loops.json")
		row := budgetDecode([]byte(checkpointRecord)).(map[string]any)
		row["evidence"] = []any{map[string]any{"kind": "check", "outcome": "completed", "exit_code": 0}}
		data, err := json.Marshal(row)
		Expect(err).NotTo(HaveOccurred())
		writeFixture(file, []byte(checkpointHistory(string(data))), 0600)
		Expect(report(true)["comparison"]).To(Equal("unavailable"))
	})
	It("captures a bounded implementer's changes without putting the reference in client prompts", func() {
		var cwd string
		var env []string
		bin, cwd, repo, env = boundedFixture()
		writeFixture(filepath.Join(repo, "factory.yaml"), []byte(configuredModels()+"budget_enabled: true\nbudget_max_attempts: 6\nbudget_max_session_runs: 6\nloop_enabled: true\ncheck_command: true\n"), 0600)
		got := publicCommand(bin, repo, "loop", append(boundedArgs("run", "claude", cwd), "--requirement=SPEC-19"), env)
		Expect(got.status).To(BeZero(), got.stderr)
		r := report(true)
		Expect(r["requirement"]).To(Equal("SPEC-19"))
		Expect(r["since_start"]).To(Equal("changed"))
		Expect(r["changes"]).To(HaveKeyWithValue("unstaged", json.Number("1")))
		calls := boundedCalls(cwd)
		Expect(calls).To(HaveLen(2))
		for _, call := range calls {
			Expect(call["prompt"]).NotTo(ContainSubstring("SPEC-19"))
		}
	})
	It("keeps the reference when only Git status is unavailable and refuses relabeling on resume", func() {
		setup()
		realGit, err := exec.LookPath("git")
		Expect(err).NotTo(HaveOccurred())
		wrapper := filepath.Join(bin, "git")
		writeFixture(wrapper, []byte("#!/bin/sh\nfor arg do if [ \"$arg\" = status ]; then exit 1; fi; done\nexec \"$REAL_GIT\" \"$@\"\n"), 0700)
		got := publicCommand(bin, repo, "loop", []string{"run", "--session", "s", "--task", "t", "--harness", "codex", "--requirement", "SHIP-50", "--json"}, []string{"PATH=" + bin + ":" + os.Getenv("PATH"), "REAL_GIT=" + realGit})
		Expect(got.status).To(BeZero(), got.stderr)
		r := report(true)
		Expect(r["comparison"]).To(Equal("match"))
		Expect(r["requirement"]).To(Equal("SHIP-50"))
		Expect(r["outcome"]).To(Equal("completed"))
		Expect(r).NotTo(HaveKey("changes"))
		resumed := run("resume")
		Expect(resumed.status).To(BeZero(), resumed.stderr)
		row := manualRecord(resumed)
		checks := row["evidence"].([]any)
		Expect(checks).To(HaveLen(2))
		Expect(checks[0]).To(Equal(manualRecord(got)["evidence"].([]any)[0]))
		Expect(checks[1]).To(HaveKeyWithValue("factory_requirement_v1", "SHIP-50"))
		Expect(report(false)["changes"]).To(HaveKeyWithValue("untracked", json.Number("0")))
		row["factory_requirement_v1"] = "PRIVATE"
		data, err := json.Marshal(row)
		Expect(err).NotTo(HaveOccurred())
		writeFixture(filepath.Join(repo, ".factory", "loops.json"), []byte(checkpointHistory(string(data))), 0600)
		r = report(false)
		Expect(r).NotTo(HaveKey("requirement"))
		Expect(r).NotTo(HaveKey("changes"))
		before := installationSnapshot(repo)
		Expect(run("resume").status).To(Equal(2))
		Expect(installationSnapshot(repo)).To(Equal(before))
	})
	It("rejects ambiguous or unsafe references before recording anything", func() {
		setup()
		for _, args := range [][]string{{"--requirement", "../PRIVATE"}, {"--requirement="}, {"--requirement=One", "--requirement=Two"}} {
			got := run("run", args...)
			Expect(got.status).To(Equal(2))
			Expect(got.stdout + got.stderr).NotTo(ContainSubstring("PRIVATE"))
		}
		_, err := os.Stat(filepath.Join(repo, ".factory", "loops.json"))
		Expect(os.IsNotExist(err)).To(BeTrue())
		bad := publicCommand(bin, repo, "evidence", []string{"--session", "s", "--task", "t", "--compare", "--compare"}, nil)
		Expect(bad.status).To(Equal(2))
	})
})
