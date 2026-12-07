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

func (f *fakeValidator) Validate(_ context.Context, _ uuid.UUID, blocks []Block) ([]Block, []Problem, error) {
	return blocks, f.problems, nil
}

type fakeStore struct {
	detail  PageDetail
	page    Page
	ver     Version
	vers    []Version
	total   int64
	err     error
	content Content

	createdPage    Page
	createdVersion Version
	savedVersion   Version
	savedRevision  int64
	savedID        uuid.UUID
	publishID      uuid.UUID
	deleted        bool
}

func (f *fakeStore) List(context.Context, Viewer, uuid.UUID, int32, int32) ([]Page, int64, error) {
	return []Page{f.page}, f.total, f.err
}

func (f *fakeStore) Create(_ context.Context, _ Viewer, page Page, version Version) (PageDetail, error) {
	f.createdPage, f.createdVersion = page, version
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

func (f *fakeStore) ListVersions(context.Context, Viewer, uuid.UUID, uuid.UUID, int32, int32) ([]Version, int64, error) {
	return f.vers, f.total, f.err
}

func (f *fakeStore) CreateVersion(_ context.Context, _ Actor, _, _ uuid.UUID, version Version) (Version, error) {
	f.createdVersion = version
	return version, f.err
}

func (f *fakeStore) GetVersion(context.Context, Viewer, uuid.UUID, uuid.UUID, uuid.UUID) (Version, error) {
	return f.ver, f.err
}

func (f *fakeStore) SaveVersion(_ context.Context, _ Actor, _, _, versionID uuid.UUID, version Version, expected int64) (Version, error) {
	f.savedVersion, f.savedRevision, f.savedID = version, expected, versionID
	if f.err != nil {
		return Version{}, f.err
	}
	saved := version
	saved.ID = versionID
	saved.Revision = expected + 1
	return saved, nil
}

func (f *fakeStore) DeleteVersion(context.Context, Actor, uuid.UUID, uuid.UUID, uuid.UUID) error {
	f.deleted = true
	return f.err
}

func (f *fakeStore) Publish(_ context.Context, _ Actor, _, _, versionID uuid.UUID) (Page, error) {
	f.publishID = versionID
	return f.page, f.err
}

func (f *fakeStore) Hide(context.Context, Actor, uuid.UUID, uuid.UUID) (Page, error) {
	return f.page, f.err
}

func (f *fakeStore) PreviewContent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (Content, error) {
	return f.content, f.err
}

func (f *fakeStore) PublishedByPath(context.Context, uuid.UUID, string) (PublishedPage, error) {
	return PublishedPage{}, f.err
}

func newService(store *fakeStore, access *fakeAccess, validator *fakeValidator) *Service {
	return NewService(store, access, validator, nil)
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

	_, err := svc.Create(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), "/about", "About", SEO{}, nil, nil)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Create() error = %v, want ErrNotFound", err)
	}
	if store.createdPage.ID != uuid.Nil {
		t.Error("store must not be called without access")
	}
}

func TestCreateNormalizesAndStartsDraft(t *testing.T) {
	owner := uuid.New()
	store := &fakeStore{detail: PageDetail{Page: Page{ID: uuid.New(), Status: StatusDraft}}}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.Create(
		context.Background(),
		Actor{UserID: owner, Kind: ActorHuman},
		uuid.New(),
		" /ABOUT/ ",
		"  About us  ",
		SEO{Title: "  About  "},
		nil,
		[]Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Hi"}}},
	)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.createdPage.Path != "/about" || store.createdPage.CreatedBy != owner {
		t.Errorf("page = %+v", store.createdPage)
	}
	if store.createdPage.Status != StatusDraft {
		t.Errorf("status = %q, want draft", store.createdPage.Status)
	}
	if store.createdVersion.Title != "About us" || store.createdVersion.SEO.Title != "About" {
		t.Errorf("version = %+v", store.createdVersion)
	}
	if store.createdVersion.AuthorID != owner || store.createdVersion.PageID != store.createdPage.ID {
		t.Errorf("version author/page = %s/%s", store.createdVersion.AuthorID, store.createdVersion.PageID)
	}
}

