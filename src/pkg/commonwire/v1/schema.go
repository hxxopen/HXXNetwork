package commonwire

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Schemas embeds the canonical local schema package for offline registries.
//
//go:embed schemas/**/*.json
var Schemas embed.FS

// SchemaRegistry returns schema resources indexed by their declared $id.
func SchemaRegistry() (map[string]json.RawMessage, error) {
	registry := make(map[string]json.RawMessage)
	err := fs.WalkDir(Schemas, "schemas", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || path.Ext(name) != ".json" {
			return nil
		}
		data, err := Schemas.ReadFile(name)
		if err != nil {
			return err
		}
		var header struct {
			ID string `json:"$id"`
		}
		if err := json.Unmarshal(data, &header); err != nil {
			return fmt.Errorf("commonwire: parse %s: %w", name, err)
		}
		if header.ID == "" || !strings.HasPrefix(header.ID, "https://schemas.hxx.network/common/v1.0/") {
			return fmt.Errorf("commonwire: invalid schema id in %s", name)
		}
		if _, exists := registry[header.ID]; exists {
			return fmt.Errorf("commonwire: duplicate schema id %q", header.ID)
		}
		registry[header.ID] = json.RawMessage(data)
		return nil
	})
	return registry, err
}

// SchemaValidator must use Draft 2020-12 and a registry containing SchemaRegistry.
type SchemaValidator interface {
	Validate(schemaID string, document []byte) error
}

// LocalSchemaResolver resolves only schemas embedded in this package.
type LocalSchemaResolver struct {
	registry map[string]json.RawMessage
}

func NewLocalSchemaResolver() (*LocalSchemaResolver, error) {
	registry, err := SchemaRegistry()
	if err != nil {
		return nil, err
	}
	return &LocalSchemaResolver{registry: registry}, nil
}

// Resolve returns a copy of a packaged schema. It never performs network I/O.
func (r *LocalSchemaResolver) Resolve(schemaID string) (json.RawMessage, error) {
	if r == nil {
		return nil, fmt.Errorf("commonwire: nil local schema resolver")
	}
	schema, ok := r.registry[schemaID]
	if !ok {
		return nil, fmt.Errorf("commonwire: schema %q is not in the embedded registry", schemaID)
	}
	return append(json.RawMessage(nil), schema...), nil
}

// ValidateStructure delegates to a full Draft 2020-12 validator rather than
// maintaining an incomplete parallel schema implementation in this package.
func ValidateStructure(validator SchemaValidator, schemaID string, document []byte) error {
	if validator == nil {
		return fmt.Errorf("commonwire: Draft 2020-12 validator is required")
	}
	return validator.Validate(schemaID, document)
}
