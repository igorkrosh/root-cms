// Package layouts is the registry of page layouts the application can render.
// A layout is a Laravel view under resources/views/layouts; the database stores
// only the layout's name.
package layouts

import (
	"io/fs"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/igorkrosh/root-cms/backend/resources"
)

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

// layoutTitle reads the optional `{{/* title: … */}}` comment a layout uses to
// name itself in the panel; without it the file name is title-cased.
var layoutTitle = regexp.MustCompile(`\{\{/\*\s*title:\s*(.+?)\s*\*/\}\}`)

var (
	builtin  = discover(resources.Views, "")
	mu       sync.RWMutex
	extended []Layout
)

// SetExtensions replaces the layouts discovered in the client extension views.
// Files under layouts/ with the same name shadow a built-in layout.
func SetExtensions(fsys fs.FS) {
	found := []Layout{}
	if fsys != nil {
		found = discover(fsys, "extensions")
	}

	mu.Lock()
	extended = found
	mu.Unlock()
}

// All lists the layouts the code ships plus the client extensions: every
// top-level layouts/*.html view except the partials whose file name starts
// with "_".
func All() []Layout {
	mu.RLock()
	client := slices.Clone(extended)
	mu.RUnlock()

	byName := map[string]Layout{}
	for _, layout := range builtin {
		byName[layout.Name] = layout
	}
	for _, layout := range client {
		byName[layout.Name] = layout
	}

	found := make([]Layout, 0, len(byName))
	for _, layout := range byName {
		found = append(found, layout)
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Name < found[j].Name })

	return found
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

func discover(fsys fs.FS, namespace string) []Layout {
	entries, err := fs.ReadDir(fsys, "layouts")
	if err != nil {
		return nil
	}

	found := make([]Layout, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".html") {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), ".html")
		if strings.HasPrefix(name, "_") {
			continue
		}

		viewName := "layouts." + name
		if namespace != "" {
			viewName = namespace + "::layouts." + name
		}
		found = append(found, Layout{
			Name:  name,
			Title: readTitle(fsys, entry.Name(), name),
			View:  viewName,
		})
	}

	sort.Slice(found, func(i, j int) bool { return found[i].Name < found[j].Name })

	return found
}

func readTitle(fsys fs.FS, fileName, name string) string {
	data, err := fs.ReadFile(fsys, "layouts/"+fileName)
	if err == nil {
		if match := layoutTitle.FindSubmatch(data); match != nil {
			return strings.TrimSpace(string(match[1]))
		}
	}

	return titleCase(name)
}

// titleCase turns `news-article` into "News Article".
func titleCase(name string) string {
	words := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' })
	for i, word := range words {
		first, size := utf8.DecodeRuneInString(word)
		if first == utf8.RuneError {
			continue
		}
		words[i] = string(unicode.ToUpper(first)) + word[size:]
	}

	return strings.Join(words, " ")
}
