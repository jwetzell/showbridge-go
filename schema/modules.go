package schema

import (
	"encoding/json"
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/module"
)

func GetModulesSchema() *jsonschema.Schema {

	modulesSchema := &jsonschema.Schema{
		Schema:      "https://json-schema.org/draft/2020-12/schema",
		ID:          "https://showbridge.io/modules.schema.json",
		Title:       "Modules",
		Description: "module configurations",
		Type:        "array",
		Default:     json.RawMessage(`[]`),
	}

	moduleDefinitionSchemas := []*jsonschema.Schema{}
	for _, mod := range module.GetModuleRegistrations() {
		moduleSchema := &jsonschema.Schema{
			ID:   mod.Type,
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"id": {
					Type:      "string",
					MinLength: new(1),
				},
				"type": {
					Const: jsonschema.Ptr[any](mod.Type),
				},
			},
			Required:             []string{"id", "type"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		}
		if mod.Title != "" {
			moduleSchema.Title = mod.Title
		}
		if mod.Description != "" {
			moduleSchema.Description = mod.Description
		}
		if mod.ParamsSchema != nil {
			moduleSchema.Properties["params"] = mod.ParamsSchema
			if len(mod.ParamsSchema.Required) > 0 {
				moduleSchema.Required = append(moduleSchema.Required, "params")
			}
		}
		moduleDefinitionSchemas = append(moduleDefinitionSchemas, moduleSchema)
	}
	slices.SortFunc(moduleDefinitionSchemas, SchemaCmp)
	modulesSchema.Items = &jsonschema.Schema{
		OneOf: moduleDefinitionSchemas,
	}
	return modulesSchema
}
