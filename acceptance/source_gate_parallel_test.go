package acceptance_test

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega"
)

// This independent suite executes only test-owned receipts. Its entry barrier
// requires every selected worker to execute an actual criterion, not merely start.
// per docs/adr/0102-parallel-go-qualification.md:78
const sourceGateWorkerBootstrap = `package workerproof_test
import (
 "fmt"
 "os"
 "path/filepath"
 "strconv"
 "testing"
 "time"
 . "github.com/onsi/ginkgo/v2"
 . "github.com/onsi/gomega"
)
func TestWorkerProof(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t,"Go factory command acceptance") }
`

const sourceGateWorkerSuite = sourceGateWorkerBootstrap + `
func proof(name string) {
 dir:=os.Getenv("WORKER_PROOF_DIR")
 workers,err:=strconv.Atoi(os.Getenv("WORKER_PROOF_PROCS"));Expect(err).NotTo(HaveOccurred())
 Expect(os.WriteFile(filepath.Join(dir,fmt.Sprintf("worker-%d",GinkgoParallelProcess())),[]byte(strconv.Itoa(os.Getpid())),0600)).To(Succeed())
 Eventually(func() int { paths,_:=filepath.Glob(filepath.Join(dir,"worker-*"));return len(paths) },10*time.Second,10*time.Millisecond).Should(Equal(workers))
 receipt,err:=os.OpenFile(filepath.Join(dir,"criterion-"+name),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
 Expect(err).NotTo(HaveOccurred(),"criterion must execute exactly once")
 _,err=fmt.Fprint(receipt,os.Getpid());Expect(err).NotTo(HaveOccurred());Expect(receipt.Close()).To(Succeed())
 if os.Getenv("WORKER_PROOF_FAIL")==name { Fail("independent deliberate worker failure") }
}
var _=Describe("Parallel runner proof",func(){
 for i:=0;i<4;i++ { name:=fmt.Sprintf("base-%d",i);It(name,func(){proof(name)}) }
})
var _=Describe("Whole installation upgrade release candidate handoff",func(){
 for i:=0;i<4;i++ { name:=fmt.Sprintf("handoff-%d",i);It(name,func(){proof(name)}) }
})
var _=Describe("Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity",func(){
 for i:=0;i<4;i++ { name:=fmt.Sprintf("local-go-%d",i);It(name,func(){proof(name)}) }
})
var _=Describe("Go explicit local source upgrade",func(){
 for i:=0;i<4;i++ { name:=fmt.Sprintf("local-%d",i);It(name,func(){proof(name)}) }
})
var _=Describe("Go explicit local source upgrade upgrades a genuine legacy installation with fresh consent and restores exact originals through rollback",func(){
 for i:=0;i<4;i++ { name:=fmt.Sprintf("local-predecessor-%d",i);It(name,func(){proof(name)}) }
})
`

// Three small retention owners exercise scheduling without splitting Ordered fixtures.
// The heavy owners rendezvous; one stays occupied until backup retention completes.
// Their observed priorities must dispatch both safeguards before the lighter owner.
// per docs/adr/0107-published-release-qualification.md:222
// per docs/adr/0148-transactional-installed-ci-migration.md:779
const sourceGatePrioritySuite = sourceGateWorkerBootstrap + `
func exists(name string) bool { _,err:=os.Stat(filepath.Join(os.Getenv("WORKER_PROOF_DIR"),name));return err==nil }
func receipt(name string) {
 file,err:=os.OpenFile(filepath.Join(os.Getenv("WORKER_PROOF_DIR"),name),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
 Expect(err).NotTo(HaveOccurred(),"each ordered node must execute exactly once")
 _,err=fmt.Fprint(file,os.Getpid());Expect(err).NotTo(HaveOccurred());Expect(file.Close()).To(Succeed())
}
func priority(name string) int { n,err:=strconv.Atoi(os.Getenv("PRIORITY_"+name));if err!=nil {panic(err)};return n }
func group(name string) bool {
 return Describe("Whole installation upgrade release candidate handoff backup retention "+name,Ordered,ContinueOnFailure,SpecPriority(priority(name)),func(){
  BeforeAll(func(){
   receipt("started-"+name)
   switch name {
   case "HEAVY_A","HEAVY_B":
    Eventually(func() bool{return exists("started-HEAVY_A")&&exists("started-HEAVY_B")},3*time.Second,10*time.Millisecond).Should(BeTrue(),"priority oracle: both heavy groups must be dispatched first")
   case "MEDIUM":
    Expect(exists("started-HEAVY_A")&&exists("started-HEAVY_B")).To(BeTrue(),"priority oracle: medium cannot precede either heavy group")
   }
  })
  It("first",func(){receipt("criterion-"+name+"-first")})
  It("second",func(){
   Expect(exists("criterion-"+name+"-first")).To(BeTrue(),"Ordered first must precede second")
   if name=="HEAVY_B" {Eventually(func()bool{return exists("finished-MEDIUM")},3*time.Second,10*time.Millisecond).Should(BeTrue(),"priority oracle: the freed worker must dispatch backup retention")}
   receipt("criterion-"+name+"-second")
  })
  AfterAll(func(){if exists("criterion-"+name+"-second"){receipt("finished-"+name)}})
 })
}
var _=group("HEAVY_A")
var _=group("HEAVY_B")
var _=group("MEDIUM")
`

