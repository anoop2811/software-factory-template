package acceptance_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Record every invocation, even a probe or an ignored nonzero exit.
// per docs/DECISION_LOG.md:9833
func handoffPoisonNPM(f handoffBootstrapFixture) {
	GinkgoHelper()
	writeFixture(filepath.Join(f.root, "host tools", "npm"), []byte(`#!/bin/sh
printf 'npm called\n' >> "$HANDOFF_RECORD_DIR/npm-invoked"
exit 97
`), 0700)
}

// per docs/DECISION_LOG.md:9833
// per docs/DECISION_LOG.md:9841
func handoffCheckOpenCodeHook(f handoffBootstrapFixture, target string) {
	GinkgoHelper()
	_, err := os.Lstat(filepath.Join(f.records, "npm-invoked"))
	Expect(os.IsNotExist(err)).To(BeTrue(), "Go-selected initialization must not invoke npm")
	forbidden, err := os.ReadFile(filepath.Join(f.records, "forbidden-tool"))
	if err == nil {
		Fail("Go-selected initialization attempted a forbidden tool: " + string(forbidden))
	}
	Expect(os.IsNotExist(err)).To(BeTrue(), "could not read the forbidden-tool record: %v", err)
	hook, err := os.ReadFile(filepath.Join(target, ".opencode/plugin/factory-hooks.ts"))
	Expect(err).NotTo(HaveOccurred())
	Expect(string(hook)).To(ContainSubstring("test-edit-denial.sh"))
	Expect(string(hook)).NotTo(ContainSubstring("@opencode-ai/plugin"))
}

// per docs/DECISION_LOG.md:9833
// per docs/DECISION_LOG.md:9853
func handoffCheckFreshOpenCode(target string) {
	GinkgoHelper()
	ignore, err := os.ReadFile(filepath.Join(target, ".opencode/.gitignore"))
	Expect(err).NotTo(HaveOccurred())
	Expect(strings.Split(string(ignore), "\n")).To(ContainElements("node_modules", "package-lock.json", "bun.lock"))
	for _, name := range []string{"package.json", "package-lock.json", "node_modules"} {
		_, err := os.Lstat(filepath.Join(target, ".opencode", name))
		Expect(os.IsNotExist(err)).To(BeTrue(), "initialization must not create .opencode/%s", name)
	}
}
