// Package content is the overlay over the theme: component discovery, block
// validation, the JSON Schemas the admin editor builds forms from, and page
// templates.
package content

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/invopop/jsonschema"

	"root-cms/internal/page"
	"root-cms/theme"
	"root-cms/theme/component"
)

const maxBlockLabelLength = 100

// Component is one discoverable block type.
type Component struct {
	Type        string
	Title       string
	Description string
	Schema      map[string]any
	Example     map[string]any
}

// Registry validates blocks and answers component discovery.
type Registry struct {
	definitions []component.Definition
	byType      map[string]component.Definition
	components  []Component
}

// NewRegistry derives the JSON Schema of every component at startup.
func NewRegistry() *Registry {
	definitions := theme.Definitions()
	registry := &Registry{
		definitions: definitions,
		byType:      make(map[string]component.Definition, len(definitions)),
		components:  make([]Component, 0, len(definitions)),
	}

	for _, definition := range definitions {
		registry.byType[definition.Type] = definition

		schema := jsonschema.Reflect(definition.NewProps())
		registry.components = append(registry.components, Component{
			Type:        definition.Type,
			Title:       definition.Title,
			Description: definition.Description,
			Schema:      toMap(schema),
			Example:     toMap(definition.Example()),
		})
	}

	return registry
}

// Components lists every block type with its schema and an example.
func (r *Registry) Components() []Component {
	return r.components
}

// HasType reports whether a component type is registered.
func (r *Registry) HasType(componentType string) bool {
	_, ok := r.byType[componentType]
	return ok
}

// Example returns a valid props object for a type. It is what a new template
// slot starts from.
func (r *Registry) Example(componentType string) (map[string]any, bool) {
	definition, ok := r.byType[componentType]
	if !ok {
		return nil, false
	}

	return toMap(definition.Example()), true
}

// Validate checks page blocks, normalizes props and fills missing block ids.
// It returns every problem, not only the first one.
func (r *Registry) Validate(
	ctx context.Context,
	siteID uuid.UUID,
	blocks []page.Block,
) ([]page.Block, []page.Problem, error) {
	_ = ctx
	_ = siteID

	normalized := make([]page.Block, 0, len(blocks))
	seen := make(map[string]bool, len(blocks))
	problems := make([]page.Problem, 0)

	for index, block := range blocks {
		prefix := fmt.Sprintf("/blocks/%d", index)

		id := block.ID
		if id == "" {
			id = uuid.NewString()
		}
		if seen[id] {
			problems = append(problems, page.Problem{
				Code:    "invalid_block",
				Message: fmt.Sprintf("duplicate block id %q", id),
				Pointer: prefix + "/id",
			})
		}
		seen[id] = true

		label := strings.TrimSpace(block.Label)
		if utf8.RuneCountInString(label) > maxBlockLabelLength {
			problems = append(problems, page.Problem{
				Code:    "invalid_label",
				Message: fmt.Sprintf("block label is longer than %d characters", maxBlockLabelLength),
				Pointer: prefix + "/label",
			})
		}

		definition, ok := r.byType[block.Type]
		if !ok {
			problems = append(problems, page.Problem{
				Code:    "unknown_component",
				Message: fmt.Sprintf("unknown component type %q", block.Type),
				Pointer: prefix + "/type",
			})
			continue
		}

		typed, err := theme.Decode(definition, block.Props)
		if err != nil {
			problems = append(problems, page.Problem{
				Code:    "invalid_props",
				Message: strings.TrimPrefix(err.Error(), "decoding props: "),
				Pointer: prefix + "/props",
			})
			continue
		}

		for _, problem := range definition.Validate(typed) {
			pointer := prefix + "/props"
			if problem.Path != "" {
				pointer += problem.Path
			}
			problems = append(problems, page.Problem{
				Code:    "invalid_props",
				Message: problem.Message,
				Pointer: pointer,
			})
		}

		normalized = append(normalized, page.Block{
			ID:     id,
			SlotID: block.SlotID,
			Type:   block.Type,
			Label:  label,
			Props:  toMap(typed),
		})
	}

	return normalized, problems, nil
}

func toMap(value any) map[string]any {
	raw, err := json.Marshal(value)
	if err != nil {
		return map[string]any{}
	}

	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		return map[string]any{}
	}

	return result
}
