package page

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"root-cms/internal/shared/httpx"
	"root-cms/internal/shared/oapi"
	"root-cms/internal/shared/preview"
)

func testSigner() *preview.Signer {
	return preview.NewSigner("0123456789abcdef0123456789abcdef", time.Minute)
}

func writerPrincipal() httpx.Principal {
	return httpx.Principal{
		UserID:      uuid.New(),
		Permissions: []string{PermissionWrite, PermissionPublish},
	}
}

func TestCreatePageUnauthorized(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}, &fakeAccess{allowed: true}, &fakeValidator{}))

	response, err := h.CreatePage(context.Background(), oapi.CreatePageRequestObject{})
	if err != nil {
		t.Fatalf("CreatePage() error = %v", err)
	}
	if _, ok := response.(oapi.CreatePage401JSONResponse); !ok {
		t.Fatalf("response = %T, want 401", response)
	}
}

func TestCreatePageForbidden(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}, &fakeAccess{allowed: true}, &fakeValidator{}))
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{UserID: uuid.New()})

	response, err := h.CreatePage(ctx, oapi.CreatePageRequestObject{
		SiteID: uuid.New(),
		Body:   &oapi.CreatePageJSONRequestBody{Path: "/about", Title: "About"},
	})
	if err != nil {
		t.Fatalf("CreatePage() error = %v", err)
	}
	if _, ok := response.(oapi.CreatePage403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", response)
	}
}

func TestCreatePageInvalidPath(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}, &fakeAccess{allowed: true}, &fakeValidator{}))
	ctx := httpx.WithPrincipal(context.Background(), writerPrincipal())

	response, err := h.CreatePage(ctx, oapi.CreatePageRequestObject{
		SiteID: uuid.New(),
		Body:   &oapi.CreatePageJSONRequestBody{Path: "//bad", Title: "About"},
	})
	if err != nil {
		t.Fatalf("CreatePage() error = %v", err)
	}
	if _, ok := response.(oapi.CreatePage400JSONResponse); !ok {
		t.Fatalf("response = %T, want 400", response)
	}
}

func TestCreatePageValidationProblems(t *testing.T) {
	h := NewHandler(NewService(
		&fakeStore{},
		&fakeAccess{allowed: true},
		&fakeValidator{problems: []Problem{
			{Code: "invalid_props", Message: "required", Pointer: "/blocks/0/props/heading"},
		}},
	))
	ctx := httpx.WithPrincipal(context.Background(), writerPrincipal())

	response, err := h.CreatePage(ctx, oapi.CreatePageRequestObject{
		SiteID: uuid.New(),
		Body: &oapi.CreatePageJSONRequestBody{
			Path:  "/about",
			Title: "About",
			Blocks: &[]oapi.Block{
				{Id: "1", Type: "hero", Props: map[string]any{}},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreatePage() error = %v", err)
	}

	body, ok := response.(oapi.CreatePage422JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 422", response)
	}
	if body.Problems == nil || len(*body.Problems) != 1 {
		t.Fatalf("problems = %+v, want one", body.Problems)
	}
	if pointer := (*body.Problems)[0].Pointer; pointer != "/blocks/0/props/heading" {
		t.Errorf("pointer = %q", pointer)
	}
}

func TestPublishPageForbidden(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}, &fakeAccess{allowed: true}, &fakeValidator{}))
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{
		UserID:      uuid.New(),
		Permissions: []string{PermissionWrite},
	})

	response, err := h.PublishPage(ctx, oapi.PublishPageRequestObject{
		SiteID: uuid.New(),
		PageID: uuid.New(),
	})
	if err != nil {
		t.Fatalf("PublishPage() error = %v", err)
	}
	if _, ok := response.(oapi.PublishPage403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", response)
	}
}

func TestListPagesIncludesAuthor(t *testing.T) {
	authorID := uuid.New()
	store := &fakeStore{pages: []Page{{
		ID:          uuid.New(),
		Title:       "About",
		Path:        "/about",
		AuthorID:    authorID,
		AuthorEmail: "author@example.test",
	}}}
	h := NewHandler(NewService(store, &fakeAccess{allowed: true}, &fakeValidator{}))

	response, err := h.ListPages(
		httpx.WithPrincipal(context.Background(), writerPrincipal()),
		oapi.ListPagesRequestObject{SiteID: uuid.New()},
	)
	if err != nil {
		t.Fatalf("ListPages() error = %v", err)
	}

	body, ok := response.(oapi.ListPages200JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 200", response)
	}
	if len(body.Items) != 1 || body.Items[0].Author == nil {
		t.Fatalf("author is missing: %+v", body.Items)
	}
	if body.Items[0].Author.Id != authorID || body.Items[0].Author.Email != "author@example.test" {
		t.Errorf("author = %+v", body.Items[0].Author)
	}
}

