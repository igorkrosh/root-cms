package site

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	maxNameLength = 120
	defaultLimit  = 50
	maxLimit      = 100
)

// Store is what the site service needs from storage. The repository owns the
// scoped transactions; the service owns validation.
type Store interface {
	Create(ctx context.Context, userID uuid.UUID, name, host string) (Site, error)
	List(ctx context.Context, viewer Viewer, limit, offset int32) ([]Site, int64, error)
	Get(ctx context.Context, viewer Viewer, id uuid.UUID) (Site, error)
	Rename(ctx context.Context, viewer Viewer, id uuid.UUID, name string) (Site, error)
	Delete(ctx context.Context, viewer Viewer, id uuid.UUID) error
	FindByHost(ctx context.Context, host string) (Site, error)
	ListDomains(ctx context.Context, viewer Viewer, id uuid.UUID, limit, offset int32) ([]Domain, int64, error)
	AddDomain(ctx context.Context, viewer Viewer, id uuid.UUID, host string) (Domain, error)
	RemoveDomain(ctx context.Context, viewer Viewer, id uuid.UUID, host string) error
}

// Service is the site domain: validation and the public host lookup.
type Service struct {
	store Store
}

// NewService wires the site service.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// Create validates the input and creates the site with its primary domain.
func (s *Service) Create(
	ctx context.Context,
	userID uuid.UUID,
	name, host string,
) (Site, error) {
	name, err := normalizeName(name)
	if err != nil {
		return Site{}, err
	}

	host, ok := normalizeHost(host)
	if !ok {
		return Site{}, ErrInvalidHost
	}

	return s.store.Create(ctx, userID, name, host)
}

// List returns a page of sites visible to the viewer.
func (s *Service) List(
	ctx context.Context,
	viewer Viewer,
	limit, offset int,
) ([]Site, int64, error) {
	return s.store.List(ctx, viewer, pageLimit(limit), pageOffset(offset))
}

// Get returns one site the viewer can access.
func (s *Service) Get(ctx context.Context, viewer Viewer, id uuid.UUID) (Site, error) {
	return s.store.Get(ctx, viewer, id)
}

// Rename changes a site name after validation.
func (s *Service) Rename(
	ctx context.Context,
	viewer Viewer,
	id uuid.UUID,
	name string,
) (Site, error) {
	name, err := normalizeName(name)
	if err != nil {
		return Site{}, err
	}

	return s.store.Rename(ctx, viewer, id, name)
}

// ByHost resolves a request host to its site.
func (s *Service) ByHost(ctx context.Context, host string) (Site, error) {
	host, ok := normalizeHost(host)
	if !ok {
		return Site{}, ErrNotFound
	}

	return s.store.FindByHost(ctx, host)
}

// Delete removes a site and, by cascade, its domains and memberships.
func (s *Service) Delete(ctx context.Context, viewer Viewer, id uuid.UUID) error {
	return s.store.Delete(ctx, viewer, id)
}

// ListDomains returns a page of the site's domains, oldest first.
func (s *Service) ListDomains(
	ctx context.Context,
	viewer Viewer,
	id uuid.UUID,
	limit, offset int,
) ([]Domain, int64, error) {
	return s.store.ListDomains(ctx, viewer, id, pageLimit(limit), pageOffset(offset))
}

// AddDomain validates the host and attaches it to the site.
func (s *Service) AddDomain(
	ctx context.Context,
	viewer Viewer,
	id uuid.UUID,
	host string,
) (Domain, error) {
	host, ok := normalizeHost(host)
	if !ok {
		return Domain{}, ErrInvalidHost
	}

	return s.store.AddDomain(ctx, viewer, id, host)
}

// RemoveDomain detaches a host from the site; the last domain is protected.
func (s *Service) RemoveDomain(
	ctx context.Context,
	viewer Viewer,
	id uuid.UUID,
	host string,
) error {
	host, ok := normalizeHost(host)
	if !ok {
		return ErrInvalidHost
	}

	return s.store.RemoveDomain(ctx, viewer, id, host)
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return "", ErrInvalidName
	}
	return name, nil
}

func pageLimit(limit int) int32 {
	switch {
	case limit <= 0:
		return defaultLimit
	case limit > maxLimit:
		return maxLimit
	default:
		return int32(limit)
	}
}

func pageOffset(offset int) int32 {
	if offset < 0 {
		return 0
	}
	return int32(offset)
}
