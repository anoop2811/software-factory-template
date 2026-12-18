package contextcmd

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"os"
	"path/filepath"

	"github.com/anoop2811/software-factory-template/internal/budget"
	"github.com/anoop2811/software-factory-template/internal/taskcontext"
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
	return resolveSavedRequest(ctx, file, "", "")
}

// Bind rereads a saved request once and gives the runner the very bytes hashed
// by preview. No selected path is reopened after consent. specs/003-task-context-and-skills.md:106.
func Bind(ctx context.Context, root, file, expected, role string) (taskcontext.Approval, error) {
	p, err := resolveSavedRequest(ctx, file, root, role)
	if err != nil {
		var bad invalidRequest
		if errors.As(err, &bad) {
			// Catalogs and paths may contain private metadata. The explicit preview
			// owns detailed diagnostics; a managed run needs only an actionable reason.
			return taskcontext.Approval{}, errors.New("context request refused for this checkout or role; preview the request again")
		}
		return taskcontext.Approval{}, taskcontext.ErrRead
	}
	if p.Digest != expected {
		return taskcontext.Approval{}, errors.New("context digest changed; preview the request again")
	}
	if len(p.Payload.Items) == 0 {
		return taskcontext.Approval{}, errors.New("context search selected no material; revise and preview the request before running")
	}
	return taskcontext.Approval{Digest: p.Digest, Payload: string(p.canonicalPayload), Worktree: p.worktreeIdentity}, nil
}

func resolveSavedRequest(ctx context.Context, file, root, role string) (preview, error) {
	path, err := normalizePath(file)
	if err != nil {
		return preview{}, err
	}
	return withWorktree(ctx, func(tree *worktree) (preview, error) {
		var identity os.FileInfo
		if root != "" {
			expected, err := os.Stat(root)
			if err != nil {
				return preview{}, err
			}
			actual, err := tree.root.Stat()
			if err != nil {
				return preview{}, err
			}
			if !os.SameFile(expected, actual) {
				return preview{}, invalid("context and budget worktrees differ")
			}
			identity = actual
		}
		sources, err := tree.readSources(ctx, []string{path})
		if err != nil {
			return preview{}, err
		}
		req, err := decodeRequest(sources[0].data)
		if err != nil {
			return preview{}, err
		}
		if role != "" && req.Role != "" && req.Role != role {
			return preview{}, invalid("request role differs from the budget role")
		}
		if err := normalizeSelections(&req, "request max_bytes"); err != nil {
			return preview{}, err
		}
		p, err := previewSelections(ctx, tree, req)
		if err != nil {
			return preview{}, err
		}
		p.worktreeIdentity = identity
		return p, nil
	})
}

// JSON v2 rejects duplicate names, invalid Unicode and case variants of field
// names. Keep decoder errors private: they may quote untrusted document data.
func decodeRequest(data []byte) (request, error) {
	var doc struct {
		Version  int            `json:"version"`
		Catalogs jsontext.Value `json:"catalogs"`
		Select   jsontext.Value `json:"select"`
		Search   jsontext.Value `json:"search"`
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
	if doc.Search != nil {
		search := searchRequest{Scope: "."}
		if err := json.Unmarshal(doc.Search, &search, json.RejectUnknownMembers(true), rejectCatalogNull); err != nil ||
			validateRelativePath(search.Scope) != nil || !hasSearchWord(search.Query) {
			return request{}, invalid("search requires a query with a letter or digit and an eligible worktree-relative scope")
		}
		search.Scope = filepath.Clean(search.Scope)
		req.Search = &search
	}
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
	for dec.PeekKind() != ']' {
		if len(paths) >= selectionLimit {
			return nil, invalid("select at most %d catalogs", selectionLimit)
		}
		t, err := dec.ReadToken()
		if err != nil || t.Kind() != '"' {
			return nil, invalid("expected a catalog path at position %d", len(paths)+1)
		}
		paths = append(paths, t.String())
	}
	return normalizeDistinctPaths(paths, "catalog")
}

func normalizeDistinctPaths(paths []string, kind string) ([]string, error) {
	seen := make(map[string]bool, len(paths))
	for i, raw := range paths {
		path, err := normalizePath(raw)
		if err != nil {
			return nil, err
		}
		if seen[path] {
			return nil, invalid("duplicate %s path %s", kind, safeName(path))
		}
		seen[path] = true
		paths[i] = path
	}
	return paths, nil
}

// Decode one selection at a time so a request cannot allocate a slice larger
// than the published selection limit. Each lines value has exactly two integers.
func decodeSelections(data jsontext.Value) ([]selection, error) {
	selections := []selection{}
	if data == nil {
		return selections, nil
	}
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	start, err := dec.ReadToken()
	if err != nil || start.Kind() != '[' {
		return nil, invalid("expected a select array of file, source or skill selections")
	}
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
	return selections, nil
}

func decodeSelection(dec *jsontext.Decoder, index int) (selection, error) {
	var entry struct {
		File       jsontext.Value `json:"file"`
		Skill      jsontext.Value `json:"skill"`
		Source     jsontext.Value `json:"source"`
		Lines      jsontext.Value `json:"lines"`
		UseSummary jsontext.Value `json:"use_summary"`
	}
	if err := json.UnmarshalDecode(dec, &entry, json.RejectUnknownMembers(true)); err != nil {
		return selection{}, invalid("invalid selection %d: check fields and types", index)
	}
	var sel selection
	if entry.UseSummary != nil {
		if entry.Source == nil || (entry.UseSummary.Kind() != 't' && entry.UseSummary.Kind() != 'f') {
			return selection{}, invalid("selection %d requires a named source and a boolean for use_summary", index)
		}
		sel.UseSummary = entry.UseSummary.Kind() == 't'
	}
	if entry.Source != nil || entry.Skill != nil {
		if entry.File != nil || entry.Lines != nil || (entry.Source != nil && entry.Skill != nil) {
			return selection{}, invalid("selection %d must name exactly one file, source or skill; only a file accepts lines", index)
		}
		if entry.Source != nil {
			if json.Unmarshal(entry.Source, &sel.Source) != nil || !validQualifiedID(sel.Source) {
				return selection{}, invalid("selection %d requires a qualified source ID", index)
			}
		} else if json.Unmarshal(entry.Skill, &sel.Skill) != nil || !validQualifiedID(sel.Skill) {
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
