package acceptance_test

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
)

const sourceGateBaselineCommit = "d60b200ac3a221520d183fca8c7738a5cf2bfdbb"

// SpecReport.FullText() excludes SuiteDescription. Hash sorted FullText plus
// " :: " and origin basename, newline-terminated; omit absolute paths and line numbers.
// Reproduce the original 115 identities from the source gate JSON report.
// per docs/adr/0155-rebalance-source-qualification.md:133
const sourceGateOriginalSourceIdentitiesSHA256 = "bc4ae7453e4677c35774597eff99ef8293e08181828166cf46acc410354d6738"

// Whole existing families move together; names and origin files are independent
// of the selector, so an equal-count replacement cannot conceal lost controls.
// per docs/adr/0155-rebalance-source-qualification.md:34
// per docs/adr/0155-rebalance-source-qualification.md:58
var sourceGateMovedQualification = []struct{ Name, File string }{
	{"Go source qualification scheduling executes disjoint feature partitions while retaining every source quality stage", "source_gate_selection_test.go"},
	{"Go source qualification scheduling attempts the complete qualification union and propagates every group failure absent group defaults to the healthy complete union", "source_gate_selection_test.go"},
	{"Go source qualification scheduling attempts the complete qualification union and propagates every group failure base failure still attempts installation and fails", "source_gate_selection_test.go"},
	{"Go source qualification scheduling attempts the complete qualification union and propagates every group failure explicit all keeps the complete union", "source_gate_selection_test.go"},
	{"Go source qualification scheduling attempts the complete qualification union and propagates every group failure installation failure fails the default union", "source_gate_selection_test.go"},
	{"Go source qualification scheduling attempts the complete qualification union and propagates every group failure internal package failure still attempts every acceptance partition", "source_gate_selection_test.go"},
	{"Go source qualification scheduling attempts the complete qualification union and propagates every group failure release-handoff failure fails the complete union", "source_gate_selection_test.go"},
	{"Go source qualification scheduling refuses invalid worker selection before any qualification work", "source_gate_selection_test.go"},
	{"Go source qualification scheduling refuses an invalid explicit selection before any test process explicit empty group", "source_gate_selection_test.go"},
	{"Go source qualification scheduling refuses an invalid explicit selection before any test process unknown group", "source_gate_selection_test.go"},
	{"Go source qualification worker execution executes one and two actual workers with exact-once reports and propagates a real worker failure", "source_gate_parallel_test.go"},
	{"Go source qualification workflow partition preserves OS check names and pinned setup while scheduling qualification groups independently on both platforms", "source_gate_selection_test.go"},
}

// per docs/adr/0146-initialized-installed-ci.md:293
// per docs/adr/0147-installed-ci-migration-preview.md:113
// per docs/adr/0148-transactional-installed-ci-migration.md:141
// per docs/adr/0156-integrated-adopter-rehearsal.md:55
var sourceGateInitializedCINames = []string{
	"creates an authenticated ordinary workflow with stable initial harnesses for every pack union",
	"preserves application workflows while refusing every occupied generated destination before publication",
	"omits active CI for ineligible authenticated tags and offline local initialization",
	"runs the committed initialized workflow through clone preparation and real Makefile gates without repairing harnesses",
	"migration preview adds a separate authenticated JSON CI proposal without mutation",
	"migration preview binds preserved CI conflicts into consent and renders bounded confirmation advice",
	"integrated adopter rehearsal rehearses ordinary stable initialization and both clean-checkout jobs with real factory owners",
	"integrated adopter rehearsal rehearses genuine v0.1.6 adoption and clean-checkout jobs while preserving originals and rollback",
}

// per docs/adr/0148-transactional-installed-ci-migration.md:256
// per docs/adr/0154-installed-review-workflow-migration.md:111
var sourceGateCIMigrationNames = []string{
	"migration transaction migrates exact legacy workflows with ignored inert backups and complete public rollback",
	"migration transaction rejects stale consent without changing active files workflow bytes",
	"migration transaction rejects stale consent without changing active files relevant configuration",
	"migration transaction rejects stale consent without changing active files selected language version",
	"migration transaction preserves conflicting known workflow occupants before any combined mutation customized bytes",
	"migration transaction preserves conflicting known workflow occupants before any combined mutation changed mode",
	"migration transaction preserves conflicting known workflow occupants before any combined mutation dangling link",
	"migration transaction refreshes the actual merged predecessor recipe and restores its generated workflow after settings change",
	"migration transaction prunes eligible workflow backups on a later release and retains an independently usable immediate predecessor",
	"migration transaction abandons genuine preparation-only CI intent through public archive recovery without changing workflows",
	"migration transaction preserves held or edited workflow-bearing backup sets across a later release explicit operator hold",
	"migration transaction preserves held or edited workflow-bearing backup sets across a later release edited saved workflow",
	"migration transaction recovers actual interrupted workflow publication through emitted archive recovery arguments forward completion",
	"migration transaction recovers actual interrupted workflow publication through emitted archive recovery arguments reverse restoration",
	"migration transaction refuses partial or tampered workflow evidence without changing the active installation",
	"migration transaction installed review previews exact enabled Bash review as one additional authenticated transaction row",
	"migration transaction installed review applies review with ordinary CI in one backup and restores the exact enabled Bash original",
	"migration transaction installed review preserves absent and explicitly off review lanes through ordinary upgrade",
	"migration transaction installed review blocks customized unsafe and ambiguously configured enabled review without mutation",
	"migration transaction installed review requires fresh consent after review bytes or relevant settings change",
	"migration transaction installed review replays interrupted published review through the existing archive recovery owner forward completion",
	"migration transaction installed review replays interrupted published review through the existing archive recovery owner reverse exact restoration",
	"migration transaction installed review rejects missing forged or changed saved review evidence and leaves active files unchanged",
	"migration transaction installed review refreshes a genuinely initialized Go predecessor and restores its exact 0644 review independently of ordinary CI mode",
	"migration transaction installed review retires only eligible older review backups while keeping immediate predecessor restoration usable",
}

// Retained pre-change identities, independently captured from hosted run 43356159724.
// per docs/adr/0148-transactional-installed-ci-migration.md:741
var sourceGateRetentionNames = []string{
	"holds a complete predecessor backup through the installed public command without activation or acquisition",
	"prunes A only after a successful ordinary authenticated A to B to C release chain",
	"preserves a held A through C and explicitly prunes it only while exact B recovery remains usable",
	"refuses to prune the sole complete recovery set even when it is explicitly held",
	"refuses stale release confirmation after retention observations change a new explicit hold",
	"refuses stale release confirmation after retention observations change an edited saved before-image",
	"keeps prior recovery on a same-release rerun without advancing retention",
	"does not expire A when C fails its actual installed native proof",
	"safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them operator file",
	"safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them external symlink",
	"safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them foreign hardlink",
	"safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them edited before-image",
	"safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them unknown record schema",
	"safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them unsafe directory permissions",
	"safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them no longer ignored",
	"safeguards preserves unsafe older sets with a visible reason instead of recursively deleting them tracked recovery path",
	"safeguards refuses coherent legacy-shaped alternate records that omit freshly required B roles forged retain labels with only the real B marker saved",
	"safeguards refuses coherent legacy-shaped alternate records that omit freshly required B roles one invented create row with B runtime omitted",
}

