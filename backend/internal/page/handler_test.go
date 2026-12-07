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

func newTestService(store Store, access Access, validator Validator) *Service {
	return NewService(store, access, validator, nil)
}

func writerPrincipal() httpx.Principal {
	return httpx.Principal{
		UserID:      uuid.New(),
		Permissions: []string{PermissionWrite, PermissionPublish},
	}
}

func TestCreatePageUnauthorized(t *testing.T) {
	h := NewHandler(newTestService(&fakeStore{}, &fakeAccess{allowed: true}, &fakeValidator{}), testSigner())

	response, err := h.CreatePage(context.Background(), oapi.CreatePageRequestObject{})
	if err != nil {
		t.Fatalf("CreatePage() error = %v", err)
	}
	if _, ok := response.(oapi.CreatePage401JSONResponse); !ok {
		t.Fatalf("response = %T, want 401", response)
	}
}

func TestCreatePageForbidden(t *testing.T) {
	h := NewHandler(newTestService(&fakeStore{}, &fakeAccess{allowed: true}, &fakeValidator{}), testSigner())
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

func TestCreatePageValidationProblems(t *testing.T) {
	h := NewHandler(newTestService(
		&fakeStore{},
		&fakeAccess{allowed: true},
		&fakeValidator{problems: []Problem{
			{Code: "invalid_props", Message: "required", Pointer: "/blocks/0/props/heading"},
		}},
	), testSigner())
	ctx := httpx.WithPrincipal(context.Background(), writerPrincipal())

	response, err := h.CreatePage(ctx, oapi.CreatePageRequestObject{
		SiteID: uuid.New(),
		Body: &oapi.CreatePageJSONRequestBody{
			Path:   "/about",
			Title:  "About",
			Blocks: &[]oapi.Block{{Id: "1", Type: "hero", Props: map[string]any{}}},
		},
	})
	if err != nil {
		t.Fatalf("CreatePage() error = %v", err)
	}

	body, ok := response.(oapi.CreatePage422JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 422", response)
	}
	if body.Problems == nil || len(*body.Problems) != 1 || (*body.Problems)[0].Pointer != "/blocks/0/props/heading" {
		t.Fatalf("problems = %+v", body.Problems)
	}
}

func TestListPagesIncludesAuthorAndStatus(t *testing.T) {
	authorID := uuid.New()
	store := &fakeStore{page: Page{
		ID:          uuid.New(),
		Title:       "About",
		Path:        "/about",
		Status:      StatusHidden,
		CreatedBy:   authorID,
		AuthorEmail: "author@example.test",
	}}
	h := NewHandler(newTestService(store, &fakeAccess{allowed: true}, &fakeValidator{}), testSigner())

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
	if body.Items[0].Status != oapi.PageStatusHidden {
		t.Errorf("status = %q", body.Items[0].Status)
	}
}

func TestSavePageVersionConflict(t *testing.T) {
	h := NewHandler(newTestService(&fakeStore{err: ErrVersionConflict}, &fakeAccess{allowed: true}, &fakeValidator{}), testSigner())
	ctx := httpx.WithPrincipal(context.Background(), writerPrincipal())

	response, err := h.SavePageVersion(ctx, oapi.SavePageVersionRequestObject{
		SiteID:    uuid.New(),
		PageID:    uuid.New(),
		VersionID: uuid.New(),
		Body: &oapi.SavePageVersionJSONRequestBody{
			Title:    "About",
			Blocks:   []oapi.Block{},
			Revision: 3,
		},
	})
	if err != nil {
		t.Fatalf("SavePageVersion() error = %v", err)
	}
	body, ok := response.(oapi.SavePageVersion409JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 409", response)
	}
	if body.Code != "version_conflict" {
		t.Errorf("code = %q", body.Code)
	}
}

func TestSavePageVersionSuccess(t *testing.T) {
	store := &fakeStore{}
	h := NewHandler(newTestService(store, &fakeAccess{allowed: true}, &fakeValidator{}), testSigner())

	response, err := h.SavePageVersion(
		httpx.WithPrincipal(context.Background(), writerPrincipal()),
		oapi.SavePageVersionRequestObject{
			SiteID:    uuid.New(),
			PageID:    uuid.New(),
			VersionID: uuid.New(),
			Body: &oapi.SavePageVersionJSONRequestBody{
				Title:    "About",
				Blocks:   []oapi.Block{},
				Revision: 3,
			},
		},
	)
	if err != nil {
		t.Fatalf("SavePageVersion() error = %v", err)
	}
	body, ok := response.(oapi.SavePageVersion200JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 200", response)
	}
	if body.Revision != 4 {
		t.Errorf("revision = %d", body.Revision)
	}
}

func TestDeleteVersionInUse(t *testing.T) {
	h := NewHandler(newTestService(&fakeStore{err: ErrVersionInUse}, &fakeAccess{allowed: true}, &fakeValidator{}), testSigner())

	response, err := h.DeletePageVersion(
		httpx.WithPrincipal(context.Background(), writerPrincipal()),
		oapi.DeletePageVersionRequestObject{SiteID: uuid.New(), PageID: uuid.New(), VersionID: uuid.New()},
	)
	if err != nil {
		t.Fatalf("DeletePageVersion() error = %v", err)
	}
	if _, ok := response.(oapi.DeletePageVersion409JSONResponse); !ok {
		t.Fatalf("response = %T, want 409", response)
	}
}

func TestCreatePageVersionForks(t *testing.T) {
	versionID := uuid.New()
	store := &fakeStore{ver: Version{ID: versionID, Title: "Source"}}
	h := NewHandler(newTestService(store, &fakeAccess{allowed: true}, &fakeValidator{}), testSigner())

	response, err := h.CreatePageVersion(
		httpx.WithPrincipal(context.Background(), writerPrincipal()),
		oapi.CreatePageVersionRequestObject{
			SiteID: uuid.New(),
			PageID: uuid.New(),
			Body:   &oapi.CreatePageVersionJSONRequestBody{FromVersionId: &versionID},
		},
	)
	if err != nil {
		t.Fatalf("CreatePageVersion() error = %v", err)
	}
	body, ok := response.(oapi.CreatePageVersion201JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 201", response)
	}
	if body.ForkedFromVersionId == nil || *body.ForkedFromVersionId != versionID {
		t.Errorf("forked from = %v", body.ForkedFromVersionId)
	}
}

func TestCreatePagePreviewVersion(t *testing.T) {
	versionID := uuid.New()
	store := &fakeStore{ver: Version{ID: versionID}}
	signer := testSigner()
	h := NewHandler(
		newTestService(store, &fakeAccess{allowed: true, host: "site-a.localhost"}, &fakeValidator{}),
		signer,
	)

	response, err := h.CreatePagePreview(
		httpx.WithPrincipal(context.Background(), writerPrincipal()),
		oapi.CreatePagePreviewRequestObject{
			SiteID: uuid.New(),
			PageID: uuid.New(),
			Body:   &oapi.CreatePagePreviewJSONRequestBody{VersionId: versionID},
		},
	)
	if err != nil {
		t.Fatalf("CreatePagePreview() error = %v", err)
	}
	body, ok := response.(oapi.CreatePagePreview200JSONResponse)
	if !ok {
		t.Fatalf("response = %T, want 200", response)
	}
	if !strings.HasPrefix(body.Path, "/_preview/") || !strings.HasPrefix(body.Url, "https://site-a.localhost/_preview/") {
		t.Errorf("link = %+v", body)
	}

	claims, err := signer.Verify(strings.TrimPrefix(body.Path, "/_preview/"))
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if claims.VersionID != versionID {
		t.Errorf("claims = %+v", claims)
	}
}

func TestHidePageForbidden(t *testing.T) {
	h := NewHandler(newTestService(&fakeStore{}, &fakeAccess{allowed: true}, &fakeValidator{}), testSigner())
	ctx := httpx.WithPrincipal(context.Background(), httpx.Principal{
		UserID:      uuid.New(),
		Permissions: []string{PermissionWrite},
	})

	response, err := h.HidePage(ctx, oapi.HidePageRequestObject{
		SiteID: uuid.New(),
		PageID: uuid.New(),
	})
	if err != nil {
		t.Fatalf("HidePage() error = %v", err)
	}
	if _, ok := response.(oapi.HidePage403JSONResponse); !ok {
		t.Fatalf("response = %T, want 403", response)
	}
}
