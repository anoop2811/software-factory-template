package contextcmd

import (
	"context"
	"errors"
	"path/filepath"
)

// Reuse the required selection's snapshots and read allowance. Cache both
// successful and refused optional reads for other entries bound to that path.
type searchReader struct {
	tree      *worktree
	sources   map[string]lineSource
	remaining int64
	checked   map[string]string
}

func (r *searchReader) read(ctx context.Context, path string) (lineSource, string, error) {
	if reason, ok := r.checked[path]; ok {
		return r.sources[path], reason, nil
	}
	reason := ""
	if _, explicit := r.sources[path]; explicit {
		// Explicit selection can admit untracked text. An optional alias must
		// independently meet the tracked-file rule even if the bytes are cached.
		listed, err := r.tree.listedPaths(ctx, []string{path}, true)
		if err != nil {
			return lineSource{}, "", err
		}
		if !listed[path] {
			reason = "ineligible"
		}
	} else {
		files, err := r.tree.readSourceBatch(ctx, []string{path}, &r.remaining, true)
		var refused invalidRequest
		switch {
		case err == nil:
			r.sources[path] = indexLines(files[0])
		case errors.Is(err, errSearchReadLimit):
			reason = "read_limit"
		case errors.As(err, &refused):
			reason = "ineligible"
		default:
			return lineSource{}, "", err
		}
	}
	r.checked[path] = reason
	return r.sources[path], reason, nil
}

// specs/003-task-context-and-skills.md:96. Preserve required material and try
// every optional match in rank order, including after an oversized match.
func (p *preview) packSearch(ctx context.Context, reader *searchReader, matches []match, seen map[location]int, required []catalogEntry, limit int) ([]catalogEntry, error) {
	explicit := make(map[string]bool, len(required))
	for _, entry := range required {
		explicit[entry.ID] = true
	}
	var admitted []catalogEntry
	for i, candidate := range matches {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		m := candidate.entry
		if explicit[m.ID] {
			continue
		}
		source, reason, err := reader.read(ctx, filepath.Clean(m.Path))
		if err != nil {
			return nil, err
		}
		if reason == "" {
			it, key, err := source.material(m)
			switch {
			case err != nil && m.RangeSHA256 != nil:
				reason = "stale_range"
			case err != nil:
				reason = "ineligible"
			default:
				fits, err := p.addMatch(it, key, seen, i+1, limit)
				if err != nil {
					return nil, err
				}
				if !fits {
					reason = "byte_limit"
				}
			}
		}
		if reason != "" {
			p.Omitted = append(p.Omitted, omission{ID: m.ID, Rank: i + 1, Reason: reason})
		} else {
			admitted = append(admitted, m)
		}
	}
	switch {
	case len(matches) == 0:
		p.SearchStatus = "no_matches"
	case len(p.Omitted) == len(matches):
		p.SearchStatus = "no_admitted_matches"
	}
	return admitted, reader.tree.checkRoot()
}

func (p *preview) addMatch(it item, key location, seen map[location]int, rank, limit int) (bool, error) {
	idx, alias := seen[key]
	var value any = it
	separator := 0
	if alias {
		value = it.Citations[0]
		separator = 1 // append to a nonempty citations array
	} else {
		if len(it.Text) > limit-p.PayloadBytes {
			return false, nil
		}
		if len(p.Payload.Items) > 0 {
			separator = 1 // append to a nonempty items array
		}
	}
	data, err := canonical(value)
	if err != nil {
		return false, err
	}
	delta := separator + len(data)
	if delta > limit-p.PayloadBytes {
		return false, nil
	}
	if alias {
		p.Payload.Items[idx].Citations = append(p.Payload.Items[idx].Citations, it.Citations[0])
	} else {
		idx = len(p.Payload.Items)
		p.Payload.Items = append(p.Payload.Items, it)
		seen[key] = idx
	}
	p.PayloadBytes += delta
	p.Included = append(p.Included, included{Citations: it.Citations, Reason: "search", ItemIndex: idx, Rank: rank})
	return true, nil
}
