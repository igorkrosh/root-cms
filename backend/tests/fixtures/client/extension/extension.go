package extension

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Extension adds a client route to the core application.
type Extension struct{}

// Register adds the extension's HTTP route.
func (Extension) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, cfg *config.Config) {
		route.Get("/client/ping", func(*web.Request) *web.Response {
			return web.JSON(map[string]string{"extension": "ok"})
		})
	})

	return nil
}
