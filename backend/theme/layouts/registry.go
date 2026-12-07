// Package layouts is the compile-time page layout library of the built-in
// theme. Layouts own the document shell; the database stores only a name.
package layouts

import (
	"github.com/a-h/templ"

	"root-cms/theme/component"
)

// Layout is one page shell the theme can render.
type Layout struct {
	Name   string
	Title  string
	Render func(meta component.Meta, body templ.Component) templ.Component
}

// All lists the layouts a page template may name.
func All() []Layout {
	return []Layout{
		{
			Name:   "base",
			Title:  "Base",
			Render: Base,
		},
	}
}

// Lookup finds a layout by name.
func Lookup(name string) (Layout, bool) {
	for _, layout := range All() {
		if layout.Name == name {
			return layout, true
		}
	}

	return Layout{}, false
}

// Render renders a page through the named layout. An unknown name falls back to
// base: a stored name can outlive a refactor, and a page must still answer.
func Render(name string, meta component.Meta, body templ.Component) templ.Component {
	layout, ok := Lookup(name)
	if !ok {
		layout, _ = Lookup("base")
	}

	return layout.Render(meta, body)
}
