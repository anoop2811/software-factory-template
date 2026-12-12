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
	Revision string                    `json:"revision"`
	Fields   map[string]jsontext.Value `json:"fields"`
	Links    map[string][]ref          `json:"links"`
}

type step struct {
	Instance  string `json:"instance"`
	Namespace string `json:"namespace"`
	Type      string `json:"type"`
	Field     string `json:"field"`
	Via       string `json:"via"`
}

// The example uses portable slugs for identifiers and opaque revision tokens.
var slug = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func readJSON(path string, value any) error {
	f, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return errors.New("cannot open input")
	}
	defer f.Close()
	if err := json.UnmarshalRead(f, value, json.RejectUnknownMembers(true)); err != nil {
		return errors.New("invalid input JSON or record shape")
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
	if len(profile) == 0 || len(profile) > 128 || !slug.MatchString(ticket) {
		return nil, errors.New("expected 1 to 128 mapping steps and a ticket ID")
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
	identities := make(map[string]bool)
	catalogs := make(map[string][]object)
	owners := make(map[string]string)
	var namespaces, paths []string
	var selections []object
	var previous *record
	key := ref{profile[0].Instance, ticket}
	for i, s := range profile {
		if !slug.MatchString(s.Instance) || !slug.MatchString(s.Namespace) ||
			s.Namespace != strings.ToLower(s.Namespace) || s.Namespace == "request" ||
			s.Type == "" || s.Field == "" || (i == 0) != (s.Via == "") {
			return nil, fmt.Errorf("invalid mapping at step %d", i+1)
		}
		if previous != nil {
			targets := previous.Links[s.Via]
			if len(targets) != 1 || targets[0].Instance != s.Instance || !slug.MatchString(targets[0].ID) {
				return nil, fmt.Errorf("%s:%s needs one %q link to %s", previous.Instance, previous.ID, s.Via, s.Instance)
			}
			key = targets[0]
		}
		r, found := index[key]
		if found && r == nil {
			return nil, fmt.Errorf("duplicate snapshot identity %s:%s", key.Instance, key.ID)
		}
		if !found || r.Type != s.Type || !slug.MatchString(r.Revision) {
			return nil, fmt.Errorf("%s:%s missing or ineligible for mapping step %d", key.Instance, key.ID, i+1)
		}
		var field string
		if err := json.Unmarshal(r.Fields[s.Field], &field); err != nil || strings.TrimSpace(field) == "" {
			return nil, fmt.Errorf("%s:%s needs a text field %q", key.Instance, key.ID, s.Field)
		}
		id := s.Namespace + ":" + r.ID
		if identities[id] || (owners[s.Namespace] != "" && owners[s.Namespace] != s.Instance) {
			return nil, fmt.Errorf("conflicting catalog identity %s", id)
		}
		identities[id] = true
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
		previous = r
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

// Stage the whole bundle privately. Concurrent exporters can only publish a complete,
// nonempty directory. An existing destination (including an empty directory) is retained.
func (e export) publish() (err error) {
	if _, err := os.Lstat("exports"); !errors.Is(err, os.ErrNotExist) {
		return errors.New("a fresh exports destination is required")
	}
	stage, err := os.MkdirTemp(".", ".tracker-export-")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(stage) // Only the private staging directory from this invocation.
		}
	}()
	root, err := os.OpenRoot(stage)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, f := range e {
		if err := root.WriteFile(f.name, f.data, 0600); err != nil {
			return err
		}
	}
	return os.Rename(stage, "exports")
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