// Independently declared from the reviewed family contract, with neighboring
// descriptions that must remain in base rather than matching a substring.
// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:535
// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:543
var sourceGateCases = []struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	Group   string `json:"group"`
}{
	{"./acceptance", "Go factory command acceptance Whole installation upgrade public interface serves help", "installation"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade empty mode operands rejects empty", "installation"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade semantic consumer recovers interruption", "installation"},
	{"./acceptance", "Go factory command acceptance Installed runtime root separation reports events", "installation"},
	{"./acceptance", "Go factory command acceptance Installed hook-existence library and invocation modes accepts library", "installation"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initializes a real selected Go installation", "release-handoff"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff recovers interrupted selection", "release-handoff"},
	// per docs/adr/0148-transactional-installed-ci-migration.md:741
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff backup retention prunes qualified recovery", "release-retention"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff backup retention safeguards refuses unsafe material", "release-retention"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff backup retention", "release-retention"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff backup retention-extra unrelated", "release-handoff"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Whole installation upgrade release candidate handoff backup retention", "base"},
	// per docs/adr/0148-transactional-installed-ci-migration.md:488
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff CI checkout preparation authenticates an initialized project", "release-ci"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff CI checkout preparation", "release-ci"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff CI checkout preparation-extra unrelated", "release-handoff"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Whole installation upgrade release candidate handoff CI checkout preparation", "base"},
	// per docs/adr/0146-initialized-installed-ci.md:293
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI creates an authenticated ordinary workflow with stable initial harnesses for every pack union", "initialized-ci"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI preserves application workflows while refusing every occupied generated destination before publication", "initialized-ci"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI omits active CI for ineligible authenticated tags and offline local initialization", "initialized-ci"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI runs the committed initialized workflow through clone preparation and real Makefile gates without repairing harnesses", "initialized-ci"},
	// per docs/adr/0156-integrated-adopter-rehearsal.md:55
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI integrated adopter rehearsal rehearses ordinary stable initialization and both clean-checkout jobs with real factory owners", "initialized-ci"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI integrated adopter rehearsal rehearses genuine v0.1.6 adoption and clean-checkout jobs while preserving originals and rollback", "initialized-ci"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI", "initialized-ci"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI migration transaction migrates owned workflows", "ci-migration"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI migration transaction", "ci-migration"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI migration transaction-extra unrelated", "initialized-ci"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Whole installation upgrade release candidate handoff initialized CI migration transaction", "base"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI-extra unrelated", "release-handoff"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Whole installation upgrade release candidate handoff initialized CI", "base"},
	{"./acceptance", "Go factory command acceptance Supported predecessor recipe compatibility reconstructs predecessor", "historical-recipe"},
	{"./acceptance", "Go factory command acceptance Supported predecessor recipe compatibility", "historical-recipe"},
	{"./acceptance", "Go factory command acceptance Supported predecessor recipe compatibility-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Supported predecessor recipe compatibility", "base"},
	{"./acceptance", "Go factory command acceptance Qualified obsolete initializer cache retirement restores qualified originals", "historical-recipe"},
	{"./acceptance", "Go factory command acceptance Qualified obsolete initializer cache retirement", "historical-recipe"},
	{"./acceptance", "Go factory command acceptance Qualified obsolete initializer cache retirement-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Qualified obsolete initializer cache retirement", "base"},
	{"./acceptance", "Go factory command acceptance Go explicit local source initialization installs selected source", "local-init"},
	{"./acceptance", "Go factory command acceptance Go explicit local source initialization", "local-init"},
	{"./acceptance", "Go factory command acceptance Go explicit local source initialization-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go explicit local source initialization", "base"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade upgrades selected source", "local-upgrade"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade", "local-upgrade"},
	// per docs/adr/0151-reliable-ci-qualification.md:219
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade upgrades a genuine legacy installation with fresh consent and restores exact originals through rollback", "local-upgrade-predecessor"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade refuses missing or mismatched predecessor inputs and preserves required customized entries", "local-upgrade-predecessor"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade upgrades a genuine legacy installation with fresh consent and restores exact originals through rollback-extra unrelated", "local-upgrade"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade refuses missing or mismatched predecessor inputs and preserves required customized entries-extra unrelated", "local-upgrade"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go explicit local source upgrade refuses missing or mismatched predecessor inputs and preserves required customized entries", "base"},
	// per docs/adr/0148-transactional-installed-ci-migration.md:515
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity versioned Go image", "local-upgrade-go"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity local Go image", "local-upgrade-go"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity", "local-upgrade-go"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity-extra unrelated", "local-upgrade"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity", "base"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade recovers from a durably interrupted selected worker with retained exact images and no compiler forward", "local-recovery"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade recovers from a durably interrupted selected worker with retained exact images and no compiler reverse", "local-recovery"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade recovers from a durably interrupted selected worker with retained exact images and no compiler", "local-recovery"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade recovers from a durably interrupted selected worker with retained exact images and no compiler-extra unrelated", "local-upgrade"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go explicit local source upgrade recovers from a durably interrupted selected worker with retained exact images and no compiler", "base"},
	{"./acceptance", "Go factory command acceptance Go explicit local source upgrade-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go explicit local source upgrade", "base"},
	{"./acceptance", "Go factory command acceptance Go default packaged initialization authenticates exact selected initializer", "default-init"},
	{"./acceptance", "Go factory command acceptance Go default packaged initialization", "default-init"},
	{"./acceptance", "Go factory command acceptance Go default packaged initialization-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go default packaged initialization", "base"},
	{"./acceptance", "Go factory command acceptance Authenticated ordinary Go installer bootstrap", "default-init"},
	{"./acceptance", "Go factory command acceptance Authenticated ordinary Go installer bootstrap applies a genuine upgrade", "default-init"},
	{"./acceptance", "Go factory command acceptance Authenticated ordinary Go installer bootstrap-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Authenticated ordinary Go installer bootstrap", "base"},
	{"./acceptance", "Go factory command acceptance Go default packaged upgrade authenticates exact selected planner", "default-upgrade"},
	{"./acceptance", "Go factory command acceptance Go default packaged upgrade", "default-upgrade"},
	{"./acceptance", "Go factory command acceptance Go default packaged upgrade-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go default packaged upgrade", "base"},
	{"./acceptance", "Go factory command acceptance Go source runtime entrypoints enters native surface", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source runtime entrypoints", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source runtime entrypoints-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go source runtime entrypoints", "base"},
	{"./acceptance", "Go factory command acceptance Go source launcher signal ownership reconciles compiler", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source launcher signal ownership", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source launcher signal ownership-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go source launcher signal ownership", "base"},
	// per docs/adr/0155-rebalance-source-qualification.md:56
	{"./acceptance", "Go factory command acceptance Go source qualification scheduling retains exact qualification", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source qualification scheduling", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source qualification scheduling-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go source qualification scheduling", "base"},
	{"./acceptance", "Go factory command acceptance Go source qualification worker execution retains actual workers", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source qualification worker execution", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source qualification worker execution-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go source qualification worker execution", "base"},
	{"./acceptance", "Go factory command acceptance Go source qualification workflow partition retains hosted wiring", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source qualification workflow partition", "source-entrypoints"},
	{"./acceptance", "Go factory command acceptance Go source qualification workflow partition-extra unrelated", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Go source qualification workflow partition", "base"},
	{"./acceptance", "Go factory command acceptance Native Go report core renders events", "base"},
	{"./acceptance", "Go factory command acceptance Other suite mentions Whole installation upgrade release candidate handoff", "base"},
	{"./acceptance", "Go factory command acceptance Whole installation upgrades unrelated behavior", "base"},
	{"./acceptance", "Go factory command acceptance Installed runtime root separational unrelated behavior", "base"},
	{"./acceptance", "Go factory command acceptance Installed hook-existence library and invocation modes-extra unrelated", "base"},
	{"./internal/native", "Native ownership collaborator acceptance Native inherited terminal job control returns shell prompt", "base"},
	{"./internal/installation", "Whole installation observation causes Installation post-apply descriptor identity rejects foreign inode", "base"},
	{"./internal/acceptance", "Internal acceptance-named collaborator still requires qualification", "base"},
}

// This executable evaluates the actual Make recipe's package/focus/skip operands
// against the independent case universe, records executed commands and can fail
// either partition. It does not execute product tests, builds, models or downloads.
// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:539
const sourceGateRecordingGo = `#!/usr/bin/env python3
import hashlib,json,os,pathlib,re,subprocess,sys
args=sys.argv[1:]
record={'args':args,'selected':[],'group':''}
module='github.com/anoop2811/software-factory-template'
def operand(*names):
 for index,value in enumerate(args):
  for name in names:
   if value.startswith(name+'='):return value.split('=',1)[1]
   if value==name:return args[index+1]
 return ''
with open(os.environ['SOURCE_GATE_CASES']) as source:cases=json.load(source)
is_precompiled=pathlib.Path(sys.argv[0]).name=='ginkgo'
is_runner=is_precompiled or bool(args and args[0]=='run' and 'github.com/onsi/ginkgo/v2/ginkgo' in args)
is_preparer=bool(args and args[0]=='run' and './internal/qualification/cmd/prepare-suite' in args)
record['prepared']=is_precompiled
if is_preparer:
 record['group']='prepared-prepare' if 'prepare' in args else 'prepared-verify'
is_helper=bool(args and args[0]=='run' and './internal/qualification/cmd/worker-count' in args)
if args==['mod','download'] or (len(args)==4 and args[0]=='-C' and args[2:]==['mod','download']):
 record['group']='module-setup'
 record['toolchain']=os.environ.get('GOTOOLCHAIN','')
 directory=pathlib.Path(args[1]) if args[0]=='-C' else pathlib.Path.cwd()
 record['locks']=[hashlib.sha256((directory/name).read_bytes()).hexdigest() for name in ['go.mod','go.sum']]
 lock=os.environ.get('SOURCE_GATE_MUTATE_LOCK','')
 if lock in ['go.mod','go.sum']:
  target=directory/lock;target.write_text(target.read_text()+'\nfixture changed the lockfile\n')
if is_helper:
 record['group']='worker-plan'
 record['requested']=os.environ.get('GO_RUNTIME_TEST_PROCS','')
 record['maximum']=os.environ.get('GO_RUNTIME_TEST_MAX_PROCS','')
 helper=subprocess.run([os.environ['SOURCE_GATE_WORKER_HELPER']],capture_output=True,check=False)
 record['plan']=helper.stdout.decode('utf-8')

if args and (args[0]=='test' or is_runner):
 focus=operand('-ginkgo.focus','--focus');skip=operand('-ginkgo.skip','--skip')
 record['focus']=focus;record['skip']=skip
 packages=[value if value.startswith('./') else './'+value[len(module)+1:] for value in args[1:] if value.startswith('./') or value.startswith(module+'/')]
 if is_precompiled and './acceptance/qualification.test' in args:packages=['./acceptance']
 record['group']='installation' if focus else 'base' if skip else 'unpartitioned'
 selected_groups=set()
 for case in cases:
  included='./...' in packages or case['package'] in packages
  if included and (not focus or re.search(focus,case['name'])) and (not skip or not re.search(skip,case['name'])):
   record['selected'].append(case['package']+' :: '+case['name'])
   selected_groups.add(case['group'])
 if './...' not in packages and './acceptance' not in packages:record['group']='internal'
 if focus and selected_groups in [{'release-handoff'},{'release-retention'},{'release-ci'},{'initialized-ci'},{'ci-migration'},{'historical-recipe'},{'local-init'},{'local-upgrade'},{'local-upgrade-predecessor'},{'local-upgrade-go'},{'local-recovery'},{'default-init'},{'default-upgrade'},{'source-entrypoints'}]:record['group']=next(iter(selected_groups))
with open(os.environ['SOURCE_GATE_GO_LOG'],'a') as output:output.write(json.dumps(record)+'\n')
if is_preparer and record['group']=='prepared-verify':
 for path in ['acceptance/qualification.test','.factory/qualification/prepared-v1/ginkgo','.factory/qualification/prepared-v1/receipt.json']:
  if not pathlib.Path(path).is_file():
   print('fixture refused missing prepared input '+path,file=sys.stderr);sys.exit(45)
if is_helper:
 sys.stdout.buffer.write(helper.stdout);sys.stderr.buffer.write(helper.stderr);sys.exit(helper.returncode)
if 'install' in args:
 package=args[-1].split('@',1)[0];name=package.rsplit('/',1)[-1]
 target=pathlib.Path(os.environ['GOBIN'])/name;target.parent.mkdir(parents=True,exist_ok=True)
 target.write_text("#!/bin/sh\nprintf '%s\\n' 'cached:"+name+"' >> \"$SOURCE_GATE_QUALITY_LOG\"\n");target.chmod(0o700)
if args and args[0]=='list':
 if operand('-f')=='{{.Dir}}':print(os.getcwd())
 else:
  for package in sorted({case['package'] for case in cases}):print(module+'/'+package[2:])
if args and args[0]=='build' and '-o' in args:
 pathlib.Path(operand('-o')).write_bytes(b'test-owned inert build receipt\n')
if is_runner:
 for name in ['--json-report','--junit-report']:
  path=operand(name)
  if path:
   target=pathlib.Path(path);target.parent.mkdir(parents=True,exist_ok=True);target.write_text('test-owned report receipt\n')
if record['group'] and record['group']==os.environ.get('SOURCE_GATE_FAIL_GROUP'):
 print('fixture rejected '+record['group'],file=sys.stderr);sys.exit(43)
if ('-ginkgo.fail-on-empty' in args or '--fail-on-empty' in args) and record['group'] and not record['selected']:
 print('fixture rejected empty selection',file=sys.stderr);sys.exit(44)
`

type sourceGateFixture struct {
	root, goLog, qualityLog string
	environment             []string
}

type sourceGateCall struct {
	Prepared  bool      `json:"prepared"`
	Args      []string  `json:"args"`
	Selected  []string  `json:"selected"`
	Group     string    `json:"group"`
	Focus     string    `json:"focus"`
	Skip      string    `json:"skip"`
	Requested string    `json:"requested"`
	Maximum   string    `json:"maximum"`
	Plan      string    `json:"plan"`
	Toolchain string    `json:"toolchain"`
	Locks     [2]string `json:"locks"`
}

var sourceGateWorkerHelperPath string

// per docs/adr/0104-adaptive-qualification-workers.md:18
func sourceGateBuildWorkerHelper() string {
	GinkgoHelper()
	if _, err := os.Stat(sourceGateWorkerHelperPath); os.IsNotExist(err) {
		build := exec.Command("go", "build", "-o", sourceGateWorkerHelperPath, "./internal/qualification/cmd/worker-count") // #nosec G204 -- fixed private package and suite-owned output path.
		build.Dir = ".."
		output, err := build.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "private worker helper setup: %s", output)
	}
	return sourceGateWorkerHelperPath
}

func sourceGateMakeFixture() sourceGateFixture {
	GinkgoHelper()
	root, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	fixture := sourceGateFixture{root: root, goLog: filepath.Join(root, "go-calls.jsonl"), qualityLog: filepath.Join(root, "quality-calls")}
	for _, path := range []string{"Makefile", "go.mod", "go.sum"} {
		body, err := os.ReadFile(filepath.Join("..", path))
		Expect(err).NotTo(HaveOccurred())
		writeFixture(filepath.Join(root, path), body, 0600)
	}
	for _, path := range []string{"cmd/factory", "acceptance"} {
		Expect(os.MkdirAll(filepath.Join(root, path), 0700)).To(Succeed())
	}
	writeFixture(filepath.Join(root, "runtime/shell/readers.sh"), []byte("#!/bin/sh\n:\n"), 0600)
	writeFixture(filepath.Join(root, "runtime/shell/config.sh"), []byte("#!/bin/bash\n:\n"), 0600)
	// per docs/adr/0099-native-factory-orchestration.md:149
	writeFixture(filepath.Join(root, "runtime/shell/helpers.sh"), []byte("#!/bin/sh\n:\n"), 0600)
	// per docs/adr/0136-go-source-configuration-entrypoints.md:33
	writeFixture(filepath.Join(root, "runtime/shell/source.sh"), []byte("#!/bin/bash\n:\n"), 0600)
	writeFixture(filepath.Join(root, "packs/go/hooks/ginkgo-only-check.sh"), []byte("printf 'dialect\\n' >> \"$SOURCE_GATE_QUALITY_LOG\"\n"), 0600)
	writeFixture(filepath.Join(root, "tools/go"), []byte(sourceGateRecordingGo), 0700)
	// The recorder represents already-authenticated material; real authentication
	// and real Ginkgo execution are independently covered by prepared-suite specs.
	// per docs/adr/0151-reliable-ci-qualification.md:146
	writeFixture(filepath.Join(root, preparedQualificationRunnerPath), []byte(sourceGateRecordingGo), 0700)
	writeFixture(filepath.Join(root, preparedQualificationSuitePath), []byte("inert recorded acceptance fixture\n"), 0700)
	writeFixture(filepath.Join(root, preparedQualificationReceiptPath), []byte("fixture verification boundary\n"), 0600)
	for _, name := range []string{"gofmt", "golangci-lint", "gosec", "govulncheck"} {
		body := "#!/bin/sh\nprintf '%s\\n' '" + name + "' >> \"$SOURCE_GATE_QUALITY_LOG\"\n"
		writeFixture(filepath.Join(root, "tools", name), []byte(body), 0700)
	}
	cases, err := json.Marshal(sourceGateCases)
	Expect(err).NotTo(HaveOccurred())
	writeFixture(filepath.Join(root, "cases.json"), cases, 0600)
	repository, err := filepath.Abs("..")
	Expect(err).NotTo(HaveOccurred())
	git := exec.Command("git", "rev-parse", "--absolute-git-dir") // #nosec G204 -- fixed read-only query of the shared source repository.
	git.Dir = repository
	gitDirectory, err := git.Output()
	Expect(err).NotTo(HaveOccurred())
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if key != "PATH" && !strings.HasPrefix(key, "GIT_") && !strings.HasPrefix(key, "SOURCE_GATE_") && !strings.HasPrefix(key, "GO_RUNTIME_TEST_") && key != "GO_RUNTIME_REPORT_DIR" && key != "MAKEFLAGS" && key != "MFLAGS" {
			fixture.environment = append(fixture.environment, entry)
		}
	}
	fixture.environment = append(fixture.environment,
		"PATH="+filepath.Join(root, "tools")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_DIR="+strings.TrimSpace(string(gitDirectory)), "GIT_WORK_TREE="+root,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull,
		"SOURCE_GATE_CASES="+filepath.Join(root, "cases.json"),
		"SOURCE_GATE_WORKER_HELPER="+sourceGateBuildWorkerHelper(),
		"SOURCE_GATE_GO_LOG="+fixture.goLog, "SOURCE_GATE_QUALITY_LOG="+fixture.qualityLog,
	)
	return fixture
}

func sourceGateRun(fixture sourceGateFixture, script string, extraEnvironment []string) (int, []sourceGateCall, []string) {
	GinkgoHelper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "bash", "-c", script) // #nosec G204 G702 -- reviewed source Make/CI recipe, executed only in the evaluator's inert tools fixture.
	command.Dir = fixture.root
	overridden := map[string]bool{}
	for _, entry := range extraEnvironment {
		key, _, _ := strings.Cut(entry, "=")
		overridden[key] = true
	}
	for _, entry := range fixture.environment {
		key, _, _ := strings.Cut(entry, "=")
		if !overridden[key] {
			command.Env = append(command.Env, entry)
		}
	}
	command.Env = append(command.Env, extraEnvironment...)
	output, err := command.CombinedOutput()
	Expect(ctx.Err()).NotTo(HaveOccurred(), "source scheduler fixture timed out: %s", output)
	status := 0
	if err != nil {
		var exit *exec.ExitError
		Expect(errors.As(err, &exit)).To(BeTrue(), "%v", err)
		status = exit.ExitCode()
	}
	calls := []sourceGateCall{}
	file, err := os.Open(fixture.goLog)
	if !os.IsNotExist(err) {
		Expect(err).NotTo(HaveOccurred())
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var call sourceGateCall
			Expect(json.Unmarshal(scanner.Bytes(), &call)).To(Succeed())
			calls = append(calls, call)
		}
		Expect(scanner.Err()).NotTo(HaveOccurred())
		Expect(file.Close()).To(Succeed())
	}
	quality := []string{}
	if body, err := os.ReadFile(fixture.qualityLog); !os.IsNotExist(err) {
		Expect(err).NotTo(HaveOccurred())
		quality = strings.Split(strings.TrimSpace(string(body)), "\n")
	}
	_, _ = fmt.Fprintf(GinkgoWriter, "source scheduler script=%q; status=%d; output=%q; go=%+v; quality=%q\n", script, status, output, calls, quality)
	return status, calls, quality
}

