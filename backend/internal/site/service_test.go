package site

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type storeCall struct {
	userID        uuid.UUID
	name, host    string
	viewer        Viewer
	id            uuid.UUID
	limit, offset int32
}

type fakeStore struct {
	calls   []storeCall
	site    Site
	sites   []Site
	domains []Domain
	domain  Domain
	total   int64
	err     error
}

func (f *fakeStore) Create(_ context.Context, userID uuid.UUID, name, host string) (Site, error) {
	f.calls = append(f.calls, storeCall{userID: userID, name: name, host: host})
	return f.site, f.err
}

func (f *fakeStore) List(_ context.Context, viewer Viewer, limit, offset int32) ([]Site, int64, error) {
	f.calls = append(f.calls, storeCall{viewer: viewer, limit: limit, offset: offset})
	return f.sites, f.total, f.err
}

func (f *fakeStore) Get(_ context.Context, viewer Viewer, id uuid.UUID) (Site, error) {
	f.calls = append(f.calls, storeCall{viewer: viewer, id: id})
	return f.site, f.err
}

func (f *fakeStore) Rename(
	_ context.Context,
	viewer Viewer,
	id uuid.UUID,
	name string,
) (Site, error) {
	f.calls = append(f.calls, storeCall{viewer: viewer, id: id, name: name})
	return f.site, f.err
}

func (f *fakeStore) FindByHost(_ context.Context, host string) (Site, error) {
	f.calls = append(f.calls, storeCall{host: host})
	return f.site, f.err
}

func (f *fakeStore) Delete(_ context.Context, viewer Viewer, id uuid.UUID) error {
	f.calls = append(f.calls, storeCall{viewer: viewer, id: id})
	return f.err
}

func (f *fakeStore) ListDomains(
	_ context.Context,
	viewer Viewer,
	id uuid.UUID,
	limit, offset int32,
) ([]Domain, int64, error) {
	f.calls = append(f.calls, storeCall{
		viewer: viewer,
		id:     id,
		limit:  limit,
		offset: offset,
	})
	return f.domains, f.total, f.err
}

func (f *fakeStore) AddDomain(
	_ context.Context,
	viewer Viewer,
	id uuid.UUID,
	host string,
) (Domain, error) {
	f.calls = append(f.calls, storeCall{viewer: viewer, id: id, host: host})
	return f.domain, f.err
}

func (f *fakeStore) RemoveDomain(
	_ context.Context,
	viewer Viewer,
	id uuid.UUID,
	host string,
) error {
	f.calls = append(f.calls, storeCall{viewer: viewer, id: id, host: host})
	return f.err
}

func TestServiceCreate(t *testing.T) {
	tests := []struct {
		name     string
		inName   string
		inHost   string
		wantName string
		wantHost string
		wantErr  error
	}{
		{
			name:     "trims and normalizes",
			inName:   "  Site A  ",
			inHost:   "SITE-A.LocalHost.",
			wantName: "Site A",
			wantHost: "site-a.localhost",
		},
		{name: "empty name", inName: "  ", inHost: "site-a.localhost", wantErr: ErrInvalidName},
		{
			name:    "name too long",
			inName:  longName(),
			inHost:  "site-a.localhost",
			wantErr: ErrInvalidName,
		},
		{name: "invalid host", inName: "Site A", inHost: "not a host", wantErr: ErrInvalidHost},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{site: Site{ID: uuid.New(), Name: tt.wantName, Host: tt.wantHost}}
			svc := NewService(store)

			_, err := svc.Create(context.Background(), uuid.New(), tt.inName, tt.inHost)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Create() = %v, want %v", err, tt.wantErr)
				}
				if len(store.calls) != 0 {
					t.Error("store must not be called for invalid input")
				}
				return
			}
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if len(store.calls) != 1 {
				t.Fatalf("store calls = %d, want 1", len(store.calls))
			}
			if got := store.calls[0]; got.name != tt.wantName || got.host != tt.wantHost {
				t.Errorf("store got name=%q host=%q, want %q %q", got.name, got.host, tt.wantName, tt.wantHost)
			}
		})
	}
}

func longName() string {
	name := make([]byte, maxNameLength+1)
	for i := range name {
		name[i] = 'a'
	}
	return string(name)
}

