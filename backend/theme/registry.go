// Package theme is the compile-time component library of the built-in theme.
// Every available block is listed here explicitly; there is no reflection or
// directory scanning at runtime.
package theme

import (
	_ "embed"
	"fmt"

	"github.com/a-h/templ"

	"root-cms/theme/component"
	"root-cms/theme/components/hero"
	"root-cms/theme/components/richtext"
)

// CSS is the stylesheet of the built-in theme, served at /assets/theme.css.
//
//go:embed theme.css
var CSS []byte

// Definitions lists every component a page can contain.
func Definitions() []component.Definition {
	return []component.Definition{
		hero.Definition(),
		richtext.Definition(),
	}
}

// Lookup finds a component definition by type.
func Lookup(componentType string) (component.Definition, bool) {
	for _, definition := range Definitions() {
		if definition.Type == componentType {
			return definition, true
		}
	}

	return component.Definition{}, false
}

// Render turns stored props into a component. It is used by the public
// renderer, where blocks were already validated on write.
func Render(componentType string, props map[string]any) (templ.Component, error) {
	definition, ok := Lookup(componentType)
	if !ok {
		return nil, fmt.Errorf("unknown component type %q", componentType)
	}

	typed, err := Decode(definition, props)
	if err != nil {
		return nil, err
	}

	return definition.Render(typed)
}
