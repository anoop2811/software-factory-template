package contextcmd

import "path/filepath"

// A valid range starts at one, and valid origins have two nonempty fields.
// The zero values retain the producer's explicit null bindings.
// specs/003-task-context-and-skills.md:181.
type sourceSummary struct {
	path, sourceID, sourcePath, sourceHash string
	lines                                  [2]int64
	origin                                 catalogOrigin
}

func (s sourceSummary) matches(c citation) bool {
	var lines [2]int64
	if c.Lines != nil {
		lines = [2]int64{int64(c.Lines[0]), int64(c.Lines[1])}
	}
	var origin catalogOrigin
	if c.Origin != nil {
		origin = *c.Origin
	}
	return s.sourceID == c.ID && s.sourcePath == c.Path && s.sourceHash == c.SHA256 && s.lines == lines && s.origin == origin
}

type selectedMaterial struct {
	catalogEntry
	useSummary bool
}

// Retain the first encounter order. Shared originals and summary files use one
// descriptor-checked snapshot and count once against the read allowance.
func selectedPaths(selected []selectedMaterial) []string {
	var paths []string
	seen := make(map[string]bool)
	add := func(path string) {
		if !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	for _, m := range selected {
		add(filepath.Clean(m.Path))
		if m.useSummary {
			add(m.summary.path)
		}
	}
	return paths
}

func (m selectedMaterial) resolve(index map[string]lineSource) (item, location, error) {
	original, key, err := index[filepath.Clean(m.Path)].material(m.catalogEntry)
	if err != nil || !m.useSummary {
		return original, key, err
	}
	if !m.summary.matches(original.Citations[0]) {
		return item{}, location{}, invalid("stale summary binding; regenerate it for the current source")
	}
	// The whole summary file supplies the text. Its citation has no upstream
	// identity of its own. specs/003-task-context-and-skills.md:296.
	summary, key, err := index[m.summary.path].material(catalogEntry{Kind: "source", Path: m.summary.path})
	if err != nil {
		return item{}, location{}, err
	}
	summary.Representation = "summary"
	key.kind = "summary"
	summary.Citations = append(original.Citations, summary.Citations...)
	return summary, key, nil
}
