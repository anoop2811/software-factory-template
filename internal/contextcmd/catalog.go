package contextcmd

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"regexp"
	"strings"

	"github.com/anoop2811/software-factory-template/internal/budget"
	"github.com/anoop2811/software-factory-template/internal/taskcontext"
)

const catalogEntryLimit = 1024

var catalogID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

type catalogOrigin struct {
	Ref      string `json:"ref"`
	Revision string `json:"revision"`
}

// Preserve supplied fields in the selected declaration. In particular, a supplied
// empty tags array is distinct from omission. specs/003-task-context-and-skills.md:309.
type catalogEntry struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	Description string         `json:"description"`
	Path        string         `json:"path"`
	Lines       *[2]int        `json:"lines,omitempty"`
	Scope       *string        `json:"scope,omitempty"`
	Tags        []string       `json:"tags,omitzero"`
	Roles       []string       `json:"roles,omitzero"`
	Origin      *catalogOrigin `json:"origin,omitempty"`
	RangeSHA256 *string        `json:"range_sha256,omitempty"`
	SummaryJSON jsontext.Value `json:"summary,omitzero"`
	// Keep the original declaration above for canonical consent.
	summary *sourceSummary
}

func validQualifiedID(id string) bool {
	namespace, name, ok := strings.Cut(id, ":")
	return ok && catalogID.MatchString(namespace) && catalogID.MatchString(name)
}

type catalogIndex map[string]map[string]catalogEntry

// Share namespace storage across entries. Expand only IDs supplied by the
// request when constructing a selected declaration.
func (index catalogIndex) lookup(qualified string) (catalogEntry, bool) {
	namespace, localID, ok := strings.Cut(qualified, ":")
	if !ok {
		return catalogEntry{}, false
	}
	entry, found := index[namespace][localID]
	if found {
		entry.ID = qualified
	}
	return entry, found
}

// Typed JSON fields normally decode null to a Go zero value. Catalog fields
// require their declared types, even when a field can be omitted.
var rejectCatalogNull = json.WithUnmarshalers(json.UnmarshalFromFunc(func(d *jsontext.Decoder, _ any) error {
	if d.PeekKind() == 'n' {
		return errors.New("unexpected JSON null")
	}
	return errors.ErrUnsupported // continue with the standard decoder
}))

func loadCatalogs(ctx context.Context, tree *worktree, paths []string) (catalogIndex, error) {
	entries := make(catalogIndex)
	if len(paths) == 0 {
		return entries, nil
	}
	if len(paths) > selectionLimit {
		return nil, invalid("at most %d catalogs can be loaded", selectionLimit)
	}
	files, err := tree.readSources(ctx, paths)
	if err != nil {
		return nil, err
	}
	remaining := catalogEntryLimit
	for _, file := range files {
		var doc struct {
			Version   int            `json:"version"`
			Namespace string         `json:"namespace"`
			Entries   jsontext.Value `json:"entries"`
		}
		if err := json.Unmarshal(file.data, &doc, json.RejectUnknownMembers(true)); err != nil ||
			doc.Version != 1 || !catalogID.MatchString(doc.Namespace) || doc.Entries.Kind() != '[' {
			return nil, invalid("invalid v1 catalog %s: expected version, namespace and entries", safeName(file.path))
		}
		if _, exists := entries[doc.Namespace]; exists {
			return nil, invalid("duplicate catalog namespace %s", safeName(doc.Namespace))
		}
		local := make(map[string]catalogEntry)
		if err := readCatalogEntries(ctx, doc.Namespace, doc.Entries, local, remaining); err != nil {
			return nil, err
		}
		entries[doc.Namespace] = local
		remaining -= len(local)
	}
	return entries, nil
}

