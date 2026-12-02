package richtext

import (
	"root-cms/theme/component"
)

// Definition registers the rich text block for the theme.
func Definition() component.Definition {
	return component.Definition{
		Type:        "rich_text",
		Title:       "Rich text",
		Description: "Sanitized HTML paragraphs, headings, lists and links.",
		NewProps:    func() any { return &Props{} },
		Validate:    Validate,
		Render:      Render,
		Example: func() any {
			return &Props{HTML: "<p>Hello from Root CMS.</p>"}
		},
	}
}
