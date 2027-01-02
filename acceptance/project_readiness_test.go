package acceptance_test

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/sys/unix"
)

// Exercise the global binary outside the checkout. specs/006-project-readiness.md:31.
var _ = Describe("Project readiness assessment", func() {
	var bin, repo string
	BeforeEach(func() {
		bin, repo = fixture()
		orchestrationGit(repo, "init", "-q")
	})
	run := func(args ...string) cliResult {
		GinkgoHelper()
		return invoke(bin, repo, "factory", "", append([]string{"assess"}, args...)...)
	}
	report := func() string {
		GinkgoHelper()
		got := run()
		Expect(got.status).To(Equal(0), got.stderr)
		Expect(got.stderr).To(BeEmpty())
		Expect(got.stdout).NotTo(ContainSubstring("PRIVATE"))
		return got.stdout
	}
	put := func(path string) { writeFixture(filepath.Join(repo, path), []byte("PRIVATE"), 0600) }
	It("offers one first behavior without initializing an unborn checkout", func() {
		before := installationSnapshot(repo)
		text := report()
		for _, key := range []string{"go.mod", "package.json", "tsconfig.json", "pom.xml", "Test files", "GitHub Actions workflows"} {
			Expect(text).To(ContainSubstring(key + " — none found"))
		}
		Expect(text).To(ContainSubstring("Define one observable behavior"))
		Expect(installationSnapshot(repo)).To(Equal(before))
	})
	DescribeTable("distinguishes root manifests from test and workflow evidence", func(manifest, test string) {
		put(manifest)
		text := report()
		Expect(strings.Count(text, " — found")).To(Equal(1))
		Expect(text).To(ContainSubstring(manifest + " — found"))
		put(test)
		Expect(report()).To(ContainSubstring("Test files — found"))
		put(".github/workflows/PRIVATE.yaml")
		Expect(report()).To(ContainSubstring("GitHub Actions workflows — found"))
	}, Entry("Go", "go.mod", "pkg/PRIVATE_test.go"),
		Entry("Node", "package.json", "src/PRIVATE.test.js"),
		Entry("TypeScript", "tsconfig.json", "src/PRIVATE.spec.tsx"),
		Entry("Java", "pom.xml", "src/test/PrivateTest.java"))

	It("preserves dirty files, Git metadata and ignored state, without running tools or contacting a proxy", func() {
		put("go.mod")
		orchestrationGit(repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.org", "commit", "--allow-empty", "-qm", "baseline")
		orchestrationGit(repo, "add", "go.mod")
		writeFixture(filepath.Join(repo, "go.mod"), []byte("PRIVATE dirty"), 0600)
		writeFixture(filepath.Join(repo, ".gitignore"), []byte(".factory/\n"), 0600)
		for _, name := range []string{"package.json", "tsconfig.json", "pom.xml", "pkg/PRIVATE_test.go", ".github/workflows/PRIVATE.yml", ".factory/history.sqlite"} {
			put(name)
		}
		for _, name := range []string{"git", "node", "npm", "go", "java", "factory", "codex", "claude", "opencode", ".git/hooks/post-index-change"} {
			writeFixture(filepath.Join(repo, name), []byte("#!/bin/sh\n: > EXECUTED\nexit 1\n"), 0700)
		}
		var calls atomic.Int32
		proxy := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
		DeferCleanup(proxy.Close)
		for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY"} {
			GinkgoT().Setenv(name, proxy.URL)
		}
		GinkgoT().Setenv("NO_PROXY", "")
		GinkgoT().Setenv("PATH", repo)
		before, mtimes := installationSnapshot(repo), assessmentTimes(repo)
		text := report()
		for _, key := range []string{"go.mod", "package.json", "tsconfig.json", "pom.xml", "Test files", "GitHub Actions workflows"} {
			Expect(text).To(ContainSubstring(key + " — found"))
		}
		Expect(text).To(ContainSubstring("Inspect an existing test"))
		Expect(text).To(ContainSubstring("No tests or workflows were run"))
		Expect(text).NotTo(ContainSubstring(repo))
		Expect(report()).To(Equal(text))
		machine := run("--json")
		Expect(machine.status).To(Equal(0), machine.stderr)
		Expect(machine.stdout).NotTo(Or(ContainSubstring(repo), ContainSubstring("PRIVATE")))
		Expect(calls.Load()).To(BeZero())
		Expect(installationSnapshot(repo)).To(Equal(before))
		Expect(assessmentTimes(repo)).To(Equal(mtimes))
	})
	It("excludes dependencies, generated files and nested Git checkouts", func() {
		for _, path := range []string{"vendor", "node_modules", "build", "coverage", "dist", "target", ".factory", "submodule"} {
			put(path + "/PRIVATE_test.go")
		}
		put("submodule/.git")
		put("nested/go.mod")
		put(".github/workflows/nested/PRIVATE.yml")
		Expect(strings.Count(report(), " — none found")).To(Equal(14))
	})
	It("preserves independent evidence when linked, oversized or too deep", func() {
		put("pom.xml")
		put(strings.Repeat("inner/", 13) + "PRIVATE_test.go")
		put("package.json")
		Expect(os.Truncate(filepath.Join(repo, "package.json"), (1<<20)+1)).To(Succeed())
		writeFixture(filepath.Join(bin, "workflows/PRIVATE.yml"), nil, 0600)
		for _, path := range []string{"go.mod", ".github"} {
			Expect(os.Symlink(bin, filepath.Join(repo, path))).To(Succeed())
		}
		text := report()
		for _, key := range []string{"go.mod", "package.json", "Test files", "GitHub Actions workflows"} {
			Expect(text).To(ContainSubstring(key + " — unknown"))
		}
		Expect(text).To(ContainSubstring("pom.xml — found"))
		Expect(text).To(ContainSubstring("Review the unknown"))
	})
	It("stops a deep test search and an overfull workflow listing independently", func() {
		put(strings.Repeat("inner/", 13) + "PRIVATE_test.go")
		for i := range 513 {
			put(".github/workflows/" + strconv.Itoa(i))
		}
		text := report()
		Expect(text).To(ContainSubstring("Test files — unknown (depth limit)"))
		Expect(text).To(ContainSubstring("GitHub Actions workflows — unknown (entry limit)"))
	})
	It("separates help and usage errors from a missing or invalid Git root", func() {
		repo = filepath.Join(repo, "PRIVATE")
		Expect(os.Mkdir(repo, 0700)).To(Succeed())
		Expect(run("--help").stdout).To(ContainSubstring("factory assess"))
		for _, arg := range []string{"--PRIVATE", "PRIVATE"} {
			result := run(arg)
			Expect(result.status).To(Equal(2))
			Expect(result.stderr).NotTo(ContainSubstring("PRIVATE"))
		}
		for _, malformed := range []bool{false, true} {
			if malformed {
				put(".git")
			}
			result := run()
			Expect(result.status).To(Equal(1))
			Expect(result.stdout).To(BeEmpty())
			Expect(result.stderr).To(ContainSubstring("Git root"))
			Expect(result.stderr).NotTo(ContainSubstring("PRIVATE"))
		}
	})
	It("suggests reading CI even when no test path matches", func() {
		put(".github/workflows/ci.yml")
		text := report()
		Expect(text).To(ContainSubstring("GitHub Actions workflows — found"))
		Expect(text).To(ContainSubstring("Test files — none found"))
		Expect(text).To(ContainSubstring("Inspect the workflow"))
	})
	It("treats unreadable matches and a linked nested Git marker as incomplete", func() {
		put("go.mod")
		Expect(os.Chmod(filepath.Join(repo, "go.mod"), 0)).To(Succeed())
		put("pkg/PRIVATE_test.go")
		Expect(os.Symlink(bin, filepath.Join(repo, "pkg/.git"))).To(Succeed())
		text := report()
		Expect(text).To(ContainSubstring("go.mod — unknown"))
		Expect(text).To(ContainSubstring("Test files — unknown"))
	})
	It("rejects implicit shell completion without echoing or writing arguments", func() {
		GinkgoT().Setenv("BASH_COMP_DEBUG_FILE", "debug.log")
		before := installationSnapshot(repo)
		for _, name := range []string{"__complete", "__completeNoDesc"} {
			result := run(name, "--PRIVATE=x", "")
			Expect(result.status).To(Equal(2))
			Expect(result.stdout).To(BeEmpty())
			Expect(result.stderr).NotTo(ContainSubstring("PRIVATE"))
		}
		Expect(installationSnapshot(repo)).To(Equal(before))
	})
	It("interrupts a blocked report and restores the caller's pipe", func() {
		cmd := exec.Command(filepath.Join(bin, "factory"), "assess") // #nosec G204 -- compiled test fixture.
		cmd.Dir = repo
		interruptAssessment(cmd)
	})
})

