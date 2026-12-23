package releasecmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/anoop2811/software-factory-template/internal/initcmd"
	"github.com/anoop2811/software-factory-template/internal/installationfs"
	"github.com/anoop2811/software-factory-template/internal/native"
	"github.com/anoop2811/software-factory-template/internal/output"
)

const setupUsage = `Usage: factory setup

Restore the ignored runtime in an initialized Git checkout from its pinned
official release. Run the trusted global CLI at the project root with Git
and authenticated gh access. Existing files and CI configuration stay intact.
`

// RunSetup uses a trusted global CLI even when the pinned release predates setup.
// specs/005-developer-setup.md:29.
func RunSetup(ctx context.Context, args []string, environment map[string]string, stdout, stderr io.Writer) (status int) {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		if output.WriteEvent(ctx, stdout, []byte(setupUsage)) != nil {
			return 1
		}
		return 0
	}
	if len(args) != 0 {
		_ = writeDiagnostic(stderr, "factory setup: no arguments expected; run factory setup --help\n")
		return 2
	}
	fail := func(err error) int {
		_ = writeDiagnostic(stderr, "factory setup: %s\n", err)
		return 1
	}
	root, err := os.Getwd()
	if err != nil {
		return fail(err)
	}
	pin, err := readSetupPin(ctx, root)
	if err != nil {
		return fail(err)
	}
	host, err := acquire(ctx, pin.tag, environment)
	if err != nil {
		return fail(fmt.Errorf("cannot authenticate %s; check gh auth status and release access: %w", pin.tag, err))
	}
	defer func() { status = host.finish(stderr, status) }()
	if host.options.Revision != pin.revision {
		return fail(errors.New("project revision differs from the official release"))
	}
	if pin.origin == "" && !strings.HasPrefix(pin.launcher, "#!/bin/bash\n# Factory installation "+pin.tag+" "+pin.revision+" "+host.digest+"\n") {
		return fail(errors.New("launcher does not match the authenticated host release; older projects require the original platform or a team upgrade"))
	}
	origin := host
	if pin.origin != "" && pin.origin != host.options.Target {
		origin, err = acquireForTarget(ctx, pin.tag, pin.origin, withoutCache(environment), false)
		if err != nil {
			return fail(fmt.Errorf("cannot authenticate project origin: %w", err))
		}
		defer func() { status = origin.finish(stderr, status) }()
		if origin.options.Revision != pin.revision {
			return fail(errors.New("origin revision differs from the pinned project release"))
		}
	}
	if err := initcmd.PrepareDeveloper(ctx, root, origin.image, host.image, filepath.Join(host.staged, "bin/factory-runtime"), environment); err != nil {
		var ownership *native.OwnershipError
		if errors.As(err, &ownership) {
			host.retain, origin.retain = true, true
		}
		return fail(err)
	}
	message := fmt.Sprintf("factory setup: %s runtime ready for %s. In a trusted project run ./factory doctor to check your gates.\n", pin.tag, host.options.Target)
	if output.WriteEvent(ctx, stdout, []byte(message)) != nil {
		return 1
	}
	return 0
}

type setupPin struct{ tag, revision, origin, launcher string }

// Read bounded selection hints only. The authenticated projection must match
// the complete launcher and marker before any file is published.
func readSetupPin(ctx context.Context, root string) (pin setupPin, returned error) {
	tree, err := installationfs.Open(ctx, root)
	if err != nil {
		return pin, err
	}
	defer func() { returned = errors.Join(returned, tree.Close()) }()
	read := func(path string) (string, error) {
		file, err := tree.OpenFile(ctx, path, 4096)
		if err != nil {
			return "", err
		}
		_, data, err := file.Digest(ctx, 4096)
		return string(data), errors.Join(err, file.Close())
	}
	marker, err := read(".factory-version")
	if err != nil {
		return pin, errors.Join(err, errors.New("run from an initialized project root with a tracked .factory-version"))
	}
	ref, rest, _ := strings.Cut(marker, "\n")
	pin.tag, _ = strings.CutPrefix(ref, "ref=")
	pin.revision = strings.TrimSuffix(strings.TrimPrefix(rest, "commit="), "\n")
	if !supportedGoRelease(pin.tag) || !revisionPattern.MatchString(pin.revision) || marker != "ref="+pin.tag+"\ncommit="+pin.revision+"\n" {
		return pin, errors.New("expected an exact published Go release and revision in .factory-version")
	}
	launcher, err := read("factory")
	if err != nil {
		return pin, errors.Join(err, errors.New("missing or unsafe project launcher"))
	}
	pin.launcher = launcher
	if _, rest, ok := strings.Cut(launcher, " --installed-project "); ok {
		pin.origin, _, _ = strings.Cut(rest, " ")
		if !supportedTarget(pin.origin) {
			return pin, errors.New("unsupported launcher platform")
		}
	}
	return pin, tree.Check(ctx)
}