// Ginkgo's default JSON omits priority and Ordered fields; serialize those
// primitives explicitly from its actual per-spec callback, including in dry-run.
// per docs/adr/0107-published-release-qualification.md:222
const sourceGatePriorityObserver = `package acceptance_test
import (
 "encoding/json"
 "fmt"
 "os"
 . "github.com/onsi/ginkgo/v2"
 "github.com/onsi/ginkgo/v2/types"
 . "github.com/onsi/gomega"
)
var _=ReportAfterEach(func(spec SpecReport){
 path:=os.Getenv("PRIORITY_METADATA_PATH")
 if path==""||spec.LeafNodeType!=types.NodeTypeIt||spec.State.Is(types.SpecStateSkipped){return}
 file,err:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_APPEND,0600);Expect(err).NotTo(HaveOccurred())
 owner:=""
 if len(spec.ContainerHierarchyLocations)>0 {location:=spec.ContainerHierarchyLocations[0];owner=fmt.Sprintf("%s:%d",location.FileName,location.LineNumber)}
 err=json.NewEncoder(file).Encode(struct{Text string;Labels []string;Priority int;Ordered bool;Owner string}{spec.FullText(),spec.Labels(),spec.SpecPriority,spec.IsInOrderedContainer,owner})
 Expect(err).NotTo(HaveOccurred());Expect(file.Close()).To(Succeed())
})
`

type sourceGatePriorityEntry struct {
	Text     string
	Labels   []string
	Priority int
	Ordered  bool
	Owner    string
}

