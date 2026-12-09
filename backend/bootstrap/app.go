package bootstrap

import (
	"net/url"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/public"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Public hosts answer from the renderer; the panel and its API live
			// only on the APP_URL host. This runs before routing, so a panel
			// path on a site host never reaches the panel.
			m.Global.Append(public.Dispatch{AdminHost: adminHost(cfg)})

			// Only Caddy reaches the application, on the internal network, so
			// every X-Forwarded-* header comes from it. Without this, absolute
			// URLs are http and every request shares Caddy's address as its IP:
			// one rate-limit bucket for all admins and a wrong IP in sessions.
			m.Proxies = []string{"*"}

			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(web.MiddlewareFunc(noStoreForUsers))

			// The admin session is a cookie session on /api routes too: reuse
			// the web cookie and session stack there. CSRF stays web-only, as
			// on main, where the JSON API never carried a token.
			for _, mw := range m.Web {
				switch mw := mw.(type) {
				case middleware.EncryptCookies:
					m.API.Append(mw)
				case middleware.StartSession:
					m.API.Append(mw)
				}
			}
			m.API.Append(auth.Session[models.User]{})
			m.API.Append(web.MiddlewareFunc(noStoreForUsers))

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Errors: web.Errors{Render: renderError},
		Views:  resources.Views,

		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	permissions, err := models.Permissions(r, user.ID)
	if err != nil {
		return nil, err
	}

	props["auth.user"] = map[string]string{"id": user.ID, "email": user.Email}
	props["auth.permissions"] = permissions

	// The sidebar switcher and the breadcrumbs label every panel page, so the
	// visible sites travel with every Inertia response.
	sites, _, err := actions.List(r, actions.Viewer{
		UserID:    user.ID,
		Workspace: slices.Contains(permissions, models.PermissionSiteManage),
	}, 100, 0)
	if err != nil {
		return nil, err
	}
	props["panelSites"] = sites

	return props, nil
}

// noStoreForUsers keeps browsers and proxies from storing a page or API answer
// that belongs to a signed-in user. Append it after auth.Session.
func noStoreForUsers(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if models.CurrentUser(r) != nil {
		res = res.WithHeader("Cache-Control", "no-store")
	}

	return res
}

// adminHost is the host of APP_URL, where the panel and its API are served.
func adminHost(cfg *config.Config) string {
	parsed, err := url.Parse(cfg.App.URL)
	if err != nil {
		return ""
	}

	host, ok := actions.NormalizeHost(parsed.Host)
	if !ok {
		return ""
	}

	return host
}
