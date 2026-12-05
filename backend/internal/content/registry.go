// Package content is the overlay over the theme: component discovery, block
// validation and the JSON Schemas the admin editor builds forms from.
package content

import (
	"bytes"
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

// PatternLookup checks that a pattern block pins a real pattern version.
type PatternLookup interface {
	PatternVersionExists(ctx context.Context, siteID, patternID, versionID uuid.UUID) (bool, error)
}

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
	patterns    PatternLookup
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

// UsePatterns makes the registry able to validate pattern blocks. It is called
// once at wiring time; the registry stays pure until then.
func (r *Registry) UsePatterns(patterns PatternLookup) {
	r.patterns = patterns
}

// Components lists every block type with its schema and an example.
func (r *Registry) Components() []Component {
	return r.components
}

// Validate checks page blocks, including pattern pins.
func (r *Registry) Validate(
	ctx context.Context,
	siteID uuid.UUID,
	blocks []page.Block,
) ([]page.Block, []page.Problem, error) {
	return r.validate(ctx, siteID, blocks, true)
}

// ValidateForPattern checks blocks of a pattern. Patterns cannot nest.
func (r *Registry) ValidateForPattern(
	ctx context.Context,
	siteID uuid.UUID,
	blocks []page.Block,
) ([]page.Block, []page.Problem, error) {
	return r.validate(ctx, siteID, blocks, false)
}

// validate checks every block, normalizes props and fills missing block ids.
// It returns every problem, not only the first one.
func (r *Registry) validate(
	ctx context.Context,
	siteID uuid.UUID,
	blocks []page.Block,
	allowPattern bool,
) ([]page.Block, []page.Problem, error) {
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

		if block.Type == PatternType {
			if !allowPattern {
				problems = append(problems, page.Problem{
					Code:    "invalid_block",
					Message: "a pattern cannot contain another pattern",
					Pointer: prefix + "/type",
				})
				continue
			}

			props, patternProblems, err := r.validatePatternBlock(ctx, siteID, block.Props)
			if err != nil {
				return nil, nil, err
			}
			for _, problem := range patternProblems {
				problems = append(problems, page.Problem{
					Code:    "invalid_props",
					Message: problem.Message,
					Pointer: prefix + "/props" + problem.Path,
				})
			}
			if len(patternProblems) == 0 {
				normalized = append(normalized, page.Block{
					ID:    id,
					Type:  block.Type,
					Label: label,
					Props: props,
				})
			}
			continue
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
			ID:    id,
			Type:  block.Type,
			Label: label,
			Props: toMap(typed),
		})
	}

	return normalized, problems, nil
}

func (r *Registry) validatePatternBlock(
	ctx context.Context,
	siteID uuid.UUID,
	raw map[string]any,
) (map[string]any, []component.Problem, error) {
	var props PatternProps

	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, []component.Problem{{Message: "invalid props"}}, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&props); err != nil {
		return nil, []component.Problem{{Message: "invalid props: " + err.Error()}}, nil
	}

	patternID, err := uuid.Parse(strings.TrimSpace(props.PatternID))
	if err != nil {
		return nil, []component.Problem{{
			Path:    "/pattern_id",
			Message: "the pattern id must be a uuid",
		}}, nil
	}

	versionID, err := uuid.Parse(strings.TrimSpace(props.PatternVersionID))
	if err != nil {
		return nil, []component.Problem{{
			Path:    "/pattern_version_id",
			Message: "the pattern version id must be a uuid",
		}}, nil
	}

	if r.patterns == nil {
		return nil, []component.Problem{{
			Message: "pattern blocks are not available",
		}}, nil
	}

	exists, err := r.patterns.PatternVersionExists(ctx, siteID, patternID, versionID)
	if err != nil {
		return nil, nil, fmt.Errorf("checking pattern version: %w", err)
	}
	if !exists {
		return nil, []component.Problem{{
			Path:    "/pattern_version_id",
			Message: "no such pattern version in this site",
		}}, nil
	}

	return map[string]any{
		"pattern_id":         patternID.String(),
		"pattern_version_id": versionID.String(),
	}, nil, nil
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