// per docs/adr/0107-published-release-qualification.md:207
// per docs/adr/0107-published-release-qualification.md:222
func sourceGateHandoffPriorityProof() {
	GinkgoHelper()
	fixture := sourceGateMakeFixture()
	reportsDir := filepath.Join(fixture.root, "priority reports")
	status, calls, _ := sourceGateRun(fixture, "make go-runtime-source-check", []string{"GO_RUNTIME_TEST_GROUP=release-handoff", "GO_RUNTIME_TEST_PROCS=2", "GO_RUNTIME_REPORT_DIR=" + reportsDir})
	Expect(status).To(Equal(0))
	tests := sourceGateTests(calls)
	Expect(tests).To(HaveLen(1))
	sourceGateAssertPartition(tests[0], "release-handoff")
	jsonPath := filepath.Join(reportsDir, "release-handoff.json")
	readReport := func() types.Report {
		data, err := os.ReadFile(jsonPath)
		Expect(err).NotTo(HaveOccurred())
		var reports []types.Report
		Expect(json.Unmarshal(data, &reports)).To(Succeed())
		Expect(reports).To(HaveLen(1))
		return reports[0]
	}
	replay := func(directory string, extraArgs, environment []string) ([]byte, error) {
		args := append([]string{}, tests[0].Args...)
		// Ginkgo metadata-only dry-runs require serial mode. Real receipt
		// executions below retain the observed two-worker Make operand.
		for _, extra := range extraArgs {
			if extra == "--dry-run" {
				for index, arg := range args {
					if strings.HasPrefix(arg, "--procs=") {
						args[index] = "--procs=1"
					}
				}
			}
		}
		for index, arg := range args {
			if arg == "./acceptance" {
				args = append(args[:index], append(extraArgs, args[index:]...)...)
				break
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		command := exec.CommandContext(ctx, "go", args...) // #nosec G204 -- observed Make runner replayed with fixed fixture/dry-run operands, without a shell.
		command.Dir = directory
		command.Env = append(os.Environ(), environment...)
		output, err := command.CombinedOutput()
		Expect(ctx.Err()).NotTo(HaveOccurred(), "finite native priority proof: %s", output)
		return output, err
	}
	observerPath := filepath.Join(fixture.root, "observer_test.go")
	writeFixture(observerPath, []byte(sourceGatePriorityObserver), 0600)
	repository, err := filepath.Abs("..")
	Expect(err).NotTo(HaveOccurred())
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{filepath.Join(repository, "acceptance/source_gate_priority_observer_test.go"): observerPath}})
	Expect(err).NotTo(HaveOccurred())
	overlayPath := filepath.Join(fixture.root, "observer-overlay.json")
	writeFixture(overlayPath, overlay, 0600)
	metadataPath := filepath.Join(fixture.root, "metadata.jsonl")
	output, err := replay("..", []string{"--dry-run"}, []string{"GOFLAGS=-overlay=" + overlayPath, "PRIORITY_METADATA_PATH=" + metadataPath})
	Expect(err).NotTo(HaveOccurred(), "real handoff priority metadata: %s", output)
	readMetadata := func() []sourceGatePriorityEntry {
		data, err := os.ReadFile(metadataPath)
		Expect(err).NotTo(HaveOccurred())
		entries := []sourceGatePriorityEntry{}
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			var entry sourceGatePriorityEntry
			Expect(json.Unmarshal([]byte(line), &entry)).To(Succeed())
			entries = append(entries, entry)
		}
		return entries
	}
	// Real runners preserve the exact union and each independently owned fixture.
	// per docs/adr/0148-transactional-installed-ci-migration.md:778
	handoffMetadata := readMetadata()
	Expect(handoffMetadata).To(HaveLen(26))
	Expect(readReport().SuiteSucceeded).To(BeTrue())
	const checkoutPrefix = "Whole installation upgrade release candidate handoff CI checkout preparation "
	const retentionPrefix = "Whole installation upgrade release candidate handoff backup retention "
	for _, spec := range handoffMetadata {
		Expect(spec.Text).NotTo(HavePrefix(checkoutPrefix))
		Expect(spec.Text).NotTo(HavePrefix(retentionPrefix))
	}
	status, calls, _ = sourceGateRun(fixture, "make go-runtime-source-check", []string{"GO_RUNTIME_TEST_GROUP=release-retention", "GO_RUNTIME_TEST_PROCS=2", "GO_RUNTIME_REPORT_DIR=" + reportsDir})
	Expect(status).To(Equal(0))
	tests = sourceGateTests(calls)
	Expect(tests).To(HaveLen(2))
	tests = tests[len(tests)-1:]
	sourceGateAssertPartition(tests[0], "release-retention")
	jsonPath = filepath.Join(reportsDir, "release-retention.json")
	output, err = replay("..", []string{"--dry-run"}, []string{"GOFLAGS=-overlay=" + overlayPath, "PRIORITY_METADATA_PATH=" + metadataPath})
	Expect(err).NotTo(HaveOccurred(), "real retention priority metadata: %s", output)
	Expect(readReport().SuiteSucceeded).To(BeTrue())
	retentionMetadata := readMetadata()[len(handoffMetadata):]
	Expect(retentionMetadata).To(HaveLen(18))
	actualRetention, expectedRetention := []string{}, []string{}
	for _, name := range sourceGateRetentionNames {
		expectedRetention = append(expectedRetention, retentionPrefix+name)
	}
	for _, spec := range retentionMetadata {
		actualRetention = append(actualRetention, spec.Text)
	}
	Expect(actualRetention).To(ConsistOf(expectedRetention))
	retentionTests, retentionJSONPath := tests, jsonPath
	status, calls, _ = sourceGateRun(fixture, "make go-runtime-source-check", []string{"GO_RUNTIME_TEST_GROUP=release-ci", "GO_RUNTIME_TEST_PROCS=2", "GO_RUNTIME_REPORT_DIR=" + reportsDir})
	Expect(status).To(Equal(0))
	tests = sourceGateTests(calls)
	Expect(tests).To(HaveLen(3))
	tests = tests[len(tests)-1:]
	sourceGateAssertPartition(tests[0], "release-ci")
	jsonPath = filepath.Join(reportsDir, "release-ci.json")
	output, err = replay("..", []string{"--dry-run"}, []string{"GOFLAGS=-overlay=" + overlayPath, "PRIORITY_METADATA_PATH=" + metadataPath})
	Expect(err).NotTo(HaveOccurred(), "real CI-checkout priority metadata: %s", output)
	Expect(readReport().SuiteSucceeded).To(BeTrue())
	combinedMetadata := readMetadata()
	Expect(combinedMetadata).To(HaveLen(75))
	for _, spec := range combinedMetadata[len(handoffMetadata)+len(retentionMetadata):] {
		Expect(spec.Text).To(HavePrefix(checkoutPrefix))
	}
	// Scheduling replays the actual three-owner retention job, with real priorities.
	tests, jsonPath = retentionTests, retentionJSONPath
	type bucket struct {
		label, name     string
		count, priority int
	}
	buckets := []bucket{{"handoff-legacy-and-init", "LEGACY", 21, 2}, {"handoff-retention-safeguards", "SAFEGUARDS", 10, 2}, {"handoff-backup-retention", "BACKUPS", 8, 1}, {"handoff-go-recovery", "GO", 5, 0}}
	// Register CI groups independently of retention ownership and scheduling.
	// per docs/adr/0143-ci-checkout-preparation.md:178
	type ciGroup struct {
		ordered    bool
		priority   int
		identities []string
	}
	ciGroups := map[string]ciGroup{
		"handoff-ci-surface": {false, 0, []string{
			"owns help, exact selectors and explicit disposable-checkout consent before acquisition",
		}},
		"handoff-ci-project": {true, 2, []string{
			"restores a developer clone without touching the index, application edits or private notes",
			"restores an owner-only Git clone and binds the installed runtime to its actual modes",
			"refuses unsafe developer setup inputs without changing the checkout",
			"authenticates a cloned initialized project and runs installed checks without compiler or Python",
			"refuses unauthenticated or mismatched release and tracked runtime bindings without project mutation",
			"preserves customized, dirty, unsafe and already-owned checkout inputs on refusal",
			"refuses a selected private asset exposed by selective ignores despite ignored representative probes",
			"admits clean initialized gitlinks and refuses hidden staged or filtered child changes without executing helpers",
			"reprojects an authenticated inert foreign origin to the actual host owner without executing foreign bytes",
		}},
		"handoff-ci-ownership": {true, 2, []string{
			"hands a differing caller to the authenticated host owner and preserves checkout when that owner lacks CI",
			"settles acquired children on cancellation and retains a real published barrier after acknowledged interruption",
		}},
		// per docs/adr/0144-ci-installer-bootstrap.md:112
		"handoff-ci-bootstrap-surface": {false, 0, []string{
			"owns installer CI help and strict native-compatible selectors before acquisition",
			"forwards authenticated installer CI argv streams environment and selected-owner status literally",
			"refuses installer CI acquisition and authentication failures before selected-owner execution",
		}},
		"handoff-ci-bootstrap-project": {true, 2, []string{
			"prepares a real cloned project through the installer and runs installed checks without Go or Python",
			"joins installer and native CI acquisition cancellation while preserving an unrelated process",
		}},
		// per docs/adr/0153-authenticated-review-client-bootstrap.md:105
		"handoff-ci-review-client-surface": {false, 0, []string{
			"owns review-client native and installer help and strict selectors before acquisition",
			"hands authenticated review-client literal argv streams and selected-owner status through the installer",
			"rejects a moved review-client tag before download chmod or first execution",
			"refuses unauthenticated review-client installer selections without execution or publication",
		}},
		"handoff-ci-review-client-project": {true, 2, []string{
			"exports authenticated native review clients and runs both standalone review routes without project tools",
			"refuses review-client native revision authentication and raw image disagreement without publication",
			"preserves foreign review-client destinations and rejects linked missing unsafe or project-local output",
			"joins acknowledged review-client acquisition cancellation without disturbing unrelated processes",
			"reports failed review-client receipt output while retaining only a complete private executable",
		}},
		// per docs/adr/0145-installed-ci-workflow-rendering.md:109
		"handoff-ci-workflow-surface": {false, 0, []string{
			"renders explicit workflow selectors and help without project or acquisition effects",
			"renders one parsed least-privilege workflow with explicit setup and installed checks",
			"reports workflow output and cancellation failures without reading stdin",
		}},
		"handoff-ci-workflow-project": {true, 2, []string{
			"executes emitted preparation and real installed Makefile and harness checks without compiler or Python",
			"refuses failed or empty emitted installer downloads without executing checkout or partial bytes",
		}},
	}
	ciIdentities := map[string][]string{}
	priorities, counts := map[string]int{}, map[string]int{}
	identities := map[string]bool{}
	for _, spec := range readMetadata() {
		Expect(identities).NotTo(HaveKey(spec.Text))
		identities[spec.Text] = true
		matched := 0
		for _, b := range buckets {
			for _, label := range spec.Labels {
				if label == b.label {
					Expect(spec.Ordered).To(BeTrue(), "handoff fixture lifetime must stay Ordered: %s", spec.Text)
					matched++
					counts[b.name]++
					if value, ok := priorities[b.name]; ok {
						Expect(spec.Priority).To(Equal(value), "one whole group must have one priority")
					}
					priorities[b.name] = spec.Priority
				}
			}
		}
		for _, label := range spec.Labels {
			if group, ok := ciGroups[label]; ok {
				matched++
				Expect(spec.Ordered).To(Equal(group.ordered), "CI fixture ownership: %s", spec.Text)
				Expect(spec.Priority).To(Equal(group.priority), "CI coarse priority: %s", spec.Text)
				ciIdentities[label] = append(ciIdentities[label], spec.Text)
			}
		}
		Expect(matched).To(Equal(1), "each selected criterion must belong to exactly one known whole group")
	}
	Expect(identities).To(HaveLen(75))
	for label, group := range ciGroups {
		expected := make([]string, 0, len(group.identities))
		prefix := "Whole installation upgrade release candidate handoff CI checkout preparation "
		for _, identity := range group.identities {
			expected = append(expected, prefix+identity)
		}
		Expect(ciIdentities[label]).To(ConsistOf(expected), "exact CI group identities and count: %s", label)
	}
	for _, b := range buckets {
		Expect(counts[b.name]).To(Equal(b.count))
		Expect(priorities[b.name]).To(Equal(b.priority), "preserve every existing coarse group priority")
	}
	_, _ = fmt.Fprintf(GinkgoWriter, "actual handoff group metadata: counts=%v priorities=%v identities=%v\n", counts, priorities, identities)
	// Outer declaration locations distinguish the two same-named safeguard owners.
	// A boolean Ordered flag or one synthetic ten-case bucket cannot prove the split.
	// per docs/adr/0148-transactional-installed-ci-migration.md:779
	const unsafePrefix = retentionPrefix + "safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them "
	materialNames := map[string]bool{}
	for _, name := range []string{"operator file", "external symlink", "foreign hardlink", "edited before-image"} {
		materialNames[unsafePrefix+name] = true
	}
	retentionOwners := map[string]string{}
	retentionCounts, retentionPriorities := map[string]int{}, map[string]int{}
	for _, spec := range retentionMetadata {
		name, priority := "MEDIUM", 1
		if strings.HasPrefix(spec.Text, retentionPrefix+"safeguards ") {
			name, priority = "HEAVY_B", 2
			if materialNames[spec.Text] {
				name = "HEAVY_A"
			}
		}
		Expect(spec.Ordered).To(BeTrue())
		Expect(spec.Owner).NotTo(BeEmpty())
		Expect(spec.Priority).To(Equal(priority))
		if owner, found := retentionOwners[name]; found {
			Expect(spec.Owner).To(Equal(owner), "one immutable image owner per retention group")
		}
		retentionOwners[name] = spec.Owner
		retentionCounts[name]++
		retentionPriorities[name] = spec.Priority
	}
	Expect(retentionCounts).To(Equal(map[string]int{"HEAVY_A": 4, "HEAVY_B": 6, "MEDIUM": 8}))
	Expect(retentionOwners["HEAVY_A"]).NotTo(Equal(retentionOwners["HEAVY_B"]), "material and custody cases require distinct Ordered owners")
	Expect(retentionOwners["MEDIUM"]).NotTo(Or(Equal(retentionOwners["HEAVY_A"]), Equal(retentionOwners["HEAVY_B"])))
	scheduling := []bucket{{"handoff-retention-safeguards", "HEAVY_A", 4, 2}, {"handoff-retention-safeguards", "HEAVY_B", 6, 2}, {"handoff-backup-retention", "MEDIUM", 8, 1}}
	_, _ = fmt.Fprintf(GinkgoWriter, "actual retention ownership: counts=%v owners=%v priorities=%v\n", retentionCounts, retentionOwners, retentionPriorities)
	root := GinkgoT().TempDir()
	for _, path := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join("..", path))
		Expect(err).NotTo(HaveOccurred())
		writeFixture(filepath.Join(root, path), data, 0600)
	}
	writeFixture(filepath.Join(root, "acceptance/priority_test.go"), []byte(sourceGatePrioritySuite), 0600)
	writeFixture(filepath.Join(root, "acceptance/observer_test.go"), []byte(strings.Replace(sourceGatePriorityObserver, "package acceptance_test", "package workerproof_test", 1)), 0600)
	for _, removed := range []bool{false, true} {
		receipts := GinkgoT().TempDir()
		Expect(os.Remove(metadataPath)).To(Succeed())
		environment := []string{"WORKER_PROOF_DIR=" + receipts, "PRIORITY_METADATA_PATH=" + metadataPath}
		for _, b := range scheduling {
			value := retentionPriorities[b.name]
			if removed && b.name == "HEAVY_A" {
				value = 0
			}
			environment = append(environment, fmt.Sprintf("PRIORITY_%s=%d", b.name, value))
		}
		output, err := replay(root, []string{"--seed=1"}, environment)
		report := readReport()
		if removed {
			var exit *exec.ExitError
			Expect(errors.As(err, &exit)).To(BeTrue(), "removing one safeguard priority must make the real scheduling oracle fail: %s", output)
			Expect(report.SuiteSucceeded).To(BeFalse())
			Expect(string(output)).To(ContainSubstring("priority oracle:"))
			_, _ = fmt.Fprintf(GinkgoWriter, "removed-priority negative control: exit=%d output=%q\n", exit.ExitCode(), output)
			continue
		}
		Expect(err).NotTo(HaveOccurred(), "actual whole-group priority scheduling: %s", output)
		Expect(report.SuiteSucceeded).To(BeTrue())
		Expect(report.SuiteConfig.ParallelTotal).To(Equal(2))
		pids := map[string]string{}
		for _, b := range scheduling {
			data, err := os.ReadFile(filepath.Join(receipts, "started-"+b.name))
			Expect(err).NotTo(HaveOccurred())
			pids[b.name] = string(data)
			for _, step := range []string{"first", "second"} {
				data, err := os.ReadFile(filepath.Join(receipts, "criterion-"+b.name+"-"+step))
				Expect(err).NotTo(HaveOccurred())
				Expect(string(data)).To(Equal(pids[b.name]), "Ordered nodes must execute in their group-owned process")
			}
			Expect(retentionPriorities[b.name]).To(Equal(b.priority), "actual handoff metadata must select the reviewed coarse bucket")
		}
		Expect(pids["HEAVY_A"]).NotTo(Equal(pids["HEAVY_B"]), "both heavy groups must really execute on different workers")
		selected := 0
		for _, spec := range report.SpecReports {
			if spec.LeafNodeType == types.NodeTypeIt && !spec.State.Is(types.SpecStateSkipped) {
				selected++
				Expect(spec.State.Is(types.SpecStatePassed)).To(BeTrue())

			}
		}
		Expect(selected).To(Equal(6))
		metadata := readMetadata()
		Expect(metadata).To(HaveLen(6))
		for _, spec := range metadata {
			Expect(spec.Ordered).To(BeTrue())
		}
		paths, err := filepath.Glob(filepath.Join(receipts, "criterion-*"))
		Expect(err).NotTo(HaveOccurred())
		Expect(paths).To(HaveLen(6))
		_, _ = fmt.Fprintf(GinkgoWriter, "real two-worker coarse priority proof: PIDs=%v selected=%d output=%q\n", pids, selected, output)
	}
	// The initialized, migration preview and transaction fixtures are separate Ordered groups. Inspect their actual identities
	// independently from the three-owner retention scheduling oracle.
	// per docs/adr/0146-initialized-installed-ci.md:293
	// per docs/adr/0147-installed-ci-migration-preview.md:113
	// per docs/adr/0148-transactional-installed-ci-migration.md:256
	for index, group := range []string{"initialized-ci", "ci-migration"} {
		status, calls, _ = sourceGateRun(fixture, "make go-runtime-source-check", []string{"GO_RUNTIME_TEST_GROUP=" + group, "GO_RUNTIME_TEST_PROCS=2", "GO_RUNTIME_REPORT_DIR=" + reportsDir})
		Expect(status).To(Equal(0))
		tests = sourceGateTests(calls)
		// The recording fixture accumulates prior commands; retain the new call only.
		Expect(tests).To(HaveLen(index + 4))
		tests = tests[len(tests)-1:]
		sourceGateAssertPartition(tests[0], group)
		jsonPath = filepath.Join(reportsDir, group+".json")
		Expect(os.Remove(metadataPath)).To(Succeed())
		output, err = replay("..", []string{"--dry-run"}, []string{"GOFLAGS=-overlay=" + overlayPath, "PRIORITY_METADATA_PATH=" + metadataPath})
		Expect(err).NotTo(HaveOccurred(), "real %s group metadata: %s", group, output)
		names := sourceGateInitializedCINames
		if group == "ci-migration" {
			names = sourceGateCIMigrationNames
		}
		metadata := readMetadata()
		Expect(metadata).To(HaveLen(len(names)))
		actual, expected := []string{}, []string{}
		for _, name := range names {
			expected = append(expected, "Whole installation upgrade release candidate handoff initialized CI "+name)
		}
		for _, spec := range metadata {
			Expect(spec.Ordered).To(BeTrue(), "CI fixture ownership: %s", spec.Text)
			Expect(spec.Priority).To(Equal(2), "CI fixture priority: %s", spec.Text)
			Expect(spec.Labels).To(ContainElement("handoff-init-ci-project"))
			actual = append(actual, spec.Text)
		}
		Expect(actual).To(ConsistOf(expected))
		Expect(readReport().SuiteSucceeded).To(BeTrue())
		_, _ = fmt.Fprintf(GinkgoWriter, "actual %s group metadata: ordered=true priority=2 exact%d=%q\n", group, len(names), actual)
	}
}

