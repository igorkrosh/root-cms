// Package richtext is the rich text block. HTML is sanitized on write and again
// before it reaches the raw renderer.
package richtext

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"
	"github.com/microcosm-cc/bluemonday"

	"root-cms/theme/component"
)

// Props is the JSON Schema source of truth for the rich text block.
type Props struct {
	HTML string `json:"html" jsonschema:"title=HTML,format=textarea,description=Sanitized HTML"`
}

var policy = bluemonday.UGCPolicy()

// Validate sanitizes the HTML in place. Sanitizing is not a validation failure:
// unsafe markup is removed, not rejected.
func Validate(props any) []component.Problem {
	p, ok := props.(*Props)
	if !ok {
		return []component.Problem{{Message: "invalid props"}}
	}

	p.HTML = sanitize(p.HTML)
	return nil
}

// Render sanitizes again, so a row written outside the API still cannot inject
// markup.
func Render(props any) (templ.Component, error) {
	p, ok := props.(*Props)
	if !ok {
		return nil, fmt.Errorf("richtext: invalid props %T", props)
	}

	return RichText(Props{HTML: sanitize(p.HTML)}), nil
}

func sanitize(value string) string {
	return strings.TrimSpace(policy.Sanitize(value))
}
