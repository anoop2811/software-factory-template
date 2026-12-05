package contextcmd

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// specs/003-task-context-and-skills.md:304 defines the two canonical objects.
type selection struct {
	File  string  `json:"file,omitempty"`
	Skill string  `json:"skill,omitempty"`
	Lines *[2]int `json:"lines,omitempty"`
}

type request struct {
	Version  int         `json:"version"`
	Catalogs []string    `json:"catalogs"`
	Select   []selection `json:"select"`
	MaxBytes int         `json:"max_bytes"`
	Role     string      `json:"role,omitempty"`
}

type citation struct {
	ID     string         `json:"id,omitempty"`
	Origin *catalogOrigin `json:"origin,omitempty"`
	Path   string         `json:"path"`
	Lines  *[2]int        `json:"lines"`
	SHA256 string         `json:"sha256"`
}

type item struct {
	Kind           string     `json:"kind"`
	Representation string     `json:"representation"`
	Citations      []citation `json:"citations"`
	Text           string     `json:"text"`
}

type payload struct {
	Items []item `json:"items"`
}

type included struct {
	Citations []citation `json:"citations"`
	Reason    string     `json:"reason"`
	ItemIndex int        `json:"item_index"`
}

type preview struct {
	Version      int        `json:"version"`
	Digest       string     `json:"digest"`
	Payload      payload    `json:"payload"`
	PayloadBytes int        `json:"payload_bytes"`
	Included     []included `json:"included"`
	Omitted      []any      `json:"omitted"`

	canonicalPayload jsontext.Value
	worktreeIdentity os.FileInfo
}

func canonical(value any) (jsontext.Value, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	jcs := jsontext.Value(raw)
	if err := jcs.Canonicalize(); err != nil {
		return nil, err
	}
	return jcs, nil
}

func normalizeSelections(req *request, capLabel string) error {
	if len(req.Select) == 0 || len(req.Select) > selectionLimit {
		return invalid("select between 1 and %d items with --file or in the request's select array", selectionLimit)
	}
	if req.MaxBytes < 1 || req.MaxBytes > maxPayloadBytes {
		return invalid("%s must be between 1 and %d", capLabel, maxPayloadBytes)
	}
	for i, sel := range req.Select {
		if sel.Skill != "" {
			if !validQualifiedID(sel.Skill) {
				return invalid("selection %d needs a qualified skill ID", i+1)
			}
			continue
		}
		path, err := normalizePath(sel.File)
		if err != nil {
			return err
		}
		req.Select[i].File = path
	}
	return nil
}

// Resolve all requested skills and their audiences before opening any body.
// specs/003-task-context-and-skills.md:193.
type material struct {
	path, kind, id string
	lines          *[2]int
	origin         *catalogOrigin
}

func resolveMaterials(req request, entries catalogIndex) ([]material, []catalogEntry, error) {
	seenSkills := make(map[string]catalogEntry)
	var selected []material
	for _, sel := range req.Select {
		if sel.Skill == "" {
			selected = append(selected, material{kind: "source", path: sel.File, lines: sel.Lines})
			continue
		}
		if _, ok := seenSkills[sel.Skill]; ok {
			continue
		}
		ent, ok := entries.lookup(sel.Skill)
		if !ok {
			return nil, nil, invalid("no skill declared for %s", safeName(sel.Skill))
		}
		if ent.Kind != "skill" {
			return nil, nil, invalid("skill selector %s refers to a %s entry", safeName(sel.Skill), ent.Kind)
		}
		if len(ent.Roles) > 0 && !slices.Contains(ent.Roles, req.Role) {
			return nil, nil, invalid("skill %s requires one of these request roles: %s", safeName(sel.Skill), strings.Join(ent.Roles, ", "))
		}
		seenSkills[sel.Skill] = ent
		selected = append(selected, material{kind: "skill", path: filepath.Clean(ent.Path), lines: ent.Lines, id: ent.ID, origin: ent.Origin})
	}
	decls := make([]catalogEntry, 0, len(seenSkills))
	for _, id := range slices.Sorted(maps.Keys(seenSkills)) {
		decls = append(decls, seenSkills[id])
	}
	return selected, decls, nil
}

