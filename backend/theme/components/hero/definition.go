package hero

import (
	"fmt"

	"github.com/a-h/templ"

	"root-cms/theme/component"
)

// Definition registers the hero for the theme.
func Definition() component.Definition {
	return component.Definition{
		Type:        "hero",
		Title:       "Hero",
		Description: "A heading and an optional subheading at the top of a page.",
		NewProps:    func() any { return &Props{} },
		Validate:    Validate,
		Render:      Render,
		Example: func() any {
			return &Props{Heading: "Welcome", Subheading: "Built with Root CMS", Align: "left"}
		},
	}
}

// Render turns props into the component.
func Render(props any) (templ.Component, error) {
	p, ok := props.(*Props)
	if !ok {
		return nil, fmt.Errorf("hero: invalid props %T", props)
	}

	return Hero(*p), nil
}
