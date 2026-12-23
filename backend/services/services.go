package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// InternalAPISecret is Caddy's shared secret for the on-demand TLS ask.
	InternalAPISecret string
	// PreviewSecret signs short-lived preview links for unpublished versions.
	PreviewSecret string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		InternalAPISecret: env.Require("INTERNAL_API_SECRET"),
		PreviewSecret:     env.Require("PREVIEW_SECRET"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
