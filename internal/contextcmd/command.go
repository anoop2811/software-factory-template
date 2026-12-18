// Package contextcmd previews local task material without invoking a harness.
package contextcmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/anoop2811/software-factory-template/internal/output"
	"github.com/anoop2811/software-factory-template/internal/taskcontext"
	"github.com/spf13/cobra"
)

// Decision 185. specs/003-task-context-and-skills.md:465.
const (
	defaultPayloadBytes = 32 << 10
	maxPayloadBytes     = taskcontext.MaxPayloadBytes
	fileLimit           = 1 << 20
	totalLimit          = 4 << 20
	selectionLimit      = 128
	diagnosticLimit     = 1024
)

type invalidRequest string

func (e invalidRequest) Error() string { return string(e) }

func invalid(format string, args ...any) error {
	return invalidRequest(fmt.Sprintf(format, args...))
}

func safeName(s string) string { return strconv.Quote(s) }

// Run owns the new command's arguments and exit statuses. Spec 003, §8:
// specs/003-task-context-and-skills.md:371.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	var files []string
	var requests []string
	var maxBytes int
	var asJSON bool
	root := &cobra.Command{
		Use: "context", Short: "Inspect project material for a task",
		SilenceErrors: true, SilenceUsage: true, DisableSuggestions: true,
		Args:              cobra.ArbitraryArgs,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		RunE: func(*cobra.Command, []string) error {
			return invalid("expected context preview, skills, validate or catalog")
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(append([]string{}, args...))
	cmd := &cobra.Command{
		Use: "preview (--file PATH... | --request PATH)", Short: "Preview explicit files or saved selections from this Git worktree",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return invalid("use --file PATH for each selection or --request PATH")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			var p preview
			var err error
			switch {
			case len(requests) == 0:
				p, err = previewFiles(cmd.Context(), files, maxBytes)
			case len(requests) > 1:
				return invalid("supply --request only once")
			case len(requests) == 1 && len(files) == 0 && !cmd.Flags().Changed("max-bytes"):
				p, err = previewSavedRequest(cmd.Context(), requests[0])
			default:
				return invalid("use one --request without --file or --max-bytes")
			}
			if err != nil {
				return err
			}
			var data []byte
			if asJSON {
				data, err = canonical(p)
				data = append(data, '\n')
			} else {
				data, err = p.human()
			}
			if err != nil {
				return err
			}
			return output.WriteEvent(cmd.Context(), stdout, data)
		},
	}
	cmd.Flags().StringArrayVar(&files, "file", nil, "Worktree-relative file (repeatable)")
	cmd.Flags().StringArrayVar(&requests, "request", nil, "Worktree-relative v1 JSON request (one document)")
	cmd.Flags().IntVar(&maxBytes, "max-bytes", defaultPayloadBytes, "Maximum canonical payload bytes")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Emit the v1 preview object")
	root.SetFlagErrorFunc(func(*cobra.Command, error) error {
		return invalid("invalid option or value; see context --help")
	})
	root.AddCommand(cmd, catalogProducerCommand(), catalogCommand("skills", "List skill metadata", listSkills),
		catalogCommand("validate", "Check catalog declarations and source bindings", validateCatalogs))
	err := root.ExecuteContext(ctx)
	if err == nil {
		return 0
	}
	status := 1
	var invalidInput invalidRequest
	if errors.As(err, &invalidInput) {
		status = 2
	}
	message := "factory context: " + err.Error()
	if len(message) >= diagnosticLimit {
		message = message[:diagnosticLimit-4]
		for !utf8.ValidString(message) {
			message = message[:len(message)-1]
		}
		message += "..."
	}
	_, _ = fmt.Fprintln(stderr, message)
	return status
}

func (p preview) human() ([]byte, error) {
	var out bytes.Buffer
	fmt.Fprintf(&out, "Context preview · %d payload bytes · %d omitted\nDigest %s\n", p.PayloadBytes, len(p.Omitted), p.Digest)
	switch p.SearchStatus {
	case "no_matches":
		out.WriteString("No catalog sources matched this query and scope.\n")
	case "no_admitted_matches":
		out.WriteString("No search matches were admitted.\n")
	}
	shown := make(map[int]bool)
	for _, entry := range p.Included {
		if entry.ItemIndex < 0 || entry.ItemIndex >= len(p.Payload.Items) || len(entry.Citations) == 0 {
			return nil, errors.New("incomplete context preview")
		}
		it := p.Payload.Items[entry.ItemIndex]
		label := "Source evidence"
		if it.Kind == "skill" {
			label = "Skill procedure"
		}
		for _, c := range entry.Citations {
			if it.Representation == "summary" {
				label = "Source summary"
				if c.ID != "" {
					label = "Original source for summary"
				}
			}
			fmt.Fprintf(&out, "\n%s (%s): %s", label, entry.Reason, safeName(c.Path))
			if entry.Rank != 0 {
				fmt.Fprintf(&out, " (rank %d)", entry.Rank)
			}
			if c.ID != "" {
				fmt.Fprintf(&out, " [%s]", safeName(c.ID))
			}
			if c.Lines != nil {
				fmt.Fprintf(&out, " lines %d–%d", c.Lines[0], c.Lines[1])
			}
			fmt.Fprintf(&out, "\nSHA-256 %s\n", c.SHA256)
			if c.Origin != nil {
				fmt.Fprintf(&out, "Declared origin %s revision %s\n", safeName(c.Origin.Ref), safeName(c.Origin.Revision))
			}
		}
		if shown[entry.ItemIndex] {
			continue
		}
		shown[entry.ItemIndex] = true
		for line := range strings.Lines(it.Text) {
			quoted := strconv.Quote(strings.TrimSuffix(line, "\n"))
			fmt.Fprintf(&out, "  | %s\n", quoted[1:len(quoted)-1])
		}
	}
	for _, omitted := range p.Omitted {
		fmt.Fprintf(&out, "Omitted %s (rank %d): %s\n", safeName(omitted.ID), omitted.Rank, omitted.Reason)
	}
	return out.Bytes(), nil
}
