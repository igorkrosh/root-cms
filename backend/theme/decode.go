package theme

import (
	"bytes"
	"encoding/json"
	"fmt"

	"root-cms/theme/component"
)

// Decode unmarshals stored props into the component's typed Props struct.
// Unknown fields are rejected so a typo in a prop name cannot pass silently.
func Decode(definition component.Definition, props map[string]any) (any, error) {
	raw, err := json.Marshal(props)
	if err != nil {
		return nil, fmt.Errorf("encoding props: %w", err)
	}

	typed := definition.NewProps()

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(typed); err != nil {
		return nil, fmt.Errorf("decoding props: %w", err)
	}

	return typed, nil
}
