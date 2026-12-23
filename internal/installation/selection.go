package installation

import (
	"context"
	"os"
	"strings"

	"github.com/anoop2811/software-factory-template/internal/staging"
)

// SelectedAsset is an inert projection, not authentication or mutation authority.
// docs/adr/0101-go-release-handoff.md:148.
type SelectedAsset struct {
	Path    string
	Data    []byte
	Mode    os.FileMode
	Runtime bool
}

// PrivateIgnoreRules is shared by fresh initialization and journaled upgrades.
func PrivateIgnoreRules() []string {
	return []string{"/.factory/bin/", "/.factory/assets/", "/.factory/installation.current", "/.factory/installation-transactions/", "/.factory/backups/"}
}

// Selection shares the reviewed role generators between fresh init and upgrades.
func Selection(ctx context.Context, image staging.Inspection, inputs map[string]string) ([]SelectedAsset, error) {
	return selectionForRoles(ctx, image, inputs, rolesForImage(image))
}

// Historical selections keep their own role and descriptor closure.
// docs/adr/0115-frozen-rc3-recipe-compatibility.md:30.
func selectionForRoles(ctx context.Context, image staging.Inspection, inputs map[string]string, recipe []role) ([]SelectedAsset, error) {
	return projectSelection(ctx, image, image, inputs, recipe)
}

// DeveloperSelection retains the authenticated origin's public bytes while
// binding private files and binary identity to the native host.
// specs/005-developer-setup.md:26.
func DeveloperSelection(ctx context.Context, origin, host staging.Inspection, inputs map[string]string) ([]SelectedAsset, error) {
	if origin.Runtime.Target != host.Runtime.Target {
		if _, historical := historicalRoles(origin); historical {
			return nil, conflict("this launcher requires the original platform; ask the team to upgrade the project first")
		}
	}
	return projectSelection(ctx, origin, host, inputs, rolesForImage(host))
}

func projectSelection(ctx context.Context, origin, image staging.Inspection, inputs map[string]string, recipe []role) ([]SelectedAsset, error) {
	var result []SelectedAsset
	var actions []Action
	for _, row := range recipe {
		if row.Operation == "retire" {
			continue
		}
		source := image
		if !strings.HasPrefix(row.Path, ".factory/") {
			source = origin
		}
		data, err := generate(ctx, row, source, inputs)
		if err != nil {
			return nil, err
		}
		mode := modeFor(row)
		after := bytesImage(data, uint32(mode))
		binary := row.Path == ".factory/bin/factory-runtime"
		if binary {
			after.SHA256, after.Bytes = image.Runtime.SHA256, image.BinaryBytes
		}
		actions = append(actions, Action{Path: row.Path, After: after})
		result = append(result, SelectedAsset{Path: row.Path, Data: data, Mode: mode, Runtime: binary})
	}
	data, err := descriptorForRoles(image, actions, recipe)
	if err != nil {
		return nil, err
	}
	for index := range result {
		if result[index].Path == ".factory/installation.current" {
			result[index].Data = data
		}
	}
	return result, ctx.Err()
}
