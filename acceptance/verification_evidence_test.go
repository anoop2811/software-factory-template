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

// specs/008-verification-evidence.md:25
var _ = Describe("Verification evidence", func() {
	get := func(bin, repo, session, task string) map[string]any {
		GinkgoHelper()
		args := []string{"--task", task, "--session", session}
		for _, name := range []string{"git", "claude", "codex", "opencode", "bash"} {
			writeFixture(filepath.Join(bin, "no-native", name), []byte("#!/bin/sh\n: > EXECUTED\nexit 1\n"), 0700)
		}
		before := installationSnapshot(repo)
		env := []string{"FACTORY_LOOP_ROOT=/PRIVATE", "FACTORY_BUDGET_ROOT=/PRIVATE", "FACTORY_CONFIG=/PRIVATE", "PATH=" + bin}
		data := publicCommand(bin, repo, "evidence", append(args, "--json"), env)
		text := publicCommand(bin, repo, "evidence", args, env)
		Expect(installationSnapshot(repo)).To(Equal(before))
		for _, out := range []cliResult{data, text} {
			Expect(out.status).To(BeZero(), out.stderr)
			Expect(out.stderr).To(BeEmpty())
			Expect(out.stdout).NotTo(ContainSubstring("PRIVATE"))
		}
		var report map[string]any
		Expect(json.Unmarshal([]byte(data.stdout), &report)).To(Succeed())
		Expect(report["version"]).To(Equal(float64(1)))
		Expect(report["unknowns"]).To(Equal([]any{"requirement coverage", "file diff", "current checkout match"}))
		for _, key := range []string{"mode", "harness", "status", "head", "source_sha256", "since_start", "outcome", "diagnostic", "next_step", "scope"} {
			Expect(report[key]).To(BeAssignableToTypeOf(""))
		}
		code := "unknown"
		if report["exit_code"] != nil {
			code = fmt.Sprint(report["exit_code"])
		}
		Expect(text.stdout).To(ContainSubstring("Last recorded check: %s (exit %s)", report["outcome"], code))
		Expect(text.stdout).To(ContainSubstring("Uncertain ownership: %t", report["uncertain"]))
		lines := strings.Split(text.stdout, "\n")
		Expect(lines).To(ContainElements(
			fmt.Sprintf("Loop: %s / %s / %s", report["harness"], report["mode"], report["status"]),
			"Diagnostic: "+report["diagnostic"].(string),
			"Pre-check HEAD: "+report["head"].(string),
			"Source SHA-256: "+report["source_sha256"].(string),
			"Source at check vs. loop start: "+report["since_start"].(string),
			"Unknown: requirement coverage, file diff, current checkout match",
			report["scope"].(string), "Next step: "+report["next_step"].(string),
		))
		return report
	}
	DescribeTable("reports a historical check even after a new commit", func(cmd, outcome, diagnostic string, exit, status int) {
		bin, _, repo := loopFixture()
		writeFixture(filepath.Join(repo, "factory.yaml"), []byte("check_command: "+cmd+"\n"), 0600)
		result := publicCommand(bin, repo, "loop", []string{"run", "--session", "PRIVATE-session", "--task", "PRIVATE-task", "--harness", "codex", "--json"}, nil)
		Expect(result.status).To(Equal(status), result.stderr)
		entry := manualRecord(result)["evidence"].([]any)[0].(map[string]any)
		snapshot := entry["snapshot"].(map[string]any)
		Expect(loopProcess(repo, "git", []string{"commit", "--allow-empty", "-qm", "later"}, nil).status).To(BeZero())
		writeFixture(filepath.Join(repo, "source.txt"), []byte("PRIVATE"), 0600)
		r := get(bin, repo, "PRIVATE-session", "PRIVATE-task")
		Expect(r["status"]).To(Equal("stopped"))
		Expect(r["head"]).To(Equal(snapshot["head"]))
		Expect(r["source_sha256"]).To(Equal(snapshot["source"]))
		Expect(r["since_start"]).To(Equal("unchanged"))
		Expect(r["outcome"]).To(Equal(outcome))
		Expect(r["diagnostic"]).To(Equal(diagnostic))
		Expect(r["exit_code"]).To(Equal(float64(exit)))
	}, Entry("success", "printf PRIVATE", "completed", "unknown", 0, 0),
		Entry("failure", "printf 'AssertionError: PRIVATE'; exit 7", "failed", "test_failure", 7, 2))

	It("finds the check behind a bounded review without invoking either client again", func() {
		bin, cwd, repo, env := boundedFixture()
		writeFixture(filepath.Join(repo, "factory.yaml"), []byte(configuredModels()+"budget_enabled: true\nbudget_max_attempts: 6\nbudget_max_session_runs: 6\nloop_enabled: true\ncheck_command: true\n"), 0600)
		out := publicCommand(bin, repo, "loop", boundedArgs("run", "claude", cwd), env)
		Expect(out.status).To(BeZero(), out.stderr)
		r := get(bin, repo, "s", "t")
		Expect(r["status"]).To(Equal("completed"))
		Expect(r["outcome"]).To(Equal("completed"))
		Expect(r["exit_code"]).To(Equal(float64(0)))
		Expect(r["harness"]).To(Equal("claude"))
		Expect(boundedCalls(cwd)).To(HaveLen(2))
	})

	It("uses the last check's own snapshot and never substitutes a previous success", func() {
		bin, _, repo, file := checkpointFixtureHistory(checkpointHistory(checkpointRecord))
		Expect(get(bin, repo, "s", "t")["outcome"]).To(Equal("unknown"))
		row := budgetDecode([]byte(checkpointRecord)).(map[string]any)
		head, digest := strings.Repeat("a", 40), strings.Repeat("b", 64)
		snap := func(source string) map[string]any {
			return map[string]any{"head": head, "source": source, "safety": digest}
		}
		row["baseline"] = snap(digest)
		row["process_pid"] = 12
		row["outcome"] = "PRIVATE"
		row["snapshot"] = snap(strings.Repeat("c", 64))
		last := map[string]any{"kind": "check", "outcome": "timeout", "snapshot": snap(strings.Repeat("d", 64)), "command": "PRIVATE", "diagnostic": "PRIVATE"}
		row["evidence"] = []any{map[string]any{"kind": "check", "outcome": "completed", "exit_code": 0, "snapshot": snap(digest)}, last}
		read := func() map[string]any {
			raw, err := json.Marshal(row)
			Expect(err).NotTo(HaveOccurred())
			other := checkpointWith("session", `"other"`)
			sibling := checkpointWith("task", `"sibling"`)
			writeFixture(file, []byte(checkpointHistory(other+","+sibling+","+string(raw))), 0600)
			return get(bin, repo, "s", "t")
		}
		r := read()
		Expect(r["uncertain"]).To(BeTrue())
		Expect(r["outcome"]).To(Equal("timeout"))
		Expect(r["diagnostic"]).To(Equal("deadline"))
		Expect(r["since_start"]).To(Equal("changed"))
		Expect(r["source_sha256"]).To(Equal(strings.Repeat("d", 64)))
		Expect(r["next_step"]).To(ContainSubstring("ownership"))
		Expect(get(bin, repo, "other", "t")["outcome"]).To(Equal("unknown"))
		Expect(get(bin, repo, "s", "sibling")["outcome"]).To(Equal("unknown"))
		row["status"] = "active"
		r = read()
		Expect(r["uncertain"]).To(BeFalse())
		Expect(r["next_step"]).To(ContainSubstring("ownership"))
		row["process_pid"] = nil
		Expect(read()["next_step"]).To(ContainSubstring("ownership"))
		row["status"], row["uncertain"] = "stopped", true
		r = read()
		Expect(r["uncertain"]).To(BeTrue())
		Expect(r["next_step"]).To(ContainSubstring("ownership"))
		row["uncertain"] = false

		row["baseline"] = snap("PRIVATE")
		Expect(read()["since_start"]).To(Equal("unknown"))
		last["snapshot"] = map[string]any{"head": "PRIVATE", "source": "PRIVATE", "safety": "PRIVATE"}
		last["outcome"] = "PRIVATE"
		r = read()
		for _, key := range []string{"head", "source_sha256", "since_start", "outcome", "diagnostic"} {
			Expect(r[key]).To(Equal("unknown"), key)
		}
		row["baseline"] = snap(digest)
		last["snapshot"], last["outcome"], last["exit_code"] = snap(digest), "completed", 1
		Expect(read()["outcome"]).To(Equal("unknown"))
		last["outcome"], last["exit_code"], last["diagnostic"] = "failed", 0, "test_failure"
		r = read()
		Expect(r["outcome"]).To(Equal("unknown"))
		Expect(r["diagnostic"]).To(Equal("unknown"))
		Expect(r["exit_code"]).To(BeNil())

		delete(last, "diagnostic")
		last["outcome"] = "timeout"
		Expect(read()["outcome"]).To(Equal("timeout"))
		last["outcome"] = "launch_error"
		Expect(read()["outcome"]).To(Equal("unknown"))
		last["outcome"] = "completed"
		for key, conflict := range map[string]string{"harness": "claude", "role": "reviewer"} {
			last[key] = conflict
			Expect(read()["outcome"]).To(Equal("unknown"), key)
			delete(last, key)
		}
		for key, conflict := range map[string]string{"head": strings.Repeat("e", 40), "safety": strings.Repeat("f", 64)} {
			wrong := snap(digest)
			wrong[key] = conflict
			last["snapshot"] = wrong
			r = read()
			Expect(r["since_start"]).To(Equal("unknown"), key)
			Expect(r["outcome"]).To(Equal("unknown"), key)
		}
	})

	It("rejects ambiguous selectors and unavailable storage without writing", func() {
		bin, repo := fixture()
		GinkgoT().Setenv("BASH_COMP_DEBUG_FILE", filepath.Join(repo, "PRIVATE"))
		args := []string{"evidence", "--session", "s", "--task", "t"}
		reject := func(status int, argv ...string) {
			before := installationSnapshot(repo)
			got := invoke(bin, repo, "factory", "", argv...)
			Expect(got.status).To(Equal(status))
			Expect(got.stdout).To(BeEmpty())
			Expect(got.stderr).NotTo(ContainSubstring("PRIVATE"))
			Expect(installationSnapshot(repo)).To(Equal(before))
		}
		Expect(invoke(bin, repo, "factory", "", "evidence", "--help").status).To(BeZero())
		reject(1, args...)
		orchestrationGit(repo, "init", "-q")
		reject(1, args...)
		reject(2, "evidence", "__complete", "PRIVATE")
		reject(2, args[:3]...)
		reject(2, append(args, "--help")...)
		reject(2, append(args, "--task", "PRIVATE")...)
		reject(2, append(args, "--json", "--json")...)
		reject(2, "evidence", "--task", "../PRIVATE", "--session", "s")
		file := filepath.Join(repo, ".factory", "loops.json")
		writeFixture(file, []byte("PRIVATE"), 0600)
		reject(1, args...)
		for key, raw := range map[string]string{"mode": "12", "status": "null", "evidence": "{}"} {
			writeFixture(file, []byte(checkpointHistory(checkpointWith(key, raw))), 0600)
			reject(1, args...)
		}
		writeFixture(file, []byte(checkpointHistory(checkpointRecord)), 0600)
		reject(1, "evidence", "--session", "s", "--task", "PRIVATE")
		reject(1, "evidence", "--session", "PRIVATE", "--task", "t")
		Expect(os.Rename(file, file+".old")).To(Succeed())
		Expect(os.Symlink("loops.json.old", file)).To(Succeed())
		reject(1, args...)
	})
})
