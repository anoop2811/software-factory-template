package contextcmd

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"

	"github.com/anoop2811/software-factory-template/internal/budget"
)

// Decision 186. Both input forms use the normalized request from
// specs/003-task-context-and-skills.md:304.
func previewFiles(ctx context.Context, files []string, maxBytes int) (preview, error) {
	req := request{Version: 1, Catalogs: []string{}, MaxBytes: maxBytes}
	for _, file := range files {
		req.Select = append(req.Select, selection{File: file})
	}
	paths, err := normalizeSelections(&req, "--max-bytes")
	if err != nil {
		return preview{}, err
	}
	return withWorktree(ctx, func(tree *worktree) (preview, error) {
		return previewSelections(ctx, tree, req, paths)
	})
}

func previewSavedRequest(ctx context.Context, file string) (preview, error) {
	path, err := normalizePath(file)
	if err != nil {
		return preview{}, err
	}
	return withWorktree(ctx, func(tree *worktree) (preview, error) {
		sources, err := tree.readSources(ctx, []string{path})
		if err != nil {
			return preview{}, err
		}
		req, err := decodeRequest(sources[0].data)
		if err != nil {
			return preview{}, err
		}
		paths, err := normalizeSelections(&req, "request max_bytes")
		if err != nil {
			return preview{}, err
		}
		return previewSelections(ctx, tree, req, paths)
	})
}

// JSON v2 rejects duplicate names, invalid Unicode and case variants of field
// names. Keep decoder errors private: they may quote untrusted document data.
func decodeRequest(data []byte) (request, error) {
	var doc struct {
		Version  int            `json:"version"`
		Catalogs jsontext.Value `json:"catalogs"`
		Select   jsontext.Value `json:"select"`
		Role     jsontext.Value `json:"role"`
		MaxBytes int            `json:"max_bytes"`
	}
	doc.MaxBytes = defaultPayloadBytes
	if err := json.Unmarshal(data, &doc, json.RejectUnknownMembers(true)); err != nil {
		return request{}, invalid("invalid v1 file request: check JSON syntax, fields and types")
	}
	if doc.Version != 1 {
		return request{}, invalid("expected request version 1")
	}
	if doc.Catalogs != nil {
		var empty [0]string
		if doc.Catalogs.Kind() != '[' || json.Unmarshal(doc.Catalogs, &empty) != nil {
			return request{}, invalid("a file-only request requires catalogs to be empty or omitted")
		}
	}
	req := request{Version: 1, Catalogs: []string{}, MaxBytes: doc.MaxBytes}
	if doc.Role != nil && (json.Unmarshal(doc.Role, &req.Role) != nil || !budget.ValidRole(req.Role)) {
		return request{}, invalid("expected a recognized factory role")
	}
	selections, err := decodeSelections(doc.Select)
	if err != nil {
		return request{}, err
	}
	req.Select = selections
	return req, nil
}

// Decode one selection at a time so a request cannot allocate a slice larger
// than the published selection limit. Each lines value has exactly two integers.
func decodeSelections(data jsontext.Value) ([]selection, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	start, err := dec.ReadToken()
	if err != nil || start.Kind() != '[' {
		return nil, invalid("expected a select array of file selections")
	}
	var selections []selection
	for dec.PeekKind() != ']' {
		if len(selections) >= selectionLimit {
			return nil, invalid("select at most %d file entries", selectionLimit)
		}
		var entry struct {
			File  string         `json:"file"`
			Lines jsontext.Value `json:"lines"`
		}
		if err := json.UnmarshalDecode(dec, &entry, json.RejectUnknownMembers(true)); err != nil || entry.File == "" {
			return nil, invalid("selection %d requires a file and optional lines", len(selections)+1)
		}
		sel := selection{File: entry.File}
		if entry.Lines != nil {
			var lines [2]int
			if json.Unmarshal(entry.Lines, &lines) != nil || lines[0] < 1 || lines[1] < lines[0] {
				return nil, invalid("selection %d needs two ordered positive line numbers", len(selections)+1)
			}
			sel.Lines = &lines
		}
		selections = append(selections, sel)
	}
	if len(selections) == 0 {
		return nil, invalid("select at least one file")
	}
	return selections, nil
}
