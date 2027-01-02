package acceptance_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Decode the public format independently of the service. specs/006-project-readiness.md:91
type assessmentResult struct {
	Version         int `json:"schema_version"`
	Scope, Coverage string
	Findings        []struct{ ID, Category, Label, Status, Reason, Evidence string }
	Actions         []struct {
		ID, Description, Guide, Impact string
		FindingIDs                     []string `json:"finding_ids"`
	}
}

var _ = Describe("Project readiness assessment setup and JSON", func() {
	var bin, repo string
	BeforeEach(func() {
		bin, repo = fixture()
		orchestrationGit(repo, "init", "-q")
	})
	put := func(path string) { writeFixture(filepath.Join(repo, path), []byte("PRIVATE"), 0600) }
	run := func(args ...string) cliResult {
		GinkgoHelper()
		return invoke(bin, repo, "factory", "", append([]string{"assess"}, args...)...)
	}
	read := func() (map[string]string, []string) {
		GinkgoHelper()
		result := run("--json")
		Expect(result.status).To(Equal(0), result.stderr)
		Expect(result.stderr).To(BeEmpty())
		Expect(result.stdout).NotTo(Or(ContainSubstring(repo), ContainSubstring("PRIVATE")))
		var report assessmentResult
		Expect(json.Unmarshal([]byte(result.stdout), &report)).To(Succeed())
		Expect(report.Version).To(Equal(1))
		text := run()
		Expect(text.status).To(Equal(0))
		Expect(text.stdout).To(HavePrefix("Project evidence (schema 1)\n" + report.Scope + "\n"))
		Expect(text.stdout).NotTo(Or(ContainSubstring(repo), ContainSubstring("PRIVATE")))
		Expect(report.Findings).To(HaveLen(14))
		status := map[string]string{}
		coverage := "complete"
		rest := text.stdout
		for _, f := range report.Findings {
			Expect(f.Category).NotTo(BeEmpty())
			Expect(f.Evidence).NotTo(BeEmpty())
			Expect(f.Reason).NotTo(BeEmpty())
			Expect(f.ID).NotTo(BeEmpty())
			Expect(status).NotTo(HaveKey(f.ID))
			status[f.ID] = f.Status
			description := map[string]string{"present": "found", "absent": "none found in scope"}[f.Status]
			if f.Status == "unknown" {
				coverage = "partial"
				description = "unknown (" + f.Reason + ")"
			}
			Expect(description).NotTo(BeEmpty())
			var found bool
			if f.Label != f.Evidence {
				description += " [" + f.Evidence + "]"
			}
			_, rest, found = strings.Cut(rest, "  "+f.Label+" — "+description+"\n")
			Expect(found).To(BeTrue(), f.ID)
		}
		Expect(report.Coverage).To(Equal(coverage))
		Expect(text.stdout).To(ContainSubstring("Coverage: " + coverage))
		Expect(report.Actions).NotTo(BeEmpty())
		Expect(len(report.Actions)).To(BeNumerically("<=", 3))
		var actions []string
		for i, a := range report.Actions {
			heading := "Also worth checking"
			if i == 0 {
				heading = "Next step"
			}
			var evidence []string
			switch a.ID {
			case "inspect-gaps":
				for _, f := range report.Findings {
					if f.Status == "unknown" {
						evidence = append(evidence, f.ID)
					}
				}
			case "inspect-setup", "inspect-clone", "inspect-installation":
				evidence = []string{"factory-launcher", "factory-config", "factory-version", "factory-record", "factory-legacy"}
			case "inspect-test":
				evidence = []string{"tests"}
			case "inspect-workflow":
				evidence = []string{"github-actions"}
			case "define-behavior":
				evidence = []string{"tests", "github-actions"}
			}
			Expect(evidence).NotTo(BeEmpty(), a.ID)
			Expect(a.FindingIDs).To(Equal(evidence), a.ID)
			switch a.ID {
			case "inspect-clone":
				Expect(a.Impact).To(ContainSubstring("writes local runtime files"))
			case "inspect-installation":
				Expect(a.Impact).To(ContainSubstring("can run project code"))
			case "inspect-setup":
				Expect(a.Impact).To(ContainSubstring("can change shared files"))
			}
			Expect(a.Description).NotTo(BeEmpty())
			Expect(a.Guide).To(HavePrefix("https://softwareaifactory.sh/docs/#"))
			Expect(a.Impact).To(ContainSubstring("No project edits"))
			var found bool
			_, rest, found = strings.Cut(rest, heading+"\n"+a.Description+"\n"+a.Impact+"\n"+a.Guide+"\n")
			Expect(found).To(BeTrue(), a.ID)
			actions = append(actions, a.ID)
		}
		return status, actions
	}
	It("distinguishes first use, a partial setup, a clone and an installation record", func() {
		_, actions := read()
		Expect(actions).To(Equal([]string{"define-behavior"}))
		put(".github/workflows/ci.yml")
		_, actions = read()
		Expect(actions).To(Equal([]string{"inspect-workflow"}))
		Expect(os.Remove(filepath.Join(repo, ".github/workflows/ci.yml"))).To(Succeed())
		for _, path := range []string{"factory.yaml", "factory", ".factory-version"} {
			put(path)
		}
		for id, path := range map[string]string{"factory-launcher": "factory", "factory-config": "factory.yaml", "factory-version": ".factory-version"} {
			Expect(os.Remove(filepath.Join(repo, path))).To(Succeed())
			status, actions := read()
			Expect(status[id]).To(Equal("absent"))
			Expect(actions).To(Equal([]string{"inspect-setup"}))
			put(path)
		}
		status, actions := read()
		for _, id := range []string{"factory-launcher", "factory-config", "factory-version"} {
			Expect(status[id]).To(Equal("present"))
		}
		Expect(status["factory-record"]).To(Equal("absent"))
		Expect(actions).To(Equal([]string{"inspect-clone"}))
		put(".factory/installation.current")
		status, actions = read()
		Expect(status["factory-record"]).To(Equal("present"))
		Expect(actions).To(Equal([]string{"inspect-installation"}))
		put("factory.config")
		status, actions = read()
		Expect(status["factory-legacy"]).To(Equal("present"))
		Expect(actions).To(Equal([]string{"inspect-setup"}))
	})
	It("reports each project client independently in every combination", func() {
		paths := []string{".codex/config.toml", ".claude/settings.json", "opencode.json"}
		for mask := range 8 {
			for i, path := range paths {
				if mask&(1<<i) != 0 {
					put(path)
				}
			}
			before := installationSnapshot(repo)
			status, actions := read()
			Expect(installationSnapshot(repo)).To(Equal(before))
			Expect(actions).To(Equal([]string{"define-behavior"}))
			for i, id := range []string{"codex", "claude-code", "opencode"} {
				if mask&(1<<i) != 0 {
					Expect(status[id]).To(Equal("present"))
					Expect(os.Remove(filepath.Join(repo, paths[i]))).To(Succeed())
				} else {
					Expect(status[id]).To(Equal("absent"))
				}
			}
		}
	})
	It("keeps ordered independent actions and redacts untrusted inputs", func() {
		put("factory.yaml")
		put("PRIVATE_test.go")
		put(".github/workflows/PRIVATE.yml")
		put(".claude/settings.json")
		put("opencode.json")
		Expect(os.Truncate(filepath.Join(repo, "opencode.json"), (1<<20)+1)).To(Succeed())
		Expect(os.Symlink(bin, filepath.Join(repo, ".codex"))).To(Succeed())
		before := installationSnapshot(repo)
		status, actions := read()
		Expect(status["codex"]).To(Equal("unknown"))
		Expect(status["opencode"]).To(Equal("unknown"))
		Expect(status["claude-code"]).To(Equal("present"))
		Expect(actions).To(Equal([]string{"inspect-gaps", "inspect-setup", "inspect-test"}))
		Expect(run("--json").stdout).To(Equal(run("--json").stdout))
		Expect(installationSnapshot(repo)).To(Equal(before))
	})
	It("never trusts an inaccessible local record or a linked settings file", func() {
		for _, name := range []string{"factory", "factory.yaml", ".factory-version", ".factory/installation.current", ".claude/PRIVATE"} {
			put(name)
		}
		Expect(os.Chmod(filepath.Join(repo, ".factory/installation.current"), 0)).To(Succeed())
		Expect(os.Symlink("PRIVATE", filepath.Join(repo, ".claude/settings.json"))).To(Succeed())
		status, actions := read()
		Expect(status["factory-record"]).To(Equal("unknown"))
		Expect(status["claude-code"]).To(Equal("unknown"))
		Expect(actions).To(Equal([]string{"inspect-gaps"}))
		put("PRIVATE_test.go")
		put("factory.config")
		_, actions = read()
		Expect(actions).To(Equal([]string{"inspect-gaps", "inspect-setup", "inspect-test"}))
		for _, name := range []string{"factory.config", ".factory-version"} {
			Expect(os.Remove(filepath.Join(repo, name))).To(Succeed())
		}
		_, actions = read()
		Expect(actions).To(Equal([]string{"inspect-gaps", "inspect-setup", "inspect-test"}))
	})
	It("excludes settings and records inside other Git checkouts", func() {
		for _, name := range []string{"factory", "factory.yaml", ".factory-version", ".factory/.git", ".factory/installation.current", ".codex/.git", ".codex/config.toml", ".claude/.git", ".claude/settings.json"} {
			put(name)
		}
		status, actions := read()
		for _, id := range []string{"factory-record", "codex", "claude-code"} {
			Expect(status[id]).To(Equal("unknown"))
		}
		Expect(actions).To(Equal([]string{"inspect-gaps"}))
	})
	It("keeps help and diagnostics separate from machine output", func() {
		repo = GinkgoT().TempDir()
		Expect(run("--help").stdout).To(ContainSubstring("factory assess [--json | --help]"))
		for _, args := range [][]string{{"--json", "--json"}, {"--json", "PRIVATE"}, {"--json=PRIVATE"}, {"--json", "__complete"}} {
			result := run(args...)
			Expect(result.status).To(Equal(2))
			Expect(result.stdout).To(BeEmpty())
			Expect(result.stderr).NotTo(ContainSubstring("PRIVATE"))
		}
		result := run("--json")
		Expect(result.status).To(Equal(1))
		Expect(result.stdout).To(BeEmpty())
		Expect(result.stderr).To(ContainSubstring("Git root"))
	})
})
