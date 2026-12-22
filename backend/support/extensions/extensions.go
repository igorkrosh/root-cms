// Package extensions loads the client-owned extensions directory: public
// assets that update with the deployment, not with the core binary. Themes
// live under themes/ and are loaded by support/themes.
package extensions

import (
	"io/fs"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
)

const namespace = "extensions"

// Package registers the files under EXTENSIONS_DIR with the application.
type Package struct{}

// Register mounts the extension public assets when the directory exists.
// Missing directories are an installation without extensions.
func (Package) Register(app *laravel.Registrar) error {
	dir := app.Env().String("EXTENSIONS_DIR", "extensions")
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(app.Config().App.BasePath, dir)
	}

	public := directory(filepath.Join(dir, "public"))
	if public != nil {
		app.Assets(namespace, public)
	}

	return nil
}

func directory(path string) fs.FS {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return nil
	}

	return os.DirFS(path)
}
