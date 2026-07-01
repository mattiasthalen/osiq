package osi

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	sigsyaml "sigs.k8s.io/yaml"
)

//go:embed osi-schema.json
var schemaBytes []byte

// Load reads an OSI model file (YAML or JSON) and validates it against the
// pinned OSI schema before decoding. Any schema violation is a hard error.
func Load(path string) (*Document, error) {
	raw, err := os.ReadFile(path) // #nosec G304 - path is an operator-supplied CLI argument, not untrusted input
	if err != nil {
		return nil, fmt.Errorf("reading OSI model: %w", err)
	}
	jsonBytes := raw
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".json" {
		if jsonBytes, err = sigsyaml.YAMLToJSON(raw); err != nil {
			return nil, fmt.Errorf("parsing %s as YAML: %w", path, err)
		}
	}
	if err := validateAgainstSchema(jsonBytes); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var doc Document
	if err := json.Unmarshal(jsonBytes, &doc); err != nil {
		return nil, fmt.Errorf("decoding OSI model %s: %w", path, err)
	}
	return &doc, nil
}

func validateAgainstSchema(jsonBytes []byte) error {
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(jsonBytes))
	if err != nil {
		return fmt.Errorf("decoding JSON: %w", err)
	}
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaBytes))
	if err != nil {
		return fmt.Errorf("decoding embedded OSI schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("osi-schema.json", schemaDoc); err != nil {
		return fmt.Errorf("registering OSI schema: %w", err)
	}
	schema, err := compiler.Compile("osi-schema.json")
	if err != nil {
		return fmt.Errorf("compiling OSI schema: %w", err)
	}
	if err := schema.Validate(instance); err != nil {
		return fmt.Errorf("OSI schema validation failed: %w", err)
	}
	return nil
}
