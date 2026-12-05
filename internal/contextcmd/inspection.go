package contextcmd

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/anoop2811/software-factory-template/internal/output"
	"github.com/spf13/cobra"
)

// Both offline inspections consume explicit worktree-relative catalogs.
// specs/003-task-context-and-skills.md:367.
func catalogCommand(name, description string, inspect func(context.Context, *worktree, catalogIndex) ([]byte, error)) *cobra.Command {
	var paths []string
	cmd := &cobra.Command{
		Use: name + " --catalog PATH...", Short: description,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 || len(paths) == 0 || len(paths) > selectionLimit {
				return invalid("supply between 1 and %d catalogs using repeated --catalog PATH", selectionLimit)
			}
			normalized, err := normalizeCatalogPaths(paths)
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			data, err := withWorktree(ctx, func(tree *worktree) ([]byte, error) {
				index, err := loadCatalogs(ctx, tree, normalized)
				if err != nil {
					return nil, err
				}
				return inspect(ctx, tree, index)
			})
			if err != nil {
				return err
			}
			return output.WriteEvent(ctx, cmd.OutOrStdout(), data)
		},
	}
	cmd.Flags().StringArrayVar(&paths, "catalog", nil, "Worktree-relative v1 catalog (repeatable)")
	return cmd
}

type catalogBinding struct {
	prefix string
	entry  catalogEntry
}

// Keep one namespace prefix per catalog. Expanding every qualified ID up front
// could repeat a long namespace 1,024 times before the listing limit is checked.
func (index catalogIndex) bindings(kind string) []catalogBinding {
	var bindings []catalogBinding
	for namespace, entries := range index {
		prefix := namespace + ":"
		for _, entry := range entries {
			if entry.Kind == kind {
				bindings = append(bindings, catalogBinding{prefix, entry})
			}
		}
	}
	slices.SortFunc(bindings, func(a, b catalogBinding) int {
		if order := cmp.Compare(a.prefix, b.prefix); order != 0 {
			return order
		}
		return cmp.Compare(a.entry.ID, b.entry.ID)
	})
	return bindings
}

func listSkills(ctx context.Context, _ *worktree, index catalogIndex) ([]byte, error) {
	var out bytes.Buffer
	for _, skill := range index.bindings("skill") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		e := skill.entry
		scope, roles := ".", "all"
		if e.Scope != nil {
			scope = *e.Scope
		}
		if len(e.Roles) > 0 {
			roles = strings.Join(e.Roles, ", ")
		}
		row := fmt.Sprintf("%s%s  %s  scope=%s  path=%s  roles=%s\n", skill.prefix, e.ID, safeName(e.Description), safeName(scope), safeName(e.Path), roles)
		if len(row) > totalLimit-out.Len() {
			return nil, invalid("skill listing exceeds %d bytes", totalLimit)
		}
		out.WriteString(row)
	}
	if out.Len() == 0 {
		out.WriteString("No skills declared.\n")
	}
	return out.Bytes(), nil
}

func validateCatalogs(ctx context.Context, tree *worktree, index catalogIndex) ([]byte, error) {
	bindings := index.bindings("source")
	byPath := make(map[string][]catalogBinding)
	for _, source := range bindings {
		path := filepath.Clean(source.entry.Path)
		byPath[path] = append(byPath[path], source)
	}

	// A catalog set can bind 1,024 distinct paths. Keep only one batch of
	// descriptors open and charge aliases once across the whole inspection.
	remaining := int64(totalLimit)
	for paths := range slices.Chunk(slices.Sorted(maps.Keys(byPath)), 32) {
		files, err := tree.readSourceBatch(ctx, paths, remaining)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			remaining -= int64(len(file.data))
			if err := validateBindings(ctx, file, byPath[file.path]); err != nil {
				return nil, err
			}
		}
	}
	return fmt.Appendf(nil, "Validated %d catalog(s), %d source binding(s).\n", len(index), len(bindings)), nil
}

func validateBindings(ctx context.Context, file sourceFile, bindings []catalogBinding) error {
	source := indexLines(file)
	digests := make(map[[2]int]string)
	for _, binding := range bindings {
		if err := ctx.Err(); err != nil {
			return err
		}
		e := binding.entry
		text, _, err := source.excerpt(file.path, e.Lines)
		if err != nil {
			return fmt.Errorf("%s: %w", binding.diagnosticID(), err)
		}
		if e.RangeSHA256 == nil {
			continue
		}
		// The catalog decoder permits pins only on explicit source ranges.
		lines := *e.Lines
		digest, ok := digests[lines]
		if !ok {
			digest = fmt.Sprintf("%x", sha256.Sum256([]byte(text)))
			digests[lines] = digest
		}
		if digest != *e.RangeSHA256 {
			return invalid("stale range pin for %s", binding.diagnosticID())
		}
	}
	return nil
}

func (binding catalogBinding) diagnosticID() string {
	// Reserve room for the diagnostic prefix. A legal ID can be larger than
	// that budget; its namespace and local ID contain only ASCII.
	if len(binding.prefix)+len(binding.entry.ID) <= diagnosticLimit-64 {
		return binding.prefix + binding.entry.ID
	}
	shorten := func(part string) string {
		const edge = diagnosticLimit / 8
		if len(part) > 2*edge {
			return part[:edge] + "..." + part[len(part)-edge:]
		}
		return part
	}
	return shorten(strings.TrimSuffix(binding.prefix, ":")) + ":" + shorten(binding.entry.ID)
}