// Stream the already syntax-checked array so the entry count is bounded before
// allocating each declaration. Keep JSON decoder diagnostics private.
func readCatalogEntries(ctx context.Context, namespace string, raw jsontext.Value, entries map[string]catalogEntry, remaining int) error {
	d := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := d.ReadToken(); err != nil {
		return invalid("invalid catalog entries")
	}
	for d.PeekKind() != ']' {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(entries) >= remaining {
			return invalid("at most %d entries can be loaded across catalogs", catalogEntryLimit)
		}
		var entry catalogEntry
		if err := json.UnmarshalDecode(d, &entry, json.RejectUnknownMembers(true), rejectCatalogNull); err != nil {
			return invalid("invalid entry in catalog %s: check fields and types", safeName(namespace))
		}
		if !catalogID.MatchString(entry.ID) {
			return invalid("invalid local entry ID in catalog %s", safeName(namespace))
		}
		if _, exists := entries[entry.ID]; exists {
			return invalid("duplicate catalog entry %s", safeName(namespace+":"+entry.ID))
		}
		if err := entry.validate(); err != nil {
			return invalid("invalid catalog entry %s: %s", safeName(namespace+":"+entry.ID), err)
		}
		entries[entry.ID] = entry
	}
	return nil
}

func (e *catalogEntry) validate() error {
	if e.Description == "" || e.Kind != "skill" && e.Kind != "source" {
		return errors.New("expected a description and kind skill or source")
	}
	if _, err := normalizePath(e.Path); err != nil {
		return errors.New("invalid body path")
	}
	if e.Scope != nil && validateRelativePath(*e.Scope) != nil {
		return errors.New("invalid worktree scope")
	}
	if e.Lines != nil && (e.Lines[0] < 1 || e.Lines[1] < e.Lines[0]) {
		return errors.New("invalid line range")
	}
	if e.Origin != nil && (e.Origin.Ref == "" || e.Origin.Revision == "") {
		return errors.New("origin requires ref and revision")
	}
	if e.RangeSHA256 != nil && (e.Kind != "source" || e.Lines == nil || !taskcontext.ValidDigest(*e.RangeSHA256)) {
		return errors.New("invalid source range pin")
	}
	if e.Roles != nil {
		if e.Kind != "skill" || len(e.Roles) == 0 {
			return errors.New("roles must be a nonempty skill audience")
		}
		seen := make(map[string]bool)
		for _, role := range e.Roles {
			if !budget.ValidRole(role) || seen[role] {
				return errors.New("unknown or repeated role")
			}
			seen[role] = true
		}
	}
	if e.SummaryJSON != nil {
		e.summary = parseSummaryDeclaration(e.SummaryJSON)
		if e.Kind != "source" || e.summary == nil {
			return errors.New("invalid source summary declaration")
		}
	}
	return nil
}

// Only validate the declaration shape. Checking its binding or reading its
// contents belongs to summary selection. specs/003-task-context-and-skills.md:180.
func parseSummaryDeclaration(raw jsontext.Value) *sourceSummary {
	var summary struct {
		Path string `json:"path"`
		For  struct {
			ID     string         `json:"id"`
			Path   string         `json:"path"`
			SHA    string         `json:"sha256"`
			Lines  jsontext.Value `json:"lines"`
			Origin jsontext.Value `json:"origin"`
		} `json:"for"`
	}
	strict := json.RejectUnknownMembers(true)
	if json.Unmarshal(raw, &summary, strict) != nil {
		return nil
	}
	binding := summary.For
	if !validQualifiedID(binding.ID) || !taskcontext.ValidDigest(binding.SHA) || binding.Origin == nil || binding.Lines == nil {
		return nil
	}
	path, err := normalizePath(summary.Path)
	if err != nil {
		return nil
	}
	sourcePath, err := normalizePath(binding.Path)
	if err != nil {
		return nil
	}
	result := &sourceSummary{path: path, sourceID: binding.ID, sourcePath: sourcePath, sourceHash: binding.SHA}
	if binding.Lines.Kind() != 'n' {
		// Summary ranges enter the canonical consent document before the
		// referenced summary is selected. Preserve exact I-JSON integers.
		const maxExactJSONInteger = 1<<53 - 1
		var lines [2]int64
		if json.Unmarshal(binding.Lines, &lines, rejectCatalogNull) != nil || lines[0] < 1 || lines[1] < lines[0] || lines[1] > maxExactJSONInteger {
			return nil
		}
		result.lines = lines
	}
	if binding.Origin.Kind() != 'n' {
		var origin catalogOrigin
		if json.Unmarshal(binding.Origin, &origin, strict) != nil || origin.Ref == "" || origin.Revision == "" {
			return nil
		}
		result.origin = origin
	}
	return result
}
