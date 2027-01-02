package acceptance_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"
	"github.com/onsi/gomega/gexec"
)

// Exercise the real server and its private URL. specs/006-project-readiness.md:55
var _ = Describe("Project readiness assessment Console", func() {
	It("admits only the read-only mode at a Git root before binding", func() {
		bin, repo := fixture()
		GinkgoT().Setenv("BASH_COMP_DEBUG_FILE", "debug.log")
		before := installationSnapshot(repo)
		help := invoke(bin, repo, "factory", "", "ui", "--assess", "--help")
		Expect(help.status).To(BeZero())
		Expect(help.stdout).To(ContainSubstring("--assess"))
		Expect(invoke(bin, repo, "factory", "", "ui", "--assess=true", "--help").status).To(BeZero())
		for _, args := range [][]string{{"--assess", "--history"}, {"--no-history", "--assess"}, {"--assess", "--assess"}, {"--assess=false"}, {"--assess", "PRIVATE"}, {"__complete", "--assess", ""}, {"--assess", "__completeNoDesc", "PRIVATE"}} {
			out := invoke(bin, repo, "factory", "", append([]string{"ui"}, args...)...)
			Expect(out.status).To(Equal(2), "%v", args)
			Expect(out.stdout).To(BeEmpty())
			Expect(out.stderr).NotTo(ContainSubstring("PRIVATE"))
		}
		out := invoke(bin, repo, "factory", "", "ui", "--assess")
		Expect(out.status).To(Equal(1))
		Expect(out.stderr).To(ContainSubstring("Git root"))
		blocked := exec.Command(filepath.Join(bin, "factory"), "ui", "--assess") // #nosec G204 -- compiled fixture.
		blocked.Dir = repo
		interruptAssessment(blocked)
		Expect(out.stdout).To(BeEmpty())
		Expect(installationSnapshot(repo)).To(Equal(before))
	})
	DescribeTable("serves matching, refreshable evidence without touching the checkout", func(ctx SpecContext, history bool, flag string) {
		bin, repo := fixture()
		orchestrationGit(repo, "init", "-q")
		put := func(name string, data []byte) { writeFixture(filepath.Join(repo, name), data, 0600) }
		if history {
			put(".gitignore", []byte(".factory/\n"))
			orchestrationGit(repo, "add", ".gitignore")
			orchestrationGit(repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.org", "commit", "-qm", "baseline")
			put("go.mod", []byte("staged"))
			orchestrationGit(repo, "add", "go.mod")
			put("go.mod", []byte("PRIVATE"))
			row := budgetRow("PRIVATE")
			start := time.Now().UTC().Add(-time.Minute)
			row["started_at"], row["ended_at"] = start.Format(time.RFC3339), start.Add(time.Second).Format(time.RFC3339)
			put(".factory/budget.json", budgetHistory(row))
			checkBoard(ctx, bin, repo)
			put(".codex/config.toml", []byte("PRIVATE"))
			writeFixture(filepath.Join(repo, "git"), []byte("#!/bin/sh\n: > EXECUTED\nexit 1\n"), 0700)
		}
		before, times := installationSnapshot(repo), assessmentTimes(repo)
		session, base := startReadinessConsole(ctx, bin, repo, flag)
		client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
		get := func(method, path, host, origin, site string, status int) string {
			GinkgoHelper()
			req, err := http.NewRequestWithContext(ctx, method, "http://"+base.Host+path, nil)
			Expect(err).NotTo(HaveOccurred())
			if host != "" {
				req.Host = host
			}
			req.Header.Set("Origin", origin)
			req.Header.Set("Sec-Fetch-Site", site)
			response, err := client.Do(req) // #nosec G704 -- compiled service on its private loopback URL.
			Expect(err).NotTo(HaveOccurred())
			defer func() { Expect(response.Body.Close()).To(Succeed()) }()
			data, err := io.ReadAll(response.Body)
			Expect(err).NotTo(HaveOccurred())
			Expect(response.StatusCode).To(Equal(status))
			Expect(response.Header.Get("Cache-Control")).To(Equal("no-store"))
			Expect(response.Header.Get("Access-Control-Allow-Origin")).To(BeEmpty())
			Expect(response.Header.Get("Content-Security-Policy")).To(ContainSubstring("frame-ancestors 'none'"))
			Expect(string(data)).NotTo(Or(ContainSubstring(repo), ContainSubstring("PRIVATE")))
			return string(data)
		}
		path := base.Path + "snapshot"
		Expect(get("GET", base.Path, "", "", "", 200)).To(And(ContainSubstring("Project overview"), ContainSubstring("Action inbox"), ContainSubstring("Show evidence"), ContainSubstring("Back to inbox")))
		for _, asset := range []string{"overview.js", "overview.css", "console.css", "theme.js"} {
			Expect(get("GET", base.Path+asset, "", "", "", 200)).NotTo(BeEmpty())
		}
		get("GET", base.Path+"console.js", "", "", "", 404)
		get("GET", base.Path+"policy.js", "", "", "", 404)
		get("POST", base.Path+"preview", "", "", "", 405)
		get("GET", "/snapshot", "", "", "", 404)
		get("GET", path+"?extra=1", "", "", "", 404)
		get("GET", path, "elsewhere.test", "", "", 403)
		get("GET", path, "", "https://elsewhere.test", "", 403)
		get("GET", path, "", "", "cross-site", 403)
		get("POST", path, "", "", "", 405)
		compare := func() {
			GinkgoHelper()
			report := invoke(bin, repo, "factory", "", "assess", "--json")
			Expect(report.status).To(BeZero(), report.stderr)
			Expect(get("GET", path, "", "http://"+base.Host, "same-origin", 200)).To(MatchJSON(report.stdout))
		}
		compare()
		compare()
		Expect(installationSnapshot(repo)).To(Equal(before))
		Expect(assessmentTimes(repo)).To(Equal(times))
		gitDir := filepath.Join(repo, ".git")
		Expect(os.Rename(gitDir, gitDir+"-saved")).To(Succeed())
		get("GET", path, "", "", "", 503)
		Expect(os.Rename(gitDir+"-saved", gitDir)).To(Succeed())
		put("PRIVATE_test.go", nil)
		put("factory.yaml", nil)
		Expect(os.Symlink("PRIVATE", filepath.Join(repo, "opencode.json"))).To(Succeed())
		before, times = installationSnapshot(repo), assessmentTimes(repo)
		compare()
		var inbox assessmentResult
		Expect(json.Unmarshal([]byte(get("GET", path, "", "", "", 200)), &inbox)).To(Succeed())
		var ids []string
		for _, action := range inbox.Actions {
			ids = append(ids, action.ID)
			Expect(action.FindingIDs).NotTo(BeEmpty())
		}
		Expect(ids).To(Equal([]string{"inspect-gaps", "inspect-setup", "inspect-test"}))
		session.Signal(syscall.SIGINT)
		Eventually(session, 5*time.Second).Should(gexec.Exit(0))
		Expect(installationSnapshot(repo)).To(Equal(before))
		Expect(assessmentTimes(repo)).To(Equal(times))
		Expect(filepath.Join(repo, "EXECUTED")).NotTo(BeAnExistingFile())
		if history {
			checkBoard(ctx, bin, repo)
		}
	}, Entry("without Factory state", false, "--assess"), Entry("with existing history and dirty files", true, "--assess=true"))
})

func startReadinessConsole(ctx context.Context, bin, repo, flag string) (*gexec.Session, *url.URL) {
	GinkgoHelper()
	program := filepath.Join(bin, "factory")
	args := []string{"ui"}
	if flag != "" {
		args = append(args, flag)
		if runtime.GOOS == "darwin" {
			args = append(overviewSandbox(ctx, repo), append([]string{program}, args...)...)
			program = "/usr/bin/sandbox-exec"
		}
	}
	cmd := exec.CommandContext(ctx, program, args...) // #nosec G204 -- compiled fixture and fixed sandbox.
	cmd.Dir = repo
	cmd.Env = []string{"PATH=" + repo, "FACTORY_HISTORY_DAYS=90", "GORACE=atexit_sleep_ms=0"}
	session, err := gexec.Start(cmd, nil, GinkgoWriter)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { session.Kill().Wait(5 * time.Second) })
	const address = `http://127\.0\.0\.1:[0-9]+/[a-f0-9]{48}/`
	Eventually(session.Out, 10*time.Second).Should(gbytes.Say(address))
	base, err := url.Parse(regexp.MustCompile(address).FindString(string(session.Out.Contents())))
	Expect(err).NotTo(HaveOccurred())
	return session, base
}

