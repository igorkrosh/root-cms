// Package sitedomains implements the domain endpoints of api/openapi.yaml and
// the domain forms of the site page. The site page reads its domains through
// the sites handler; this package owns the mutations.
package sitedomains

import (
	"errors"
	"net/http"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/handlers/sites"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/api"
)

type newDomain struct {
	Host string `json:"host"`
}

func (f *newDomain) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Host, rule.Required),
	)
}

// Index lists the domains of a site, oldest first. It is the agent face of the
// list the site page renders as props.
func Index(r *web.Request) *web.Response {
	id, viewer, err := requestScope(r)
	if errors.Is(err, actions.ErrSiteNotFound) {
		return api.NotFound(r, "no such site")
	}
	if err != nil {
		return web.Fail(err)
	}

	params, err := r.Query[pagination]()
	if err != nil {
		return web.Fail(err)
	}

	domains, total, err := actions.Domains(r, viewer, id, params.Limit, params.Offset)
	if err != nil {
		return domainError(r, err)
	}

	items := make([]sites.Domain, 0, len(domains))
	for _, domain := range domains {
		items = append(items, sites.Domain{Host: domain.Host})
	}

	return web.JSON(sites.DomainList{Items: items, Total: total})
}

// Store adds a domain to a site.
func Store(r *web.Request) *web.Response {
	id, viewer, err := requestScope(r)
	if errors.Is(err, actions.ErrSiteNotFound) {
		return api.NotFound(r, "no such site")
	}
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[newDomain]()
	if err != nil {
		return web.Fail(err)
	}

	domain, err := actions.AddDomain(r, viewer, id, form.Host)
	if err != nil {
		return domainError(r, err)
	}

	if api.Face(r) {
		return web.Created(sites.Domain{Host: domain.Host})
	}

	return web.Redirect("/sites/" + id.String())
}

// Destroy removes a domain; a site keeps at least one.
func Destroy(r *web.Request) *web.Response {
	id, viewer, err := requestScope(r)
	if errors.Is(err, actions.ErrSiteNotFound) {
		return api.NotFound(r, "no such site")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RemoveDomain(r, viewer, id, r.PathValue("host")); err != nil {
		return domainError(r, err)
	}

	if api.Face(r) {
		return web.NoContent()
	}

	return web.Redirect("/sites/" + id.String())
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func requestScope(r *web.Request) (uuid.UUID, actions.Viewer, error) {
	id, err := uuid.Parse(r.PathValue("site"))
	if err != nil {
		return uuid.Nil(), actions.Viewer{}, actions.ErrSiteNotFound
	}

	user := models.CurrentUser(r)
	if user == nil {
		return uuid.Nil(), actions.Viewer{}, actions.ErrSiteNotFound
	}

	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return uuid.Nil(), actions.Viewer{}, err
	}

	return id, actions.Viewer{UserID: user.ID, Workspace: workspace}, nil
}

func domainError(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrInvalidHost):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the host is not a valid DNS name")
		}
		return web.Invalid("host", "Enter a valid DNS name, for example blog.example.com.")
	case errors.Is(err, actions.ErrHostTaken):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "host_taken", "this host already belongs to a site")
		}
		return web.Invalid("host", "This domain already belongs to a site.")
	case errors.Is(err, actions.ErrLastDomain):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "last_domain", "a site must keep at least one domain")
		}
		return web.Invalid("host", "A site must keep at least one domain.")
	case errors.Is(err, actions.ErrSiteNotFound):
		return api.NotFound(r, "no such site")
	case errors.Is(err, actions.ErrDomainNotFound):
		return api.NotFound(r, "no such domain")
	}

	return web.Fail(err)
}
