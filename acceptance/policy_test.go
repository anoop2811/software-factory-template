package acceptance_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/sys/unix"
)

// specs/007-policy-explorer.md:23
var _ = Describe("Policy simulation", func() {
	var bin, repo, file string
	configure := func(patterns string) {
		writeFixture(file, []byte("test_file_patterns: \""+patterns+"\"\nother: PRIVATE\n"), 0600)
	}
	BeforeEach(func() {
		bin, repo = fixture()
		orchestrationGit(repo, "init", "-q")
		file = filepath.Join(repo, "factory.yaml")
		GinkgoT().Setenv("FACTORY_CONFIG", "")
		GinkgoT().Setenv("FACTORY_AGENT_ROLE", "implementer")
		GinkgoT().Setenv("BASH_COMP_DEBUG_FILE", filepath.Join(repo, "debug.log"))
	})
	args := func(h, r, a, p string) []string {
		return []string{"policy", "--harness", h, "--role", r, "--action", a, "--path", p}
	}
	run := func(argv ...string) cliResult {
		GinkgoHelper()
		got := invoke(bin, repo, "factory", "", argv...)
		Expect(got.stdout + got.stderr).NotTo(ContainSubstring("PRIVATE"))
		return got
	}
	predict := func(h, r, a, p, want string) string {
		GinkgoHelper()
		got := run(append(args(h, r, a, p), "--json")...)
		Expect(got.status).To(Equal(0), got.stderr)
		Expect(got.stderr).To(BeEmpty())
		var fields map[string]any
		Expect(json.Unmarshal([]byte(got.stdout), &fields)).To(Succeed())
		Expect(fields).To(Equal(map[string]any{"version": float64(1), "harness": h, "role": r, "action": a, "observed": false,
			"prediction": want, "reason": fields["reason"], "next_step": fields["next_step"], "scope": fields["scope"]}))
		for _, key := range []string{"reason", "next_step", "scope"} {
			Expect(fields[key]).To(BeAssignableToTypeOf(""))
			Expect(fields[key]).NotTo(BeEmpty())
		}
		Expect(fields["scope"]).To(ContainSubstring("installation and payload"))
		return fields["reason"].(string)
	}
	It("compares shipped pack paths and roles without reading the target or changing history", func() {
		configure(`_test\.go([^[:alnum:]_]|$)`)
		Expect(unix.Mkfifo(filepath.Join(repo, "PRIVATE_test.go"), 0600)).To(Succeed())
		before := installationSnapshot(repo)
		GinkgoT().Setenv("FACTORY_AGENT_ROLE", "reviewer")
		predict("codex", "implementer", "edit", "PRIVATE_test.go", "would_deny")
		GinkgoT().Setenv("FACTORY_AGENT_ROLE", "implementer")
		predict("codex", "implementer", "edit", "PRIVATE.go", "no_denial")
		for _, r := range []string{"spec-writer", "reviewer", "refactorer", "wiki-maintainer", "unset"} {
			predict("codex", r, "edit", "PRIVATE_test.go", "no_denial")
		}
		Expect(installationSnapshot(repo)).To(Equal(before))
		configure(`(Test|Tests|IT|ITCase)\.java$`)
		predict("claude", "implementer", "write", "src/PRIVATEIT.java", "would_deny")
		configure(`\.test\.[jt]sx?$ \.spec\.[jt]sx?$`)
		predict("opencode", "implementer", "edit", "PRIVATE.spec.tsx", "would_deny")
		text := run(args("opencode", "implementer", "edit", "PRIVATE.spec.tsx")...)
		Expect(text.status).To(Equal(0))
		for _, s := range []string{"would_deny", "test_file_patterns", "Next step", "No client"} {
			Expect(text.stdout).To(ContainSubstring(s))
		}
	})
	It("distinguishes a matcher from a known patch target or a shell action", func() {
		configure("_test[.]go$")
		for _, h := range []string{"codex", "claude", "opencode"} {
			predict(h, "implementer", "shell", "PRIVATE_test.go", "not_covered")
			want := "not_covered"
			if h == "codex" {
				want = "unknown"
			}
			predict(h, "implementer", "apply_patch", "PRIVATE_test.go", want)
		}
	})
	It("separates missing, unsafe or unsupported settings from an empty rule", func() {
		check := func(want string) string {
			GinkgoHelper()
			return predict("codex", "implementer", "edit", "PRIVATE_test.go", want)
		}
		Expect(check("unknown")).To(ContainSubstring("missing"))
		configure("")
		Expect(check("no_denial")).To(ContainSubstring("no active"))
		configure("^[[:alpha:]_]+[.]go$ [^[:space:]]+_test[.]go$")
		check("would_deny")
		predict("claude", "implementer", "write", "3 4.go", "no_denial")
		configure("foo|")
		Expect(check("unknown")).To(ContainSubstring("unsupported"))
		for _, p := range []string{"[PRIVATE", "[[.a.]]", "[[=a=]]", "[[:word:]]", "a**", "a++", "a+?", "(|x)", `\d+`, strings.Repeat("a", 257), strings.Repeat("x ", 33), "-e"} {
			configure(p)
			check("unknown")
		}
		const first = "test_file_patterns: _test[.]go$\n#"
		body := first + strings.Repeat("x", (1<<20)-len(first))
		writeFixture(file, []byte(body), 0600)
		check("would_deny")
		writeFixture(file, []byte(body+"x"), 0600)
		check("unknown")
		configure("_test[.]go$")
		Expect(os.Link(file, file+".link")).To(Succeed())
		check("unknown")
		Expect(os.Remove(file + ".link")).To(Succeed())
		Expect(os.Rename(file, file+".old")).To(Succeed())
		Expect(os.Symlink("factory.yaml.old", file)).To(Succeed())
		check("unknown")
		Expect(os.Remove(file)).To(Succeed())
		Expect(unix.Mkfifo(file, 0600)).To(Succeed())
		check("unknown")
		Expect(os.Remove(file)).To(Succeed())
		configure("_test[.]go$")
		check("would_deny")
		GinkgoT().Setenv("FACTORY_CONFIG", file+".old")
		Expect(check("unknown")).To(ContainSubstring("FACTORY_CONFIG"))
		predict("claude", "implementer", "shell", "PRIVATE.go", "not_covered")
		Expect(predict("codex", "reviewer", "edit", "PRIVATE.go", "no_denial")).To(ContainSubstring("Settings were skipped"))
	})
	It("rejects ambiguous input without reflecting it or writing completion data", func() {
		good := args("codex", "implementer", "edit", "PRIVATE.go")
		before := installationSnapshot(repo)
		for _, argv := range [][]string{{"policy"}, {"policy", "__complete", "PRIVATE"}, append(good, "--role", "reviewer"), append(good, "--json", "--json"), append(good, "--PRIVATE")} {
			got := run(argv...)
			Expect(got.status).To(Equal(2))
			Expect(got.stderr).To(ContainSubstring("invalid arguments"))
		}
		for _, p := range []string{"", "/PRIVATE", "../PRIVATE", "./PRIVATE", "PRIVATE\n.go", `PRIVATE\x`, "--json"} {
			Expect(run(args("codex", "implementer", "edit", p)...).status).To(Equal(2))
		}
		for _, index := range []int{2, 4, 6} {
			invalid := append([]string{}, good...)
			invalid[index] = "PRIVATE"
			Expect(run(invalid...).status).To(Equal(2))
		}
		Expect(installationSnapshot(repo)).To(Equal(before))
		repo = filepath.Join(repo, "PRIVATE")
		writeFixture(filepath.Join(repo, "factory.yaml"), []byte("test_file_patterns: ."), 0600)
		for _, a := range []string{"edit", "shell"} {
			got := run(args("codex", "implementer", a, "PRIVATE.go")...)
			Expect(got.status).To(Equal(1))
			Expect(got.stdout).To(BeEmpty())
		}
	})
})