func sourceGateTests(calls []sourceGateCall) []sourceGateCall {
	tests := []sourceGateCall{}
	for _, call := range calls {
		if call.Prepared || len(call.Args) > 0 && (call.Args[0] == "test" || call.Args[0] == "run") && call.Group != "internal" && call.Group != "worker-plan" && !strings.HasPrefix(call.Group, "prepared-") {
			tests = append(tests, call)
		}
	}
	return tests
}

func sourceGateExpected(group string) []string {
	expected := []string{}
	for _, row := range sourceGateCases {
		if row.Group == group && row.Package == "./acceptance" {
			expected = append(expected, row.Package+" :: "+row.Name)
		}
	}
	sort.Strings(expected)
	return expected
}

// Reuse the captured current evaluator with its original instrumentation.
// Dry-run skips node execution, including BeforeSuite, while retaining actual
// Ginkgo selection and reports without another compiler invocation.
// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:543
// per docs/adr/0155-rebalance-source-qualification.md:168
func sourceGateNativeDiscovery(call sourceGateCall) (status, selected, total int, identities []string) {
	GinkgoHelper()
	Expect(sourceCompilerHelperImage).NotTo(BeEmpty(), "BeforeSuite must capture the current evaluator before discovery")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	reportPath := filepath.Join(GinkgoT().TempDir(), "ginkgo-discovery.json")
	args := []string{"-test.count=1", "-test.timeout=25m", "-test.run=^TestAcceptance$", "-test.v", "-ginkgo.dry-run", "-ginkgo.no-color", "-ginkgo.json-report=" + reportPath}
	if call.Focus != "" {
		args = append(args, "-ginkgo.focus="+call.Focus)
	}
	if call.Skip != "" {
		args = append(args, "-ginkgo.skip="+call.Skip)
	}
	for _, operand := range call.Args {
		if operand == "-ginkgo.fail-on-empty" || operand == "--fail-on-empty" {
			args = append(args, "-ginkgo.fail-on-empty")
		}
	}
	command := exec.CommandContext(ctx, sourceCompilerHelperImage, args...) // #nosec G204 -- byte-identical captured evaluator; literal discovery argv executes no spec bodies.
	output, err := command.CombinedOutput()
	Expect(ctx.Err()).NotTo(HaveOccurred(), "native Ginkgo discovery exceeded its finite bound: %s", output)
	if err != nil {
		var exit *exec.ExitError
		Expect(errors.As(err, &exit)).To(BeTrue(), "%v", err)
		status = exit.ExitCode()
	}
	counts := regexp.MustCompile(`Ran ([0-9]+) of ([0-9]+) Specs`).FindAllStringSubmatch(string(output), -1)
	Expect(counts).To(HaveLen(1), "must observe the actual Ginkgo summary, not a recording fixture: %s", output)
	selected, err = strconv.Atoi(counts[0][1])
	Expect(err).NotTo(HaveOccurred())
	total, err = strconv.Atoi(counts[0][2])
	Expect(err).NotTo(HaveOccurred())
	if selected > 0 {
		body, err := os.ReadFile(reportPath)
		Expect(err).NotTo(HaveOccurred())
		var reports []types.Report
		Expect(json.Unmarshal(body, &reports)).To(Succeed())
		Expect(reports).To(HaveLen(1))
		for _, spec := range reports[0].SpecReports {
			if spec.LeafNodeType == types.NodeTypeIt && spec.State.Is(types.SpecStatePassed) {
				identities = append(identities, fmt.Sprintf("%s %s :: %s:%d", reports[0].SuiteDescription, spec.FullText(), filepath.Base(spec.LeafNodeLocation.FileName), spec.LeafNodeLocation.LineNumber))
			}
		}
		Expect(identities).To(HaveLen(selected), "actual report identities must agree with native discovery's summary")
	}
	_, _ = fmt.Fprintf(GinkgoWriter, "actual native discovery args=%q; status=%d; selected=%d; total=%d; output=%q\n", args, status, selected, total, output)
	return status, selected, total, identities
}

func sourceGateOperand(args []string, name string) string {
	for index, argument := range args {
		if value, ok := strings.CutPrefix(argument, name+"="); ok {
			return value
		}
		if argument == name && index+1 < len(args) {
			return args[index+1]
		}
	}
	return ""
}

// per docs/adr/0102-parallel-go-qualification.md:28
func sourceGateAssertInternal(calls []sourceGateCall, required bool) {
	GinkgoHelper()
	internal := []sourceGateCall{}
	for _, call := range calls {
		if call.Group == "internal" {
			internal = append(internal, call)
		}
	}
	if !required {
		Expect(internal).To(BeEmpty())
		return
	}
	Expect(internal).To(HaveLen(1), "base must retain every non-acceptance package in a separate fresh race run")
	Expect(internal[0].Args).To(ContainElements("test", "-race", "-count=1", "-timeout=25m", "-ginkgo.fail-on-empty"))
	expected := []string{}
	for _, row := range sourceGateCases {
		if row.Package != "./acceptance" {
			expected = append(expected, row.Package+" :: "+row.Name)
		}
	}
	Expect(internal[0].Selected).To(ConsistOf(expected), "exclude only the exact root acceptance package, including no omission of internal/acceptance")
	Expect(internal[0].Args).NotTo(ContainElements("./...", "./acceptance", "github.com/anoop2811/software-factory-template/acceptance"))
}

// per docs/adr/0104-adaptive-qualification-workers.md:36
func sourceGateAssertWorkerPlan(calls []sourceGateCall, requested, maximum string) {
	GinkgoHelper()
	plans := []sourceGateCall{}
	for _, call := range calls {
		if call.Group == "worker-plan" {
			plans = append(plans, call)
		}
	}
	Expect(plans).To(HaveLen(1), "one early helper probe selects both worker counts")
	Expect(plans[0].Args).To(Equal([]string{"run", "-mod=readonly", "./internal/qualification/cmd/worker-count"}))
	Expect(plans[0].Requested).To(Equal(requested), "worker settings must cross as literal environment data")
	Expect(plans[0].Maximum).To(Equal(maximum))
	fields := strings.Fields(plans[0].Plan)
	Expect(fields).To(HaveLen(2), "record the actual compiled helper output before Make consumes it")
	base, err := strconv.Atoi(fields[0])
	Expect(err).NotTo(HaveOccurred())
	handoff, err := strconv.Atoi(fields[1])
	Expect(err).NotTo(HaveOccurred())
	Expect(plans[0].Plan).To(Equal(fmt.Sprintf("%d %d\n", base, handoff)), "the helper protocol is one canonical line")
	limit, err := strconv.Atoi(maximum)
	Expect(err).NotTo(HaveOccurred())
	Expect(base).To(BeNumerically(">=", 1))
	Expect(base).To(BeNumerically("<=", limit))
	Expect(handoff).To(Equal(min(base, 2)))
	if requested != "auto" {
		workers, err := strconv.Atoi(requested)
		Expect(err).NotTo(HaveOccurred())
		Expect(base).To(Equal(workers))
	}
	for _, call := range sourceGateTests(calls) {
		expected := base
		if call.Group == "installation" {
			continue
		}
		if call.Group == "release-handoff" || call.Group == "release-retention" || call.Group == "release-ci" || call.Group == "historical-recipe" || call.Group == "local-init" || call.Group == "local-recovery" || call.Group == "default-init" || call.Group == "default-upgrade" {
			expected = handoff
		}
		// per docs/adr/0146-initialized-installed-ci.md:300
		// per docs/adr/0151-reliable-ci-qualification.md:219
		if call.Group == "initialized-ci" || call.Group == "ci-migration" || call.Group == "local-upgrade" || call.Group == "local-upgrade-predecessor" || call.Group == "local-upgrade-go" {
			expected = 1
		}
		Expect(sourceGateOperand(call.Args, "--procs")).To(Equal(strconv.Itoa(expected)), "%s dispatch must use the exact real helper plan %q", call.Group, plans[0].Plan)
	}
}

func sourceGateAssertPartition(call sourceGateCall, group string) {
	GinkgoHelper()
	Expect(call.Selected).To(ConsistOf(sourceGateExpected(group)))
	Expect(call.Group).To(Equal(group))
	Expect(call.Args).To(ContainElement("./acceptance"))
	Expect(call.Args).NotTo(ContainElement("./..."))
	if group == "installation" {
		Expect(call.Args[0]).To(Equal("test"))
		Expect(call.Args).To(ContainElements("-race", "-count=1", "-timeout=25m", "-ginkgo.fail-on-empty"))
		Expect(call.Skip).NotTo(BeEmpty(), "the shared installation family must exclude its separately qualified handoff criteria")
	} else {
		// per docs/adr/0102-parallel-go-qualification.md:23
		// per docs/adr/0102-parallel-go-qualification.md:40
		Expect(len(call.Args)).To(BeNumerically(">=", 3))
		Expect(call.Args[:3]).To(Equal([]string{"run", "-mod=readonly", "github.com/onsi/ginkgo/v2/ginkgo"}))
		Expect(call.Args).To(ContainElements("--race", "--timeout=25m", "--fail-on-empty", "--keep-going", "--no-color", "--", "-test.count=1", "-test.timeout=25m"))
		workers, err := strconv.Atoi(sourceGateOperand(call.Args, "--procs"))
		Expect(err).NotTo(HaveOccurred())
		Expect(workers).To(BeNumerically(">=", 1))
		workerLimit := 32
		if group == "release-handoff" || group == "release-retention" || group == "release-ci" || group == "historical-recipe" || group == "local-init" || group == "local-recovery" || group == "default-init" || group == "default-upgrade" {
			workerLimit = 2
		}
		// per docs/adr/0146-initialized-installed-ci.md:300
		// per docs/adr/0151-reliable-ci-qualification.md:219
		if group == "initialized-ci" || group == "ci-migration" || group == "local-upgrade" || group == "local-upgrade-predecessor" || group == "local-upgrade-go" {
			workerLimit = 1
		}
		Expect(workers).To(BeNumerically("<=", workerLimit))
	}
	if group == "base" {
		Expect(call.Skip).NotTo(BeEmpty())
		Expect(call.Focus).To(BeEmpty())
	} else {
		Expect(call.Focus).NotTo(BeEmpty())
		switch group {
		case "local-upgrade":
			Expect(call.Skip).NotTo(BeEmpty(), "ordinary local upgrades must not co-select the dedicated durable recovery family")
		case "release-handoff":
			Expect(call.Skip).NotTo(BeEmpty(), "release handoff must exclude the dedicated initialized CI family")
		case "initialized-ci":
			Expect(call.Skip).NotTo(BeEmpty(), "initialization must exclude its separately qualified CI migration transactions")
		case "release-retention", "release-ci", "ci-migration", "historical-recipe", "local-init", "local-upgrade-predecessor", "local-upgrade-go", "local-recovery", "default-init", "default-upgrade", "source-entrypoints":
			Expect(call.Skip).To(BeEmpty())
		}
	}
}

