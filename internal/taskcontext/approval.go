// Package taskcontext defines the bytes and identities shared by context preview
// and managed consumers. specs/003-task-context-and-skills.md:106.
package taskcontext

import (
	"errors"
	"os"
	"regexp"
)

const MaxPayloadBytes = 1 << 20

var (
	digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	ErrRead       = errors.New("cannot read the context request or its inputs")
)

// Approval carries exactly the canonical payload whose digest the user approved.
type Approval struct {
	Digest   string
	Payload  string      `json:"-"`
	Worktree os.FileInfo `json:"-"`
}

func ValidDigest(value string) bool { return len(value) == 64 && digestPattern.MatchString(value) }