func TestCreateRejectsInvalidBlocks(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{
		problems: []Problem{{Code: "invalid_props", Message: "bad", Pointer: "/blocks/0/props/heading"}},
	})

	_, err := svc.Create(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), "/about", "About", SEO{}, nil, nil)
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Create() error = %v, want ValidationError", err)
	}
	if store.createdPage.ID != uuid.Nil {
		t.Error("store must not be called for invalid blocks")
	}
}

func TestSaveVersionPassesExpectedRevision(t *testing.T) {
	versionID := uuid.New()
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	note := "  note  "
	saved, err := svc.SaveVersion(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(), uuid.New(), versionID,
		"  Title  ", SEO{}, nil, &note, 7,
	)
	if err != nil {
		t.Fatalf("SaveVersion() error = %v", err)
	}
	if store.savedRevision != 7 || store.savedID != versionID || saved.Revision != 8 {
		t.Errorf("expected/saved = %d/%d", store.savedRevision, saved.Revision)
	}
	if store.savedVersion.Title != "Title" || store.savedVersion.Name != "note" {
		t.Errorf("version = %+v", store.savedVersion)
	}
}

func TestSaveVersionRejectsStaleRevision(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.SaveVersion(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(), uuid.New(), uuid.New(),
		"Title", SEO{}, nil, nil, 0,
	)
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("SaveVersion() error = %v, want ErrVersionConflict", err)
	}
	if store.savedID != uuid.Nil {
		t.Error("store must not be called with a stale revision")
	}
}

func TestCreateVersionForksContent(t *testing.T) {
	source := Version{
		ID:     uuid.New(),
		Title:  "Source",
		SEO:    SEO{Title: "SEO"},
		Blocks: []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "One"}}},
	}
	store := &fakeStore{ver: source}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	created, err := svc.CreateVersion(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(), uuid.New(),
		&source.ID, "", SEO{}, nil, "fork",
	)
	if err != nil {
		t.Fatalf("CreateVersion() error = %v", err)
	}
	if created.Title != "Source" || created.ForkedFromVersionID != source.ID || created.Name != "fork" {
		t.Errorf("created = %+v", created)
	}
}

func TestCreateVersionNewRequiresTitle(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.CreateVersion(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(), uuid.New(), nil, "  ", SEO{}, nil, "",
	)
	if !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("CreateVersion() error = %v, want ErrInvalidTitle", err)
	}
	if store.createdVersion.ID != uuid.Nil {
		t.Error("store must not be called for an empty title")
	}
}

func TestPublishDelegatesVersion(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})
	versionID := uuid.New()

	if _, err := svc.Publish(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), uuid.New(), versionID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	if store.publishID != versionID {
		t.Errorf("published version = %s, want %s", store.publishID, versionID)
	}
}

func TestPreviewTargetsVersion(t *testing.T) {
	versionID := uuid.New()
	store := &fakeStore{ver: Version{ID: versionID}}
	svc := newService(store, &fakeAccess{allowed: true, host: "site-a.localhost"}, &fakeValidator{})

	host, err := svc.Preview(context.Background(), Actor{UserID: uuid.New(), Kind: ActorHuman}, uuid.New(), uuid.New(), versionID)
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if host != "site-a.localhost" {
		t.Errorf("host = %q", host)
	}
}

func TestSaveVersionRejectsLongName(t *testing.T) {
	store := &fakeStore{}
	svc := newService(store, &fakeAccess{allowed: true}, &fakeValidator{})

	_, err := svc.SaveVersion(
		context.Background(),
		Actor{UserID: uuid.New(), Kind: ActorHuman},
		uuid.New(), uuid.New(), uuid.New(),
		"Title", SEO{}, nil, ptr(strings.Repeat("x", maxNameLength+1)), 1,
	)
	if !errors.Is(err, ErrInvalidName) {
		t.Fatalf("SaveVersion() error = %v, want ErrInvalidName", err)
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

func ptr(value string) *string {
	return &value
}
