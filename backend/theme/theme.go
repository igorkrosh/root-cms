// Package theme embeds the themes built into the core binary.
package theme

import "embed"

// Files holds one directory per built-in theme.
//
//go:embed default
var Files embed.FS
