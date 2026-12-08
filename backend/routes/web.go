package routes

import (
	"net/http"

	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", auth.ShowLogin).Name("login").Middleware(goauth.RedirectIfAuthenticated{})
	route.Post("/login", auth.Login)

	route.Post("/logout", auth.Logout).Middleware(goauth.Authenticate{})

	route.Get("/", auth.Dashboard).Name("dashboard").Middleware(
		goauth.Authenticate{},
		auth.RequirePermission(models.PermissionAdminAccess),
	)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
