// Command tracker-export turns selected fields from a local tracker snapshot into
// factory v1 context files. It has no factory or tracker dependencies.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type ref struct {
	Instance string `json:"instance"`
	ID       string `json:"id"`
}

type record struct {
	ref      `json:",inline"`
	Type     string                    `json:"type"`
	TypeID   string                    `json:"type_id"`
	Revision string                    `json:"revision"`
	Fields   map[string]jsontext.Value `json:"fields"`
	Links    map[string][]ref          `json:"links"`
}

type step struct {
	Instance  string `json:"instance"`
	Namespace string `json:"namespace"`
	Type      string `json:"type"`
	TypeID    string `json:"type_id"`
	Field     string `json:"field"`
	Via       string `json:"via"`
	FromStep  *int   `json:"from_step"`
	Optional  bool   `json:"optional"`
}

func (s step) validTypeSelector() bool {
	if s.TypeID != "" {
		return s.Type == "" && slug.MatchString(s.TypeID)
	}
	return strings.TrimSpace(s.Type) != ""
}

func (s step) matches(r *record) bool {
	if s.TypeID != "" {
		return r.TypeID == s.TypeID
	}
	return r.Type == s.Type
}

// The example uses portable slugs for identifiers and opaque revision tokens.
var slug = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func readJSON(path string, value any) error {
	f, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		if pathErr, ok := errors.AsType[*os.PathError](err); ok {
			return fmt.Errorf("cannot open input: %w", pathErr.Err)
		}
		return errors.New("cannot open input")
	}
	defer f.Close()
	if err := json.UnmarshalRead(f, value, json.RejectUnknownMembers(true)); err != nil {
		// Decoder messages can quote private fields and values. Return only the offset.
		if syntax, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
			return fmt.Errorf("invalid JSON near byte %d", syntax.ByteOffset)
		}
		if shape, ok := errors.AsType[*json.SemanticError](err); ok {
			return fmt.Errorf("invalid record shape near byte %d", shape.ByteOffset)
		}
		return errors.New("cannot decode input")
	}
	return nil
}

type object = map[string]any

type file struct {
	name string
	data []byte
}

type export []file

func (e *export) add(name string, data []byte) {
	*e = append(*e, file{name, data})
}

func (e *export) addJSON(name string, doc object) error {
	data, err := json.Marshal(doc, json.Deterministic(true), jsontext.WithIndent("  "))
	if err == nil {
		e.add(name, append(data, '\n'))
	}
	return err
}

