// Package public embeds the built admin panel assets into the binary.
package public

import (
	"embed"
	"io/fs"
)

//go:embed build favicon.ico
var files embed.FS

// Build is the Vite build output: manifest.json and the hashed assets.
var Build, _ = fs.Sub(files, "build")

// Favicon is the browser icon served for the admin panel.
var Favicon, _ = fs.ReadFile(files, "favicon.ico")
