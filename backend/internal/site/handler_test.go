package site

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"root-cms/internal/shared/httpx"
	"root-cms/internal/shared/oapi"
)

func adminPrincipal() httpx.Principal {
	return httpx.Principal{
		UserID:      uuid.New(),
		Permissions: []string{PermissionManage},
	}
}

func TestCreateSiteUnauthorized(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}))

	resp, err := h.CreateSite(context.Background(), oapi.CreateSiteRequestObject{})
	if err != nil {
		t.Fatalf("CreateSite() error = %v", err)
	}
	if _, ok := resp.(oapi.CreateSite401JSONResponse); !ok {
		t.Fatalf("response = %T, want 401", resp)
	}
}

func TestCreateSiteForbidden(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}))
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{UserID: uuid.New()})

	resp, err := h.CreateSite(ctx, oapi.CreateSiteRequestObject{})
	if err != nil {
		t.Fatalf("CreateSite() error = %v", err)
	}
	if _, ok := resp.(oapi.CreateSite403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", resp)
	}
}

func TestCreateSiteInvalidHost(t *testing.T) {
	store := &fakeStore{}
	h := NewHandler(NewService(store))

	resp, err := h.CreateSite(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.CreateSiteRequestObject{Body: &oapi.CreateSiteJSONRequestBody{
			Name: "Site A",
			Host: "not a host",
		}},
	)
	if err != nil {
		t.Fatalf("CreateSite() error = %v", err)
	}
	if _, ok := resp.(oapi.CreateSite400JSONResponse); !ok {
		t.Fatalf("response = %T, want 400", resp)
	}
	if len(store.calls) != 0 {
		t.Error("store must not be called for invalid input")
	}
}

func TestCreateSiteHostTaken(t *testing.T) {
	store := &fakeStore{err: ErrHostTaken}
	h := NewHandler(NewService(store))

	resp, err := h.CreateSite(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.CreateSiteRequestObject{Body: &oapi.CreateSiteJSONRequestBody{
			Name: "Site A",
			Host: "site-a.localhost",
		}},
	)
	if err != nil {
		t.Fatalf("CreateSite() error = %v", err)
	}
	if _, ok := resp.(oapi.CreateSite409JSONResponse); !ok {
		t.Fatalf("response = %T, want 409", resp)
	}
}

func TestCreateSiteSuccess(t *testing.T) {
	created := Site{ID: uuid.New(), Name: "Site A", Host: "site-a.localhost"}
	store := &fakeStore{site: created}
	h := NewHandler(NewService(store))

	resp, err := h.CreateSite(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.CreateSiteRequestObject{Body: &oapi.CreateSiteJSONRequestBody{
			Name: "  Site A  ",
			Host: "SITE-A.localhost",
		}},
	)
	if err != nil {
		t.Fatalf("CreateSite() error = %v", err)
	}

	body, ok := resp.(oapi.CreateSite201JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 201", resp)
	}
	got := oapi.Site(body)
	if got.Id != created.ID || got.Name != created.Name || got.Host != created.Host {
		t.Errorf("response = %+v, want %+v", got, created)
	}
	if call := store.calls[0]; call.name != "Site A" || call.host != "site-a.localhost" {
		t.Errorf("store got name=%q host=%q", call.name, call.host)
	}
}

func TestListSitesPassesViewer(t *testing.T) {
	store := &fakeStore{sites: []Site{{ID: uuid.New(), Name: "Site A", Host: "site-a.localhost"}}}
	h := NewHandler(NewService(store))
	principal := httpx.Principal{UserID: uuid.New(), Permissions: []string{PermissionManage}}

	resp, err := h.ListSites(
		httpx.WithPrincipal(context.Background(), principal),
		oapi.ListSitesRequestObject{},
	)
	if err != nil {
		t.Fatalf("ListSites() error = %v", err)
	}
	if _, ok := resp.(oapi.ListSites200JSONResponse); !ok {
		t.Fatalf("response = %T, want 200", resp)
	}

	call := store.calls[0]
	if !call.viewer.Workspace || call.viewer.UserID != principal.UserID {
		t.Errorf("viewer = %+v, want workspace admin %s", call.viewer, principal.UserID)
	}
}

func TestGetSiteNotFound(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{err: ErrNotFound}))

	resp, err := h.GetSite(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.GetSiteRequestObject{SiteID: uuid.New()},
	)
	if err != nil {
		t.Fatalf("GetSite() error = %v", err)
	}
	if _, ok := resp.(oapi.GetSite404JSONResponse); !ok {
		t.Fatalf("response = %T, want 404", resp)
	}
}

