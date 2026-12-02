// Package hero is the landing hero component.
package hero

import (
	"fmt"
	"strings"

	"root-cms/theme/component"
)

// Props is the JSON Schema source of truth for the hero block.
type Props struct {
	Heading    string `json:"heading" jsonschema:"title=Heading,minLength=1,maxLength=120"`
	Subheading string `json:"subheading,omitempty" jsonschema:"title=Subheading,maxLength=200"`
	Align      string `json:"align,omitempty" jsonschema:"title=Alignment,enum=left,enum=center,enum=right,default=left"`
}

// Validate checks the required fields and normalizes the alignment.
func Validate(props any) []component.Problem {
	p, ok := props.(*Props)
	if !ok {
		return []component.Problem{{Message: "invalid props"}}
	}

	p.Heading = strings.TrimSpace(p.Heading)
	p.Subheading = strings.TrimSpace(p.Subheading)

	var problems []component.Problem

	if p.Heading == "" {
		problems = append(problems, component.Problem{
			Path:    "/heading",
			Message: "the heading is required",
		})
	}

	switch p.Align {
	case "":
		p.Align = "left"
	case "left", "center", "right":
	default:
		problems = append(problems, component.Problem{
			Path:    "/align",
			Message: fmt.Sprintf("unknown alignment %q", p.Align),
		})
	}

	return problems
}
