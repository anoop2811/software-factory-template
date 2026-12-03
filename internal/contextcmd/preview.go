package contextcmd

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"strings"
)

// specs/003-task-context-and-skills.md:304 defines the two canonical objects.
type selection struct {
	File  string  `json:"file"`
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
	Path   string  `json:"path"`
	Lines  *[2]int `json:"lines"`
	SHA256 string  `json:"sha256"`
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

func normalizeSelections(req *request) ([]string, error) {
	if len(req.Select) == 0 || len(req.Select) > selectionLimit {
		return nil, invalid("select between 1 and %d files", selectionLimit)
	}
	if req.MaxBytes < 1 || req.MaxBytes > maxPayloadBytes {
		return nil, invalid("--max-bytes must be between 1 and %d", maxPayloadBytes)
	}
	paths := make([]string, len(req.Select))
	for i, sel := range req.Select {
		path, err := normalizePath(sel.File)
		if err != nil {
			return nil, err
		}
		paths[i] = path
		req.Select[i].File = path
	}
	return paths, nil
}

func previewRequest(ctx context.Context, req request, tree *worktree) (preview, error) {
	paths, err := normalizeSelections(&req)
	if err != nil {
		return preview{}, err
	}
	sources, err := tree.readSources(ctx, paths)
	if err != nil {
		return preview{}, err
	}
	indexed := make(map[string]lineSource, len(sources))
	for _, source := range sources {
		indexed[source.path] = indexLines(source)
	}
	// Size each distinct item before serializing the whole payload. Overlapping
	// ranges can expand far beyond the raw input budget. Spec 003 FR6.
	p := preview{Version: 1, PayloadBytes: len(`{"items":[]}`), Omitted: []any{}}
	type location struct {
		path  string
		lines [2]int
	}
	seen := make(map[location]bool)
	var sizes strings.Builder
	for _, sel := range req.Select {
		if err := ctx.Err(); err != nil {
			return preview{}, err
		}
		source := indexed[sel.File]
		text, lines, err := source.excerpt(sel)
		if err != nil {
			return preview{}, err
		}
		key := location{path: sel.File}
		if lines != nil {
			key.lines = *lines
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		c := citation{Path: sel.File, Lines: lines, SHA256: source.hash}
		citations := []citation{c}
		entry := item{"source", "original", citations, text}
		encoded, err := canonical(entry)
		if err != nil {
			return preview{}, err
		}
		i := len(p.Payload.Items)
		if i > 0 {
			p.PayloadBytes++ // comma between items
		}
		p.PayloadBytes += len(encoded)
		if sizes.Len() < diagnosticLimit {
			fmt.Fprintf(&sizes, "; %s", safeName(sel.File))
			if sel.Lines != nil {
				fmt.Fprintf(&sizes, " lines %d–%d", sel.Lines[0], sel.Lines[1])
			}
			fmt.Fprintf(&sizes, " (%d item bytes)", len(encoded))
		}
		p.Payload.Items = append(p.Payload.Items, entry)
		p.Included = append(p.Included, included{citations, "explicit", i})
	}
	if p.PayloadBytes > req.MaxBytes {
		return preview{}, invalid("required payload needs %d bytes, limit %d%s", p.PayloadBytes, req.MaxBytes, sizes.String())
	}
	envelope, err := canonical(struct {
		Version      int     `json:"version"`
		Request      request `json:"request"`
		Declarations []any   `json:"declarations"`
		Payload      payload `json:"payload"`
	}{1, req, []any{}, p.Payload})
	if err != nil {
		return preview{}, err
	}
	p.Digest = fmt.Sprintf("%x", sha256.Sum256(envelope))
	return p, nil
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
func (s lineSource) excerpt(sel selection) (string, *[2]int, error) {
	count := len(s.offsets) - 1
	if sel.Lines == nil {
		if count == 0 {
			return "", nil, nil
		}
		return s.text, &[2]int{1, count}, nil
	}
	first, last := sel.Lines[0], sel.Lines[1]
	if first < 1 || last < first || last > count {
		return "", nil, invalid("line range [%d,%d] is outside %s (%d lines)", first, last, safeName(sel.File), count)
	}
	return s.text[s.offsets[first-1]:s.offsets[last]], sel.Lines, nil
}