// per docs/adr/0102-parallel-go-qualification.md:23
// per docs/adr/0102-parallel-go-qualification.md:44
var _ = Describe("Go source qualification worker execution", func() {
	// per docs/adr/0102-parallel-go-qualification.md:78
	// per docs/adr/0104-adaptive-qualification-workers.md:62
	// per docs/adr/0146-initialized-installed-ci.md:293
	// per docs/adr/0148-transactional-installed-ci-migration.md:520
	// per docs/adr/0151-reliable-ci-qualification.md:219
	It("executes one and two actual workers with exact-once reports and propagates a real worker failure", func() {
		// per docs/adr/0104-adaptive-qualification-workers.md:42
		// Exercise the compiled detector in children, without mutating this worker's runtime.
		detect := func(settings ...string) (string, string) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, sourceGateBuildWorkerHelper()) // #nosec G204 -- cached independently built private helper.
			for _, entry := range os.Environ() {
				key, _, _ := strings.Cut(entry, "=")
				if !strings.HasPrefix(key, "GO_RUNTIME_TEST_") && key != "GOMAXPROCS" && key != "GODEBUG" {
					command.Env = append(command.Env, entry)
				}
			}
			command.Env = append(command.Env, "GO_RUNTIME_TEST_PROCS=auto", "GO_RUNTIME_TEST_MAX_PROCS=4")
			command.Env = append(command.Env, settings...)
			var stdout, stderr strings.Builder
			command.Stdout, command.Stderr = &stdout, &stderr
			err := command.Run()
			Expect(ctx.Err()).NotTo(HaveOccurred())
			Expect(err).NotTo(HaveOccurred(), "actual detector: %s", stderr.String())
			return stdout.String(), stderr.String()
		}
		stdout, stderr := detect("GOMAXPROCS=1")
		Expect(stdout).To(Equal("1 1\n"))
		Expect(stderr).To(ContainSubstring("cpus=1"))
		if runtime.GOOS == "linux" {
			for _, value := range []string{"0", "00", "+0", "-1", "invalid", "1,containermaxprocs=0"} {
				stdout, stderr = detect("GODEBUG=containermaxprocs=" + value)
				Expect(stdout).To(Equal("1 1\n"))
				Expect(stderr).To(ContainSubstring("cpus=1"))
			}
			_, enabled := detect("GODEBUG=containermaxprocs=1")
			_, finalEnabled := detect("GODEBUG=containermaxprocs=0,containermaxprocs=1")
			cpuField := func(diagnostic string) string {
				for _, field := range strings.Fields(diagnostic) {
					if strings.HasPrefix(field, "cpus=") {
						return field
					}
				}
				Fail("actual detector must report its CPU count")
				return ""
			}
			Expect(cpuField(finalEnabled)).To(Equal(cpuField(enabled)), "the final duplicate runtime setting takes precedence")
		}
		root, _ := fixtureDirectories()
		for _, path := range []string{"go.mod", "go.sum"} {
			body, err := os.ReadFile(filepath.Join("..", path))
			Expect(err).NotTo(HaveOccurred())
			writeFixture(filepath.Join(root, path), body, 0600)
		}
		writeFixture(filepath.Join(root, "acceptance/worker_test.go"), []byte(sourceGateWorkerSuite), 0600)
		// Compile the pinned runner and race-enabled fixture in bounded setup phases.
		// Every proof below still replays the original source command and deadline.
		// per docs/DECISION_LOG.md:9026
		for _, args := range [][]string{
			{"build", "-mod=readonly", "-o", os.DevNull, "github.com/onsi/ginkgo/v2/ginkgo"},
			{"test", "-mod=readonly", "-race", "-c", "-o", os.DevNull, "./acceptance"},
		} {
			build := handoffCooperativeProcess(root, nil, "", []string{root}, "go", args...)
			Expect(build.status).To(Equal(0), "prepare worker fixture with go %v: %s", args, build.stderr)
		}
		for _, run := range []struct {
			group, requested, workers, failure string
		}{{"base", "1", "1", ""}, {"base", "3", "3", ""}, {"release-handoff", "3", "2", ""}, {"release-handoff", "2", "2", "handoff-0"}, {"local-upgrade", "2", "1", ""}, {"local-upgrade", "3", "1", "local-0"}, {"local-upgrade-predecessor", "2", "1", ""}, {"local-upgrade-predecessor", "3", "1", "local-predecessor-0"}, {"local-upgrade-go", "2", "1", ""}, {"local-upgrade-go", "3", "1", ""}, {"local-upgrade-go", "2", "1", "local-go-0"}} {
			fixture := sourceGateMakeFixture()
			reportDirectory := filepath.Join(fixture.root, "reports")
			status, calls, _ := sourceGateRun(fixture, "make go-runtime-source-check", []string{"GO_RUNTIME_TEST_GROUP=" + run.group, "GO_RUNTIME_TEST_PROCS=" + run.requested, "GO_RUNTIME_REPORT_DIR=" + reportDirectory})
			Expect(status).To(Equal(0))
			tests := sourceGateTests(calls)
			Expect(tests).To(HaveLen(1))
			sourceGateAssertPartition(tests[0], run.group)
			Expect(tests[0].Args[0]).To(Equal("run"), "replay the real Make-selected pinned runner")
			jsonPath, junitPath := filepath.Join(reportDirectory, run.group+".json"), filepath.Join(reportDirectory, run.group+".xml")
			Expect(os.Remove(jsonPath)).To(Succeed())
			Expect(os.Remove(junitPath)).To(Succeed())
			receipts := GinkgoT().TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			command := exec.CommandContext(ctx, "go", tests[0].Args...) // #nosec G204 -- independently observed Make argv, replayed against an inert test-owned suite.
			command.Dir = root
			command.Env = append(os.Environ(), "WORKER_PROOF_DIR="+receipts, "WORKER_PROOF_PROCS="+run.workers, "WORKER_PROOF_FAIL="+run.failure)
			output, err := command.CombinedOutput()
			Expect(ctx.Err()).NotTo(HaveOccurred(), "actual runner exceeded its finite fixture bound: %s", output)
			cancel()
			if run.failure == "" {
				Expect(err).NotTo(HaveOccurred(), "actual %s/%s runner: %s", run.group, run.workers, output)
			} else {
				var exit *exec.ExitError
				Expect(errors.As(err, &exit)).To(BeTrue(), "a real failed worker must reach the selected runner: %s", output)
				Expect(exit.ExitCode()).NotTo(Equal(0))
			}
			workers, err := filepath.Glob(filepath.Join(receipts, "worker-*"))
			Expect(err).NotTo(HaveOccurred())
			expectedWorkers, err := strconv.Atoi(run.workers)
			Expect(err).NotTo(HaveOccurred())
			Expect(workers).To(HaveLen(expectedWorkers))
			pids := map[string]bool{}
			for _, path := range workers {
				pid, err := os.ReadFile(path)
				Expect(err).NotTo(HaveOccurred())
				Expect(string(pid)).To(MatchRegexp("^[1-9][0-9]*$"))
				Expect(pids).NotTo(HaveKey(string(pid)), "two workers must be different executing processes")
				pids[string(pid)] = true
			}
			criteria, err := filepath.Glob(filepath.Join(receipts, "criterion-*"))
			Expect(err).NotTo(HaveOccurred())
			Expect(criteria).To(HaveLen(4), "one failed worker must not hide the other selected criteria")
			prefix, container := "base", "Parallel runner proof"
			if run.group == "release-handoff" {
				prefix, container = "handoff", "Whole installation upgrade release candidate handoff"
			}
			// per docs/adr/0151-reliable-ci-qualification.md:219
			if run.group == "local-upgrade" {
				prefix, container = "local", "Go explicit local source upgrade"
			}
			if run.group == "local-upgrade-predecessor" {
				prefix, container = "local-predecessor", "Go explicit local source upgrade upgrades a genuine legacy installation with fresh consent and restores exact originals through rollback"
			}
			// per docs/adr/0148-transactional-installed-ci-migration.md:520
			if run.group == "local-upgrade-go" {
				prefix, container = "local-go", "Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity"
			}
			expected := []string{}
			for index := range 4 {
				name := fmt.Sprintf("%s-%d", prefix, index)
				pid, err := os.ReadFile(filepath.Join(receipts, "criterion-"+name))
				Expect(err).NotTo(HaveOccurred())
				Expect(pids).To(HaveKey(string(pid)))
				expected = append(expected, container+" "+name)
			}
			data, err := os.ReadFile(jsonPath)
			Expect(err).NotTo(HaveOccurred())
			var reports []types.Report
			Expect(json.Unmarshal(data, &reports)).To(Succeed())
			Expect(reports).To(HaveLen(1))
			Expect(reports[0].SuiteConfig.ParallelTotal).To(Equal(expectedWorkers))
			Expect(reports[0].SuiteSucceeded).To(Equal(run.failure == ""))
			identities, failed := []string{}, 0
			for _, spec := range reports[0].SpecReports {
				if spec.LeafNodeType != types.NodeTypeIt || spec.State.Is(types.SpecStateSkipped) {
					continue
				}
				identities = append(identities, spec.FullText())
				Expect(spec.RunTime).To(BeNumerically(">", 0))
				Expect(spec.StartTime.IsZero()).To(BeFalse())
				if spec.State.Is(types.SpecStateFailed) {
					failed++
				} else {
					Expect(spec.State.Is(types.SpecStatePassed)).To(BeTrue())
				}
			}
			sort.Strings(identities)
			sort.Strings(expected)
			Expect(identities).To(Equal(expected), "machine-readable identities must be exactly the independently declared four selected criteria")
			expectedFailures := 0
			if run.failure != "" {
				expectedFailures = 1
			}
			Expect(failed).To(Equal(expectedFailures))
			data, err = os.ReadFile(junitPath)
			Expect(err).NotTo(HaveOccurred())
			var junit struct {
				Suites []struct {
					Cases []struct {
						Name    string    `xml:"name,attr"`
						Time    string    `xml:"time,attr"`
						Skipped *struct{} `xml:"skipped"`
						Failure *struct{} `xml:"failure"`
					} `xml:"testcase"`
				} `xml:"testsuite"`
			}
			Expect(xml.Unmarshal(data, &junit)).To(Succeed())
			active, junitFailures := 0, 0
			for _, suite := range junit.Suites {
				for _, entry := range suite.Cases {
					if entry.Skipped == nil {
						active++
						Expect(entry.Name).To(ContainSubstring(container))
						Expect(entry.Time).NotTo(BeEmpty())
						if entry.Failure != nil {
							junitFailures++
						}
					}
				}
			}
			Expect(active).To(Equal(4))
			Expect(junitFailures).To(Equal(expectedFailures))
			_, _ = fmt.Fprintf(GinkgoWriter, "actual runner group=%s workers=%s PIDs=%v exact identities=%q deliberate_failure=%q output=%q\n", run.group, run.workers, pids, identities, run.failure, strings.TrimSpace(string(output)))
		}
		// per docs/adr/0107-published-release-qualification.md:222
		sourceGateHandoffPriorityProof()
	})
})
