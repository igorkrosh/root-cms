// Package extensions loads the client-owned extensions directory: page layouts
// and public assets that update with the deployment, not with the core binary.
package extensions

import (
	"io/fs"
	"os"
	"path/filepath"

	laravel "go.laravel.com"

	"github.com/igorkrosh/root-cms/backend/support/layouts"
)

const namespace = "extensions"

// Package registers the files under EXTENSIONS_DIR with the application.
type Package struct{}

// Register mounts the extension views and public assets when the directory
// exists. Missing directories are an installation without extensions.
func (Package) Register(app *laravel.Registrar) error {
	dir := app.Env().String("EXTENSIONS_DIR", "extensions")
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(app.Config().App.BasePath, dir)
	}

	views := directory(filepath.Join(dir, "views"))
	layouts.SetExtensions(views)
	if views != nil {
		app.Views(namespace, views)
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
