package acceptance_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A real process guard complements the cross-platform proxy sentinel. Even a
// caught network error must fail the assessment. specs/006-project-readiness.md:52
var _ = Describe("Project readiness assessment network boundary", func() {
	It("terminates a direct connection control but permits an offline report", func() {
		bin, repo := fixture()
		orchestrationGit(repo, "init", "-q")
		writeFixture(filepath.Join(repo, ".github/workflows/check.yml"), nil, 0600)
		const policy = "(version 1)(allow default)(deny network* (with send-signal SIGKILL))"
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		probe := exec.CommandContext(ctx, "/usr/bin/sandbox-exec", "-p", policy, "/usr/bin/nc", "-z", "-w", "1", "127.0.0.1", "1")
		Expect(probe.Run()).To(HaveOccurred())
		Expect(ctx.Err()).NotTo(HaveOccurred())
		Expect(probe.ProcessState).NotTo(BeNil(), "the macOS network-denial test requires sandbox-exec")
		Expect(probe.ProcessState.Sys().(syscall.WaitStatus).Signal()).To(Equal(syscall.SIGKILL))
		cmd := exec.CommandContext(ctx, "/usr/bin/sandbox-exec", "-p", policy, filepath.Join(bin, "factory"), "assess") // #nosec G204 -- test-owned binary and fixed sandbox policy.
		cmd.Dir = repo
		output, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))
		Expect(string(output)).To(ContainSubstring("GitHub Actions workflows — found"))
	})
})
