package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"

	"github.com/anoop2811/software-factory-template/internal/bridge"
	"github.com/anoop2811/software-factory-template/internal/cli"
	"github.com/anoop2811/software-factory-template/internal/configuredcmd"
	"github.com/anoop2811/software-factory-template/internal/installation"
	"github.com/anoop2811/software-factory-template/internal/installedlayout"
	"github.com/anoop2811/software-factory-template/internal/releasecmd"
	"github.com/anoop2811/software-factory-template/internal/sourcebootstrap"
)

func main() { os.Exit(run(context.Background(), os.Args[1:])) }

// Installed admission precedes both public and private sourceable protocols.
// docs/adr/0098-whole-installation-upgrade-and-rollback.md:275.
func run(ctx context.Context, args []string) (status int) {
	executable, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "factory: executable unavailable")
		return 1
	}
	root, physical, err := installedlayout.PhysicalRoot(ctx, executable)
	if err != nil {
		fmt.Fprintln(os.Stderr, "factory: installed physical root unavailable")
		return 1
	}
	var expected []string
	var foreignOrigin string
	if len(args) > 0 && args[0] == "--installed-project" {
		if !physical || len(args) < 6 || args[5] != "--" {
			fmt.Fprintln(os.Stderr, "factory: invalid project invocation")
			return 2
		}
		if args[1] != runtime.GOOS+"/"+runtime.GOARCH {
			foreignOrigin = args[1]
		}
		expected, args = args[2:5], args[6:]
	} else if len(args) > 0 && args[0] == "--installed" {
		if !physical || len(args) < 5 || args[4] != "--" {
			fmt.Fprintln(os.Stderr, "factory: invalid installed invocation")
			return 2
		}
		expected = args[1:4]
		args = args[5:]
	}
	if physical {
		// Modern upgrade owners choose admission before retaining an ordinary SH lease.
		if len(args) > 0 && args[0] == "upgrade" && cli.UpgradeOwnsAdmission(args[1:]) && os.Getenv("FACTORY_BRIDGE_PROTOCOL") == "" {
			// Mark the physical caller without retaining SH; the transaction owns EX.
			// docs/adr/0122-default-packaged-go-upgrade.md:71.
			return cli.RunInstalled(ctx, args, root, "", "")
		}
		native := expected
		if foreignOrigin != "" {
			native = nil
		}
		selected, err := installedlayout.Open(ctx, root, native)
		if err != nil {
			fmt.Fprintln(os.Stderr, "factory: installed custody or admission unavailable")
			return installation.ErrorStatus(err)
		}
		defer func() {
			if err := selected.Close(context.WithoutCancel(ctx)); err != nil {
				fmt.Fprintln(os.Stderr, "factory: installed admission closure failed")
				status = 1
			}
		}()
		if foreignOrigin != "" && !matchesOrigin(selected.Descriptor, foreignOrigin, expected) {
			fmt.Fprintln(os.Stderr, "factory: installed project origin mismatch")
			return 1
		}
		if os.Getenv("FACTORY_BRIDGE_PROTOCOL") != "" {
			return bridge.RunInstalled(ctx, args, selected.Root)
		}
		return cli.RunInstalled(ctx, args, selected.Root, selected.Assets, selected.Descriptor.Version)
	}
	if len(expected) != 0 {
		fmt.Fprintln(os.Stderr, "factory: installed marker has no physical installation")
		return 2
	}
	// Installed admission precedes this source-only invocation lifetime.
	// docs/adr/0126-go-source-launcher-and-direct-init-upgrade.md:189.
	if len(args) > 0 && args[0] == "--source-launcher" {
		if len(args) < 2 || args[1] != "--" {
			fmt.Fprintln(os.Stderr, "factory: invalid private source invocation")
			return 2
		}
		invocation, err := sourcebootstrap.OpenInvocation(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, "factory: private source admission failed:", err)
			return 2
		}
		defer func() {
			if err := invocation.Close(context.WithoutCancel(ctx)); err != nil {
				fmt.Fprintln(os.Stderr, "factory:", err)
				if status == 0 {
					status = 1
				}
			}
		}()
		args = args[2:]
	}

	// Candidate sourceable calls use an explicit private protocol; ordinary
	// invocation retains its public dispatcher. docs/DECISION_LOG.md:1960.
	if os.Getenv("FACTORY_BRIDGE_PROTOCOL") != "" {
		return bridge.Run(ctx, args)
	}
	// Installed custody and sourceable protocols retain their existing owners.
	// docs/adr/0116-explicit-go-local-initialization.md:64.
	if releasecmd.LocalImageClaimed(args) {
		return releasecmd.RunLocalImage(ctx, args, configuredcmd.CaptureEnvironment(), os.Stdin, os.Stdout, os.Stderr)
	}
	if releasecmd.LocalUpgradeImageClaimed(args) {
		return releasecmd.RunLocalUpgradeImage(ctx, args, configuredcmd.CaptureEnvironment(), os.Stdout, os.Stderr)
	}
	return cli.Run(ctx, args)
}

// The host descriptor already validated the native executable and every asset.
// An origin pin must reproduce the exact checked launcher, including its target.
// specs/005-developer-setup.md:26.
func matchesOrigin(d installedlayout.Descriptor, target string, pin []string) bool {
	if d.Target != runtime.GOOS+"/"+runtime.GOARCH || d.Version != pin[0] || d.Revision != pin[1] {
		return false
	}
	launcher := installation.ProjectLauncher(target, pin[0], pin[1], pin[2])
	for _, asset := range d.Assets {
		if asset.Path == "factory" {
			return asset.SHA256 == fmt.Sprintf("%x", sha256.Sum256(launcher))
		}
	}
	return false
}
