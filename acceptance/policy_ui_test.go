package acceptance_test

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

// specs/007-policy-explorer.md:68
var _ = Describe("Policy explorer Console", func() {
	It("requires a standalone private session and an ordinary Git root", func() {
		bin, repo := fixture()
		before := installationSnapshot(repo)
		help := invoke(bin, repo, "factory", "", "ui", "--policy", "--help")
		Expect(help.status).To(BeZero())
		Expect(help.stdout).To(ContainSubstring("--policy"))
		for _, args := range [][]string{{"--policy=false"}, {"--policy", "--policy"}, {"--history", "--policy"}, {"--policy", "--no-history"}, {"--policy", "--assess"}, {"--policy", "PRIVATE"}, {"__complete", "--policy"}} {
			got := invoke(bin, repo, "factory", "", append([]string{"ui"}, args...)...)
			Expect(got.status).To(Equal(2))
			Expect(got.stdout).To(BeEmpty())
			Expect(got.stderr).NotTo(ContainSubstring("PRIVATE"))
		}
		out := invoke(bin, repo, "factory", "", "ui", "--policy")
		Expect(out.status).To(Equal(1))
		Expect(out.stdout).To(BeEmpty())
		Expect(installationSnapshot(repo)).To(Equal(before))
	})
	It("serves only the explorer and matches the CLI without exposing paths or using history", func(ctx SpecContext) {
		bin, repo := fixture()
		orchestrationGit(repo, "init", "-q")
		GinkgoT().Setenv("FACTORY_CONFIG", "")
		writeFixture(filepath.Join(repo, ".factory/telemetry.sqlite"), []byte("PRIVATE"), 0600)
		file := filepath.Join(repo, "factory.yaml")
		writeFixture(file, []byte("test_file_patterns: _test[.]go$\n"), 0600)
		before := installationSnapshot(repo)
		session, base := startReadinessConsole(ctx, bin, repo, "--policy")
		client := &http.Client{Timeout: 5 * time.Second}
		defer client.CloseIdleConnections()
		origin := "http://" + base.Host
		const form = "application/x-www-form-urlencoded"
		request := func(method, addr, from, kind, body string, status int) string {
			GinkgoHelper()
			req, err := http.NewRequestWithContext(ctx, method, addr, strings.NewReader(body))
			Expect(err).NotTo(HaveOccurred())
			req.Header.Set("Origin", from)
			req.Header.Set("Content-Type", kind)
			res, err := client.Do(req) // #nosec G704 -- private address from the compiled fixture.
			Expect(err).NotTo(HaveOccurred())
			defer res.Body.Close()
			data, err := io.ReadAll(res.Body)
			Expect(err).NotTo(HaveOccurred())
			Expect(res.StatusCode).To(Equal(status))
			Expect(res.Header.Get("Cache-Control")).To(Equal("no-store"))
			Expect(res.Header.Get("Access-Control-Allow-Origin")).To(BeEmpty())
			Expect(string(data)).NotTo(Or(ContainSubstring("PRIVATE"), ContainSubstring(repo)))
			return string(data)
		}
		for _, asset := range []string{"", "theme.js", "policy.js", "policy.css", "console.css"} {
			Expect(request("GET", base.String()+asset, "", "", "", 200)).NotTo(BeEmpty())
		}
		for _, asset := range []string{"snapshot", "overview.js", "console.js", "preview?path=PRIVATE"} {
			request("GET", base.String()+asset, "", "", "", 404)
		}
		endpoint := base.String() + "preview"
		compare := func(h, r, a, p string) {
			GinkgoHelper()
			values := url.Values{"harness": {h}, "role": {r}, "action": {a}, "path": {p}}
			report := invoke(bin, repo, "factory", "", "policy", "--harness", h, "--role", r, "--action", a, "--path", p, "--json")
			Expect(report.status).To(BeZero())
			Expect(request("POST", endpoint, origin, form+";charset=UTF-8", values.Encode(), 200)).To(MatchJSON(report.stdout))
		}
		compare("codex", "implementer", "edit", "PRIVATE +&/shipping_test.go")
		compare("opencode", "spec-writer", "write", "PRIVATE_test.go")
		compare("claude", "implementer", "shell", "PRIVATE_test.go")
		compare("codex", "implementer", "edit", "PRIVATE.go")
		for _, h := range []string{"codex", "claude", "opencode"} {
			compare(h, "implementer", "apply_patch", "PRIVATE_test.go")
		}
		const valid = "harness=codex&role=implementer&action=edit&path=PRIVATE_test.go"
		request("GET", endpoint, origin, "", "", 405)
		request("POST", origin+"/preview", origin, form, valid, 404)
		request("POST", endpoint+"?x", origin, form, valid, 404)
		for _, from := range []string{"", "null", "https://elsewhere.test"} {
			request("POST", endpoint, from, form, valid, 403)
		}
		request("POST", endpoint, origin, "text/plain", valid, 415)
		for _, body := range []string{"", valid + "&path=a", valid + "&other=b", valid + "%GG", strings.Replace(valid, "PRIVATE", "../PRIVATE", 1)} {
			request("POST", endpoint, origin, form, body, 400)
		}
		request("POST", endpoint, origin, form, valid+strings.Repeat("x", 16384), 413)
		Expect(installationSnapshot(repo)).To(Equal(before))
		Expect(os.Remove(file)).To(Succeed())
		compare("codex", "implementer", "edit", "PRIVATE_test.go")
		writeFixture(file, []byte("test_file_patterns: (Test|IT)[.]java$"), 0600)
		compare("claude", "implementer", "write", "PRIVATETest.java")
		writeFixture(file, []byte("test_file_patterns: [.]spec[.][jt]sx?$"), 0600)
		compare("opencode", "implementer", "edit", "PRIVATE.spec.tsx")
		writeFixture(file, nil, 0600)
		compare("codex", "implementer", "edit", "PRIVATE_test.go")
		writeFixture(file, []byte("test_file_patterns: [\n"), 0600)
		compare("codex", "implementer", "edit", "PRIVATE_test.go")
		Expect(os.Rename(filepath.Join(repo, ".git"), filepath.Join(repo, ".git-old"))).To(Succeed())
		request("POST", endpoint, origin, form, valid, 503)
		session.Signal(syscall.SIGINT)
		Eventually(session, 5*time.Second).Should(gexec.Exit(0))
		Expect(string(session.Out.Contents()) + string(session.Err.Contents())).NotTo(ContainSubstring("PRIVATE"))
	})
})
