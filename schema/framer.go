package schema

import (
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/framer"
)

func GetFramerSchema() *jsonschema.Schema {

	framerSchema := &jsonschema.Schema{
		Schema:      "https://json-schema.org/draft/2020-12/schema",
		ID:          "https://showbridge.io/framer.schema.json",
		Title:       "Framer",
		Description: "framer configuration",
		Type:        "object",
	}

	framerDefinitionSchemas := []*jsonschema.Schema{}
	for _, proc := range framer.GetFramerRegistrations() {
		framerSchema := &jsonschema.Schema{
			ID:   proc.Type,
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"type": {
					Const: jsonschema.Ptr[any](proc.Type),
				},
			},
			Required:             []string{"type"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		}
		if proc.Title != "" {
			framerSchema.Title = proc.Title
		}
		if proc.Description != "" {
			framerSchema.Description = proc.Description
		}
		if proc.ParamsSchema != nil {
			framerSchema.Properties["params"] = proc.ParamsSchema
			if len(proc.ParamsSchema.Required) > 0 {
				framerSchema.Required = append(framerSchema.Required, "params")
			}
		}
		framerDefinitionSchemas = append(framerDefinitionSchemas, framerSchema)
	}

	slices.SortFunc(framerDefinitionSchemas, SchemaCmp)
	framerSchema.OneOf = framerDefinitionSchemas
	return framerSchema
}
