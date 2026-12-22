// Package themes discovers the installed themes and resolves page layouts
// within the theme a site uses. A theme is a directory with layouts and
// public assets; the database stores only its name.
package themes

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	laravel "go.laravel.com"

	"github.com/igorkrosh/root-cms/backend/theme"
)

const (
	defaultTheme = "default"
	baseLayout   = "base"
	assetNS      = "themes"
)

type themeEntry struct {
	name      string
	title     string
	files     fs.FS
	namespace string
	layouts   []Layout
}

// Theme is one installed theme as the panel and the API list it.
type Theme struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

// List is the API and panel shape of the installed themes.
type List struct {
	Items []Theme `json:"items"`
	Total int64   `json:"total"`
}

// Layout is one page shell a page type may name. Its view depends on the
// site's theme.
type Layout struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	View  string `json:"-"`
}

// LayoutList is the API and panel shape of a theme's layouts.
type LayoutList struct {
	Items []Layout `json:"items"`
	Total int64    `json:"total"`
}

// layoutTitle reads the optional `{{/* title: … */}}` comment a layout uses to
// name itself in the panel; without it the file name is title-cased.
var layoutTitle = regexp.MustCompile(`\{\{/\*\s*title:\s*(.+?)\s*\*/\}\}`)

var (
	themeName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
	builtin   = discover(theme.Files)
	mu        sync.RWMutex
	installed = builtin
)

// Package registers the built-in themes and the themes under
// EXTENSIONS_DIR/themes with the application.
type Package struct{}

// Register mounts every theme's views and public files. A theme from the
// extensions directory replaces a built-in theme of the same name.
func (Package) Register(app *laravel.Registrar) error {
	dir := app.Env().String("EXTENSIONS_DIR", "extensions")
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(app.Config().App.BasePath, dir)
	}

	entries := collect(directory(filepath.Join(dir, "themes")))

	mu.Lock()
	installed = entries
	mu.Unlock()

	for _, entry := range entries {
		app.Views(entry.namespace, entry.files)
	}
	app.Assets(assetNS, newPublicFiles(entries))

	return nil
}

// Available lists the installed themes, sorted by name.
func Available() List {
	entries := current()
	items := make([]Theme, 0, len(entries))
	for _, entry := range entries {
		items = append(items, Theme{Name: entry.name, Title: entry.title})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })

	return List{Items: items, Total: int64(len(items))}
}

// Exists reports whether a theme with this name is installed.
func Exists(name string) bool {
	_, ok := current()[name]

	return ok
}

// Layouts lists the layouts of a site's theme. An unknown theme falls back to
// the built-in default, as it does when rendering.
func Layouts(name string) LayoutList {
	entry := resolve(current(), name)
	items := slices.Clone(entry.layouts)

	return LayoutList{Items: items, Total: int64(len(items))}
}

// LayoutExists reports whether a site's theme provides the named layout.
func LayoutExists(name, layout string) bool {
	entry := resolve(current(), name)
	return slices.ContainsFunc(entry.layouts, func(found Layout) bool {
		return found.Name == layout
	})
}

// View returns the view of a layout in a site's theme. A missing layout falls
// back to the theme's base, and a missing theme to the built-in default.
func View(name, layout string) string {
	entries := current()
	entry := resolve(entries, name)

	if view, ok := layoutView(entry, layout); ok {
		return view
	}
	if view, ok := layoutView(entry, baseLayout); ok {
		return view
	}
	if view, ok := layoutView(entries[defaultTheme], baseLayout); ok {
		return view
	}

	return ""
}

func layoutView(entry themeEntry, name string) (string, bool) {
	for _, layout := range entry.layouts {
		if layout.Name == name {
			return layout.View, true
		}
	}

	return "", false
}

// resolve picks a theme by name, or the built-in default when it is absent.
func resolve(entries map[string]themeEntry, name string) themeEntry {
	if entry, ok := entries[name]; ok {
		return entry
	}
	if entry, ok := entries[defaultTheme]; ok {
		return entry
	}

	// The built-in default is always collected, so this is unreachable unless
	// the embedded theme itself lost its base layout.
	return themeEntry{name: defaultTheme, title: "Default"}
}

func current() map[string]themeEntry {
	mu.RLock()
	defer mu.RUnlock()

	return installed
}

func collect(extension fs.FS) map[string]themeEntry {
	entries := make(map[string]themeEntry, len(builtin))
	for name, entry := range builtin {
		entries[name] = entry
	}
	if extension == nil {
		return entries
	}
	for name, entry := range discover(extension) {
		entries[name] = entry
	}

	return entries
}

func discover(root fs.FS) map[string]themeEntry {
	entries := map[string]themeEntry{}
	if root == nil {
		return entries
	}

	items, err := fs.ReadDir(root, ".")
	if err != nil {
		return entries
	}
	for _, item := range items {
		name := item.Name()
		if !item.IsDir() || !themeName.MatchString(name) {
			continue
		}

		files, err := fs.Sub(root, name)
		if err != nil || !hasLayout(files, baseLayout) {
			continue
		}
		entries[name] = themeEntry{
			name:      name,
			title:     titleCase(name),
			files:     files,
			namespace: namespace(name),
			layouts:   layouts(files, namespace(name)),
		}
	}

	return entries
}

func hasLayout(files fs.FS, name string) bool {
	info, err := fs.Stat(files, "layouts/"+name+".html")
	return err == nil && !info.IsDir()
}

func namespace(name string) string {
	return "themes_" + strings.ReplaceAll(name, "-", "_")
}

func layouts(files fs.FS, viewNamespace string) []Layout {
	items, err := fs.ReadDir(files, "layouts")
	if err != nil {
		return []Layout{}
	}

	found := make([]Layout, 0, len(items))
	for _, item := range items {
		if item.IsDir() || !strings.HasSuffix(item.Name(), ".html") {
			continue
		}

		name := strings.TrimSuffix(item.Name(), ".html")
		if strings.HasPrefix(name, "_") {
			continue
		}
		found = append(found, Layout{
			Name:  name,
			Title: readTitle(files, item.Name(), name),
			View:  viewNamespace + "::layouts." + name,
		})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Name < found[j].Name })

	return found
}

func readTitle(files fs.FS, fileName, name string) string {
	data, err := fs.ReadFile(files, "layouts/"+fileName)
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

func directory(path string) fs.FS {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return nil
	}

	return os.DirFS(path)
}

type publicFiles map[string]fs.FS

func (p publicFiles) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}

	themeName, rest, ok := strings.Cut(name, "/")
	files := p[themeName]
	if !ok || rest == "" || files == nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}

	return files.Open(rest)
}

func newPublicFiles(entries map[string]themeEntry) publicFiles {
	public := make(publicFiles, len(entries))
	for name, entry := range entries {
		info, err := fs.Stat(entry.files, "public")
		if err != nil || !info.IsDir() {
			continue
		}
		files, err := fs.Sub(entry.files, "public")
		if err == nil {
			public[name] = files
		}
	}

	return public
}
