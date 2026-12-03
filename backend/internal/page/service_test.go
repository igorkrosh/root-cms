package page

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fakeAccess struct {
	allowed bool
	host    string
	err     error
	calls   int
}

func (f *fakeAccess) Site(context.Context, uuid.UUID, uuid.UUID, bool) (string, bool, error) {
	f.calls++
	return f.host, f.allowed, f.err
}

type fakeValidator struct {
	problems []Problem
}

func (f *fakeValidator) Validate(blocks []Block) ([]Block, []Problem) {
	return blocks, f.problems
}

type fakeStore struct {
	detail      PageDetail
	pages       []Page
	total       int64
	revs        []Revision
	rev         Revision
	revision    Revision
	page        Page
	err         error
	created     Page
	draft       Revision
	saved       Revision
	publish     uuid.UUID
	limit       int32
	offset      int32
	deleted     bool
	unpublished bool
	viewer      Viewer
}

func (f *fakeStore) List(
	_ context.Context,
	viewer Viewer,
	_ uuid.UUID,
	limit, offset int32,
) ([]Page, int64, error) {
	f.viewer, f.limit, f.offset = viewer, limit, offset
	return f.pages, f.total, f.err
}

func (f *fakeStore) Create(
	_ context.Context,
	viewer Viewer,
	created Page,
	revision Revision,
) (PageDetail, error) {
	f.viewer, f.created, f.draft = viewer, created, revision
	return f.detail, f.err
}

func (f *fakeStore) Get(context.Context, Viewer, uuid.UUID, uuid.UUID) (PageDetail, error) {
	return f.detail, f.err
}

func (f *fakeStore) UpdatePath(context.Context, Viewer, uuid.UUID, uuid.UUID, string) (Page, error) {
	return f.page, f.err
}

func (f *fakeStore) Delete(context.Context, Viewer, uuid.UUID, uuid.UUID) error {
	f.deleted = true
	return f.err
}

func (f *fakeStore) ListRevisions(
	context.Context,
	Viewer,
	uuid.UUID,
	uuid.UUID,
	int32,
	int32,
) ([]Revision, int64, error) {
	return f.revs, f.total, f.err
}

func (f *fakeStore) SaveRevision(
	_ context.Context,
	viewer Viewer,
	_ uuid.UUID,
	_ uuid.UUID,
	revision Revision,
) (Revision, error) {
	f.viewer, f.saved = viewer, revision
	return f.rev, f.err
}

func (f *fakeStore) Revision(context.Context, Viewer, uuid.UUID, uuid.UUID, uuid.UUID) (Revision, error) {
	return f.revision, f.err
}

func (f *fakeStore) Publish(
	_ context.Context,
	_ Viewer,
	_, _, revisionID uuid.UUID,
) (Page, error) {
	f.publish = revisionID
	return f.page, f.err
}

func (f *fakeStore) Unpublish(context.Context, Viewer, uuid.UUID, uuid.UUID) (Page, error) {
	f.unpublished = true
	return f.page, f.err
}

func (f *fakeStore) PublishedByPath(context.Context, uuid.UUID, string) (PublishedPage, error) {
	return PublishedPage{}, f.err
}

func newService(store *fakeStore, access *fakeAccess, validator *fakeValidator) *Service {
	return NewService(store, access, validator)
}

func TestNormalizePath(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "root", input: "/", want: "/"},
		{name: "simple", input: "/about", want: "/about"},
		{name: "trailing slash", input: "/about/", want: "/about"},
		{name: "missing leading slash", input: "about", want: "/about"},
		{name: "uppercase", input: "/About", want: "/about"},
		{name: "spaces around", input: "  /about  ", want: "/about"},
		{name: "empty", input: "", wantErr: true},
		{name: "double slash", input: "//about", wantErr: true},
		{name: "dot segment", input: "/a/../b", wantErr: true},
		{name: "space", input: "/a b", wantErr: true},
		{name: "query", input: "/a?b", wantErr: true},
		{name: "api", input: "/api/pages", wantErr: true},
		{name: "internal", input: "/_next", wantErr: true},
		{name: "asset", input: "/assets/theme.css", wantErr: true},
		{name: "health", input: "/healthz", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizePath(test.input)
			if test.wantErr {
				if !errors.Is(err, ErrInvalidPath) {
					t.Fatalf("NormalizePath(%q) error = %v, want ErrInvalidPath", test.input, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizePath(%q) error = %v", test.input, err)
			}
			if got != test.want {
				t.Errorf("NormalizePath(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestCreateRejectsInvalidPath(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		"//bad",
		"Title",
		SEO{},
		nil,
	)
	if !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("Create() error = %v, want ErrInvalidPath", err)
	}
	if store.created.ID != uuid.Nil {
		t.Error("store must not be called for an invalid path")
	}
}

func TestCreateRequiresAccess(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: false}, &fakeValidator{})

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		"/about",
		"Title",
		SEO{},
		nil,
	)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Create() error = %v, want ErrNotFound", err)
	}
	if store.created.ID != uuid.Nil {
		t.Error("store must not be called without access")
	}
}