// Resolve only explicit instance-and-ID links, per specs/003-task-context-and-skills.md:249.
func build(profile []step, records []record, ticket string) (export, error) {
	if len(profile) == 0 || len(profile) > 128 {
		return nil, errors.New("expected 1 to 128 mapping steps")
	}
	if !slug.MatchString(ticket) {
		return nil, errors.New("invalid assigned ticket ID")
	}
	index := make(map[ref]*record, len(records))
	for i := range records {
		r := &records[i]
		if _, exists := index[r.ref]; exists {
			index[r.ref] = nil // An ambiguous identity matters only if the profile selects it.
		} else {
			index[r.ref] = r
		}
	}

	var out export
	seen := make(map[ref]bool)
	catalogs := make(map[string][]object)
	owners := make(map[string]string)
	var namespaces, paths []string
	var selections []object
	// Keep the declared step numbers stable even when a branch has no records.
	// Per specs/003-task-context-and-skills.md:288.
	selected := make([]*record, len(profile))
	for i, s := range profile {
		if !slug.MatchString(s.Instance) || !slug.MatchString(s.Namespace) ||
			s.Namespace != strings.ToLower(s.Namespace) || s.Namespace == "request" ||
			!s.validTypeSelector() ||
			s.Field == "" || (i == 0) != (s.Via == "") || (i == 0 && s.Optional) {
			return nil, fmt.Errorf("invalid mapping at step %d", i+1)
		}
		// from_step chooses the source of the link; the link target is this step's
		// new selection. Per specs/003-task-context-and-skills.md:252.
		from := i
		if s.FromStep != nil {
			from = *s.FromStep
			if from < 1 || from > i {
				return nil, fmt.Errorf("mapping step %d: from_step must identify an earlier step", i+1)
			}
		}
		key := ref{s.Instance, ticket}
		if from > 0 {
			source := selected[from-1]
			if source == nil {
				continue
			}
			targets, present := source.Links[s.Via]
			if s.Optional && len(targets) == 0 {
				if present && targets == nil {
					return nil, fmt.Errorf("%s:%s link %q must be an array", source.Instance, source.ID, s.Via)
				}
				continue
			}
			if len(targets) != 1 {
				return nil, fmt.Errorf("%s:%s expected one %q link to %s, found %d", source.Instance, source.ID, s.Via, s.Instance, len(targets))
			}
			if targets[0].Instance != s.Instance || !slug.MatchString(targets[0].ID) {
				return nil, fmt.Errorf("%s:%s needs a valid %q link to instance %s", source.Instance, source.ID, s.Via, s.Instance)
			}
			key = targets[0]
		}
		r, found := index[key]
		if found && r == nil {
			return nil, fmt.Errorf("duplicate snapshot identity %s:%s", key.Instance, key.ID)
		}
		if !found || !slug.MatchString(r.Revision) {
			return nil, fmt.Errorf("%s:%s missing or ineligible for mapping step %d", key.Instance, key.ID, i+1)
		}
		if strings.TrimSpace(r.Type) == "" {
			return nil, fmt.Errorf("%s:%s missing native type label", key.Instance, key.ID)
		}
		if !s.matches(r) {
			return nil, fmt.Errorf("%s:%s does not match type selector at step %d", key.Instance, key.ID, i+1)
		}
		if seen[key] {
			return nil, fmt.Errorf("repeated snapshot identity %s:%s", key.Instance, key.ID)
		}
		var field string
		if err := json.Unmarshal(r.Fields[s.Field], &field); err != nil || strings.TrimSpace(field) == "" {
			return nil, fmt.Errorf("%s:%s needs a text field %q", key.Instance, key.ID, s.Field)
		}
		id := s.Namespace + ":" + r.ID
		if owners[s.Namespace] != "" && owners[s.Namespace] != s.Instance {
			return nil, fmt.Errorf("conflicting catalog identity %s", id)
		}
		seen[key] = true
		if owners[s.Namespace] == "" {
			owners[s.Namespace] = s.Instance
			namespaces = append(namespaces, s.Namespace)
			paths = append(paths, "exports/"+s.Namespace+".json")
		}
		label := r.Type + " " + r.ID
		excerpt := []byte(label + "\n" + strings.TrimSuffix(field, "\n") + "\n")
		name := fmt.Sprintf("record-%d.txt", i+1)
		out.add(name, excerpt)
		catalogs[s.Namespace] = append(catalogs[s.Namespace], object{
			"id": r.ID, "kind": "source", "description": label, "path": "exports/" + name,
			"lines": [2]int{1, bytes.Count(excerpt, []byte{'\n'})}, "range_sha256": fmt.Sprintf("%x", sha256.Sum256(excerpt)),
			"origin": object{"ref": r.Instance + ":" + r.ID, "revision": r.Revision},
		})
		selections = append(selections, object{"source": id})
		selected[i] = r
	}
	for _, ns := range namespaces {
		if err := out.addJSON(ns+".json", object{"version": 1, "namespace": ns, "entries": catalogs[ns]}); err != nil {
			return nil, err
		}
	}
	if err := out.addJSON("request.json", object{"version": 1, "catalogs": paths, "select": selections}); err != nil {
		return nil, err
	}
	return out, nil
}

// Reserve the destination in one operation. Publish the complete request last.
func (e export) publish() (publishErr error) {
	if err := os.Mkdir("exports", 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("a fresh exports destination is required")
		}
		return err
	}
	root, err := os.OpenRoot("exports")
	if err != nil {
		return err
	}
	defer root.Close()
	for _, f := range e {
		name := f.name
		if name == "request.json" {
			name = ".request.tmp"
		}
		dst, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		if name == ".request.tmp" {
			defer func() {
				if publishErr != nil {
					_ = root.Remove(".request.tmp")
				}
			}()
		}
		_, writeErr := dst.Write(f.data)
		if err := errors.Join(writeErr, dst.Close()); err != nil {
			return err
		}
	}
	return root.Rename(".request.tmp", "request.json")
}

func run(args []string) error {
	if len(args) != 3 {
		return errors.New("usage: tracker-export PROFILE.json SNAPSHOT.json TICKET")
	}
	var profile []step
	if err := readJSON(args[0], &profile); err != nil {
		return fmt.Errorf("profile: %w", err)
	}
	var records []record
	if err := readJSON(args[1], &records); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	output, err := build(profile, records, args[2])
	if err != nil {
		return err
	}
	return output.publish()
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