func TestCreatePagePreview(t *testing.T) {
	revision := Revision{ID: uuid.New(), SiteID: uuid.New(), PageID: uuid.New(), Title: "About"}
	signer := testSigner()
	h := NewHandler(
		NewService(&fakeStore{revision: revision}, &fakeAccess{allowed: true, host: "site-a.localhost"}, &fakeValidator{}),
		signer,
	)

	response, err := h.CreatePagePreview(
		httpx.WithPrincipal(context.Background(), writerPrincipal()),
		oapi.CreatePagePreviewRequestObject{
			SiteID: revision.SiteID,
			PageID: revision.PageID,
		},
	)
	if err != nil {
		t.Fatalf("CreatePagePreview() error = %v", err)
	}

	body, ok := response.(oapi.CreatePagePreview200JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 200", response)
	}
	if !strings.HasPrefix(body.Path, "/_preview/") {
		t.Errorf("path = %q, want a preview path", body.Path)
	}
	if !strings.HasPrefix(body.Url, "https://site-a.localhost/_preview/") {
		t.Errorf("url = %q", body.Url)
	}

	token := strings.TrimPrefix(body.Path, "/_preview/")
	claims, err := signer.Verify(token)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if claims.SiteID != revision.SiteID || claims.PageID != revision.PageID || claims.RevisionID != revision.ID {
		t.Errorf("claims = %+v", claims)
	}
}

func TestCreatePagePreviewNotFound(t *testing.T) {
	h := NewHandler(
		NewService(&fakeStore{err: ErrNotFound}, &fakeAccess{allowed: true, host: "site-a.localhost"}, &fakeValidator{}),
		testSigner(),
	)

	response, err := h.CreatePagePreview(
		httpx.WithPrincipal(context.Background(), writerPrincipal()),
		oapi.CreatePagePreviewRequestObject{
			SiteID: uuid.New(),
			PageID: uuid.New(),
		},
	)
	if err != nil {
		t.Fatalf("CreatePagePreview() error = %v", err)
	}
	if _, ok := response.(oapi.CreatePagePreview404JSONResponse); !ok {
		t.Fatalf("response = %T, want 404", response)
	}
}

func TestUnpublishPageForbidden(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}, &fakeAccess{allowed: true}, &fakeValidator{}))
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{
		UserID:      uuid.New(),
		Permissions: []string{PermissionWrite},
	})

	response, err := h.UnpublishPage(ctx, oapi.UnpublishPageRequestObject{
		SiteID: uuid.New(),
		PageID: uuid.New(),
	})
	if err != nil {
		t.Fatalf("UnpublishPage() error = %v", err)
	}
	if _, ok := response.(oapi.UnpublishPage403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", response)
	}
}

func TestUnpublishPageNotFound(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{err: ErrNotFound}, &fakeAccess{allowed: true}, &fakeValidator{}))
	ctx := httpx.WithPrincipal(context.Background(), writerPrincipal())

	response, err := h.UnpublishPage(ctx, oapi.UnpublishPageRequestObject{
		SiteID: uuid.New(),
		PageID: uuid.New(),
	})
	if err != nil {
		t.Fatalf("UnpublishPage() error = %v", err)
	}
	if _, ok := response.(oapi.UnpublishPage404JSONResponse); !ok {
		t.Fatalf("response = %T, want 404", response)
	}
}

func TestListPagesForbiddenToStranger(t *testing.T) {
	h := NewHandler(NewService(&fakeStore{}, &fakeAccess{allowed: false}, &fakeValidator{}))
	ctx := httpx.WithPrincipal(context.Background(), writerPrincipal())

	response, err := h.ListPages(ctx, oapi.ListPagesRequestObject{SiteID: uuid.New()})
	if err != nil {
		t.Fatalf("ListPages() error = %v", err)
	}
	if _, ok := response.(oapi.ListPages404JSONResponse); !ok {
		t.Fatalf("response = %T, want 404", response)
	}
}
