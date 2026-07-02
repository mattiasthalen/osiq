// internal/config/commands/generate_config.go
//
// Generate command configuration: metadata + options (single source of truth).

package commands

import "github.com/mattiasthalen/osiq/.ckeletin/pkg/config"

// GenerateMetadata defines all metadata for the generate command.
var GenerateMetadata = config.CommandMetadata{
	Use:   "generate",
	Short: "Generate a Qlik load script from an OSI semantic model",
	Long: `Reads an Open Semantic Interchange (OSI) semantic model (YAML or JSON),
validates it against the pinned OSI schema, and emits a Qlik load script:
the associative data model, metrics as SET variables, dimensions as SET variables.

Connection mapping (OSI database -> Qlik LIB CONNECT name) comes from the
config file keys 'app.connections' and 'app.default_connection'.`,
	ConfigPrefix: "app.generate",
	FlagOverrides: map[string]string{
		"app.generate.input":  "in",
		"app.generate.output": "out",
	},
	Examples: []string{
		"generate --in model.osi.yaml --out app.qvs",
		"generate --in model.osi.yaml --config osiq.yaml",
		"generate --in model.osi.yaml --strict=false",
	},
	SeeAlso: []string{"config validate"},
}

// GenerateOptions returns configuration options for the generate command.
func GenerateOptions() []config.ConfigOption {
	return []config.ConfigOption{
		{
			Key:          "app.generate.input",
			DefaultValue: "",
			Description:  "Path to the OSI semantic model (YAML or JSON)",
			Type:         "string",
			Required:     false,
			Example:      "model.osi.yaml",
		},
		{
			Key:          "app.generate.output",
			DefaultValue: "",
			Description:  "Output .qvs path (empty writes to stdout)",
			Type:         "string",
			Required:     false,
			Example:      "app.qvs",
		},
		{
			Key:          "app.generate.strict",
			DefaultValue: true,
			Description:  "Exit non-zero if any metric is left untranslated",
			Type:         "bool",
			Required:     false,
			Example:      "true",
		},
	}
}

func init() {
	config.RegisterOptionsProvider(GenerateOptions)
}
