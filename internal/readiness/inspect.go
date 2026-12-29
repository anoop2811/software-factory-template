// Package readiness inspects checkout metadata without running project code.
// specs/006-project-readiness.md:82
package readiness

import (
	"context"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const (
	maxFile         = 1 << 20
	maxDepth        = 12
	testEntries     = 20_000
	workflowEntries = 512
)

var (
	testName     = regexp.MustCompile(`(_test\.go|\.(test|spec)\.[jt]sx?|(Tests?|IT|ITCase)\.java)$`)
	workflowName = regexp.MustCompile(`\.ya?ml$`)
	errRoot      = errors.New("run at a Git root with a local .git directory (linked worktrees are unsupported)")
)

// ValidateRoot checks admission before serving without running a second scan.
// specs/006-project-readiness.md:100
func ValidateRoot(ctx context.Context) error {
	dir, err := openRoot(ctx)
	if err != nil {
		return err
	}
	_ = dir.Close()
	return nil
}

func openRoot(ctx context.Context) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir, err := os.Open(".")
	if err != nil {
		return nil, errors.New("cannot open the current directory for inspection")
	}
	if !ordinaryCheckout(ctx, dir) {
		_ = dir.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errRoot
	}
	return dir, nil
}

// Inspect returns partial observations on scan limits, but no report on interruption.
// specs/006-project-readiness.md:121
func Inspect(ctx context.Context) (Report, error) {
	dir, err := openRoot(ctx)
	if err != nil {
		return Report{}, err
	}
	defer dir.Close()
	scan, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	report := collect(scan, dir)
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	return report, nil
}

func collect(scan context.Context, dir *os.File) Report {
	var findings []Finding
	for _, item := range []struct{ id, category, label, path string }{
		{"go", "Project", "go.mod", "go.mod"},
		{"node", "Project", "package.json", "package.json"},
		{"typescript", "Project", "tsconfig.json", "tsconfig.json"},
		{"java", "Project", "pom.xml", "pom.xml"},
		{"factory-launcher", "Factory", "Factory launcher", "factory"},
		{"factory-config", "Factory", "Factory configuration", "factory.yaml"},
		{"factory-version", "Factory", "Factory version pin", ".factory-version"},
		{"factory-record", "Factory", "Local installation record", ".factory/installation.current"},
		{"factory-legacy", "Factory", "Legacy Factory configuration", "factory.config"},
		{"codex", "Clients", "Codex settings", ".codex/config.toml"},
		{"claude-code", "Clients", "Claude Code settings", ".claude/settings.json"},
		{"opencode", "Clients", "OpenCode settings", "opencode.json"},
	} {
		findings = append(findings, Finding{item.id, item.category, item.label, item.path, marker(scan, dir, item.path)})
	}
	ci := workflows(scan, dir)
	tests := search{ctx: scan, remaining: testEntries, tests: true}
	findings = append(findings, Finding{"tests", "Tests", "Test files", "Conventional test filenames", tests.find(dir, 0)},
		Finding{"github-actions", "CI", "GitHub Actions workflows", ".github/workflows", ci})
	return summarize(findings)
}

// Descend a single component at a time. Never resolve a repository-provided
// path via the working directory or open a candidate file for reading.
func child(ctx context.Context, dir *os.File, name string) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

func metadata(ctx context.Context, dir *os.File, name string) (unix.Stat_t, error) {
	var stat unix.Stat_t
	if err := ctx.Err(); err != nil {
		return stat, err
	}
	err := unix.Fstatat(int(dir.Fd()), name, &stat, unix.AT_SYMLINK_NOFOLLOW)
	return stat, err
}

func ordinaryCheckout(ctx context.Context, dir *os.File) bool {
	git, err := child(ctx, dir, ".git")
	if err != nil {
		return false
	}
	defer git.Close()
	for _, name := range []string{"HEAD", "objects", "refs"} {
		want := uint32(unix.S_IFDIR)
		if name == "HEAD" {
			want = unix.S_IFREG
		}
		stat, err := metadata(ctx, git, name)
		if err != nil || uint32(stat.Mode)&unix.S_IFMT != want {
			return false
		}
	}
	return true
}

func marker(ctx context.Context, dir *os.File, name string) Observation {
	if parent, leaf, nested := strings.Cut(name, "/"); nested {
		sub, observation := projectChild(ctx, dir, parent)
		if sub == nil {
			return observation
		}
		defer sub.Close()
		return marker(ctx, sub, leaf)
	}
	stat, err := metadata(ctx, dir, name)
	if err != nil {
		return unavailable(err)
	}
	return candidate(ctx, dir, name, stat)
}

