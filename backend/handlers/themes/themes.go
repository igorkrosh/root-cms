// Package themes lists the installed site themes for the API.
package themes

import (
	"go.laravel.com/web"

	pagethemes "github.com/igorkrosh/root-cms/backend/support/themes"
)

// Index lists the installed themes with their titles.
func Index(*web.Request) *web.Response {
	return web.JSON(pagethemes.Available())
}
