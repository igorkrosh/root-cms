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
	detail  PageDetail
	page    Page
	draft   Draft
	ver     Version
	vers    []Version
	total   int64
	err     error
	content Content

	createdPage   Page
	createdDraft  Draft
	savedDraft    Draft
	savedVersion  int64
	conflict      Draft
	conflictMsg   string
	startVersion  uuid.UUID
	startExpect   int64
	publishByID   *uuid.UUID
	deleted       bool
	deleteConfirm bool
}

func (f *fakeStore) List(context.Context, Viewer, uuid.UUID, int32, int32) ([]Page, int64, error) {
	return []Page{f.page}, f.total, f.err
}

func (f *fakeStore) Create(_ context.Context, _ Viewer, page Page, draft Draft) (PageDetail, error) {
	f.createdPage, f.createdDraft = page, draft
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

func (f *fakeStore) SaveDraft(_ context.Context, _ Actor, _, _ uuid.UUID, draft Draft, expected int64) (Draft, error) {
	f.savedDraft, f.savedVersion = draft, expected
	return f.draft, f.err
}

func (f *fakeStore) DeleteDraft(context.Context, Actor, uuid.UUID, uuid.UUID) error {
	f.deleted = true
	return f.err
}

func (f *fakeStore) GetDraft(context.Context, Viewer, uuid.UUID, uuid.UUID) (Draft, error) {
	if f.err != nil {
		return Draft{}, f.err
	}
	return f.draft, nil
}

func (f *fakeStore) DraftFromVersion(_ context.Context, _ Actor, _, _, versionID uuid.UUID, expected int64) (Draft, error) {
	f.startVersion, f.startExpect = versionID, expected
	return f.draft, f.err
}

func (f *fakeStore) ResolveConflict(_ context.Context, _ Actor, _, _ uuid.UUID, content Draft, message string) (Draft, Version, Version, error) {
	f.conflict, f.conflictMsg = content, message
	return f.draft, f.ver, f.ver, f.err
}

func (f *fakeStore) ListVersions(context.Context, Viewer, uuid.UUID, uuid.UUID, int32, int32) ([]Version, int64, error) {
	return f.vers, f.total, f.err
}

func (f *fakeStore) CreateVersion(_ context.Context, _ Actor, _, _ uuid.UUID, version Version) (Version, error) {
	f.ver = version
	return version, f.err
}

func (f *fakeStore) GetVersion(context.Context, Viewer, uuid.UUID, uuid.UUID, uuid.UUID) (Version, error) {
	return f.ver, f.err
}

func (f *fakeStore) DeleteVersion(_ context.Context, _ Actor, _, _, _ uuid.UUID, confirm bool) error {
	f.deleteConfirm = confirm
	f.deleted = true
	return f.err
}

func (f *fakeStore) PublishDraft(context.Context, Actor, uuid.UUID, uuid.UUID) (Page, error) {
	return f.page, f.err
}

func (f *fakeStore) PublishVersion(_ context.Context, _ Actor, _, _, versionID uuid.UUID) (Page, error) {
	f.publishByID = &versionID
	return f.page, f.err
}

func (f *fakeStore) Unpublish(context.Context, Actor, uuid.UUID, uuid.UUID) (Page, error) {
	return f.page, f.err
}

func (f *fakeStore) PreviewContent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (Content, error) {
	return f.content, f.err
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
		{name: "empty", input: "", wantErr: true},
		{name: "double slash", input: "//about", wantErr: true},
		{name: "dot segment", input: "/a/../b", wantErr: true},
		{name: "space", input: "/a b", wantErr: true},
		{name: "api", input: "/api/pages", wantErr: true},
		{name: "preview", input: "/_preview/x", wantErr: true},
		{name: "asset", input: "/assets/theme.css", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizePath(test.input)
			if test.wantErr {
				if !errors.Is(err, ErrInvalidPath) {
					t.Fatalf("NormalizePath(%q) error = %v", test.input, err)
				}
				return
			}
			if err != nil || got != test.want {
				t.Fatalf("NormalizePath(%q) = %q, %v; want %q", test.input, got, err, test.want)
			}
		})
	}
}

func TestCreateRequiresAccess(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: false}, &fakeValidator{})

	_, err := svc.Create(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), "/about", "About", SEO{}, nil)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Create() error = %v, want ErrNotFound", err)
	}
	if store.createdPage.ID != uuid.Nil {
		t.Error("store must not be called without access")
	}
}