// The new CI boundary shares exact family selection while preserving the local
// source target's compilation and complete quality obligations.
// per docs/adr/0151-reliable-ci-qualification.md:35
// per docs/adr/0151-reliable-ci-qualification.md:146
func sourceGatePreparedExecutionProof() {
	GinkgoHelper()
	identity := []string{"GO_RUNTIME_REVISION=" + strings.Repeat("a", 40), "GO_RUNTIME_RUN_ID=12345", "GO_RUNTIME_PRODUCER_ATTEMPT=1"}
	fixture := sourceGateMakeFixture()
	status, calls, quality := sourceGateRun(fixture, "make go-runtime-ci-prepare GO_RUNTIME_TEST_TIMEOUT=25m", identity)
	Expect(status).To(BeZero(), "the preparation target must run global gates and publish the prepared image")
	sourceGateAssertInternal(calls, true)
	Expect(sourceGateTests(calls)).To(BeEmpty(), "preparation cannot execute acceptance")
	Expect(quality).To(ContainElements("gofmt", "dialect", "golangci-lint", "gosec", "govulncheck"))
	prepared := []sourceGateCall{}
	for _, call := range calls {
		if call.Group == "prepared-prepare" {
			prepared = append(prepared, call)
		}
	}
	Expect(prepared).To(HaveLen(1))
	Expect(prepared[0].Args).To(Equal([]string{"run", "-mod=readonly", "./internal/qualification/cmd/prepare-suite", "prepare", "--root", fixture.root, "--revision", strings.Repeat("a", 40), "--run-id", "12345", "--producer-attempt", "1"}))
	// Provenance values are literal data at Make/shell transport; the separately
	// exercised real private CLI owns their actual identity validation.
	// per docs/adr/0151-reliable-ci-qualification.md:61
	for key, flag := range map[string]string{"GO_RUNTIME_REVISION": "--revision", "GO_RUNTIME_RUN_ID": "--run-id", "GO_RUNTIME_PRODUCER_ATTEMPT": "--producer-attempt"} {
		fixture = sourceGateMakeFixture()
		literal := "$(shell touch SOURCE_GATE_METADATA_EXECUTED) `touch SOURCE_GATE_SHELL_METADATA_EXECUTED` 'literal value'"
		environment := []string{}
		for _, entry := range identity {
			if !strings.HasPrefix(entry, key+"=") {
				environment = append(environment, entry)
			}
		}
		environment = append(environment, key+"="+literal)
		status, calls, _ = sourceGateRun(fixture, "make go-runtime-ci-prepare GO_RUNTIME_TEST_TIMEOUT=25m", environment)
		Expect(status).To(BeZero())
		found := false
		for _, call := range calls {
			if call.Group == "prepared-prepare" {
				found = true
				Expect(sourceGateOperand(call.Args, flag)).To(Equal(literal))
			}
		}
		Expect(found).To(BeTrue())
		for _, marker := range []string{"SOURCE_GATE_METADATA_EXECUTED", "SOURCE_GATE_SHELL_METADATA_EXECUTED"} {
			_, err := os.Lstat(filepath.Join(fixture.root, marker))
			Expect(os.IsNotExist(err)).To(BeTrue(), key)
		}
	}
	fixture = sourceGateMakeFixture()
	status, calls, _ = sourceGateRun(fixture, "make go-runtime-ci-prepare GO_RUNTIME_TEST_TIMEOUT=25m", append(append([]string{}, identity...), "SOURCE_GATE_FAIL_GROUP=internal"))
	Expect(status).NotTo(BeZero())
	for _, call := range calls {
		Expect(call.Group).NotTo(Equal("prepared-prepare"), "failed package qualification cannot publish an admissible image")
	}
	groups := []string{"base-acceptance", "installation", "release-handoff", "release-retention", "release-ci", "initialized-ci", "ci-migration", "historical-recipe", "local-init", "local-upgrade", "local-upgrade-predecessor", "local-upgrade-go", "local-recovery", "default-init", "default-upgrade", "source-entrypoints"}
	for _, group := range groups {
		for _, failed := range []bool{false, true} {
			fixture = sourceGateMakeFixture()
			expected := group
			if group == "base-acceptance" {
				expected = "base"
			}
			environment := append(append([]string{}, identity...), "GO_RUNTIME_REPORT_DIR="+filepath.Join(fixture.root, "reports"), "GITHUB_RUN_ATTEMPT=2")
			if failed {
				environment = append(environment, "SOURCE_GATE_FAIL_GROUP="+expected)
			}
			status, calls, quality = sourceGateRun(fixture, "make go-runtime-ci-acceptance GO_RUNTIME_TEST_TIMEOUT=25m GO_RUNTIME_TEST_PROCS=2 GO_RUNTIME_TEST_GROUP="+group, environment)
			if failed {
				Expect(status).NotTo(BeZero(), group)
			} else {
				Expect(status).To(BeZero(), group)
			}
			Expect(quality).To(BeEmpty(), "consumer repeats no global quality stage")
			sourceGateAssertInternal(calls, false)
			Expect(calls).NotTo(BeEmpty())
			Expect(calls[0].Group).To(Equal("prepared-verify"), "verification must precede worker planning and cached execution")
			Expect(calls[0].Args).To(Equal([]string{"run", "-mod=readonly", "./internal/qualification/cmd/prepare-suite", "verify", "--root", fixture.root, "--revision", strings.Repeat("a", 40), "--run-id", "12345"}))
			tests := sourceGateTests(calls)
			Expect(tests).To(HaveLen(1))
			call := tests[0]
			Expect(call.Prepared).To(BeTrue())
			Expect(call.Selected).To(ConsistOf(sourceGateExpected(expected)))
			Expect(call.Group).To(Equal(expected))
			Expect(call.Args).To(ContainElements("./acceptance/qualification.test", "--timeout=25m", "--fail-on-empty", "--keep-going", "--no-color", "--", "-test.count=1", "-test.timeout=25m"))
			Expect(call.Args).NotTo(ContainElement("--race"))
			Expect(call.Args).NotTo(ContainElement("./acceptance"))
			workers, err := strconv.Atoi(sourceGateOperand(call.Args, "--procs"))
			Expect(err).NotTo(HaveOccurred())
			if group == "installation" || group == "initialized-ci" || group == "ci-migration" || group == "local-upgrade" || group == "local-upgrade-predecessor" || group == "local-upgrade-go" {
				Expect(workers).To(Equal(1))
			} else {
				Expect(workers).To(Equal(2))
			}
			for _, kind := range []string{"json", "xml"} {
				flag := "--json-report"
				if kind == "xml" {
					flag = "--junit-report"
				}
				path := filepath.Join(fixture.root, "reports", expected+"."+kind)
				Expect(sourceGateOperand(call.Args, flag)).To(Equal(path))
				_, err := os.Stat(path)
				Expect(err).NotTo(HaveOccurred())
			}
		}
	}
	for _, missing := range []string{preparedQualificationSuitePath, preparedQualificationRunnerPath, preparedQualificationReceiptPath, "verification-refusal", "empty-selection"} {
		fixture = sourceGateMakeFixture()
		environment := append([]string{}, identity...)
		switch missing {
		case "verification-refusal":
			environment = append(environment, "SOURCE_GATE_FAIL_GROUP=prepared-verify")
		case "empty-selection":
			writeFixture(filepath.Join(fixture.root, "cases.json"), []byte("[]"), 0600)
		default:
			Expect(os.Remove(filepath.Join(fixture.root, missing))).To(Succeed())
		}
		status, calls, quality = sourceGateRun(fixture, "make go-runtime-ci-acceptance GO_RUNTIME_TEST_TIMEOUT=25m GO_RUNTIME_TEST_GROUP=base-acceptance", environment)
		Expect(status).NotTo(BeZero(), missing)
		Expect(quality).To(BeEmpty())
		if missing != "empty-selection" {
			Expect(sourceGateTests(calls)).To(BeEmpty(), "refused material cannot start cached programs")
		}
	}
	for _, group := range []string{"all", "base", "packages", "unrecognized", ""} {
		fixture = sourceGateMakeFixture()
		status, calls, quality = sourceGateRun(fixture, "make go-runtime-ci-acceptance GO_RUNTIME_TEST_GROUP="+group, identity)
		Expect(status).NotTo(BeZero(), group)
		Expect(sourceGateTests(calls)).To(BeEmpty())
		Expect(quality).To(BeEmpty())
	}
}

