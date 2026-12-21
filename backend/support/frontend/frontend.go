// Package frontend serves the built Inertia panel and resolves its Vite tags
// from the embedded build instead of a public directory on disk.
package frontend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/view"
	"go.laravel.com/vite"

	"github.com/igorkrosh/root-cms/backend/public"
)

const namespace = "root-cms"

type chunk struct {
	File      string   `json:"file"`
	CSS       []string `json:"css"`
	Imports   []string `json:"imports"`
	Integrity string   `json:"integrity"`
}

type parsedManifest struct {
	chunks    map[string]chunk
	integrity map[string]string
}

var loadManifest = sync.OnceValues(func() (parsedManifest, error) {
	raw, err := fs.ReadFile(public.Build, "manifest.json")
	if err != nil {
		return parsedManifest{}, fmt.Errorf("reading embedded Vite manifest: %w", err)
	}

	chunks := map[string]chunk{}
	if err := json.Unmarshal(raw, &chunks); err != nil {
		return parsedManifest{}, fmt.Errorf("parsing embedded Vite manifest: %w", err)
	}

	integrity := map[string]string{}
	for _, c := range chunks {
		if c.Integrity != "" {
			integrity[c.File] = c.Integrity
		}
	}

	return parsedManifest{chunks: chunks, integrity: integrity}, nil
})

// Package registers the embedded frontend assets under the core namespace.
type Package struct{}

// Register mounts the embedded Vite build for the router to serve.
func (Package) Register(app *laravel.Registrar) error {
	app.Assets(namespace, public.Build)

	return nil
}

// Funcs returns the view helpers that load the embedded panel assets. While the
// Vite development server runs, the framework's helpers keep hot reload working.
func Funcs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"vite": func(entries ...string) (template.HTML, error) {
			if _, hot := vite.From(ctx).HotURL(); hot {
				return vite.From(ctx).Tags(ctx, entries...)
			}

			return EmbeddedTags(ctx, entries...)
		},
		"viteReactRefresh": func() template.HTML {
			if _, hot := vite.From(ctx).HotURL(); hot {
				return vite.From(ctx).ReactRefresh(ctx)
			}

			return ""
		},
	}
}

// EmbeddedTags renders the script and stylesheet tags for entries from the
// compiled Vite manifest, pointing them at the mounted core assets.
func EmbeddedTags(ctx context.Context, entries ...string) (template.HTML, error) {
	return renderTags(func(file string) string {
		return view.VendorAsset(ctx, namespace, file)
	}, entries...)
}

func renderTags(url func(string) string, entries ...string) (template.HTML, error) {
	m, err := loadManifest()
	if err != nil {
		return "", err
	}
	chunks, integrity := m.chunks, m.integrity

	var stylesheets, preloads, scripts []string
	for _, entry := range entries {
		c, ok := chunks[entry]
		if !ok {
			return "", fmt.Errorf("vite: %s is missing from the embedded manifest", entry)
		}

		collect(chunks, entry, map[string]bool{}, &stylesheets, &preloads)
		if isCSS(c.File) {
			addUnique(&stylesheets, c.File)
		} else {
			addUnique(&scripts, c.File)
		}
	}

	var tags []string
	for _, file := range stylesheets {
		tags = append(tags, stylesheet(url(file), integrity[file]))
	}
	for _, file := range preloads {
		if slices.Contains(scripts, file) {
			continue
		}

		tags = append(tags, `<link rel="modulepreload" href="`+
			html.EscapeString(url(file))+`"`+
			attributes(integrity[file])+`>`)
	}
	for _, file := range scripts {
		tags = append(tags, script(url(file), integrity[file]))
	}

	return template.HTML(strings.Join(tags, "\n")), nil
}

// FaviconHandler serves the embedded browser icon.
func FaviconHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "favicon.ico", time.Time{}, bytes.NewReader(public.Favicon))
	})
}

func collect(chunks map[string]chunk, key string, visited map[string]bool, stylesheets, preloads *[]string) {
	if visited[key] {
		return
	}
	visited[key] = true

	c, ok := chunks[key]
	if !ok {
		return
	}
	for _, imported := range c.Imports {
		if dependency, ok := chunks[imported]; ok {
			addUnique(preloads, dependency.File)
		}
		collect(chunks, imported, visited, stylesheets, preloads)
	}
	for _, css := range c.CSS {
		addUnique(stylesheets, css)
	}
}

func addUnique(items *[]string, item string) {
	if !slices.Contains(*items, item) {
		*items = append(*items, item)
	}
}

func isCSS(path string) bool {
	return slices.ContainsFunc([]string{".css", ".scss", ".sass", ".less", ".styl", ".pcss"}, func(extension string) bool {
		return strings.HasSuffix(path, extension)
	})
}

func script(src, integrity string) string {
	return `<script type="module" src="` + html.EscapeString(src) + `"` + attributes(integrity) + `></script>`
}

func stylesheet(href, integrity string) string {
	return `<link rel="stylesheet" href="` + html.EscapeString(href) + `"` + attributes(integrity) + `>`
}

func attributes(integrity string) string {
	if integrity == "" {
		return ""
	}

	return ` integrity="` + html.EscapeString(integrity) + `"`
}