func candidate(ctx context.Context, dir *os.File, name string, stat unix.Stat_t) Observation {
	if stat.Mode&unix.S_IFMT != unix.S_IFREG {
		return unknown("linked or non-regular entry")
	}
	if stat.Size > maxFile {
		return unknown("file exceeds 1 MiB")
	}
	if ctx.Err() != nil {
		return unknown("time limit")
	}
	// Treat mode 000 as unreadable even for a privileged caller. The access
	// check also covers permissions for the current user and filesystem ACLs.
	if stat.Mode&0444 == 0 || unix.Faccessat(int(dir.Fd()), name, unix.R_OK, unix.AT_SYMLINK_NOFOLLOW) != nil {
		return unknown("unreadable file")
	}
	return present()
}

func unavailable(err error) Observation {
	if errors.Is(err, unix.ENOENT) {
		return absent()
	}
	return probeFailure(err, "linked or inaccessible path")
}

// Interrupted probes must retain the stopping reason even mid-descent.
func probeFailure(err error, reason string) Observation {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return unknown("time limit")
	}
	return unknown(reason)
}

// Direct probes and workflow discovery must respect the same checkout boundary.
func projectChild(ctx context.Context, dir *os.File, name string) (*os.File, Observation) {
	next, err := child(ctx, dir, name)
	if err != nil {
		return nil, unavailable(err)
	}
	nested, err := nestedCheckout(ctx, next)
	if err != nil || nested {
		_ = next.Close()
		if err != nil {
			return nil, probeFailure(err, "inaccessible directory")
		}
		return nil, unknown("nested Git checkout")
	}
	return next, present()
}

func workflows(ctx context.Context, dir *os.File) Observation {
	for _, name := range []string{".github", "workflows"} {
		next, observation := projectChild(ctx, dir, name)
		if next == nil {
			return observation
		}
		defer next.Close()
		dir = next
	}
	s := search{ctx: ctx, remaining: workflowEntries}
	return s.find(dir, 0)
}

func nestedCheckout(ctx context.Context, dir *os.File) (bool, error) {
	stat, err := metadata(ctx, dir, ".git")
	if errors.Is(err, unix.ENOENT) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	switch stat.Mode & unix.S_IFMT {
	case unix.S_IFDIR, unix.S_IFREG:
		return true, nil
	}
	return false, errors.New("unsupported Git marker")
}

type search struct {
	ctx       context.Context
	remaining int
	tests     bool
}

// Tie-break on the fixed reason labels, never the order returned by the filesystem.
func mergeUnknown(current, next Observation) Observation {
	if next.Status == Unknown && (current.Status != Unknown || next.Reason < current.Reason) {
		return next
	}
	return current
}

// Readdirnames batches bound memory even in a single very wide directory.
func (s *search) find(dir *os.File, depth int) Observation {
	result := absent()
	for {
		if s.ctx.Err() != nil {
			return unknown("time limit")
		}
		names, err := dir.Readdirnames(min(64, s.remaining+1))
		if s.ctx.Err() != nil {
			return unknown("time limit")
		}
		for _, name := range names {
			if s.ctx.Err() != nil {
				return unknown("time limit")
			}
			if s.remaining == 0 {
				return unknown("entry limit")
			}
			s.remaining--
			o := s.inspect(dir, name, depth)
			if o.Status == Present || o.Reason == "entry limit" || o.Reason == "time limit" {
				return o
			}
			result = mergeUnknown(result, o)
		}
		if errors.Is(err, io.EOF) {
			return result
		}
		if err != nil {
			return unknown("unreadable directory")
		}
	}
}

func (s *search) inspect(dir *os.File, name string, depth int) Observation {
	ctx := s.ctx
	if !s.tests && !workflowName.MatchString(name) {
		return absent()
	}
	stat, err := metadata(ctx, dir, name)
	if err != nil {
		return probeFailure(err, "inaccessible entry")
	}
	switch stat.Mode & unix.S_IFMT {
	case unix.S_IFREG:
		if !s.tests || testName.MatchString(name) {
			return candidate(ctx, dir, name, stat)
		}
		return absent()
	case unix.S_IFDIR:
		if !s.tests {
			return absent()
		}
		switch name {
		case ".git", ".factory", "node_modules", "vendor", "target", "build", "dist", "coverage":
			return absent()
		}
		if depth >= maxDepth {
			return unknown("depth limit")
		}
		next, err := child(ctx, dir, name)
		if err != nil {
			return probeFailure(err, "inaccessible directory")
		}
		defer next.Close()
		nested, err := nestedCheckout(ctx, next)
		if err != nil {
			return probeFailure(err, "inaccessible directory")
		}
		if nested {
			return absent()
		}
		return s.find(next, depth+1)
	default:
		return unknown("linked or non-regular entry")
	}
}
