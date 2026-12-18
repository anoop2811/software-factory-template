package contextcmd

import (
	"bytes"
	"cmp"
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
	File       string  `json:"file,omitempty"`
	Skill      string  `json:"skill,omitempty"`
	Source     string  `json:"source,omitempty"`
	Lines      *[2]int `json:"lines,omitempty"`
	UseSummary bool    `json:"use_summary,omitempty"`
}

type request struct {
	Version  int            `json:"version"`
	Catalogs []string       `json:"catalogs"`
	Select   []selection    `json:"select"`
	MaxBytes int            `json:"max_bytes"`
	Role     string         `json:"role,omitempty"`
	Search   *searchRequest `json:"search,omitempty"`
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

type location struct {
	kind, path string
	lines      [2]int
}

func (s lineSource) material(m catalogEntry) (item, location, error) {
	text, lines, err := s.excerpt(m)
	if err != nil {
		return item{}, location{}, err
	}
	key := location{kind: m.Kind, path: filepath.Clean(m.Path)}
	if lines != nil {
		key.lines = *lines
	}
	c := citation{Path: key.path, Lines: lines, SHA256: s.hash, ID: m.ID, Origin: m.Origin}
	return item{m.Kind, "original", []citation{c}, text}, key, nil
}

type payload struct {
	Items []item `json:"items"`
}

type included struct {
	Citations []citation `json:"citations"`
	Reason    string     `json:"reason"`
	ItemIndex int        `json:"item_index"`
	Rank      int        `json:"rank,omitempty"`
}

type preview struct {
	Version      int        `json:"version"`
	Digest       string     `json:"digest"`
	Payload      payload    `json:"payload"`
	PayloadBytes int        `json:"payload_bytes"`
	Included     []included `json:"included"`
	Omitted      []omission `json:"omitted"`
	SearchStatus string     `json:"search_status,omitempty"`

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
	if (len(req.Select) == 0 && req.Search == nil) || len(req.Select) > selectionLimit {
		return invalid("select between 1 and %d items with --file or in the request's select array", selectionLimit)
	}
	if req.MaxBytes < 1 || req.MaxBytes > maxPayloadBytes {
		return invalid("%s must be between 1 and %d", capLabel, maxPayloadBytes)
	}
	for i, sel := range req.Select {
		if sel.Skill != "" || sel.Source != "" {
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

// Resolve named declarations and skill audiences before reading selected bodies.
// specs/003-task-context-and-skills.md:66 and specs/003-task-context-and-skills.md:193.
func resolveMaterials(req request, entries catalogIndex) ([]selectedMaterial, []catalogEntry, error) {
	used := make(map[string]selectedMaterial)
	var selected []selectedMaterial
	for _, sel := range req.Select {
		if sel.File != "" {
			selected = append(selected, selectedMaterial{catalogEntry: catalogEntry{Kind: "source", Path: sel.File, Lines: sel.Lines}})
			continue
		}
		kind, id := "source", sel.Source
		if sel.Skill != "" {
			kind, id = "skill", sel.Skill
		}
		entry, ok := entries.lookup(id)
		if !ok {
			return nil, nil, invalid("no %s declared for %s", kind, safeName(id))
		}
		if entry.Kind != kind {
			return nil, nil, invalid("%s selector %s refers to a %s entry", kind, safeName(id), entry.Kind)
		}
		if previous, repeated := used[id]; repeated {
			if previous.useSummary != sel.UseSummary {
				return nil, nil, invalid("conflicting original and summary selections for %s", safeName(id))
			}
			continue
		}
		if sel.UseSummary && entry.summary == nil {
			return nil, nil, invalid("no summary declared for %s", safeName(id))
		}
		if len(entry.Roles) > 0 && !slices.Contains(entry.Roles, req.Role) {
			return nil, nil, invalid("skill %s requires one of these request roles: %s", safeName(id), strings.Join(entry.Roles, ", "))
		}
		m := selectedMaterial{entry, sel.UseSummary}
		used[id] = m // Bind the producer's spelling even when the path is cleaned for lookup.
		selected = append(selected, m)
	}
	decls := make([]catalogEntry, 0, len(used))
	for _, id := range slices.Sorted(maps.Keys(used)) {
		decls = append(decls, used[id].catalogEntry)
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
	var matches []match
	if req.Search != nil {
		matches, err = req.Search.rank(ctx, entries)
		if err != nil {
			return preview{}, err
		}
	}
	indexed := make(map[string]lineSource)
	remaining, err := tree.visitSources(ctx, selectedPaths(selected), func(source sourceFile) error {
		indexed[source.path] = indexLines(source)
		return nil
	})
	if err != nil {
		return preview{}, err
	}
	p := preview{Version: 1, Payload: payload{Items: []item{}}, Included: []included{}, Omitted: []omission{}}
	seen := make(map[location]int)
	var excerptBytes int
	for _, m := range selected {
		if err := ctx.Err(); err != nil {
			return preview{}, err
		}
		it, key, err := m.resolve(indexed)
		if err != nil {
			if namespace, id, named := strings.Cut(m.ID, ":"); named {
				return preview{}, fmt.Errorf("%s: %w", diagnosticID(namespace, id), err)
			}
			return preview{}, err
		}
		if index, ok := seen[key]; ok {
			for _, c := range it.Citations {
				if !slices.ContainsFunc(p.Payload.Items[index].Citations, func(old citation) bool { return old.ID == c.ID }) {
					p.Payload.Items[index].Citations = append(p.Payload.Items[index].Citations, c)
				}
			}
			continue
		}
		seen[key] = len(p.Payload.Items)
		excerptBytes += len(it.Text)
		// Each excerpt is a substring of one retained source, including for overlaps.
		p.Payload.Items = append(p.Payload.Items, it)
	}
	for i, entry := range p.Payload.Items {
		p.Included = append(p.Included, included{Citations: entry.Citations, Reason: "explicit", ItemIndex: i})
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
	if req.Search != nil {
		reader := searchReader{tree: tree, sources: indexed, remaining: remaining, checked: make(map[string]string)}
		added, err := p.packSearch(ctx, &reader, matches, seen, decls, req.MaxBytes)
		if err != nil {
			return preview{}, err
		}
		if len(added) > 0 {
			decls = append(decls, added...)
			slices.SortFunc(decls, func(a, b catalogEntry) int { return cmp.Compare(a.ID, b.ID) })
			body, err = canonical(p.Payload)
			if err != nil {
				return preview{}, err
			}
		}
		if len(body) != p.PayloadBytes {
			return preview{}, fmt.Errorf("context search payload size mismatch")
		}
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
	// A source alias can supply its own pin for a previously hashed range.
	rangeHashes map[[2]int]string
	// offsets[0] is the start of the file; offsets[n] is the end of line n.
	offsets []int
}

func indexLines(source sourceFile) lineSource {
	return lineSource{text: string(source.data), hash: fmt.Sprintf("%x", sha256.Sum256(source.data)), offsets: lineOffsets(source.data), rangeHashes: make(map[[2]int]string)}
}

func lineOffsets(data []byte) []int {
	offsets := make([]int, 1, bytes.Count(data, []byte{'\n'})+2)
	for line := range bytes.Lines(data) {
		offsets = append(offsets, offsets[len(offsets)-1]+len(line))
	}
	return offsets
}

// Keep original line endings and allow a final unterminated line.
// specs/003-task-context-and-skills.md:240.
func (s lineSource) excerpt(entry catalogEntry) (string, *[2]int, error) {
	lines := entry.Lines
	count := len(s.offsets) - 1
	if lines == nil {
		if count == 0 {
			return "", nil, nil
		}
		return s.text, &[2]int{1, count}, nil
	}
	first, last := lines[0], lines[1]
	if first < 1 || last < first || last > count {
		return "", nil, invalid("line range [%d,%d] is outside %s (%d lines)", first, last, safeName(entry.Path), count)
	}
	text := s.text[s.offsets[first-1]:s.offsets[last]]
	if entry.RangeSHA256 != nil {
		digest, ok := s.rangeHashes[*lines]
		if !ok {
			digest = fmt.Sprintf("%x", sha256.Sum256([]byte(text)))
			s.rangeHashes[*lines] = digest
		}
		if digest != *entry.RangeSHA256 {
			return "", nil, invalid("stale range pin")
		}
	}
	return text, lines, nil
}
