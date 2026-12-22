// Package sites implements the site and domain pages of the admin panel and
// the site endpoints of api/openapi.yaml. One handler serves both faces: an
// agent API request gets JSON, an Inertia visit gets props; an Inertia visit
// carries X-Inertia, so the Accept header alone does not pick the API.
package sites

import (
	"errors"
	"net/http"
	"uuid"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/api"
	"github.com/igorkrosh/root-cms/backend/support/themes"
)

const maxNameLength = 120

// Site is the API shape of a site.
type Site struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Theme string    `json:"theme"`
	Host  string    `json:"host"`
}

// SiteList is a page of sites. The panel and the API share it.
type SiteList struct {
	Items []Site `json:"items"`
	Total int64  `json:"total"`
}

// Domain is one host of a site.
type Domain struct {
	Host string `json:"host"`
}

// DomainList is a page of domains. The panel and the API share it.
type DomainList struct {
	Items []Domain `json:"items"`
	Total int64    `json:"total"`
}

type newSite struct {
	Name string `json:"name"`
	Host string `json:"host"`
}

func (f *newSite) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(maxNameLength)),
		rule.Field(&f.Host, rule.Required),
	)
}

type updateSite struct {
	Name  validation.Sometimes[string] `json:"name"`
	Theme validation.Sometimes[string] `json:"theme"`
}

func (f *updateSite) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(maxNameLength)),
		rule.Field(&f.Theme, rule.Required, rule.Max(64)),
	)
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// Index lists the sites visible to the session. A user with site:manage sees
// every site; everyone else sees only the sites they are a member of.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[pagination]()
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewer(r)
	if err != nil {
		return web.Fail(err)
	}

	found, total, err := actions.List(r, viewer, params.Limit, params.Offset)
	if err != nil {
		return web.Fail(err)
	}

	list := SiteList{Items: toSites(found), Total: total}
	if api.Face(r) {
		return web.JSON(list)
	}

	canManage, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Sites"})

	return inertia.Render("Sites/Index", inertia.Props{
		"sites":     list,
		"canManage": canManage,
	})
}

// Show renders one site with its domains. The API face answers the site only;
// agents list domains through the domains endpoint.
func Show(r *web.Request) *web.Response {
	id, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	viewer, err := viewer(r)
	if err != nil {
		return web.Fail(err)
	}

	site, err := actions.Get(r, viewer, id)
	if errors.Is(err, actions.ErrSiteNotFound) {
		return api.NotFound(r, "no such site")
	}
	if err != nil {
		return web.Fail(err)
	}

	if api.Face(r) {
		return web.JSON(toSite(site))
	}

	domains, total, err := actions.Domains(r, viewer, id, 0, 0)
	if err != nil {
		return web.Fail(err)
	}

	canManage, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: site.Name})

	return inertia.Render("Sites/Show", inertia.Props{
		"site":      toSite(site),
		"domains":   DomainList{Items: toDomains(domains), Total: total},
		"themes":    themes.Available(),
		"canManage": canManage,
	})
}

// Store creates a site with its primary domain and the creator's membership.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return api.Fail(http.StatusUnauthorized, "unauthorized", "no valid session")
	}

	form, err := r.Validate[newSite]()
	if err != nil {
		return web.Fail(err)
	}

	site, err := actions.Create(r, user.ID, form.Name, form.Host)
	if err != nil {
		return siteError(r, err)
	}

	if api.Face(r) {
		return web.Created(toSite(site))
	}

	return web.Redirect("/sites/" + site.ID.String())
}

// Update changes a site's name and theme; omitted fields keep their value.
func Update(r *web.Request) *web.Response {
	id, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	viewer, err := viewer(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateSite]()
	if err != nil {
		return web.Fail(err)
	}

	changes := actions.SiteChanges{}
	if name, present := form.Name.Get(); present {
		changes.Name = &name
	}
	if theme, present := form.Theme.Get(); present {
		changes.Theme = &theme
	}

	site, err := actions.Update(r, viewer, id, changes)
	if err != nil {
		return siteError(r, err)
	}

	if api.Face(r) {
		return web.JSON(toSite(site))
	}

	return web.Redirect("/sites/" + site.ID.String())
}

// Destroy deletes a site and, by cascade, its domains and memberships.
func Destroy(r *web.Request) *web.Response {
	id, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	viewer, err := viewer(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Delete(r, viewer, id); err != nil {
		return siteError(r, err)
	}

	if api.Face(r) {
		return web.NoContent()
	}

	return web.Redirect("/sites")
}

func siteID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("site"))
}

func viewer(r *web.Request) (actions.Viewer, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return actions.Viewer{}, errors.New("sites: no signed-in user")
	}

	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return actions.Viewer{}, err
	}

	return actions.Viewer{UserID: user.ID, Workspace: workspace}, nil
}

func siteError(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrInvalidName):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the name is empty or too long")
		}
		return web.Invalid("name", "The name is required and must be at most 120 characters.")
	case errors.Is(err, actions.ErrInvalidHost):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the host is not a valid DNS name")
		}
		return web.Invalid("host", "Enter a valid DNS name, for example site-a.localhost.")
	case errors.Is(err, actions.ErrUnknownTheme):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the theme is not installed")
		}
		return web.Invalid("theme", "Choose an installed theme.")
	case errors.Is(err, actions.ErrHostTaken):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "host_taken", "this host already belongs to a site")
		}
		return web.Invalid("host", "This domain already belongs to a site.")
	case errors.Is(err, actions.ErrSiteNotFound):
		return api.NotFound(r, "no such site")
	}

	return web.Fail(err)
}

func toSite(site actions.Site) Site {
	return Site{ID: site.ID, Name: site.Name, Theme: site.Theme, Host: site.Host}
}

func toSites(sites []actions.Site) []Site {
	out := make([]Site, 0, len(sites))
	for _, site := range sites {
		out = append(out, toSite(site))
	}

	return out
}

func toDomains(domains []actions.Domain) []Domain {
	out := make([]Domain, 0, len(domains))
	for _, domain := range domains {
		out = append(out, Domain{Host: domain.Host})
	}

	return out
}