var _ = Describe("Go source qualification scheduling", func() {
	// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:535
	// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:530
	// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:543
	// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:549
	// per docs/adr/0099-native-factory-orchestration.md:155
	// per docs/adr/0101-go-release-handoff.md:560
	// per docs/adr/0121-local-upgrade-readiness-boundary.md:117
	// per docs/adr/0122-default-packaged-go-upgrade.md:180
	// per docs/adr/0126-go-source-launcher-and-direct-init-upgrade.md:343
	// per docs/adr/0146-initialized-installed-ci.md:293
	// per docs/adr/0148-transactional-installed-ci-migration.md:488
	// per docs/adr/0148-transactional-installed-ci-migration.md:515
	It("executes disjoint feature partitions while retaining every source quality stage", func() {
		// per docs/DECISION_LOG.md:9222
		By("stopping before expensive package qualification when the vulnerability scan fails", func() {
			fixture := sourceGateMakeFixture()
			writeFixture(filepath.Join(fixture.root, "tools", "govulncheck"), []byte(`#!/bin/sh
printf 'govulncheck %s\n' "$*" >> "$SOURCE_GATE_QUALITY_LOG"
exit 3
`), 0700)
			status, calls, quality := sourceGateRun(fixture, "make go-runtime-source-check GO_RUNTIME_TEST_GROUP=packages", nil)
			Expect(status).NotTo(BeZero())
			var scans []string
			Expect(quality).To(ContainElement(HavePrefix("govulncheck "), &scans))
			Expect(scans).To(Equal([]string{"govulncheck ./..."}))
			Expect(quality).NotTo(ContainElement(MatchRegexp(`^(golangci-lint|gosec)([[:space:]]|$)`)))
			for _, call := range calls {
				Expect(call.Args).NotTo(BeEmpty(), "recorded Go invocation has no arguments: %+v", call)
				Expect(call.Args[0]).NotTo(BeElementOf("vet", "test", "build"), "unexpected qualification command: %v", call.Args)
			}
		})
		sourceGatePreparedExecutionProof()
		// per docs/adr/0148-transactional-installed-ci-migration.md:671
		for _, group := range []string{"packages", "base-acceptance"} {
			for _, failure := range []string{"", "selected", "empty"} {
				fixture := sourceGateMakeFixture()
				environment := []string{}
				selectedGroup := "base"
				if group == "packages" {
					selectedGroup = "internal"
				}
				if failure == "selected" {
					environment = append(environment, "SOURCE_GATE_FAIL_GROUP="+selectedGroup)
				}
				if failure == "empty" {
					remaining := []any{}
					for _, row := range sourceGateCases {
						selected := row.Package != "./acceptance"
						if group == "base-acceptance" {
							selected = row.Package == "./acceptance" && row.Group == "base"
						}
						if !selected {
							remaining = append(remaining, row)
						}
					}
					data, err := json.Marshal(remaining)
					Expect(err).NotTo(HaveOccurred())
					writeFixture(filepath.Join(fixture.root, "cases.json"), data, 0600)
				}
				status, calls, quality := sourceGateRun(fixture, "make go-runtime-source-check GO_RUNTIME_TEST_GROUP="+group, environment)
				sourceGateAssertWorkerPlan(calls, "auto", "4")
				if failure == "" {
					Expect(status).To(BeZero(), group)
					Expect(quality).To(ContainElements("gofmt", "dialect", "golangci-lint", "gosec", "govulncheck"))
					commands := []string{}
					for _, call := range calls {
						commands = append(commands, call.Args[0])
					}
					Expect(commands).To(ContainElements("list", "vet", "build"))
				} else {
					Expect(status).NotTo(BeZero(), "%s must reject %s qualification", group, failure)
					Expect(quality).NotTo(ContainElement("golangci-lint"), "failed qualification cannot proceed as a passing gate")
				}
				tests := sourceGateTests(calls)
				if group == "packages" {
					Expect(tests).To(BeEmpty(), "package-only selection cannot also launch acceptance")
					if failure != "empty" {
						sourceGateAssertInternal(calls, true)
					}
				} else {
					sourceGateAssertInternal(calls, false)
					Expect(tests).To(HaveLen(1), "acceptance-only selection must launch its actual runner")
					if failure == "empty" {
						Expect(tests[0].Selected).To(BeEmpty())
					} else {
						sourceGateAssertPartition(tests[0], "base")
					}
				}
			}
		}
		callsByGroup := map[string]sourceGateCall{}
		for _, group := range []string{"base", "installation", "release-handoff", "release-retention", "release-ci", "initialized-ci", "ci-migration", "historical-recipe", "local-init", "local-upgrade", "local-upgrade-predecessor", "local-upgrade-go", "local-recovery", "default-init", "default-upgrade", "source-entrypoints"} {
			fixture := sourceGateMakeFixture()
			status, calls, quality := sourceGateRun(fixture, "make go-runtime-source-check GO_RUNTIME_TEST_GROUP="+group, nil)
			Expect(status).To(Equal(0))
			tests := sourceGateTests(calls)
			Expect(tests).To(HaveLen(1))
			// per docs/adr/0102-parallel-go-qualification.md:23
			// per docs/adr/0102-parallel-go-qualification.md:32
			if group != "installation" {
				Expect(tests[0].Args[0]).To(Equal("run"), "base and handoff must use the pinned Ginkgo CLI rather than serial package execution")
			}
			sourceGateAssertPartition(tests[0], group)
			sourceGateAssertInternal(calls, group == "base")
			sourceGateAssertWorkerPlan(calls, "auto", "4")
			callsByGroup[group] = tests[0]
			// per docs/adr/0148-transactional-installed-ci-migration.md:741
			if group == "release-retention" {
				Expect(tests[0].Focus).To(Equal("^Go factory command acceptance Whole installation upgrade release candidate handoff backup retention( |$)"))
			}
			// per docs/adr/0148-transactional-installed-ci-migration.md:488
			if group == "release-ci" {
				Expect(tests[0].Focus).To(Equal("^Go factory command acceptance Whole installation upgrade release candidate handoff CI checkout preparation( |$)"))
			}
			if group == "initialized-ci" {
				Expect(tests[0].Focus).To(Equal("^Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI( |$)"))
				Expect(callsByGroup["release-handoff"].Skip).To(Equal(tests[0].Focus+"|"+callsByGroup["release-ci"].Focus+"|"+callsByGroup["release-retention"].Focus), "release handoff must exclude precisely the separately selected CI and retention families")
			}
			if group == "ci-migration" {
				Expect(tests[0].Focus).To(Equal("^Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI migration transaction( |$)"))
				Expect(callsByGroup["initialized-ci"].Skip).To(Equal(tests[0].Focus), "initialized CI must exclude precisely the transaction family")
			}
			// per docs/adr/0151-reliable-ci-qualification.md:219
			if group == "local-upgrade-predecessor" {
				Expect(tests[0].Focus).To(Equal("^Go factory command acceptance Go explicit local source upgrade (upgrades a genuine legacy installation with fresh consent and restores exact originals through rollback|refuses missing or mismatched predecessor inputs and preserves required customized entries)( |$)"))
			}
			// per docs/adr/0148-transactional-installed-ci-migration.md:515
			if group == "local-upgrade-go" {
				Expect(tests[0].Focus).To(Equal("^Go factory command acceptance Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity( |$)"))
			}
			if group == "local-recovery" {
				Expect(callsByGroup["local-upgrade"].Skip).To(Equal(tests[0].Focus+"|"+callsByGroup["local-upgrade-go"].Focus+"|"+callsByGroup["local-upgrade-predecessor"].Focus), "ordinary local upgrades must exclude precisely the three separately selected families")
			}

			if group == "default-init" {
				const family = "^Go factory command acceptance (Go default packaged initialization|Authenticated ordinary Go installer bootstrap)( |$)"
				Expect(tests[0].Focus).To(Equal(family))
				Expect(callsByGroup["base"].Skip).To(ContainSubstring(family))
			}
			if group == "source-entrypoints" {
				// per docs/adr/0155-rebalance-source-qualification.md:38
				const family = "^Go factory command acceptance (Go source runtime entrypoints|Go source launcher signal ownership|Go source qualification (scheduling|worker execution|workflow partition))( |$)"
				Expect(tests[0].Focus).To(Equal(family))
				Expect(callsByGroup["base"].Skip).To(ContainSubstring(tests[0].Focus), "one source-family expression must be reused by base exclusion")
			}
			if group != "installation" {
				workers, err := strconv.Atoi(sourceGateOperand(tests[0].Args, "--procs"))
				Expect(err).NotTo(HaveOccurred())
				Expect(workers).To(BeNumerically("<=", 4), "automatic default cannot exceed its configured default cap")
				Expect(sourceGateOperand(tests[0].Args, "--json-report")).To(BeEmpty(), "reports remain an explicit local option")
			}
			Expect(quality).To(ContainElements("gofmt", "dialect", "golangci-lint", "gosec", "govulncheck"))
			commands := []string{}
			for _, call := range calls {
				commands = append(commands, call.Args[0])
			}
			Expect(commands).To(ContainElements("list", "vet", "build"))
		}
		// per docs/adr/0121-local-upgrade-readiness-boundary.md:134
		for _, negativeGroup := range []string{"release-retention", "release-ci", "initialized-ci", "ci-migration", "historical-recipe", "local-upgrade", "local-upgrade-predecessor", "local-upgrade-go", "local-recovery", "default-upgrade", "source-entrypoints"} {
			for _, empty := range []bool{false, true} {
				fixture := sourceGateMakeFixture()
				environment := []string{"SOURCE_GATE_FAIL_GROUP=" + negativeGroup}
				if empty {
					environment = nil
					cases := []any{}
					for _, row := range sourceGateCases {
						if row.Group != negativeGroup {
							cases = append(cases, row)
						}
					}
					data, err := json.Marshal(cases)
					Expect(err).NotTo(HaveOccurred())
					writeFixture(filepath.Join(fixture.root, "cases.json"), data, 0600)
				}
				status, calls, _ := sourceGateRun(fixture, "make go-runtime-source-check GO_RUNTIME_TEST_GROUP="+negativeGroup, environment)
				Expect(status).NotTo(Equal(0), "explicit selected heavy group must propagate both runner failure and empty selection")
				tests := sourceGateTests(calls)
				Expect(tests).To(HaveLen(1), "refusal must follow the selected runner rather than an unrecognized group")
				Expect(tests[0].Args).To(ContainElement("--fail-on-empty"))
				if empty {
					Expect(tests[0].Selected).To(BeEmpty())
				} else {
					sourceGateAssertPartition(tests[0], negativeGroup)
				}
			}
		}
		// per docs/adr/0102-parallel-go-qualification.md:29
		// per docs/adr/0102-parallel-go-qualification.md:44
		// per docs/adr/0102-parallel-go-qualification.md:139
		for _, workers := range []string{"1", "2", "3"} {
			fixture := sourceGateMakeFixture()
			reports := filepath.Join(fixture.root, `reports "quoted" with spaces`)
			status, calls, _ := sourceGateRun(fixture, "make go-runtime-source-check", []string{"GO_RUNTIME_TEST_PROCS=" + workers, "GO_RUNTIME_REPORT_DIR=" + reports})
			Expect(status).To(Equal(0))
			sourceGateAssertInternal(calls, true)
			sourceGateAssertWorkerPlan(calls, workers, "4")
			for _, call := range sourceGateTests(calls) {
				sourceGateAssertPartition(call, call.Group)
				if call.Group == "installation" {
					continue
				}
				expected := workers
				if (call.Group == "release-handoff" || call.Group == "release-retention" || call.Group == "release-ci" || call.Group == "historical-recipe" || call.Group == "local-init" || call.Group == "local-recovery" || call.Group == "default-init" || call.Group == "default-upgrade") && workers == "3" {
					expected = "2"
				}
				if call.Group == "initialized-ci" || call.Group == "ci-migration" || call.Group == "local-upgrade" || call.Group == "local-upgrade-predecessor" || call.Group == "local-upgrade-go" {
					expected = "1"
				}
				Expect(sourceGateOperand(call.Args, "--procs")).To(Equal(expected))
				for _, report := range []struct{ flag, suffix string }{{"--json-report", ".json"}, {"--junit-report", ".xml"}} {
					path := filepath.Join(reports, call.Group+report.suffix)
					Expect(sourceGateOperand(call.Args, report.flag)).To(Equal(path), "each group receives an independent literal report path")
					Expect(os.ReadFile(path)).To(Equal([]byte("test-owned report receipt\n")))
				}
			}
		}
		negativeStatus, negativeCount, negativeTotal, _ := sourceGateNativeDiscovery(sourceGateCall{Focus: "^NO_SUCH_SOURCE_QUALIFICATION_SPEC$", Args: []string{"-ginkgo.fail-on-empty"}})
		Expect(negativeStatus).NotTo(Equal(0), "real fail-on-empty must reject an actual zero selection")
		Expect(negativeCount).To(Equal(0))
		// Forty-nine hosted large-review criteria remain in the base partition.
		// Seven ordinary local upgrades, two legacy/predecessor-integrity, two Go predecessor, two durable recovery, and ten default-init criteria are independently discovered below.
		// per docs/adr/0151-reliable-ci-qualification.md:219
		// per docs/adr/0118-default-packaged-go-initialization.md:76
		// per docs/adr/0117-explicit-go-local-upgrade.md:94
		// per docs/adr/0109-complete-large-review-inputs.md:72
		// Fourteen default-upgrade criteria gain their own independent family.
		// per docs/adr/0122-default-packaged-go-upgrade.md:180
		// Twenty-six source proof criteria replace two obsolete mapped-script
		// entries and stay in base. per docs/adr/0120-native-source-gate-proof.md:101
		// Seven owned-cache retirement criteria join the measured historical lane.
		// per docs/adr/0123-owned-obsolete-initializer-cache-retirement.md:140
		// The ordinary installer family now shares default-init with the native initializer.
		// per docs/DECISION_LOG.md:9809
		// Timer-publication and verifier controls move with the same installer family.
		// per docs/adr/0124-ordinary-authenticated-go-installer-bootstrap.md:216
		// Eight native copy-inventory criteria join the measured base partition.
		// per docs/adr/0125-native-initializer-copy-inventory-gate.md:118
		// Current source entrypoint acceptance joins this family.
		// per docs/adr/0127-go-source-observability-entrypoints.md:42; per docs/adr/0128-go-source-harness-sync-entrypoints.md:58
		// per docs/adr/0129-go-source-doctor-entrypoint.md:63
		// per docs/adr/0130-go-source-prerequisite-entrypoint.md:57
		// Three direct golden-evaluation criteria join the source entrypoint family.
		// per docs/adr/0132-go-source-golden-evaluation.md:56
		// Twenty-eight evaluation-runner criteria join the independently discovered source census.
		// per docs/adr/0133-go-source-evaluation-runners.md:59
		// Seven structural-evaluation criteria join the independently discovered source census.
		// per docs/adr/0134-go-source-structural-evaluation.md:59
		// Eight review entrypoint criteria join the independently discovered source census.
		// per docs/adr/0135-go-source-review-entrypoints.md:63
		// Seven check adapter criteria join the measured source partition.
		// per docs/adr/0138-go-source-check-orchestration.md:76
		// Seven source budget criteria and one native loop hangup regression join discovery.
		// per docs/adr/0139-go-source-budget-entrypoint.md:76
		// per docs/adr/0139-go-source-budget-entrypoint.md:107
		// Seven loop adapter and current retirement criteria join actual discovery.
		// per docs/adr/0140-go-source-loop-and-python-retirement.md:66
		// per docs/adr/0141-go-source-public-selftest.md:66
		// Three installed manual-hook criteria join the independently discovered installation partition.
		// per docs/adr/0142-installed-full-check-hook-setup.md:66
		// Nine native CI checkout criteria join the authenticated release-handoff family.
		// per docs/adr/0143-ci-checkout-preparation.md:126
		// Five installer CI criteria reuse the native controller's release partition.
		// per docs/adr/0144-ci-installer-bootstrap.md:112
		// per docs/adr/0146-initialized-installed-ci.md:127
		// per docs/adr/0147-installed-ci-migration-preview.md:113
		// Fifteen CI migration criteria join the merged compiler provenance census.
		// per docs/adr/0148-transactional-installed-ci-migration.md:325
		// Ninety-three strict provenance criteria and one real historical rebootstrap join discovery.
		// per docs/adr/0149-compiler-provenance-and-security-patches.md:76
		// per docs/adr/0152-phase-bounded-local-recovery-qualification.md:61
		// Nine standalone review-client criteria reuse the release CI partition.
		// per docs/adr/0153-authenticated-review-client-bootstrap.md:108
		// per docs/adr/0154-installed-review-workflow-migration.md:95
		// Two integrated adopter journeys and four strict JSON sync criteria join
		// the exact existing partition union.
		// per docs/adr/0156-integrated-adopter-rehearsal.md:55
		// per docs/adr/0156-integrated-adopter-rehearsal.md:91
		// The modeled startup-signal regression and seven admission-control
		// refusals join the independently discovered base partition.
		// per docs/DECISION_LOG.md:8833
		// per docs/DECISION_LOG.md:8842
		// Three public rollback preflight scenarios join the installation partition.
		// per docs/DECISION_LOG.md:9021
		// Four explicit-file preview cases join the base partition.
		// per docs/DECISION_LOG.md:9249
		// Three saved file request cases use the same base partition.
		// per specs/003-task-context-and-skills.md:366
		// Three catalog skill previews use the base partition.
		// per specs/003-task-context-and-skills.md:489
		// Five managed Codex consent and delivery cases join the base partition.
		// per specs/003-task-context-and-skills.md:490
		// Five local catalog inspection cases join the base partition.
		// per specs/003-task-context-and-skills.md:367
		// Four named-source selection cases join the base partition.
		// per specs/003-task-context-and-skills.md:44
		// Five Markdown catalog production criteria join the base partition.
		// per specs/003-task-context-and-skills.md:203
		// Seven scoped catalog search criteria join the base partition.
		// per specs/003-task-context-and-skills.md:86
		// Four portable schema criteria join the base partition.
		// per specs/003-task-context-and-skills.md:346
		// Fourteen offline tracker producer criteria cover both Aha!–Jira profiles and Linear in the base partition.
		// per specs/003-task-context-and-skills.md:51
		// per specs/003-task-context-and-skills.md:284
		// per specs/003-task-context-and-skills.md:285
		// One factory corpus retrieval and drift rehearsal joins the base partition.
		// per specs/003-task-context-and-skills.md:216
		// Four criteria per harness cover Claude Code and OpenCode; one more checks OpenCode version and root-role admission.
		// per specs/003-task-context-and-skills.md:492
		// Twelve tracker/adapter handoffs replace the original Markdown work-order case.
		// per specs/003-task-context-and-skills.md:420
		// Five cases add source-bound summaries to preview and managed consent.
		// per specs/003-task-context-and-skills.md:47
		// per specs/003-task-context-and-skills.md:50
		// One disposable multi-team handoff covers the three managed harnesses.
		// per specs/003-task-context-and-skills.md:511
		// One offline paired evaluation uses a protected golden oracle and two fresh budgeted arms.
		// per specs/003-task-context-and-skills.md:501
		// Six Factory Console criteria cover admission, snapshots, diagnostics and default history in the base partition.
		// per specs/004-factory-console.md:23
		// Two repository review admission cases join the base partition.
		// per docs/DECISION_LOG.md:9940
		expectedCounts := map[string]int{"base": 3181, "installation": 104, "release-handoff": 26, "release-retention": 18, "release-ci": 31, "initialized-ci": 8, "ci-migration": 25, "historical-recipe": 20, "local-init": 10, "local-upgrade": 7, "local-upgrade-predecessor": 2, "local-upgrade-go": 2, "local-recovery": 2, "default-init": 28, "default-upgrade": 14, "source-entrypoints": 127}
		expectedCounts["base"] += 3 // Doctor instruction links. docs/adr/0159-doctor-instruction-link-permissions.md:23
		expectedCounts["base"] += 4 // Policy simulation. specs/007-policy-explorer.md:23
		expectedCounts["base"] += 2 // Private policy explorer. specs/007-policy-explorer.md:68
		expectedCounts["base"] += 5 // Historical evidence. specs/008-verification-evidence.md:25
		expectedCounts["base"] += 5 // Check binding. specs/008-verification-evidence.md:36
		expectedCounts["base"]++    // Console check investigation. specs/008-verification-evidence.md:39
		// Pin the cross-platform cases independently of the Darwin-only network guard.
		// per docs/DECISION_LOG.md:10280
		// per docs/DECISION_LOG.md:10313
		// per docs/DECISION_LOG.md:10355
		readinessOrigins := map[string]int{"project_readiness_test.go": 14, "project_readiness_setup_test.go": 6, "project_readiness_ui_test.go": 3}
		if runtime.GOOS == "darwin" {
			readinessOrigins["project_readiness_darwin_test.go"] = 1
		}
		for _, count := range readinessOrigins {
			expectedCounts["base"] += count
		}
		expectedTotal := 0
		for _, count := range expectedCounts {
			expectedTotal += count
		}
		Expect(negativeTotal).To(Equal(expectedTotal))
		allStatus, allCount, allTotal, allIdentities := sourceGateNativeDiscovery(sourceGateCall{Args: []string{"-ginkgo.fail-on-empty"}})
		Expect(allStatus).To(Equal(0))
		Expect(allCount).To(Equal(allTotal))
		Expect(allTotal).To(Equal(expectedTotal))
		// Eight source configuration criteria preserve the existing native matrices.
		// per docs/adr/0136-go-source-configuration-entrypoints.md:97
		// Seven source helper criteria join the independently discovered census.
		// per docs/adr/0137-go-source-shared-helpers.md:99
		// per docs/adr/0138-go-source-check-orchestration.md:76
		// per docs/adr/0139-go-source-budget-entrypoint.md:76
		// per docs/adr/0140-go-source-loop-and-python-retirement.md:70
		// per docs/adr/0124-ordinary-authenticated-go-installer-bootstrap.md:279
		// per docs/adr/0145-installed-ci-workflow-rendering.md:109
		// per docs/adr/0148-transactional-installed-ci-migration.md:493
		// per docs/adr/0155-rebalance-source-qualification.md:40
		// per docs/adr/0156-integrated-adopter-rehearsal.md:55
		// per docs/DECISION_LOG.md:8833
		// per docs/DECISION_LOG.md:8842
		seen, union := map[string]bool{}, []string{}
		for _, group := range []string{"base", "installation", "release-handoff", "release-retention", "release-ci", "initialized-ci", "ci-migration", "historical-recipe", "local-init", "local-upgrade", "local-upgrade-predecessor", "local-upgrade-go", "local-recovery", "default-init", "default-upgrade", "source-entrypoints"} {
			status, count, total, identities := sourceGateNativeDiscovery(callsByGroup[group])
			Expect(status).To(Equal(0), group)
			Expect(count).To(Equal(expectedCounts[group]), "actual pinned Ginkgo census for %s", group)
			Expect(total).To(Equal(allTotal))
			if group == "base" {
				origins := map[string]int{}
				for _, identity := range identities {
					if strings.HasPrefix(identity, "Go factory command acceptance Project readiness assessment ") {
						_, location, found := strings.Cut(identity, " :: ")
						Expect(found).To(BeTrue())
						file, _, _ := strings.Cut(location, ":")
						origins[file]++
					}
				}
				Expect(origins).To(Equal(readinessOrigins))
			}
			// per docs/adr/0155-rebalance-source-qualification.md:58
			if group == "default-init" {
				origins := map[string]int{}
				for _, identity := range identities {
					_, location, found := strings.Cut(identity, " :: ")
					Expect(found).To(BeTrue())
					file, _, _ := strings.Cut(location, ":")
					origins[file]++
				}
				Expect(origins).To(Equal(map[string]int{
					"default_init_test.go": 10, "ordinary_bootstrap_test.go": 9, "bootstrap_timer_stop_test.go": 9,
				}))
			}
			if group == "source-entrypoints" {
				moved := map[string]string{}
				for _, criterion := range sourceGateMovedQualification {
					moved[criterion.Name] = criterion.File
				}
				actualMoved, original := []string{}, []string{}
				for _, identity := range identities {
					name, location, found := strings.Cut(identity, " :: ")
					Expect(found).To(BeTrue())
					name = strings.TrimPrefix(name, "Go factory command acceptance ")
					file, _, found := strings.Cut(location, ":")
					Expect(found).To(BeTrue())
					if strings.HasPrefix(name, "Go source qualification ") {
						Expect(moved).To(HaveKey(name), "unrecognized moved qualification criterion")
						Expect(file).To(Equal(moved[name]), name)
						actualMoved = append(actualMoved, name)
					} else {
						original = append(original, name+" :: "+file)
					}
				}
				expectedMoved := []string{}
				for _, criterion := range sourceGateMovedQualification {
					expectedMoved = append(expectedMoved, criterion.Name)
				}
				Expect(actualMoved).To(ConsistOf(expectedMoved), "all twelve existing controls must move together")
				Expect(original).To(HaveLen(115), "retain every original source criterion alongside the moved controls")
				sort.Strings(original)
				actualHash := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(original, "\n")+"\n")))
				Expect(actualHash).To(Equal(sourceGateOriginalSourceIdentitiesSHA256), "original source identities changed: %q", original)
			}
			if group == "release-retention" {
				expected, actual := []string{}, []string{}
				for _, name := range sourceGateRetentionNames {
					expected = append(expected, "Go factory command acceptance Whole installation upgrade release candidate handoff backup retention "+name)
				}
				for _, identity := range identities {
					name, location, found := strings.Cut(identity, " :: ")
					Expect(found).To(BeTrue())
					Expect(location).To(MatchRegexp(`^installation_retention_test\.go:[1-9][0-9]*$`))
					actual = append(actual, name)
				}
				Expect(actual).To(ConsistOf(expected), "retention must preserve every independently retained criterion identity")
			}
			if group == "initialized-ci" || group == "ci-migration" {
				expected := []string{}
				names := sourceGateInitializedCINames
				if group == "ci-migration" {
					names = sourceGateCIMigrationNames
				}
				for _, name := range names {
					expected = append(expected, "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI "+name)
				}
				actual := []string{}
				for _, identity := range identities {
					name, location, found := strings.Cut(identity, " :: ")
					Expect(found).To(BeTrue())
					if strings.Contains(name, "initialized CI integrated adopter rehearsal ") {
						// per docs/adr/0156-integrated-adopter-rehearsal.md:55
						Expect(location).To(MatchRegexp(`^integrated_adopter_rehearsal_test\.go:[1-9][0-9]*$`))
					} else if strings.Contains(name, "initialized CI migration preview ") {
						Expect(location).To(MatchRegexp(`^ci_migration_preview_test\.go:[1-9][0-9]*$`))
					} else if strings.HasPrefix(name, "Go factory command acceptance Whole installation upgrade release candidate handoff initialized CI migration transaction installed review ") {
						// per docs/adr/0154-installed-review-workflow-migration.md:95
						Expect(location).To(MatchRegexp(`^installed_review_migration_test\.go:[1-9][0-9]*$`))
					} else if strings.Contains(name, "initialized CI migration transaction ") {
						Expect(location).To(MatchRegexp(`^ci_migration_transaction_test\.go:[1-9][0-9]*$`))
					} else {
						Expect(location).To(MatchRegexp(`^init_ci_test\.go:[1-9][0-9]*$`))
					}
					actual = append(actual, name)
				}
				Expect(actual).To(ConsistOf(expected), "each partition must retain its exact independently declared criteria")
			}
			// per docs/adr/0151-reliable-ci-qualification.md:219
			if group == "local-upgrade" || group == "local-upgrade-predecessor" {
				actual := []string{}
				for _, identity := range identities {
					name, location, found := strings.Cut(identity, " :: ")
					Expect(found).To(BeTrue())
					Expect(location).To(MatchRegexp(`^local_source_upgrade_test\.go:[1-9][0-9]*$`))
					actual = append(actual, name)
				}
				const prefix = "Go factory command acceptance Go explicit local source upgrade "
				names := []string{
					"upgrades a genuine legacy installation with fresh consent and restores exact originals through rollback",
					"refuses missing or mismatched predecessor inputs and preserves required customized entries",
				}
				if group == "local-upgrade" {
					names = []string{
						"binds fresh consent to literal local source and reports repeatable public apply instructions",
						"validates local upgrade selectors before work and preserves nonlocal assessment routing",
						"preserves source project and cache on dirty checkout or actual compiler failure",
						"cancels only the public caller after an actual compiler readiness handshake SIGINT",
						"cancels only the public caller after an actual compiler readiness handshake SIGTERM",
						"uses direct installed exclusive admission and preserves pending barriers",
						"retains replayable qualified inputs after a genuine preparation-only publication refusal",
					}
				}
				expected := []string{}
				for _, name := range names {
					expected = append(expected, prefix+name)
				}
				Expect(actual).To(ConsistOf(expected), "the existing fixture owners must retain their exact original criterion identities")
			}
			// per docs/adr/0148-transactional-installed-ci-migration.md:520
			if group == "local-upgrade-go" {
				actual := []string{}
				for _, identity := range identities {
					name, location, found := strings.Cut(identity, " :: ")
					Expect(found).To(BeTrue())
					Expect(location).To(MatchRegexp(`^local_source_upgrade_test\.go:[1-9][0-9]*$`))
					actual = append(actual, name)
				}
				const prefix = "Go factory command acceptance Go explicit local source upgrade upgrades an exact Go predecessor and restores its original native identity "
				Expect(actual).To(ConsistOf(prefix+"versioned Go image", prefix+"local Go image"))
			}
			for _, identity := range identities {
				_, duplicate := seen[identity]
				Expect(duplicate).To(BeFalse(), "actual criterion appeared in two partitions: %s", identity)
				seen[identity] = true
			}
			union = append(union, identities...)
		}
		sort.Strings(union)
		sort.Strings(allIdentities)
		Expect(union).To(Equal(allIdentities), "all real discovered identity sets must be disjoint and exhaustive")
	})

	// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:535
	// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:539
	// per docs/adr/0101-go-release-handoff.md:560
	// per docs/adr/0126-go-source-launcher-and-direct-init-upgrade.md:343
	// per docs/adr/0146-initialized-installed-ci.md:293
	// per docs/adr/0148-transactional-installed-ci-migration.md:488
	// per docs/adr/0148-transactional-installed-ci-migration.md:515
	// per docs/adr/0151-reliable-ci-qualification.md:223
	DescribeTable("attempts the complete qualification union and propagates every group failure", func(selection, failing string) {
		failures := []string{failing}
		if selection == "all" && failing == "" {
			failures = append(failures, "release-retention", "release-ci", "initialized-ci", "ci-migration", "historical-recipe", "local-init", "local-upgrade", "local-upgrade-predecessor", "local-upgrade-go", "local-recovery", "default-init", "default-upgrade", "source-entrypoints")
		}
		if selection == "default" && failing == "" {
			failures = append(failures, "release-retention", "release-ci", "initialized-ci", "ci-migration", "historical-recipe", "local-upgrade", "local-upgrade-predecessor", "local-upgrade-go", "local-recovery", "default-upgrade", "source-entrypoints")
		}
		for _, failing := range failures {
			fixture := sourceGateMakeFixture()
			script := "make go-runtime-source-check"
			if selection != "default" {
				script += " GO_RUNTIME_TEST_GROUP=all"
			}
			status, calls, _ := sourceGateRun(fixture, script, []string{"SOURCE_GATE_FAIL_GROUP=" + failing})
			sourceGateAssertWorkerPlan(calls, "auto", "4")
			tests := sourceGateTests(calls)
			Expect(tests).To(HaveLen(16), "all must attempt every qualification partition even after any earlier failure")
			sourceGateAssertInternal(calls, true)
			seen, union, expected := map[string]bool{}, []string{}, []string{}
			for _, call := range tests {
				Expect(seen).NotTo(HaveKey(call.Group))
				seen[call.Group] = true
				sourceGateAssertPartition(call, call.Group)
				union = append(union, call.Selected...)
				expected = append(expected, sourceGateExpected(call.Group)...)
			}
			Expect(seen).To(HaveKey("base"))
			Expect(seen).To(HaveKey("installation"))
			Expect(seen).To(HaveKey("release-handoff"))
			Expect(seen).To(HaveKey("release-retention"))
			Expect(seen).To(HaveKey("release-ci"))
			Expect(seen).To(HaveKey("initialized-ci"))
			Expect(seen).To(HaveKey("ci-migration"))
			Expect(seen).To(HaveKey("historical-recipe"))
			Expect(seen).To(HaveKey("local-init"))
			Expect(seen).To(HaveKey("local-upgrade"))
			Expect(seen).To(HaveKey("local-upgrade-predecessor"))
			Expect(seen).To(HaveKey("local-upgrade-go"))
			Expect(seen).To(HaveKey("local-recovery"))
			Expect(seen).To(HaveKey("default-init"))
			Expect(seen).To(HaveKey("default-upgrade"))
			Expect(seen).To(HaveKey("source-entrypoints"))
			Expect(union).To(ConsistOf(expected))
			if failing == "" {
				Expect(status).To(Equal(0))
			} else {
				Expect(status).NotTo(Equal(0), "a real selected runner failure must reach Make's exit status")
			}
		}
	}, Entry("absent group defaults to the healthy complete union", "default", ""), Entry("explicit all keeps the complete union", "all", ""), Entry("base failure still attempts installation and fails", "all", "base"), Entry("internal package failure still attempts every acceptance partition", "all", "internal"), Entry("installation failure fails the default union", "default", "installation"), Entry("release-handoff failure fails the complete union", "all", "release-handoff"))

	// per docs/adr/0102-parallel-go-qualification.md:29
	// per docs/adr/0104-adaptive-qualification-workers.md:36
	It("refuses invalid worker selection before any qualification work", func() {
		for _, setting := range []string{"GO_RUNTIME_TEST_PROCS", "GO_RUNTIME_TEST_MAX_PROCS"} {
			for _, value := range []string{"", "0", "33", "-1", "01", " 2", "1; exit 0", "$(shell touch WITNESS)"} {
				for _, argument := range []bool{false, true} {
					// GNU Make parses leading assignment whitespace before export; the environment path tests it literally.
					if argument && strings.HasPrefix(value, " ") {
						continue
					}
					fixture := sourceGateMakeFixture()
					witness := filepath.Join(fixture.root, "worker-setting-was-executed")
					literal := strings.ReplaceAll(value, "WITNESS", witness)
					script, environment := "make go-runtime-source-check", []string{setting + "=" + literal}
					if argument {
						// The shell expands only a quoted environment operand; Make receives literal argv.
						script = "make go-runtime-source-check \"$SOURCE_GATE_LITERAL_SETTING\""
						environment = []string{"SOURCE_GATE_LITERAL_SETTING=" + setting + "=" + literal}
					}
					status, calls, quality := sourceGateRun(fixture, script, environment)
					Expect(status).NotTo(Equal(0), "invalid setting %s=%q must be refused", setting, literal)
					Expect(calls).To(HaveLen(1), "only the real private helper may execute while validating malformed settings")
					Expect(calls[0].Group).To(Equal("worker-plan"))
					Expect(calls[0].Args).To(Equal([]string{"run", "-mod=readonly", "./internal/qualification/cmd/worker-count"}), "literal values cross the environment, never executable shell operands")
					Expect(quality).To(BeEmpty())
					_, err := os.Lstat(witness)
					Expect(os.IsNotExist(err)).To(BeTrue(), "Make must not expand $(shell ...) before the helper refuses it")
				}
			}
		}
	})

	// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:529
	// per docs/adr/0098-whole-installation-upgrade-and-rollback.md:535
	DescribeTable("refuses an invalid explicit selection before any test process", func(group string) {
		fixture := sourceGateMakeFixture()
		status, calls, _ := sourceGateRun(fixture, "make go-runtime-source-check", []string{"GO_RUNTIME_TEST_GROUP=" + group})
		Expect(status).NotTo(Equal(0))
		Expect(calls).To(BeEmpty(), "invalid group must be refused before invoking even the Go worker-plan helper")
		Expect(sourceGateTests(calls)).To(BeEmpty(), "invalid group cannot become any scheduled qualification work")
	}, Entry("unknown group", "unrecognized"), Entry("explicit empty group", ""))
})

