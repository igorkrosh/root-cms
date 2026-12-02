package site

import (
	"context"
	"errors"
	"fmt"

	"root-cms/internal/shared/httpx"
	"root-cms/internal/shared/oapi"
)

// Handler implements the site endpoints of the generated contract.
type Handler struct {
	svc *Service
}

// NewHandler binds the handler to the service.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ListSites returns the sites visible to the session.
func (h *Handler) ListSites(
	ctx context.Context,
	request oapi.ListSitesRequestObject,
) (oapi.ListSitesResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListSites401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := 0, 0
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}
	if request.Params.Offset != nil {
		offset = *request.Params.Offset
	}

	sites, total, err := h.svc.List(ctx, viewerFor(principal), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing sites: %w", err)
	}

	return oapi.ListSites200JSONResponse(toOAPIList(sites, total)), nil
}

// CreateSite creates a site with its primary domain.
func (h *Handler) CreateSite(
	ctx context.Context,
	request oapi.CreateSiteRequestObject,
) (oapi.CreateSiteResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.CreateSite401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionManage) {
		return oapi.CreateSite403JSONResponse(
			apiError("forbidden", "the site:manage permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.CreateSite400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	created, err := h.svc.Create(ctx, principal.UserID, request.Body.Name, request.Body.Host)
	switch {
	case errors.Is(err, ErrInvalidName):
		return oapi.CreateSite400JSONResponse(
			apiError("invalid_request", "the name is empty or too long"),
		), nil
	case errors.Is(err, ErrInvalidHost):
		return oapi.CreateSite400JSONResponse(
			apiError("invalid_request", "the host is not a valid DNS name"),
		), nil
	case errors.Is(err, ErrHostTaken):
		return oapi.CreateSite409JSONResponse(
			apiError("host_taken", "this host already belongs to a site"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("creating site: %w", err)
	}

	return oapi.CreateSite201JSONResponse(toOAPISite(created)), nil
}

// GetSite returns one site the session can access.
func (h *Handler) GetSite(
	ctx context.Context,
	request oapi.GetSiteRequestObject,
) (oapi.GetSiteResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.GetSite401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	found, err := h.svc.Get(ctx, viewerFor(principal), request.SiteID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.GetSite404JSONResponse(apiError("not_found", "no such site")), nil
	case err != nil:
		return nil, fmt.Errorf("getting site: %w", err)
	}

	return oapi.GetSite200JSONResponse(toOAPISite(found)), nil
}

// UpdateSite renames a site.
func (h *Handler) UpdateSite(
	ctx context.Context,
	request oapi.UpdateSiteRequestObject,
) (oapi.UpdateSiteResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.UpdateSite401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionManage) {
		return oapi.UpdateSite403JSONResponse(
			apiError("forbidden", "the site:manage permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.UpdateSite400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	updated, err := h.svc.Rename(ctx, viewerFor(principal), request.SiteID, request.Body.Name)
	switch {
	case errors.Is(err, ErrInvalidName):
		return oapi.UpdateSite400JSONResponse(
			apiError("invalid_request", "the name is empty or too long"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.UpdateSite404JSONResponse(apiError("not_found", "no such site")), nil
	case err != nil:
		return nil, fmt.Errorf("renaming site: %w", err)
	}

	return oapi.UpdateSite200JSONResponse(toOAPISite(updated)), nil
}

// DeleteSite removes a site and everything that belongs to it.
func (h *Handler) DeleteSite(
	ctx context.Context,
	request oapi.DeleteSiteRequestObject,
) (oapi.DeleteSiteResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.DeleteSite401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionManage) {
		return oapi.DeleteSite403JSONResponse(
			apiError("forbidden", "the site:manage permission is required"),
		), nil
	}

	err := h.svc.Delete(ctx, viewerFor(principal), request.SiteID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.DeleteSite404JSONResponse(apiError("not_found", "no such site")), nil
	case err != nil:
		return nil, fmt.Errorf("deleting site: %w", err)
	}

	return oapi.DeleteSite204Response{}, nil
}

// ListSiteDomains returns the domains of a site, oldest first.
func (h *Handler) ListSiteDomains(
	ctx context.Context,
	request oapi.ListSiteDomainsRequestObject,
) (oapi.ListSiteDomainsResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListSiteDomains401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionManage) {
		return oapi.ListSiteDomains403JSONResponse(
			apiError("forbidden", "the site:manage permission is required"),
		), nil
	}

	limit, offset := 0, 0
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}
	if request.Params.Offset != nil {
		offset = *request.Params.Offset
	}

	domains, total, err := h.svc.ListDomains(
		ctx,
		viewerFor(principal),
		request.SiteID,
		limit,
		offset,
	)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.ListSiteDomains404JSONResponse(apiError("not_found", "no such site")), nil
	case err != nil:
		return nil, fmt.Errorf("listing site domains: %w", err)
	}

	return oapi.ListSiteDomains200JSONResponse(toOAPIDomainList(domains, total)), nil
}

// AddSiteDomain attaches a host to a site.
func (h *Handler) AddSiteDomain(
	ctx context.Context,
	request oapi.AddSiteDomainRequestObject,
) (oapi.AddSiteDomainResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.AddSiteDomain401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionManage) {
		return oapi.AddSiteDomain403JSONResponse(
			apiError("forbidden", "the site:manage permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.AddSiteDomain400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	added, err := h.svc.AddDomain(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.Body.Host,
	)
	switch {
	case errors.Is(err, ErrInvalidHost):
		return oapi.AddSiteDomain400JSONResponse(
			apiError("invalid_request", "the host is not a valid DNS name"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.AddSiteDomain404JSONResponse(apiError("not_found", "no such site")), nil
	case errors.Is(err, ErrHostTaken):
		return oapi.AddSiteDomain409JSONResponse(
			apiError("host_taken", "this host already belongs to a site"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("adding site domain: %w", err)
	}

	return oapi.AddSiteDomain201JSONResponse(toOAPIDomain(added)), nil
}

// RemoveSiteDomain detaches a host from a site.
func (h *Handler) RemoveSiteDomain(
	ctx context.Context,
	request oapi.RemoveSiteDomainRequestObject,
) (oapi.RemoveSiteDomainResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.RemoveSiteDomain401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionManage) {
		return oapi.RemoveSiteDomain403JSONResponse(
			apiError("forbidden", "the site:manage permission is required"),
		), nil
	}

	err := h.svc.RemoveDomain(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.Host,
	)
	switch {
	case errors.Is(err, ErrInvalidHost):
		return oapi.RemoveSiteDomain400JSONResponse(
			apiError("invalid_request", "the host is not a valid DNS name"),
		), nil
	case errors.Is(err, ErrLastDomain):
		return oapi.RemoveSiteDomain409JSONResponse(
			apiError("last_domain", "a site must keep at least one domain"),
		), nil
	case errors.Is(err, ErrDomainNotFound), errors.Is(err, ErrNotFound):
		return oapi.RemoveSiteDomain404JSONResponse(
			apiError("not_found", "no such site or domain"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("removing site domain: %w", err)
	}

	return oapi.RemoveSiteDomain204Response{}, nil
}

func viewerFor(principal httpx.Principal) Viewer {
	return Viewer{
		UserID:    principal.UserID,
		Workspace: principal.HasPermission(PermissionManage),
	}
}

func toOAPISite(s Site) oapi.Site {
	return oapi.Site{Id: s.ID, Name: s.Name, Host: s.Host}
}

func toOAPIDomain(d Domain) oapi.Domain {
	return oapi.Domain{Host: d.Host}
}

func toOAPIDomainList(domains []Domain, total int64) oapi.DomainList {
	items := make([]oapi.Domain, 0, len(domains))
	for _, d := range domains {
		items = append(items, toOAPIDomain(d))
	}

	return oapi.DomainList{Items: items, Total: int(total)}
}

func toOAPIList(sites []Site, total int64) oapi.SiteList {
	items := make([]oapi.Site, 0, len(sites))
	for _, s := range sites {
		items = append(items, toOAPISite(s))
	}

	return oapi.SiteList{Items: items, Total: int(total)}
}

func apiError(code, message string) oapi.Error {
	return oapi.Error{Code: code, Message: message}
}
