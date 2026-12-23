package routes

import (
	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/igorkrosh/root-cms/backend/handlers/auth"
	"github.com/igorkrosh/root-cms/backend/handlers/files"
	"github.com/igorkrosh/root-cms/backend/handlers/layouts"
	"github.com/igorkrosh/root-cms/backend/handlers/pagepreviews"
	"github.com/igorkrosh/root-cms/backend/handlers/pagepublications"
	"github.com/igorkrosh/root-cms/backend/handlers/pages"
	"github.com/igorkrosh/root-cms/backend/handlers/pagetypes"
	"github.com/igorkrosh/root-cms/backend/handlers/pagetypeversions"
	"github.com/igorkrosh/root-cms/backend/handlers/pageversions"
	"github.com/igorkrosh/root-cms/backend/handlers/settings"
	"github.com/igorkrosh/root-cms/backend/handlers/sitedomains"
	"github.com/igorkrosh/root-cms/backend/handlers/sites"
	"github.com/igorkrosh/root-cms/backend/handlers/sitevariables"
	"github.com/igorkrosh/root-cms/backend/handlers/themes"
	"github.com/igorkrosh/root-cms/backend/handlers/tlsallow"
	"github.com/igorkrosh/root-cms/backend/handlers/users"
	"github.com/igorkrosh/root-cms/backend/models"
)