func assessmentTimes(repo string) map[string]time.Time {
	GinkgoHelper()
	result := map[string]time.Time{}
	Expect(filepath.WalkDir(repo, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := e.Info()
		if err == nil {
			result[path] = info.ModTime()
		}
		return err
	})).To(Succeed())
	return result
}

func interruptAssessment(cmd *exec.Cmd) {
	GinkgoHelper()
	reader, writer, err := os.Pipe()
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = reader.Close(); _ = writer.Close() })
	sourceSelftestFillPipe(writer)
	fd := writer.Fd()
	nonblocking := func() bool {
		flags, err := unix.FcntlInt(fd, unix.F_GETFL, 0)
		Expect(err).NotTo(HaveOccurred())
		return flags&unix.O_NONBLOCK != 0
	}
	Expect(nonblocking()).To(BeFalse())
	cmd.Stdout, cmd.Stderr = writer, writer
	Expect(cmd.Start()).To(Succeed())
	done := make(chan error, 1)
	go func() { defer close(done); done <- cmd.Wait() }()
	DeferCleanup(func() { _ = cmd.Process.Kill(); <-done })
	// A nonblocking borrow is the handshake that publication actually started.
	Eventually(nonblocking, 10*time.Second).Should(BeTrue())
	Expect(cmd.Process.Signal(unix.SIGINT)).To(Succeed())
	Eventually(done, 5*time.Second).Should(Receive(HaveOccurred()))
	Expect(cmd.ProcessState.ExitCode()).To(Equal(1))
	Expect(nonblocking()).To(BeFalse())
}