func TestCreateNormalizesAndValidates(t *testing.T) {
	owner := uuid.New()
	store := &fakeStore{detail: PageDetail{Page: Page{ID: uuid.New()}}}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: owner, Kind: ActorHuman},
		uuid.New(),
		" /ABOUT/ ",
		"  About us  ",
		SEO{Title: "  About  "},
		[]Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Hi"}}},
	)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.createdPage.Path != "/about" || store.createdPage.CreatedBy != owner {
		t.Errorf("page = %+v", store.createdPage)
	}
	if store.createdDraft.Title != "About us" || store.createdDraft.SEO.Title != "About" {
		t.Errorf("draft = %+v", store.createdDraft)
	}
	if store.createdDraft.AuthorID != owner {
		t.Errorf("draft author = %s, want %s", store.createdDraft.AuthorID, owner)
	}
}

func TestCreateRejectsInvalidBlocks(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{
		problems: []Problem{{Code: "invalid_props", Message: "bad", Pointer: "/blocks/0/props/heading"}},
	})

	_, err := svc.Create(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), "/about", "About", SEO{}, nil)
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Create() error = %v, want ValidationError", err)
	}
	if store.createdPage.ID != uuid.Nil {
		t.Error("store must not be called for invalid blocks")
	}
}

func TestSaveDraftPassesExpectedVersion(t *testing.T) {
	store := &fakeStore{draft: Draft{ID: uuid.New(), Version: 8}}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	draft, err := svc.SaveDraft(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), uuid.New(), "Title", SEO{}, nil, 7)
	if err != nil {
		t.Fatalf("SaveDraft() error = %v", err)
	}
	if store.savedVersion != 7 || draft.Version != 8 {
		t.Errorf("expected/saved = %d/%d", store.savedVersion, draft.Version)
	}
}

func TestResolveConflictNormalizes(t *testing.T) {
	store := &fakeStore{draft: Draft{ID: uuid.New()}, ver: Version{ID: uuid.New()}}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.ResolveConflict(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(), uuid.New(),
		"  Mine  ", SEO{}, []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Mine"}}},
		"  note  ",
	)
	if err != nil {
		t.Fatalf("ResolveConflict() error = %v", err)
	}
	if store.conflict.Title != "Mine" || store.conflictMsg != "note" {
		t.Errorf("conflict = %q, message = %q", store.conflict.Title, store.conflictMsg)
	}
}

func TestPublishDelegatesDraftAndVersion(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	if _, err := svc.Publish(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), uuid.New(), nil); err != nil {
		t.Fatalf("Publish(draft) error = %v", err)
	}
	versionID := uuid.New()
	if _, err := svc.Publish(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), uuid.New(), &versionID); err != nil {
		t.Fatalf("Publish(version) error = %v", err)
	}
	if store.publishByID == nil || *store.publishByID != versionID {
		t.Errorf("published version = %v, want %s", store.publishByID, versionID)
	}
}

func TestStartFromVersionPassesDraftVersion(t *testing.T) {
	store := &fakeStore{draft: Draft{ID: uuid.New()}}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})
	versionID := uuid.New()

	if _, err := svc.StartFromVersion(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), uuid.New(), versionID, 3); err != nil {
		t.Fatalf("StartFromVersion() error = %v", err)
	}
	if store.startVersion != versionID || store.startExpect != 3 {
		t.Errorf("version/expected = %s/%d", store.startVersion, store.startExpect)
	}
}

func TestPreviewTargetsDraftOrVersion(t *testing.T) {
	draftID := uuid.New()
	store := &fakeStore{draft: Draft{ID: draftID}}
	svc := newService(store, &fakeAccess{allowed: true, host: "site-a.localhost"}, &fakeValidator{})

	target, host, err := svc.Preview(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), uuid.New(), nil)
	if err != nil {
		t.Fatalf("Preview(draft) error = %v", err)
	}
	if target.DraftID != draftID || target.VersionID != uuid.Nil || host != "site-a.localhost" {
		t.Errorf("target = %+v host = %q", target, host)
	}

	versionID := uuid.New()
	store.ver = Version{ID: versionID}
	target, _, err = svc.Preview(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), uuid.New(), &versionID)
	if err != nil {
		t.Fatalf("Preview(version) error = %v", err)
	}
	if target.VersionID != versionID || target.DraftID != uuid.Nil {
		t.Errorf("target = %+v", target)
	}
}

func TestResolveConflictRejectsLongMessage(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.ResolveConflict(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(), uuid.New(),
		"Title", SEO{}, nil, strings.Repeat("x", maxMessageLength+1),
	)
	if !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("ResolveConflict() error = %v, want ErrInvalidMessage", err)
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