// Preserve an absent shell separately from an explicit empty override.
// per docs/adr/0149-compiler-provenance-and-security-patches.md:210
type sourceGateWorkflowStep struct {
	ID    string            `yaml:"id"`
	If    string            `yaml:"if"`
	Name  string            `yaml:"name"`
	Uses  string            `yaml:"uses"`
	With  map[string]any    `yaml:"with"`
	Run   string            `yaml:"run"`
	Shell *string           `yaml:"shell"`
	Env   map[string]string `yaml:"env"`
}

type sourceGateWorkflowJob struct {
	Name     string `yaml:"name"`
	RunsOn   string `yaml:"runs-on"`
	Timeout  int    `yaml:"timeout-minutes"`
	Needs    any    `yaml:"needs"`
	Strategy struct {
		FailFast *bool `yaml:"fail-fast"`
		Matrix   struct {
			OS      []string         `yaml:"os"`
			Group   []string         `yaml:"group"`
			Include []map[string]any `yaml:"include"`
			Exclude []map[string]any `yaml:"exclude"`
		} `yaml:"matrix"`
	} `yaml:"strategy"`
	Steps []sourceGateWorkflowStep `yaml:"steps"`
	Env   map[string]string        `yaml:"env"`
}

// Exercise the hosted step against the actual fixture manifests and a recording Go.
// per docs/DECISION_LOG.md:9233
func sourceGateAssertHistoricalModules(step sourceGateWorkflowStep) {
	GinkgoHelper()
	shell := "bash"
	Expect(step.Shell).To(Equal(&shell))
	Expect(step.Env).To(HaveKeyWithValue("QUALIFICATION_GROUP", "${{ matrix.group }}"))
	groups := map[string][]string{
		"base-acceptance":   {historicalDispatcherRevision},
		"historical-recipe": {recipeRC3Revision, minimalInventoryPredecessor, minimalInventoryGeneration},
		"ci-migration":      {ciMigrationPredecessorRevision, installedReviewPredecessorRevision},
	}
	conditions := []string{}
	for group, revisions := range groups {
		conditions = append(conditions, "matrix.group == '"+group+"'")
		expected := map[[2]string]bool{}
		for _, revision := range revisions {
			var pair [2]string
			for i, name := range []string{"go.mod", "go.sum"} {
				body := imageGit("..", "show", revision+":"+name)
				pair[i] = fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
			}
			expected[pair] = true
		}
		fixture := sourceGateMakeFixture()
		scratch := GinkgoT().TempDir()
		trace := filepath.Join(fixture.root, "historical-git.trace")
		status, calls, _ := sourceGateRun(fixture, "set -eo pipefail\n"+step.Run, []string{"RUNNER_TEMP=" + scratch, "QUALIFICATION_GROUP=" + group, "GIT_TRACE=" + trace})
		Expect(status).To(BeZero(), group)
		// Several genuine predecessors have identical locks. Confirm each selected
		// revision supplied its objects even when the digest pair is shared.
		gitCalls, err := os.ReadFile(trace)
		Expect(err).NotTo(HaveOccurred())
		for _, revision := range revisions {
			Expect(string(gitCalls)).To(ContainSubstring(revision + ":go.mod"))
			Expect(string(gitCalls)).To(ContainSubstring(revision + ":go.sum"))
		}
		seen := map[[2]string]bool{}
		for _, call := range calls {
			Expect(call.Args).To(HaveLen(4))
			Expect(call.Args).To(Equal([]string{"-C", call.Args[1], "mod", "download"}))
			Expect(call.Toolchain).To(Equal("local"))
			relative, err := filepath.Rel(scratch, call.Args[1])
			Expect(err).NotTo(HaveOccurred())
			Expect(filepath.IsLocal(relative) && relative != ".").To(BeTrue(), "locks must use private runner scratch: %q", call.Args[1])
			seen[call.Locks] = true
		}
		Expect(seen).To(Equal(expected), "locked module pairs for %s", group)
	}
	Expect(strings.Split(step.If, " || ")).To(ConsistOf(conditions))
	for _, failure := range []string{"missing lock", "download", "go.mod", "go.sum"} {
		fixture := sourceGateMakeFixture()
		scratch := GinkgoT().TempDir()
		env := []string{"RUNNER_TEMP=" + scratch, "QUALIFICATION_GROUP=ci-migration"}
		firstDownload := 1
		switch failure {
		case "missing lock":
			writeFixture(filepath.Join(fixture.root, "tools", "git"), []byte("#!/bin/sh\nexit 47\n"), 0700)
			firstDownload = 0
		case "download":
			env = append(env, "SOURCE_GATE_FAIL_GROUP=module-setup")
		default:
			env = append(env, "SOURCE_GATE_MUTATE_LOCK="+failure)
		}
		status, calls, _ := sourceGateRun(fixture, "set -eo pipefail\n"+step.Run, env)
		Expect(calls).To(HaveLen(firstDownload), "stop before any subsequent download after %s", failure)
		Expect(status).NotTo(BeZero(), "historical setup must reject %s", failure)
	}
}

