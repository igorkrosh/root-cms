// Package layouts is the registry of page layouts the application can render.
// A layout is a Laravel view under resources/views/layouts; the database stores
// only the layout's name.
package layouts

// Layout is one page shell a page type may name.
type Layout struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	View  string `json:"-"`
}

// List is the API and panel shape of the available layouts.
type List struct {
	Items []Layout `json:"items"`
	Total int64    `json:"total"`
}

// All lists the layouts a page type may name.
//
// shortcut: the templ theme registry is not compiled on this branch; keep this
// list in sync with backend/theme/layouts until the renderer ports.
func All() []Layout {
	return []Layout{
		{Name: "base", Title: "Base", View: "layouts.base"},
	}
}

// Available returns the list the panel and the API show.
func Available() List {
	items := All()

	return List{Items: items, Total: int64(len(items))}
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

// Exists reports whether the code ships a layout with this name.
func Exists(name string) bool {
	_, ok := Lookup(name)

	return ok
}