func API(route *routing.Router, cfg *config.Config) {
	// Caddy only: public routes answer /api/internal/* with 404.
	route.Get("/internal/tls/allow", tlsallow.Show)

	route.Post("/auth/login", auth.Login)
	// Logout is idempotent: the handler ends a session when there is one and
	// answers 204 either way. Requiring Authenticate here turned a second
	// logout into a 401, which the API contract does not document.
	route.Post("/auth/logout", auth.Logout)
	route.Get("/auth/me", auth.Me).Middleware(goauth.Authenticate{})

	api := route.Middleware(
		goauth.Authenticate{},
		auth.RequirePermission(models.PermissionAdminAccess),
	)

	api.Get("/v1/themes", themes.Index)

	userManager := api.Middleware(auth.RequirePermission(models.PermissionUsersManage))
	userManager.Get("/v1/users", users.Index)
	userManager.Post("/v1/users", users.Store)
	userManager.Patch("/v1/users/{user}", users.Update).Where("user", routing.UUID)

	settingsManager := api.Middleware(auth.RequirePermission(models.PermissionSettingsManage))
	settingsManager.Get("/v1/settings", settings.Index)
	settingsManager.Post("/v1/settings", settings.Store)
	settingsManager.Patch("/v1/settings/{setting}", settings.Update).Where("setting", routing.UUID)
	settingsManager.Delete("/v1/settings/{setting}", settings.Destroy).Where("setting", routing.UUID)

	api.Get("/v1/sites", sites.Index)
	api.Get("/v1/sites/{site}", sites.Show).Where("site", routing.UUID)

	manage := api.Middleware(auth.RequirePermission(models.PermissionSiteManage))
	manage.Post("/v1/sites", sites.Store)
	manage.Patch("/v1/sites/{site}", sites.Update).Where("site", routing.UUID)
	manage.Delete("/v1/sites/{site}", sites.Destroy).Where("site", routing.UUID)

	manage.Get("/v1/sites/{site}/domains", sitedomains.Index).Where("site", routing.UUID)
	manage.Post("/v1/sites/{site}/domains", sitedomains.Store).Where("site", routing.UUID)
	manage.Delete("/v1/sites/{site}/domains/{host}", sitedomains.Destroy).Where("site", routing.UUID)

	api.Get("/v1/sites/{site}/pages", pages.Index).Where("site", routing.UUID)
	api.Get("/v1/sites/{site}/pages/{page}", pages.Show).
		Where("site", routing.UUID).
		Where("page", routing.UUID)

	api.Get("/v1/sites/{site}/variables", sitevariables.Show).Where("site", routing.UUID)
	api.Get("/v1/sites/{site}/layouts", layouts.Index).Where("site", routing.UUID)

	api.Get("/v1/sites/{site}/page-types", pagetypes.Index).Where("site", routing.UUID)
	api.Get("/v1/sites/{site}/page-types/{type}", pagetypes.Show).
		Where("site", routing.UUID).
		Where("type", routing.UUID)

	typeManager := api.Middleware(auth.RequirePermission(models.PermissionTypesManage))
	typeManager.Post("/v1/sites/{site}/page-types", pagetypes.Store).Where("site", routing.UUID)
	typeManager.Put("/v1/sites/{site}/page-types/{type}", pagetypes.Update).
		Where("site", routing.UUID).
		Where("type", routing.UUID)
	typeManager.Delete("/v1/sites/{site}/page-types/{type}", pagetypes.Destroy).
		Where("site", routing.UUID).
		Where("type", routing.UUID)

	api.Get("/v1/sites/{site}/page-types/{type}/versions", pagetypeversions.Index).
		Where("site", routing.UUID).
		Where("type", routing.UUID)
	api.Get("/v1/sites/{site}/page-types/{type}/versions/{version}", pagetypeversions.Show).
		Where("site", routing.UUID).
		Where("type", routing.UUID).
		Where("version", routing.UUID)

	typeManager.Post("/v1/sites/{site}/page-types/{type}/versions", pagetypeversions.Store).
		Where("site", routing.UUID).
		Where("type", routing.UUID)
	typeManager.Put("/v1/sites/{site}/page-types/{type}/versions/{version}", pagetypeversions.Update).
		Where("site", routing.UUID).
		Where("type", routing.UUID).
		Where("version", routing.UUID)
	typeManager.Delete("/v1/sites/{site}/page-types/{type}/versions/{version}", pagetypeversions.Destroy).
		Where("site", routing.UUID).
		Where("type", routing.UUID).
		Where("version", routing.UUID)
	typeManager.Post("/v1/sites/{site}/page-types/{type}/versions/{version}/publish", pagetypeversions.Publish).
		Where("site", routing.UUID).
		Where("type", routing.UUID).
		Where("version", routing.UUID)

	api.Get("/v1/sites/{site}/pages/{page}/versions", pageversions.Index).
		Where("site", routing.UUID).
		Where("page", routing.UUID)
	api.Get("/v1/sites/{site}/pages/{page}/versions/{version}", pageversions.Show).
		Where("site", routing.UUID).
		Where("page", routing.UUID).
		Where("version", routing.UUID)

	writer := api.Middleware(auth.RequirePermission(models.PermissionContentWrite))
	writer.Put("/v1/sites/{site}/variables", sitevariables.Update).Where("site", routing.UUID)
	writer.Post("/v1/sites/{site}/pages", pages.Store).Where("site", routing.UUID)
	writer.Patch("/v1/sites/{site}/pages/{page}", pages.Update).
		Where("site", routing.UUID).
		Where("page", routing.UUID)
	writer.Delete("/v1/sites/{site}/pages/{page}", pages.Destroy).
		Where("site", routing.UUID).
		Where("page", routing.UUID)

	writer.Post("/v1/sites/{site}/files", files.Store).Where("site", routing.UUID)
	writer.Patch("/v1/sites/{site}/files/{file}", files.Update).
		Where("site", routing.UUID).
		Where("file", routing.UUID)

	api.Post("/v1/sites/{site}/pages/{page}/preview", pagepreviews.Store).
		Where("site", routing.UUID).
		Where("page", routing.UUID)

	writer.Post("/v1/sites/{site}/pages/{page}/versions", pageversions.Store).
		Where("site", routing.UUID).
		Where("page", routing.UUID)
	writer.Put("/v1/sites/{site}/pages/{page}/versions/{version}", pageversions.Update).
		Where("site", routing.UUID).
		Where("page", routing.UUID).
		Where("version", routing.UUID)
	writer.Delete("/v1/sites/{site}/pages/{page}/versions/{version}", pageversions.Destroy).
		Where("site", routing.UUID).
		Where("page", routing.UUID).
		Where("version", routing.UUID)

	publisher := api.Middleware(auth.RequirePermission(models.PermissionContentPublish))
	publisher.Post("/v1/sites/{site}/pages/{page}/publish", pagepublications.Store).
		Where("site", routing.UUID).
		Where("page", routing.UUID)
	publisher.Post("/v1/sites/{site}/pages/{page}/hide", pagepublications.Destroy).
		Where("site", routing.UUID).
		Where("page", routing.UUID)
}
