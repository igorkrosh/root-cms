// Package layouts exposes the page layouts the code ships so an agent can pick
// one when it creates or edits a page type.
package layouts

import (
	"go.laravel.com/web"

	pagelayouts "github.com/igorkrosh/root-cms/backend/support/layouts"
)

// Index lists the registered layouts with their titles.
func Index(r *web.Request) *web.Response {
	return web.JSON(pagelayouts.Available())
}