// Allow the private listener, but stop the process on any outgoing connect
// or attempted history read. specs/006-project-readiness.md:52
func overviewSandbox(ctx context.Context, repo string) []string {
	GinkgoHelper()
	root, err := filepath.EvalSymlinks(repo)
	Expect(err).NotTo(HaveOccurred())
	const policy = `(version 1)(allow default)
    (deny network-outbound (with send-signal SIGKILL))
    (deny file-read-data (literal (param "DB")) (literal (param "RUNS")) (literal (param "LOOPS")) (with send-signal SIGKILL))`
	state := filepath.Join(root, ".factory")
	db := filepath.Join(state, "telemetry.sqlite")
	args := []string{"-D", "DB=" + db, "-D", "RUNS=" + filepath.Join(state, "budget.json"), "-D", "LOOPS=" + filepath.Join(state, "loops.json"), "-p", policy}
	deny := func(control ...string) {
		GinkgoHelper()
		guard, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		probe := exec.CommandContext(guard, "/usr/bin/sandbox-exec", append(args, control...)...) // #nosec G204 -- local controls.
		Expect(probe.Run()).To(HaveOccurred())
		Expect(guard.Err()).NotTo(HaveOccurred())
		Expect(probe.ProcessState).NotTo(BeNil())
		Expect(probe.ProcessState.Sys().(syscall.WaitStatus).Signal()).To(Equal(syscall.SIGKILL))
	}
	deny("/usr/bin/nc", "-z", "-w", "1", "127.0.0.1", "1")
	if _, err := os.Stat(db); err == nil {
		deny("/bin/cat", db)
	}
	return args
}

// Load a genuine database through the ordinary board before and after assessment.
func checkBoard(ctx context.Context, bin, repo string) {
	GinkgoHelper()
	proc, base := startReadinessConsole(ctx, bin, repo, "")
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String()+"snapshot", nil)
	Expect(err).NotTo(HaveOccurred())
	Eventually(func(g Gomega) {
		resp, err := client.Do(req) // #nosec G704 -- compiled test server on loopback.
		g.Expect(err).NotTo(HaveOccurred())
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(string(body)).To(And(ContainSubstring(`"runs":1`), ContainSubstring("PRIVATE")))
	}, 15*time.Second, 100*time.Millisecond).Should(Succeed())
	proc.Signal(syscall.SIGTERM)
	Eventually(proc, 5*time.Second).Should(gexec.Exit(0))
	Expect(os.ReadFile(filepath.Join(repo, ".factory/telemetry.sqlite"))).To(HavePrefix("SQLite format 3"))
}
