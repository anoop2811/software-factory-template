package acceptance_test

import (
	"debug/buildinfo"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Historical executable setup must not relabel a current-compiler build.
// per docs/adr/0149-compiler-provenance-and-security-patches.md:63
// per docs/adr/0149-compiler-provenance-and-security-patches.md:69
func buildHistoricalRuntime(source, destination string, args ...string) {
	GinkgoHelper()
	buildFixtureWithCompiler("FACTORY_HISTORICAL_GO", "go1.27.3", source, destination, args...)
}

// per docs/adr/0157-go-compiler-security-patch.md:10
func buildInstalledReviewPredecessor(source, destination string, args ...string) {
	GinkgoHelper()
	buildFixtureWithCompiler("FACTORY_REVIEW_PREDECESSOR_GO", "go1.27.4", source, destination, args...)
}

// per docs/adr/0157-go-compiler-security-patch.md:12
func buildFixtureWithCompiler(variable, required, source, destination string, args ...string) {
	GinkgoHelper()
	compiler := os.Getenv(variable)
	Expect(filepath.IsAbs(compiler)).To(BeTrue(), "set %s to an absolute %s compiler path for immutable predecessor qualification", variable, required)
	_, err := exec.LookPath(compiler)
	Expect(err).NotTo(HaveOccurred(), "%s must name an executable %s compiler", variable, required)
	environment := map[string]string{"GOTOOLCHAIN": "local", "GOROOT": "", "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH}
	version := imageProcess(source, environment, compiler, "version")
	Expect(version.status).To(BeZero(), "compiler from %s is unavailable: %+v", variable, version)
	Expect(strings.Fields(version.stdout)).To(Equal([]string{"go", "version", required, runtime.GOOS + "/" + runtime.GOARCH}), "%s must be the native %s compiler", variable, required)
	built := imageProcess(source, environment, compiler, args...)
	Expect(built.status).To(BeZero(), "immutable historical build: %+v", built)
	info, err := buildinfo.ReadFile(destination)
	Expect(err).NotTo(HaveOccurred())
	Expect(info.GoVersion).To(Equal(required), "actual historical executable must match its recorded compiler provenance")
}
