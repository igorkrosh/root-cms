// Package cms is the public entry point for building a Root CMS binary with
// compile-time extensions.
package cms

import (
	laravel "go.laravel.com"

	"github.com/igorkrosh/root-cms/backend/bootstrap"
)

// Extension adds routes, views, assets, jobs, listeners, commands or other
// components to the core application. Extensions are compiled into the binary;
// they are not loaded at runtime.
type Extension = laravel.Package

// Options returns the core application options with extensions appended.
func Options(extensions ...Extension) laravel.Options {
	opts := bootstrap.Options()
	opts.Packages = append(opts.Packages, extensions...)

	return opts
}

// Run starts the application with the given extensions.
func Run(extensions ...Extension) {
	laravel.Run(Options(extensions...))
}
