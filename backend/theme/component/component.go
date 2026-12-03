// Package component is the contract between the theme registry and the
// component packages. It exists so a component keeps no dependency on the
// registry that imports it.
package component

import (
	"github.com/a-h/templ"
)

// Problem is one invalid field of a component's props. Path is relative to the
// props object, for example "/heading".
type Problem struct {
	Path    string
	Message string
}

// Definition describes one component type: how to decode its props, how to
// validate and normalize them, and how to render them.
type Definition struct {
	Type        string
	Title       string
	Description string

	// NewProps returns a pointer to a zero Props struct.
	NewProps func() any
	// Validate reports problems and may normalize the props in place, for
	// example by sanitizing rich text.
	Validate func(any) []Problem
	// Render turns decoded props into a component.
	Render func(any) (templ.Component, error)
	// Example returns a valid props object a caller can start from.
	Example func() any
}

// Meta is what a page layout needs from the page and the site.
type Meta struct {
	Title       string
	Description string
	Canonical   string
	SiteName    string
	NoIndex     bool
}