func TestUpdateSiteForbidden(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}))
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{UserID: uuid.New()})

	resp, err := h.UpdateSite(ctx, oapi.UpdateSiteRequestObject{
		SiteID: uuid.New(),
		Body:   &oapi.UpdateSiteJSONRequestBody{Name: "Site A"},
	})
	if err != nil {
		t.Fatalf("UpdateSite() error = %v", err)
	}
	if _, ok := resp.(oapi.UpdateSite403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", resp)
	}
}

func TestDeleteSiteForbidden(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}))
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{UserID: uuid.New()})

	resp, err := h.DeleteSite(ctx, oapi.DeleteSiteRequestObject{SiteID: uuid.New()})
	if err != nil {
		t.Fatalf("DeleteSite() error = %v", err)
	}
	if _, ok := resp.(oapi.DeleteSite403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", resp)
	}
}

func TestDeleteSiteNotFound(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{err: ErrNotFound}))

	resp, err := h.DeleteSite(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.DeleteSiteRequestObject{SiteID: uuid.New()},
	)
	if err != nil {
		t.Fatalf("DeleteSite() error = %v", err)
	}
	if _, ok := resp.(oapi.DeleteSite404JSONResponse); !ok {
		t.Fatalf("response = %T, want 404", resp)
	}
}

func TestDeleteSiteSuccess(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}))

	resp, err := h.DeleteSite(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.DeleteSiteRequestObject{SiteID: uuid.New()},
	)
	if err != nil {
		t.Fatalf("DeleteSite() error = %v", err)
	}
	if _, ok := resp.(oapi.DeleteSite204Response); !ok {
		t.Fatalf("response = %T, want 204", resp)
	}
}

func TestListSiteDomainsForbidden(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}))
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{UserID: uuid.New()})

	resp, err := h.ListSiteDomains(ctx, oapi.ListSiteDomainsRequestObject{
		SiteID: uuid.New(),
	})
	if err != nil {
		t.Fatalf("ListSiteDomains() error = %v", err)
	}
	if _, ok := resp.(oapi.ListSiteDomains403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", resp)
	}
}

func TestAddSiteDomainInvalidHost(t *testing.T) {
	store := &fakeStore{}
	h := NewHandler(NewService(store))

	resp, err := h.AddSiteDomain(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.AddSiteDomainRequestObject{
			SiteID: uuid.New(),
			Body:   &oapi.AddSiteDomainJSONRequestBody{Host: "not a host"},
		},
	)
	if err != nil {
		t.Fatalf("AddSiteDomain() error = %v", err)
	}
	if _, ok := resp.(oapi.AddSiteDomain400JSONResponse); !ok {
		t.Fatalf("response = %T, want 400", resp)
	}
	if len(store.calls) != 0 {
		t.Error("store must not be called for an invalid host")
	}
}

func TestAddSiteDomainHostTaken(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{err: ErrHostTaken}))

	resp, err := h.AddSiteDomain(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.AddSiteDomainRequestObject{
			SiteID: uuid.New(),
			Body:   &oapi.AddSiteDomainJSONRequestBody{Host: "blog.example.com"},
		},
	)
	if err != nil {
		t.Fatalf("AddSiteDomain() error = %v", err)
	}
	if _, ok := resp.(oapi.AddSiteDomain409JSONResponse); !ok {
		t.Fatalf("response = %T, want 409", resp)
	}
}

func TestRemoveSiteDomainLastDomain(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{err: ErrLastDomain}))

	resp, err := h.RemoveSiteDomain(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.RemoveSiteDomainRequestObject{
			SiteID: uuid.New(),
			Host:   "site-a.localhost",
		},
	)
	if err != nil {
		t.Fatalf("RemoveSiteDomain() error = %v", err)
	}
	if _, ok := resp.(oapi.RemoveSiteDomain409JSONResponse); !ok {
		t.Fatalf("response = %T, want 409", resp)
	}
}

func TestRemoveSiteDomainNotFound(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{err: ErrDomainNotFound}))

	resp, err := h.RemoveSiteDomain(
		httpx.WithPrincipal(context.Background(), adminPrincipal()),
		oapi.RemoveSiteDomainRequestObject{
			SiteID: uuid.New(),
			Host:   "blog.example.com",
		},
	)
	if err != nil {
		t.Fatalf("RemoveSiteDomain() error = %v", err)
	}
	if _, ok := resp.(oapi.RemoveSiteDomain404JSONResponse); !ok {
		t.Fatalf("response = %T, want 404", resp)
	}
}
