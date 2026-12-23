package routes

import (
	"net/http"

	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/handlers/auth"
	"github.com/igorkrosh/root-cms/backend/handlers/pagepublications"
	"github.com/igorkrosh/root-cms/backend/handlers/pages"
	"github.com/igorkrosh/root-cms/backend/handlers/pagetypes"
	"github.com/igorkrosh/root-cms/backend/handlers/pagetypeversions"
	"github.com/igorkrosh/root-cms/backend/handlers/pageversions"
	"github.com/igorkrosh/root-cms/backend/handlers/settings"
	"github.com/igorkrosh/root-cms/backend/handlers/sitedomains"
	"github.com/igorkrosh/root-cms/backend/handlers/sites"
	"github.com/igorkrosh/root-cms/backend/handlers/sitevariables"
	"github.com/igorkrosh/root-cms/backend/handlers/users"
	"github.com/igorkrosh/root-cms/backend/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", auth.ShowLogin).Name("login").Middleware(goauth.RedirectIfAuthenticated{})
	route.Post("/login", auth.Login)

	route.Post("/logout", auth.Logout).Middleware(goauth.Authenticate{})

	panel := route.Middleware(
		goauth.Authenticate{},
		auth.RequirePermission(models.PermissionAdminAccess),
	)
	panel.Get("/", auth.Dashboard).Name("dashboard")
	panel.Get("/profile", auth.Profile).Name("profile")

	userManager := panel.Middleware(auth.RequirePermission(models.PermissionUsersManage))
	userManager.Get("/users", users.Index).Name("users.index")
	userManager.Post("/users", users.Store).Name("users.store")
	userManager.Patch("/users/{user}", users.Update).
		Name("users.update").
		Where("user", routing.UUID)

	settingsManager := panel.Middleware(auth.RequirePermission(models.PermissionSettingsManage))
	settingsManager.Get("/settings", settings.Index).Name("settings.index")
	settingsManager.Post("/settings", settings.Store).Name("settings.store")
	settingsManager.Patch("/settings/{setting}", settings.Update).
		Name("settings.update").
		Where("setting", routing.UUID)
	settingsManager.Delete("/settings/{setting}", settings.Destroy).
		Name("settings.destroy").
		Where("setting", routing.UUID)

	panel.Get("/sites", sites.Index).Name("sites.index")
	panel.Get("/sites/{site}", sites.Show).Name("sites.show").Where("site", routing.UUID)

	manage := panel.Middleware(auth.RequirePermission(models.PermissionSiteManage))
	manage.Post("/sites", sites.Store).Name("sites.store")
	manage.Patch("/sites/{site}", sites.Update).Name("sites.update").Where("site", routing.UUID)
	manage.Delete("/sites/{site}", sites.Destroy).Name("sites.destroy").Where("site", routing.UUID)

	manage.Post("/sites/{site}/domains", sitedomains.Store).
		Name("sites.domains.store").
		Where("site", routing.UUID)
	manage.Delete("/sites/{site}/domains/{host}", sitedomains.Destroy).
		Name("sites.domains.destroy").
		Where("site", routing.UUID)

	panel.Get("/sites/{site}/page-types", pagetypes.Index).
		Name("sites.page-types.index").
		Where("site", routing.UUID)
	panel.Get("/sites/{site}/page-types/{type}", pagetypes.Show).
		Name("sites.page-types.show").
		Where("site", routing.UUID).
		Where("type", routing.UUID)

	typeManager := panel.Middleware(auth.RequirePermission(models.PermissionTypesManage))
	typeManager.Post("/sites/{site}/page-types", pagetypes.Store).
		Name("sites.page-types.store").
		Where("site", routing.UUID)
	typeManager.Put("/sites/{site}/page-types/{type}", pagetypes.Update).
		Name("sites.page-types.update").
		Where("site", routing.UUID).
		Where("type", routing.UUID)
	typeManager.Delete("/sites/{site}/page-types/{type}", pagetypes.Destroy).
		Name("sites.page-types.destroy").
		Where("site", routing.UUID).
		Where("type", routing.UUID)

	typeManager.Post("/sites/{site}/page-types/{type}/versions", pagetypeversions.Store).
		Name("sites.page-types.versions.store").
		Where("site", routing.UUID).
		Where("type", routing.UUID)
	typeManager.Put("/sites/{site}/page-types/{type}/versions/{version}", pagetypeversions.Update).
		Name("sites.page-types.versions.update").
		Where("site", routing.UUID).
		Where("type", routing.UUID).
		Where("version", routing.UUID)
	typeManager.Delete("/sites/{site}/page-types/{type}/versions/{version}", pagetypeversions.Destroy).
		Name("sites.page-types.versions.destroy").
		Where("site", routing.UUID).
		Where("type", routing.UUID).
		Where("version", routing.UUID)
	typeManager.Post("/sites/{site}/page-types/{type}/versions/{version}/publish", pagetypeversions.Publish).
		Name("sites.page-types.versions.publish").
		Where("site", routing.UUID).
		Where("type", routing.UUID).
		Where("version", routing.UUID)

	panel.Get("/sites/{site}/variables", sitevariables.Show).
		Name("sites.variables.show").
		Where("site", routing.UUID)

	panel.Get("/sites/{site}/pages", pages.Index).
		Name("sites.pages.index").
		Where("site", routing.UUID)
	panel.Get("/sites/{site}/pages/{page}", pages.Show).
		Name("sites.pages.show").
		Where("site", routing.UUID).
		Where("page", routing.UUID)

	writer := panel.Middleware(auth.RequirePermission(models.PermissionContentWrite))
	writer.Put("/sites/{site}/variables", sitevariables.Update).
		Name("sites.variables.update").
		Where("site", routing.UUID)
	writer.Post("/sites/{site}/pages", pages.Store).
		Name("sites.pages.store").
		Where("site", routing.UUID)
	writer.Patch("/sites/{site}/pages/{page}", pages.Update).
		Name("sites.pages.update").
		Where("site", routing.UUID).
		Where("page", routing.UUID)
	writer.Delete("/sites/{site}/pages/{page}", pages.Destroy).
		Name("sites.pages.destroy").
		Where("site", routing.UUID).
		Where("page", routing.UUID)

	writer.Post("/sites/{site}/pages/{page}/versions", pageversions.Store).
		Name("sites.pages.versions.store").
		Where("site", routing.UUID).
		Where("page", routing.UUID)
	writer.Put("/sites/{site}/pages/{page}/versions/{version}", pageversions.Update).
		Name("sites.pages.versions.update").
		Where("site", routing.UUID).
		Where("page", routing.UUID).
		Where("version", routing.UUID)
	writer.Delete("/sites/{site}/pages/{page}/versions/{version}", pageversions.Destroy).
		Name("sites.pages.versions.destroy").
		Where("site", routing.UUID).
		Where("page", routing.UUID).
		Where("version", routing.UUID)

	publisher := panel.Middleware(auth.RequirePermission(models.PermissionContentPublish))
	publisher.Post("/sites/{site}/pages/{page}/publish", pagepublications.Store).
		Name("sites.pages.publish").
		Where("site", routing.UUID).
		Where("page", routing.UUID)
	publisher.Post("/sites/{site}/pages/{page}/hide", pagepublications.Destroy).
		Name("sites.pages.hide").
		Where("site", routing.UUID).
		Where("page", routing.UUID)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
