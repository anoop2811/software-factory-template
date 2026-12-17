package contextcmd

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"slices"

	"github.com/anoop2811/software-factory-template/internal/output"
	"github.com/spf13/cobra"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
)

// specs/003-task-context-and-skills.md:203 defines the offline Markdown producer.
func catalogProducerCommand() *cobra.Command {
	var namespace string
	var level int
	group := &cobra.Command{
		Use: "catalog", Short: "Generate a local catalog from project material",
		RunE: func(*cobra.Command, []string) error { return invalid("expected context catalog markdown") },
	}
	cmd := &cobra.Command{
		Use: "markdown --namespace NAME --level N -- PATH...", Short: "Index sections under top-level Markdown headings",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !catalogID.MatchString(namespace) || level < 1 || level > 6 {
				return invalid("supply a valid --namespace and a --level from 1 to 6")
			}
			if len(args) == 0 || len(args) > catalogEntryLimit {
				return invalid("supply between 1 and %d worktree-relative Markdown paths", catalogEntryLimit)
			}
			paths, err := normalizeDistinctPaths(args, "input")
			if err != nil {
				return err
			}
			slices.Sort(paths)
			ctx := cmd.Context()
			data, err := withWorktree(ctx, func(tree *worktree) ([]byte, error) {
				return markdownCatalog(ctx, tree, namespace, level, paths)
			})
			if err != nil {
				return err
			}
			return output.WriteEvent(ctx, cmd.OutOrStdout(), data)
		},
	}
	cmd.Flags().StringVar(&namespace, "namespace", "", "Namespace for the generated catalog")
	cmd.Flags().IntVar(&level, "level", 0, "ATX heading level (1–6)")
	group.AddCommand(cmd)
	return group
}

func markdownCatalog(ctx context.Context, tree *worktree, namespace string, level int, paths []string) ([]byte, error) {
	doc := struct {
		Version   int            `json:"version"`
		Namespace string         `json:"namespace"`
		Entries   []catalogEntry `json:"entries"`
	}{1, namespace, []catalogEntry{}}
	md := parser.New()
	_, err := tree.visitSources(ctx, paths, func(file sourceFile) error {
		return appendMarkdownSections(ctx, md, file, level, &doc.Entries)
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(doc.Entries, func(a, b catalogEntry) int { return cmp.Compare(a.ID, b.ID) })
	data, err := canonical(doc)
	if err == nil && len(data) > fileLimit {
		return nil, invalid("generated catalog exceeds %d bytes; generate smaller catalogs with distinct namespaces", fileLimit)
	}
	return data, err
}

func appendMarkdownSections(ctx context.Context, md parser.Parser, file sourceFile, level int, entries *[]catalogEntry) error {
	offsets := lineOffsets(file.data)
	// CommonMark also recognizes a bare CR as a line ending. Keep byte offsets
	// aligned with the original, which remains the source of all range hashes.
	source := markdownParseBytes(file.data)
	seen := make(map[string]int)
	var active *catalogEntry
	finish := func(last int) {
		if active != nil {
			active.Lines[1] = last
			raw := file.data[offsets[active.Lines[0]-1]:offsets[last]]
			hash := fmt.Sprintf("%x", sha256.Sum256(raw))
			active.RangeSHA256 = &hash
			active = nil
		}
	}
	for node := range md.Parse(source).Children() {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, ok := node.(*ast.Heading)
		if !ok || h.Level > level {
			continue
		}
		selected := h.HeadingKind == ast.HeadingKindATX && h.Level == level
		if !selected && active == nil {
			continue
		}
		// offsets[n] is the end of line n. Find the first end after this byte.
		first, _ := slices.BinarySearch(offsets, h.Pos()+1)
		if bytes.IndexByte(source[offsets[first-1]:h.Pos()], '\n') >= 0 {
			return invalid("heading boundary inside line %d of %s; use LF or CRLF for distinct catalog lines", first, safeName(file.path))
		}
		finish(first - 1)
		if !selected {
			continue
		}
		var title string
		if parts := h.Source(); len(parts) != 0 {
			title = string(bytes.Trim(parts[0].Bytes(source), " \t\r\n\v\f"))
		}
		if title == "" {
			return invalid("empty heading at line %d of %s; give the section a title", first, safeName(file.path))
		}
		if previous, duplicate := seen[title]; duplicate {
			return invalid("duplicate heading at lines %d and %d in %s; rename one heading or give each a distinct ID in a hand-authored catalog", previous, first, safeName(file.path))
		}
		if len(*entries) >= catalogEntryLimit {
			return invalid("generated catalog exceeds %d entries", catalogEntryLimit)
		}
		seen[title] = first
		identity, err := canonical([2]string{file.path, title})
		if err != nil {
			return err
		}
		*entries = append(*entries, catalogEntry{ID: fmt.Sprintf("h-%x", sha256.Sum256(identity)),
			Kind: "source", Description: title, Path: file.path, Lines: &[2]int{first, first}})
		active = &(*entries)[len(*entries)-1]
	}
	finish(len(offsets) - 1)
	return nil
}

func markdownParseBytes(raw []byte) []byte {
	source := raw
	copied := false
	for i, c := range raw {
		if c == '\r' && (i+1 == len(raw) || raw[i+1] != '\n') {
			if !copied {
				source = bytes.Clone(raw)
				copied = true
			}
			source[i] = '\n'
		}
	}
	return source
}