var _ = Describe("Go source qualification workflow partition", func() {
	// per docs/adr/0151-reliable-ci-qualification.md:35
	// per docs/adr/0151-reliable-ci-qualification.md:79
	// per docs/adr/0151-reliable-ci-qualification.md:85
	// per docs/adr/0151-reliable-ci-qualification.md:98
	// per docs/adr/0151-reliable-ci-qualification.md:219
	// per docs/adr/0157-go-compiler-security-patch.md:7
	// per docs/adr/0157-go-compiler-security-patch.md:10
	It("preserves OS check names and pinned setup while scheduling qualification groups independently on both platforms", func() {
		baselineCommand := exec.Command("git", "show", sourceGateBaselineCommit+":.github/workflows/go-runtime.yml") // #nosec G204 -- immutable independently identified workflow.
		baselineCommand.Dir = ".."
		baselineBytes, err := baselineCommand.Output()
		Expect(err).NotTo(HaveOccurred())
		candidateBytes, err := os.ReadFile("../.github/workflows/go-runtime.yml")
		Expect(err).NotTo(HaveOccurred())
		var baseline, candidate struct {
			Jobs map[string]sourceGateWorkflowJob `yaml:"jobs"`
		}
		Expect(yaml.Unmarshal(baselineBytes, &baseline)).To(Succeed())
		Expect(yaml.Unmarshal(candidateBytes, &candidate)).To(Succeed())
		// per docs/adr/0101-go-release-handoff.md:608
		for _, path := range []string{"../.github/workflows/go-runtime.yml", "../.github/workflows/runtime-bundles.yml"} {
			body, err := os.ReadFile(path)
			Expect(err).NotTo(HaveOccurred())
			var workflow struct {
				Concurrency struct {
					Group  string `yaml:"group"`
					Cancel string `yaml:"cancel-in-progress"`
				} `yaml:"concurrency"`
			}
			Expect(yaml.Unmarshal(body, &workflow)).To(Succeed())
			Expect(workflow.Concurrency.Group).To(Equal("${{ github.workflow }}-${{ github.event_name == 'pull_request' && github.ref || github.run_id }}"))
			Expect(workflow.Concurrency.Cancel).To(Equal("${{ github.event_name == 'pull_request' }}"))
		}
		original := baseline.Jobs["go-runtime"]
		Expect(candidate.Jobs).To(HaveLen(2))
		Expect(candidate.Jobs).To(HaveKey("go-runtime"))
		Expect(candidate.Jobs).To(HaveKey("go-runtime-installation"))
		Expect(original.Steps[0].Uses).To(Equal("actions/checkout@v7.0.1"))
		Expect(original.Steps[1].Uses).To(Equal("actions/setup-go@v7.0.0"))
		original.Steps[0].Uses = "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1"
		original.Steps[1].Uses = "actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e"
		original.Steps[1].With["go-version"] = "1.27.5"
		original.Steps[1].With["cache-dependency-path"] = "go.sum\ntools/security/go.sum\n"
		cachePin := "55cc8345863c7cc4c66a329aec7e433d2d1c52a9"
		imageKey := "factory-prepared-v1-${{ github.run_id }}-${{ github.sha }}-${{ runner.os }}-${{ runner.arch }}-go1.27.5-race-${{ hashFiles('go.mod', 'go.sum') }}"
		imagePaths := "acceptance/qualification.test\n.factory/qualification/prepared-v1/ginkgo\n.factory/qualification/prepared-v1/receipt.json\n"
		qualityKey := "factory-quality-v2-${{ runner.os }}-${{ runner.arch }}-go1.27.5-golangci-v2.14.0-govuln-v1.7.0-${{ hashFiles('tools/security/go.mod', 'tools/security/go.sum') }}"
		groups := []string{"base-acceptance", "installation", "release-handoff", "release-retention", "release-ci", "initialized-ci", "ci-migration", "historical-recipe", "local-init", "local-upgrade", "local-upgrade-predecessor", "local-upgrade-go", "local-recovery", "default-init", "default-upgrade", "source-entrypoints"}
		for identifier, job := range candidate.Jobs {
			producer := identifier == "go-runtime"
			Expect(job.RunsOn).To(Equal(original.RunsOn))
			Expect(job.Timeout).To(Equal(30))
			Expect(job.Strategy.FailFast).To(Equal(original.Strategy.FailFast))
			Expect(job.Strategy.Matrix.OS).To(Equal(original.Strategy.Matrix.OS))
			Expect(job.Strategy.Matrix.Include).To(BeEmpty())
			Expect(job.Strategy.Matrix.Exclude).To(BeEmpty())
			if producer {
				Expect(job.Name).To(Equal(original.Name))
				Expect(job.Needs).To(BeNil())
				Expect(job.Strategy.Matrix.Group).To(BeEmpty())
			} else {
				Expect(job.Name).To(Equal("go-runtime-${{ matrix.group }} (${{ matrix.os }})"))
				Expect(job.Needs).To(Equal("go-runtime"))
				Expect(job.Strategy.Matrix.Group).To(ConsistOf(groups))
			}
			Expect(job.Env).To(HaveKeyWithValue("GO_RUNTIME_TEST_MAX_PROCS", "${{ vars.GO_RUNTIME_TEST_MAX_PROCS || '4' }}"))
			Expect(job.Env).To(HaveKeyWithValue("GO_RUNTIME_REVISION", "${{ github.sha }}"))
			Expect(job.Env).To(HaveKeyWithValue("GO_RUNTIME_RUN_ID", "${{ github.run_id }}"))
			if producer {
				Expect(job.Env).To(HaveKeyWithValue("GO_RUNTIME_PRODUCER_ATTEMPT", "${{ github.run_attempt }}"))
			}
			byName := map[string]sourceGateWorkflowStep{}
			positions := map[string]int{}
			for index, step := range job.Steps {
				if step.Name == "" {
					continue
				}
				Expect(byName).NotTo(HaveKey(step.Name), "duplicate workflow step %q", step.Name)
				byName[step.Name] = step
				positions[step.Name] = index
			}
			Expect(job.Steps[0]).To(Equal(original.Steps[0]))
			currentIndex := 1
			if !producer {
				for _, fixtureCompiler := range []struct{ name, condition, version, variable string }{
					{"historical fixture compiler", "matrix.group == 'historical-recipe' || matrix.group == 'ci-migration'", "1.27.3", "FACTORY_HISTORICAL_GO"},
					{"review predecessor compiler", "matrix.group == 'ci-migration'", "1.27.4", "FACTORY_REVIEW_PREDECESSOR_GO"},
				} {
					historical := byName["Set up the "+fixtureCompiler.name]
					capture := byName["Retain the "+fixtureCompiler.name+" path"]
					Expect(historical).To(Equal(sourceGateWorkflowStep{Name: "Set up the " + fixtureCompiler.name, If: fixtureCompiler.condition, Uses: "actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e", With: map[string]any{"go-version": fixtureCompiler.version, "cache": false}, Env: map[string]string{"GOTOOLCHAIN": "local", "GOENV": "off"}}))
					Expect(capture.If).To(Equal(historical.If))
					Expect(capture.Shell).To(HaveValue(Equal("bash")))
					Expect(capture.Env).To(Equal(map[string]string{"FIXTURE_COMPILER_ENV": fixtureCompiler.variable}))
					Expect(positions[historical.Name]).To(Equal(currentIndex))
					Expect(positions[capture.Name]).To(Equal(currentIndex + 1))
					currentIndex += 2
					for _, relative := range []bool{false, true} {
						fixture := sourceGateMakeFixture()
						envFile := filepath.Join(fixture.root, "github-env")
						diagnostic := filepath.Join(fixture.root, "capture.stderr")
						environment := []string{"GITHUB_ENV=" + envFile, "CAPTURE_STDERR=" + diagnostic, "FIXTURE_COMPILER_ENV=" + capture.Env["FIXTURE_COMPILER_ENV"]}
						if relative {
							environment = append(environment, "PATH=tools:/usr/bin:/bin")
						}
						status, calls, _ := sourceGateRun(fixture, "(\n"+capture.Run+"\n) 2>\"$CAPTURE_STDERR\"", environment)
						Expect(calls).To(BeEmpty())
						if relative {
							Expect(status).NotTo(BeZero())
							output, err := os.ReadFile(diagnostic)
							Expect(err).NotTo(HaveOccurred())
							Expect(string(output)).To(ContainSubstring(fixtureCompiler.variable))
							_, err = os.Lstat(envFile)
							Expect(os.IsNotExist(err)).To(BeTrue())
						} else {
							Expect(status).To(BeZero())
							Expect(os.ReadFile(envFile)).To(Equal([]byte(fixtureCompiler.variable + "=" + filepath.Join(fixture.root, "tools/go") + "\n")))
						}
					}
				}
			}
			Expect(job.Steps[currentIndex:currentIndex+3]).To(Equal(original.Steps[1:4]), "current Go and actual Python qualification remain unchanged")
			var imageCache, qualityCache, pathStep, install, artifact sourceGateWorkflowStep
			for _, step := range job.Steps {
				switch {
				case strings.HasPrefix(step.Uses, "actions/cache/save@"), strings.HasPrefix(step.Uses, "actions/cache/restore@"):
					Expect(imageCache.Uses).To(BeEmpty())
					imageCache = step
				case strings.HasPrefix(step.Uses, "actions/cache@"):
					Expect(qualityCache.Uses).To(BeEmpty())
					qualityCache = step
				case strings.Contains(step.Run, "$GITHUB_PATH"):
					Expect(pathStep.Run).To(BeEmpty())
					pathStep = step
				case step.Name == "Install pinned quality tools":
					install = step
				case strings.HasPrefix(step.Uses, "actions/upload-artifact@"):
					Expect(artifact.Uses).To(BeEmpty())
					artifact = step
				}
			}
			Expect(imageCache.With["key"]).To(Equal(imageKey))
			Expect(imageCache.With["path"]).To(Equal(imagePaths))
			Expect(imageCache.With).NotTo(HaveKey("restore-keys"))
			Expect(imageCache.With["key"]).NotTo(ContainSubstring("run_attempt"))
			Expect(imageCache.With["key"]).NotTo(ContainSubstring("head.sha"))
			Expect(artifact.Uses).To(Equal("actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9"))
			Expect(artifact.If).To(Equal("always()"))
			Expect(artifact).To(Equal(job.Steps[len(job.Steps)-1]))
			Expect(artifact.With["retention-days"]).To(Equal(7))
			Expect(artifact.With["if-no-files-found"]).To(Equal("warn"))
			if producer {
				runner := byName["Qualify packages and prepare race acceptance"]
				Expect(runner.Run).To(ContainSubstring("make go-runtime-ci-prepare"))
				Expect(runner.If).To(BeEmpty())
				Expect(runner.Run).To(ContainSubstring("GO_RUNTIME_TEST_TIMEOUT=25m"))
				Expect(imageCache.Uses).To(Equal("actions/cache/save@" + cachePin))
				Expect(imageCache.With).To(HaveLen(2))
				Expect(positions[imageCache.Name]).To(BeNumerically(">", positions[runner.Name]))
				Expect(imageCache.If).To(Or(BeEmpty(), Equal("success()")))
				Expect(qualityCache.Uses).To(Equal("actions/cache@" + cachePin))
				Expect(qualityCache.ID).To(Equal("quality-tools"))
				Expect(qualityCache.If).To(BeEmpty())
				Expect(qualityCache.With).To(Equal(map[string]any{"path": "${{ runner.temp }}/factory-quality-tools", "key": qualityKey}))
				Expect(pathStep.If).To(BeEmpty())
				Expect(install.If).To(Equal("steps.quality-tools.outputs.cache-hit != 'true'"))
				Expect(install.Env).To(Equal(map[string]string{"GOBIN": "${{ runner.temp }}/factory-quality-tools"}))
				Expect(artifact.With["name"]).To(Equal("go-runtime-preparation-${{ runner.os }}-${{ runner.arch }}"))
				Expect(artifact.With["include-hidden-files"]).To(Equal(true))
				Expect(artifact.With["path"]).To(Equal(".factory/qualification/prepared-v1/prepare.log\n.factory/qualification/prepared-v1/receipt.json\n"))
				for _, warm := range []bool{false, true} {
					fixture := sourceGateMakeFixture()
					toolDirectory := filepath.Join(fixture.root, "factory-quality-tools")
					pathFile := filepath.Join(fixture.root, "github-path")
					expand := func(value string) string {
						value = strings.ReplaceAll(value, "${{ runner.temp }}", fixture.root)
						return strings.ReplaceAll(value, "${{ vars.GO_RUNTIME_TEST_MAX_PROCS || '4' }}", "4")
					}
					environment := []string{"RUNNER_TEMP=" + fixture.root, "GITHUB_PATH=" + pathFile, "GO_RUNTIME_REVISION=" + strings.Repeat("a", 40), "GO_RUNTIME_RUN_ID=12345", "GO_RUNTIME_PRODUCER_ATTEMPT=1"}
					for key, value := range job.Env {
						if key != "GO_RUNTIME_REVISION" && key != "GO_RUNTIME_RUN_ID" && key != "GO_RUNTIME_PRODUCER_ATTEMPT" {
							environment = append(environment, key+"="+expand(value))
						}
					}
					status, _, _ := sourceGateRun(fixture, pathStep.Run, environment)
					Expect(status).To(BeZero())
					Expect(os.ReadFile(pathFile)).To(Equal([]byte(toolDirectory + "\n")))
					if warm {
						for _, name := range []string{"golangci-lint", "gosec", "govulncheck"} {
							writeFixture(filepath.Join(toolDirectory, name), []byte("#!/bin/sh\nprintf '%s\\n' 'cached:"+name+"' >> \"$SOURCE_GATE_QUALITY_LOG\"\n"), 0700)
						}
					} else {
						installEnv := append(append([]string{}, environment...), "GOBIN="+toolDirectory)
						status, _, _ = sourceGateRun(fixture, install.Run, installEnv)
						Expect(status).To(BeZero())
					}
					environment = append(environment, "PATH="+toolDirectory+":"+filepath.Join(fixture.root, "tools")+":"+os.Getenv("PATH"))
					status, calls, quality := sourceGateRun(fixture, expand(runner.Run), environment)
					Expect(status).To(BeZero())
					sourceGateAssertInternal(calls, true)
					Expect(sourceGateTests(calls)).To(BeEmpty())
					Expect(quality).To(ContainElements("gofmt", "dialect", "cached:golangci-lint", "cached:gosec", "cached:govulncheck"))
					installations := [][]string{}
					preparations := 0
					for _, call := range calls {
						if len(call.Args) > 0 && (call.Args[0] == "install" || call.Args[0] == "-C") {
							installations = append(installations, call.Args)
						}
						if call.Group == "prepared-prepare" {
							preparations++
						}
					}
					Expect(preparations).To(Equal(1))
					if warm {
						Expect(installations).To(BeEmpty())
					} else {
						Expect(installations).To(Equal([][]string{{"install", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0"}, {"-C", "tools/security", "install", "-mod=readonly", "github.com/securego/gosec/v2/cmd/gosec"}, {"install", "golang.org/x/vuln/cmd/govulncheck@v1.7.0"}}))
					}
				}
			} else {
				Expect(qualityCache.Uses).To(BeEmpty())
				Expect(pathStep.Run).To(BeEmpty())
				Expect(install.Run).To(BeEmpty())
				runner := byName["Run prepared acceptance qualification"]
				Expect(runner.Run).To(ContainSubstring("make go-runtime-ci-acceptance"))
				Expect(runner.Run).To(ContainSubstring("GO_RUNTIME_TEST_GROUP=${{ matrix.group }}"))
				Expect(runner.Run).To(ContainSubstring("GO_RUNTIME_TEST_TIMEOUT=25m"))
				Expect(runner.If).To(BeEmpty())
				Expect(imageCache.Uses).To(Equal("actions/cache/restore@" + cachePin))
				Expect(imageCache.ID).To(Equal("prepared-suite"))
				Expect(imageCache.With).To(HaveLen(3))
				Expect(imageCache.With["fail-on-cache-miss"]).To(Equal(true))
				Expect(imageCache.If).To(BeEmpty())
				exact := byName["Require exact prepared suite cache"]
				Expect(exact.Run).NotTo(BeEmpty())
				Expect(exact.If).To(BeEmpty())
				Expect(exact.Env).To(Equal(map[string]string{"CACHE_HIT": "${{ steps.prepared-suite.outputs.cache-hit }}"}))
				Expect(positions[imageCache.Name]).To(BeNumerically("<", positions[exact.Name]))
				Expect(positions[exact.Name]).To(BeNumerically("<", positions[runner.Name]))
				module := byName["Provision locked modules for source workflow qualification"]
				Expect(module).To(Equal(sourceGateWorkflowStep{Name: "Provision locked modules for source workflow qualification", If: "matrix.group == 'source-entrypoints'", Run: "GOTOOLCHAIN=local go mod download\ngit diff --exit-code -- go.mod go.sum\n"}))
				Expect(positions[module.Name]).To(BeNumerically("<", positions[runner.Name]))
				historicalModules := byName["Provision locked modules for historical fixtures"]
				Expect(historicalModules.Run).NotTo(BeEmpty(), "immutable historical builds must have their own module locks available on cold CI")
				Expect(positions[historicalModules.Name]).To(Equal(positions[runner.Name] - 1))
				sourceGateAssertHistoricalModules(historicalModules)
				Expect(artifact.With).To(Equal(map[string]any{"name": "go-runtime-${{ matrix.group }}-${{ runner.os }}-${{ runner.arch }}", "path": "${{ runner.temp }}/factory-go-reports/", "if-no-files-found": "warn", "retention-days": 7}))
				for _, hit := range []string{"true", "false", ""} {
					fixture := sourceGateMakeFixture()
					script := "set -e\n" + exact.Run + "\n" + strings.ReplaceAll(runner.Run, "${{ matrix.group }}", "installation")
					environment := []string{"CACHE_HIT=" + hit, "RUNNER_TEMP=" + fixture.root, "GO_RUNTIME_REVISION=" + strings.Repeat("a", 40), "GO_RUNTIME_RUN_ID=12345", "GITHUB_RUN_ATTEMPT=2"}
					status, calls, quality := sourceGateRun(fixture, script, environment)
					Expect(quality).To(BeEmpty())
					if hit == "true" {
						Expect(status).To(BeZero())
						tests := sourceGateTests(calls)
						Expect(tests).To(HaveLen(1))
						Expect(tests[0].Prepared).To(BeTrue())
						Expect(sourceGateOperand(tests[0].Args, "--procs")).To(Equal("1"))
						Expect(tests[0].Selected).To(ConsistOf(sourceGateExpected("installation")))
					} else {
						Expect(status).NotTo(BeZero())
						Expect(calls).To(BeEmpty(), "partial or missing cache cannot compile, verify or execute any cached program")
					}
				}
				// The repository variable must reach a nonserial prepared runner,
				// not merely an installation group that is always forced to one.
				// per docs/adr/0151-reliable-ci-qualification.md:42
				limited := sourceGateMakeFixture()
				capExpression := strings.ReplaceAll(job.Env["GO_RUNTIME_TEST_MAX_PROCS"], "${{ vars.GO_RUNTIME_TEST_MAX_PROCS || '4' }}", "1")
				status, calls, quality := sourceGateRun(limited, strings.ReplaceAll(runner.Run, "${{ matrix.group }}", "base-acceptance"), []string{"GO_RUNTIME_TEST_MAX_PROCS=" + capExpression, "RUNNER_TEMP=" + limited.root, "GO_RUNTIME_REVISION=" + strings.Repeat("a", 40), "GO_RUNTIME_RUN_ID=12345"})
				Expect(status).To(BeZero())
				Expect(quality).To(BeEmpty())
				sourceGateAssertWorkerPlan(calls, "auto", "1")
				tests := sourceGateTests(calls)
				Expect(tests).To(HaveLen(1))
				Expect(tests[0].Prepared).To(BeTrue())
				Expect(sourceGateOperand(tests[0].Args, "--procs")).To(Equal("1"))
				Expect(tests[0].Selected).To(ConsistOf(sourceGateExpected("base")))
				for _, refusal := range []string{"download", "go.mod", "go.sum"} {
					fixture := sourceGateMakeFixture()
					environment := []string{"SOURCE_GATE_MUTATE_LOCK=" + refusal}
					if refusal == "download" {
						environment = []string{"SOURCE_GATE_FAIL_GROUP=module-setup"}
					}
					status, calls, quality := sourceGateRun(fixture, "set -e\n"+module.Run+strings.ReplaceAll(runner.Run, "${{ matrix.group }}", "source-entrypoints"), environment)
					Expect(status).NotTo(BeZero())
					Expect(calls).To(HaveLen(1))
					Expect(calls[0].Args).To(Equal([]string{"mod", "download"}))
					Expect(calls[0].Toolchain).To(Equal("local"))
					Expect(quality).To(BeEmpty())
				}
			}
		}
	})
})