func previewSelections(ctx context.Context, tree *worktree, req request) (preview, error) {
	entries, err := loadCatalogs(ctx, tree, req.Catalogs)
	if err != nil {
		return preview{}, err
	}
	selected, decls, err := resolveMaterials(req, entries)
	if err != nil {
		return preview{}, err
	}
	paths := make([]string, len(selected))
	for i, m := range selected {
		paths[i] = m.path
	}
	sources, err := tree.readSources(ctx, paths)
	if err != nil {
		return preview{}, err
	}
	indexed := make(map[string]lineSource, len(sources))
	for _, source := range sources {
		indexed[source.path] = indexLines(source)
	}
	p := preview{Version: 1, Omitted: []any{}}
	type location struct {
		kind, path string
		lines      [2]int
	}
	seen := make(map[location]int)
	var excerptBytes int
	for _, m := range selected {
		if err := ctx.Err(); err != nil {
			return preview{}, err
		}
		source := indexed[m.path]
		text, lines, err := source.excerpt(m.path, m.lines)
		if err != nil {
			return preview{}, err
		}
		key := location{kind: m.kind, path: m.path}
		if lines != nil {
			key.lines = *lines
		}
		c := citation{Path: m.path, Lines: lines, SHA256: source.hash, ID: m.id, Origin: m.origin}
		if index, ok := seen[key]; ok {
			if m.id != "" { // Distinct skill IDs can cite the same procedure.
				p.Payload.Items[index].Citations = append(p.Payload.Items[index].Citations, c)
			}
			continue
		}
		seen[key] = len(p.Payload.Items)
		excerptBytes += len(text)
		// Each excerpt is a substring of one retained source, including for overlaps.
		p.Payload.Items = append(p.Payload.Items, item{m.kind, "original", []citation{c}, text})
	}
	for i, entry := range p.Payload.Items {
		p.Included = append(p.Included, included{entry.Citations, "explicit", i})
	}
	// JSON string escaping never shortens valid UTF-8 text. Refuse obvious
	// overflows before copying or serializing overlapping excerpts (FR6).
	if excerptBytes > req.MaxBytes {
		return preview{}, requiredSizeError(p.Payload.Items, req.MaxBytes, excerptBytes, true)
	}
	body, err := canonical(p.Payload)
	if err != nil {
		return preview{}, err
	}
	p.PayloadBytes = len(body)
	if p.PayloadBytes > req.MaxBytes {
		return preview{}, requiredSizeError(p.Payload.Items, req.MaxBytes, p.PayloadBytes, false)
	}
	envelope, err := canonical(struct {
		Version      int             `json:"version"`
		Request      request         `json:"request"`
		Declarations []catalogEntry  `json:"declarations"`
		Payload      json.RawMessage `json:"payload"`
	}{1, req, decls, json.RawMessage(body)})
	if err != nil {
		return preview{}, err
	}
	p.Digest = fmt.Sprintf("%x", sha256.Sum256(envelope))
	p.canonicalPayload = body
	return p, nil
}

func requiredSizeError(items []item, limit, total int, raw bool) error {
	var detail strings.Builder
	unit := "item"
	if raw {
		unit = "excerpt"
		fmt.Fprintf(&detail, "required payload exceeds limit %d: %d excerpt bytes before JSON framing", limit, total)
	} else {
		fmt.Fprintf(&detail, "required payload needs %d bytes, limit %d", total, limit)
	}
	for _, it := range items {
		if detail.Len() >= diagnosticLimit {
			break
		}
		size := len(it.Text)
		if !raw {
			data, err := canonical(it)
			if err != nil {
				return err
			}
			size = len(data)
		}
		c := it.Citations[0]
		fmt.Fprintf(&detail, "; %s", safeName(c.Path))
		if c.Lines != nil {
			fmt.Fprintf(&detail, " lines %d–%d", c.Lines[0], c.Lines[1])
		}
		fmt.Fprintf(&detail, " (%d %s bytes)", size, unit)
	}
	return invalidRequest(detail.String())
}

type lineSource struct {
	text string
	hash string
	// offsets[0] is the start of the file; offsets[n] is the end of line n.
	offsets []int
}

func indexLines(source sourceFile) lineSource {
	text := string(source.data)
	offsets := make([]int, 1, strings.Count(text, "\n")+2)
	for line := range strings.Lines(text) {
		offsets = append(offsets, offsets[len(offsets)-1]+len(line))
	}
	return lineSource{text: text, hash: fmt.Sprintf("%x", sha256.Sum256(source.data)), offsets: offsets}
}

// Keep original line endings and allow a final unterminated line.
// specs/003-task-context-and-skills.md:240.
func (s lineSource) excerpt(path string, lines *[2]int) (string, *[2]int, error) {
	count := len(s.offsets) - 1
	if lines == nil {
		if count == 0 {
			return "", nil, nil
		}
		return s.text, &[2]int{1, count}, nil
	}
	first, last := lines[0], lines[1]
	if first < 1 || last < first || last > count {
		return "", nil, invalid("line range [%d,%d] is outside %s (%d lines)", first, last, safeName(path), count)
	}
	return s.text[s.offsets[first-1]:s.offsets[last]], lines, nil
}