func TestServiceListPagination(t *testing.T) {
	tests := []struct {
		name       string
		limit      int
		offset     int
		wantLimit  int32
		wantOffset int32
	}{
		{name: "defaults", limit: 0, offset: 0, wantLimit: 50, wantOffset: 0},
		{name: "clamps maximum", limit: 500, offset: 0, wantLimit: 100, wantOffset: 0},
		{name: "negative offset", limit: 25, offset: -5, wantLimit: 25, wantOffset: 0},
		{name: "explicit page", limit: 25, offset: 10, wantLimit: 25, wantOffset: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{}
			svc := NewService(store)

			if _, _, err := svc.List(context.Background(), Viewer{}, tt.limit, tt.offset); err != nil {
				t.Fatalf("List() error = %v", err)
			}
			got := store.calls[0]
			if got.limit != tt.wantLimit || got.offset != tt.wantOffset {
				t.Errorf("store got limit=%d offset=%d, want %d %d",
					got.limit, got.offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestServiceByHost(t *testing.T) {
	found := Site{ID: uuid.New(), Name: "Site A", Host: "site-a.localhost"}
	store := &fakeStore{site: found}
	svc := NewService(store)

	got, err := svc.ByHost(context.Background(), "SITE-A.localhost:443")
	if err != nil {
		t.Fatalf("ByHost() error = %v", err)
	}
	if got != found {
		t.Errorf("ByHost() = %+v, want %+v", got, found)
	}
	if store.calls[0].host != "site-a.localhost" {
		t.Errorf("store got host %q, want %q", store.calls[0].host, "site-a.localhost")
	}
}

func TestServiceByHostRejectsInvalidHost(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)

	if _, err := svc.ByHost(context.Background(), "not a host"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ByHost() = %v, want ErrNotFound", err)
	}
	if len(store.calls) != 0 {
		t.Error("store must not be called for an invalid host")
	}
}

func TestServiceRenameValidatesName(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)

	if _, err := svc.Rename(context.Background(), Viewer{}, uuid.New(), " "); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("Rename() = %v, want ErrInvalidName", err)
	}
	if len(store.calls) != 0 {
		t.Error("store must not be called for an invalid name")
	}
}

func TestServiceAddDomain(t *testing.T) {
	tests := []struct {
		name     string
		inHost   string
		wantHost string
		wantErr  error
	}{
		{name: "normalizes", inHost: "Blog.Example.COM.", wantHost: "blog.example.com"},
		{name: "invalid host", inHost: "not a host", wantErr: ErrInvalidHost},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{domain: Domain{Host: tt.wantHost}}
			svc := NewService(store)

			_, err := svc.AddDomain(context.Background(), Viewer{}, uuid.New(), tt.inHost)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("AddDomain() = %v, want %v", err, tt.wantErr)
				}
				if len(store.calls) != 0 {
					t.Error("store must not be called for invalid input")
				}
				return
			}
			if err != nil {
				t.Fatalf("AddDomain() error = %v", err)
			}
			if len(store.calls) != 1 {
				t.Fatalf("store calls = %d, want 1", len(store.calls))
			}
			if store.calls[0].host != tt.wantHost {
				t.Errorf("store got host %q, want %q", store.calls[0].host, tt.wantHost)
			}
		})
	}
}

func TestServiceRemoveDomainNormalizesHost(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)

	if err := svc.RemoveDomain(context.Background(), Viewer{}, uuid.New(), "BLOG.example.com"); err != nil {
		t.Fatalf("RemoveDomain() error = %v", err)
	}
	if store.calls[0].host != "blog.example.com" {
		t.Errorf("store got host %q, want %q", store.calls[0].host, "blog.example.com")
	}
}

func TestServiceRemoveDomainRejectsInvalidHost(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)

	if err := svc.RemoveDomain(context.Background(), Viewer{}, uuid.New(), "not a host"); !errors.Is(err, ErrInvalidHost) {
		t.Fatalf("RemoveDomain() = %v, want ErrInvalidHost", err)
	}
	if len(store.calls) != 0 {
		t.Error("store must not be called for an invalid host")
	}
}

func TestServiceListDomainsPagination(t *testing.T) {
	tests := []struct {
		name       string
		limit      int
		offset     int
		wantLimit  int32
		wantOffset int32
	}{
		{name: "defaults", limit: 0, offset: 0, wantLimit: 50, wantOffset: 0},
		{name: "clamps maximum", limit: 500, offset: 0, wantLimit: 100, wantOffset: 0},
		{name: "negative offset", limit: 10, offset: -1, wantLimit: 10, wantOffset: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{}
			svc := NewService(store)

			if _, _, err := svc.ListDomains(
				context.Background(),
				Viewer{},
				uuid.New(),
				tt.limit,
				tt.offset,
			); err != nil {
				t.Fatalf("ListDomains() error = %v", err)
			}
			got := store.calls[0]
			if got.limit != tt.wantLimit || got.offset != tt.wantOffset {
				t.Errorf("store got limit=%d offset=%d, want %d %d",
					got.limit, got.offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}
