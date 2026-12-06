package contextcmd

import (
	"cmp"
	"context"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// Decision 192. Ranking and request identity follow specs/003-task-context-and-skills.md:86.
const (
	searchCandidateLimit = 64
	searchIDByteLimit    = 4 << 20
)

type searchRequest struct {
	Query string `json:"query"`
	Scope string `json:"scope"`
}

type omission struct {
	ID     string `json:"id"`
	Rank   int    `json:"rank"`
	Reason string `json:"reason"`
}

func isWordRune(r rune) bool      { return unicode.IsLetter(r) || unicode.IsDigit(r) }
func hasSearchWord(s string) bool { return strings.IndexFunc(s, isWordRune) >= 0 }

// SimpleFold cycles through equivalent code points in ascending order.
// Choosing the smallest distinguishes simple folding from full case conversion.
func foldedRune(r rune) rune {
	for {
		next := unicode.SimpleFold(r)
		if next <= r {
			return next
		}
		r = next
	}
}

type words map[string]bool

func (set words) add(text string, query, already words) {
	for word := range strings.FieldsFuncSeq(text, func(r rune) bool { return !isWordRune(r) }) {
		key := strings.Map(foldedRune, word)
		if (query == nil || query[key]) && !already[key] {
			set[key] = true
		}
	}
}

type match struct {
	entry catalogEntry
	score int
}

func (search searchRequest) rank(ctx context.Context, index catalogIndex) ([]match, error) {
	query := words{}
	query.add(search.Query, nil, nil)
	var matches []match
	var count, idBytes int
	descendants := search.Scope + "/"
	for namespace, entries := range index {
		// A namespace is part of every qualified ID. Tokenize it only once.
		common := words{}
		common.add(namespace, query, nil)
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			scope := "."
			if entry.Scope != nil {
				scope = filepath.Clean(*entry.Scope)
			}
			if entry.Kind != "source" || (search.Scope != "." && scope != search.Scope && !strings.HasPrefix(scope, descendants)) {
				continue
			}
			hits := words{}
			hits.add(entry.ID, query, common)
			hits.add(entry.Description, query, common)
			for _, tag := range entry.Tags {
				hits.add(tag, query, common)
			}
			score := len(common) + len(hits)
			if score == 0 {
				continue
			}
			count++
			if count > searchCandidateLimit {
				return nil, invalid("search matches more than %d sources; narrow the query or scope", searchCandidateLimit)
			}
			idBytes += len(namespace) + 1 + len(entry.ID)
			if idBytes > searchIDByteLimit {
				// Count remaining matches without expanding their IDs. Count
				// refusal takes precedence regardless of catalog map order.
				continue
			}
			entry.ID = namespace + ":" + entry.ID
			matches = append(matches, match{entry, score})
		}
	}
	if idBytes > searchIDByteLimit {
		return nil, invalid("search result IDs exceed %d bytes; narrow the query or scope", searchIDByteLimit)
	}
	slices.SortFunc(matches, func(a, b match) int {
		if a.score != b.score {
			return cmp.Compare(b.score, a.score)
		}
		return cmp.Compare(a.entry.ID, b.entry.ID)
	})
	return matches, nil
}
