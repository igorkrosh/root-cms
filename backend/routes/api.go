package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandler "app/handlers/auth"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/auth/login", authhandler.Login)
	route.Post("/auth/logout", authhandler.Logout).Middleware(auth.Authenticate{})
	route.Get("/auth/me", authhandler.Me).Middleware(auth.Authenticate{})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
