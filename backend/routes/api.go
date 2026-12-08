package routes

import (
	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/auth"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/auth/login", auth.Login)
	// Logout is idempotent: the handler ends a session when there is one and
	// answers 204 either way. Requiring Authenticate here turned a second
	// logout into a 401, which the API contract does not document.
	route.Post("/auth/logout", auth.Logout)
	route.Get("/auth/me", auth.Me).Middleware(goauth.Authenticate{})
}
