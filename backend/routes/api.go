package routes

import (
	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/auth"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/auth/login", auth.Login)
	route.Post("/auth/logout", auth.Logout).Middleware(goauth.Authenticate{})
	route.Get("/auth/me", auth.Me).Middleware(goauth.Authenticate{})
}