func TestCreatePassesNormalizedRevision(t *testing.T) {
	owner := uuid.New()
	siteID := uuid.New()
	store := &fakeStore{detail: PageDetail{Page: Page{ID: uuid.New()}}}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: owner, Kind: ActorHuman},
		siteID,
		" /ABOUT/ ",
		"  About us  ",
		SEO{Title: "  About  ", Description: "  Description  "},
		[]Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Hi"}}},
	)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if store.created.Path != "/about" {
		t.Errorf("path = %q, want /about", store.created.Path)
	}
	if store.draft.Title != "About us" {
		t.Errorf("title = %q, want trimmed", store.draft.Title)
	}
	if store.draft.SEO.Title != "About" || store.draft.SEO.Description != "Description" {
		t.Errorf("seo = %+v, want trimmed", store.draft.SEO)
	}
	if store.draft.AuthorID != owner || store.draft.ActorKind != ActorHuman {
		t.Errorf("author = %s/%s, want %s/human", store.draft.AuthorID, store.draft.ActorKind, owner)
	}
	if store.draft.PageID != store.created.ID {
		t.Errorf("revision page = %s, want %s", store.draft.PageID, store.created.ID)
	}
	if store.draft.SiteID != siteID {
		t.Errorf("revision site = %s, want %s", store.draft.SiteID, siteID)
	}
}

func TestCreateRejectsInvalidTitle(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		"/about",
		"   ",
		SEO{},
		nil,
	)
	if !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("Create() error = %v, want ErrInvalidTitle", err)
	}
}

func TestSaveRevisionReturnsEveryProblem(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{
		problems: []Problem{
			{Code: "unknown_component", Message: "unknown", Pointer: "/blocks/0/type"},
			{Code: "invalid_props", Message: "bad", Pointer: "/blocks/1/props/heading"},
		},
	})

	_, err := svc.SaveRevision(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		uuid.New(),
		"Title",
		SEO{},
		[]Block{{ID: "1", Type: "nope"}},
		"",
	)

	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("SaveRevision() error = %v, want ValidationError", err)
	}
	if len(invalid.Problems) != 2 {
		t.Errorf("problems = %d, want 2", len(invalid.Problems))
	}
	if store.saved.ID != uuid.Nil {
		t.Error("store must not be called for invalid blocks")
	}
}

func TestSaveRevisionRejectsLongMessage(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.SaveRevision(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		uuid.New(),
		"Title",
		SEO{},
		nil,
		strings.Repeat("x", maxMessageLength+1),
	)
	if !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("SaveRevision() error = %v, want ErrInvalidMessage", err)
	}
}

func TestPublishDefaultsToDraft(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	if _, err := svc.Publish(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		uuid.New(),
		nil,
	); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	if store.publish != uuid.Nil {
		t.Errorf("revision = %s, want uuid.Nil (the draft)", store.publish)
	}

	revisionID := uuid.New()
	if _, err := svc.Publish(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		uuid.New(),
		&revisionID,
	); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	if store.publish != revisionID {
		t.Errorf("revision = %s, want %s", store.publish, revisionID)
	}
}

func TestUnpublishRequiresAccess(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: false}, &fakeValidator{})

	if _, err := svc.Unpublish(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		uuid.New(),
	); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Unpublish() error = %v, want ErrNotFound", err)
	}
	if store.unpublished {
		t.Error("store must not be called without access")
	}
}

func TestUnpublishCallsStore(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	if _, err := svc.Unpublish(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(),
		uuid.New(),
	); err != nil {
		t.Fatalf("Unpublish() error = %v", err)
	}
	if !store.unpublished {
		t.Error("store was not asked to unpublish")
	}
}

func TestListClampsPagination(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	if _, _, err := svc.List(
		context.Background(),
		Viewer{UserID: uuid.New()},
		uuid.New(),
		500, -5,
	); err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if store.limit != maxLimit || store.offset != 0 {
		t.Errorf("limit/offset = %d/%d, want %d/0", store.limit, store.offset, maxLimit)
	}
}

func TestAccessFailureIsWrapped(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{err: errors.New("database is down")}, &fakeValidator{})

	_, err := svc.Get(context.Background(), Viewer{UserID: uuid.New()}, uuid.New(), uuid.New())
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() error = %v, want a wrapped access failure", err)
	}
}
