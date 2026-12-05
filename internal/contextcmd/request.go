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
	if err := normalizeSelections(&req, "--max-bytes"); err != nil {
		return preview{}, err
	}
	return withWorktree(ctx, func(tree *worktree) (preview, error) {
		return previewSelections(ctx, tree, req)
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
		if err := normalizeSelections(&req, "request max_bytes"); err != nil {
			return preview{}, err
		}
		return previewSelections(ctx, tree, req)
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
		return request{}, invalid("invalid v1 context request: check JSON syntax, fields and types")
	}
	if doc.Version != 1 {
		return request{}, invalid("expected request version 1")
	}
	catalogs, err := decodeCatalogPaths(doc.Catalogs)
	if err != nil {
		return request{}, err
	}
	req := request{Version: 1, Catalogs: catalogs, MaxBytes: doc.MaxBytes}
	selections, err := decodeSelections(doc.Select)
	if err != nil {
		return request{}, err
	}
	req.Select = selections
	if doc.Role != nil && (json.Unmarshal(doc.Role, &req.Role) != nil || !budget.ValidRole(req.Role)) {
		for _, sel := range req.Select {
			if validQualifiedID(sel.Skill) {
				return request{}, invalid("expected a recognized factory role for skill %s", safeName(sel.Skill))
			}
		}
		return request{}, invalid("expected a recognized factory role")
	}
	return req, nil
}

// Normalize catalog paths in declaration order. Spec 003 binds this ordered
// list to the request even when only a subset of its entries is selected.
// specs/003-task-context-and-skills.md:306.
func decodeCatalogPaths(data jsontext.Value) ([]string, error) {
	paths := []string{}
	if data == nil {
		return paths, nil
	}
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	if t, err := dec.ReadToken(); err != nil || t.Kind() != '[' {
		return nil, invalid("expected catalogs to be an array of worktree-relative paths")
	}
	seen := map[string]bool{}
	for dec.PeekKind() != ']' {
		if len(paths) >= selectionLimit {
			return nil, invalid("select at most %d catalogs", selectionLimit)
		}
		t, err := dec.ReadToken()
		if err != nil || t.Kind() != '"' {
			return nil, invalid("expected a catalog path at position %d", len(paths)+1)
		}
		path, err := normalizePath(t.String())
		if err != nil {
			return nil, err
		}
		if seen[path] {
			return nil, invalid("duplicate catalog path %s", safeName(path))
		}
		seen[path] = true
		paths = append(paths, path)
	}
	return paths, nil
}

// Decode one selection at a time so a request cannot allocate a slice larger
// than the published selection limit. Each lines value has exactly two integers.
func decodeSelections(data jsontext.Value) ([]selection, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	start, err := dec.ReadToken()
	if err != nil || start.Kind() != '[' {
		return nil, invalid("expected a select array of file or skill selections")
	}
	var selections []selection
	for dec.PeekKind() != ']' {
		if len(selections) >= selectionLimit {
			return nil, invalid("select at most %d entries", selectionLimit)
		}
		sel, err := decodeSelection(dec, len(selections)+1)
		if err != nil {
			return nil, err
		}
		selections = append(selections, sel)
	}
	if len(selections) == 0 {
		return nil, invalid("select at least one file or skill")
	}
	return selections, nil
}

func decodeSelection(dec *jsontext.Decoder, index int) (selection, error) {
	var entry struct {
		File  jsontext.Value `json:"file"`
		Skill jsontext.Value `json:"skill"`
		Lines jsontext.Value `json:"lines"`
	}
	if err := json.UnmarshalDecode(dec, &entry, json.RejectUnknownMembers(true)); err != nil {
		return selection{}, invalid("invalid file or skill selection %d: check fields and types", index)
	}
	var sel selection
	if entry.Skill != nil {
		if entry.File != nil || entry.Lines != nil {
			return selection{}, invalid("selection %d combines skill with file or lines", index)
		}
		if json.Unmarshal(entry.Skill, &sel.Skill) != nil || sel.Skill == "" {
			return selection{}, invalid("selection %d requires a qualified skill ID", index)
		}
		return sel, nil
	}
	if json.Unmarshal(entry.File, &sel.File) != nil || sel.File == "" {
		return selection{}, invalid("selection %d requires a file path", index)
	}
	if entry.Lines != nil {
		var lines [2]int
		if json.Unmarshal(entry.Lines, &lines) != nil || lines[0] < 1 || lines[1] < lines[0] {
			return selection{}, invalid("selection %d needs two ordered positive line numbers", index)
		}
		sel.Lines = &lines
	}
	return sel, nil
}
