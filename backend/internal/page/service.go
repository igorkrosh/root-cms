package page

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	maxPathLength    = 512
	maxTitleLength   = 300
	maxMessageLength = 500
	defaultLimit     = 50
	maxLimit         = 100
)

// Store is what the page service needs from storage. The repository owns the
// scoped transactions; the service owns validation and access.
type Store interface {
	List(ctx context.Context, viewer Viewer, siteID uuid.UUID, limit, offset int32) ([]Page, int64, error)
	Create(ctx context.Context, viewer Viewer, page Page, revision Revision) (PageDetail, error)
	Get(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) (PageDetail, error)
	UpdatePath(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID, path string) (Page, error)
	Delete(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) error
	ListRevisions(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID, limit, offset int32) ([]Revision, int64, error)
	SaveRevision(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID, revision Revision) (Revision, error)
	Revision(ctx context.Context, viewer Viewer, siteID, pageID, revisionID uuid.UUID) (Revision, error)
	Publish(ctx context.Context, viewer Viewer, siteID, pageID, revisionID uuid.UUID) (Page, error)
	Unpublish(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) (Page, error)
	PublishedByPath(ctx context.Context, siteID uuid.UUID, path string) (PublishedPage, error)
}

// Service is the page domain: validation, access and pointer semantics.
type Service struct {
	store     Store
	access    Access
	validator Validator
}

// NewService wires the page service.
func NewService(store Store, access Access, validator Validator) *Service {
	return &Service{store: store, access: access, validator: validator}
}

// List returns a page of pages visible to the viewer.
func (s *Service) List(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	limit, offset int,
) ([]Page, int64, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return nil, 0, err
	}

	return s.store.List(ctx, viewer, siteID, pageLimit(limit), pageOffset(offset))
}

// Create writes the page and its first draft revision in one transaction.
func (s *Service) Create(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	path, title string,
	seo SEO,
	blocks []Block,
) (PageDetail, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return PageDetail{}, err
	}

	path, err := NormalizePath(path)
	if err != nil {
		return PageDetail{}, err
	}

	title, err = normalizeTitle(title)
	if err != nil {
		return PageDetail{}, err
	}

	blocks, err = s.validateBlocks(blocks)
	if err != nil {
		return PageDetail{}, err
	}

	created := Page{
		ID:     uuid.New(),
		SiteID: siteID,
		Path:   path,
	}

	revision := Revision{
		ID:        uuid.New(),
		SiteID:    siteID,
		PageID:    created.ID,
		Title:     title,
		SEO:       normalizeSEO(seo),
		Blocks:    blocks,
		AuthorID:  actor.UserID,
		ActorKind: actor.Kind,
	}

	return s.store.Create(ctx, actor.Viewer(), created, revision)
}

// Get returns one page with its current draft.
func (s *Service) Get(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
) (PageDetail, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return PageDetail{}, err
	}

	return s.store.Get(ctx, viewer, siteID, pageID)
}

// UpdatePath changes the public URL of a page.
func (s *Service) UpdatePath(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	path string,
) (Page, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Page{}, err
	}

	path, err := NormalizePath(path)
	if err != nil {
		return Page{}, err
	}

	return s.store.UpdatePath(ctx, actor.Viewer(), siteID, pageID, path)
}

// Delete removes the page and, by cascade, its revisions.
func (s *Service) Delete(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) error {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return err
	}

	return s.store.Delete(ctx, actor.Viewer(), siteID, pageID)
}

// ListRevisions returns a page of revisions, newest first.
func (s *Service) ListRevisions(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
	limit, offset int,
) ([]Revision, int64, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return nil, 0, err
	}

	return s.store.ListRevisions(ctx, viewer, siteID, pageID, pageLimit(limit), pageOffset(offset))
}

// SaveRevision inserts an immutable revision and moves the draft pointer.
func (s *Service) SaveRevision(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	title string,
	seo SEO,
	blocks []Block,
	message string,
) (Revision, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Revision{}, err
	}

	title, err := normalizeTitle(title)
	if err != nil {
		return Revision{}, err
	}

	blocks, err = s.validateBlocks(blocks)
	if err != nil {
		return Revision{}, err
	}

	message = strings.TrimSpace(message)
	if utf8.RuneCountInString(message) > maxMessageLength {
		return Revision{}, ErrInvalidMessage
	}

	revision := Revision{
		ID:        uuid.New(),
		SiteID:    siteID,
		PageID:    pageID,
		Title:     title,
		SEO:       normalizeSEO(seo),
		Blocks:    blocks,
		AuthorID:  actor.UserID,
		ActorKind: actor.Kind,
		Message:   message,
	}

	return s.store.SaveRevision(ctx, actor.Viewer(), siteID, pageID, revision)
}

// Publish moves the published pointer to a revision; nil means the draft.
func (s *Service) Publish(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	revisionID *uuid.UUID,
) (Page, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Page{}, err
	}

	target := uuid.Nil
	if revisionID != nil {
		target = *revisionID
	}

	return s.store.Publish(ctx, actor.Viewer(), siteID, pageID, target)
}

// Unpublish hides a page: the public pointer is cleared, the draft and the
// revision history stay.
func (s *Service) Unpublish(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) (Page, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Page{}, err
	}

	return s.store.Unpublish(ctx, actor.Viewer(), siteID, pageID)
}

// Preview returns a revision for a signed preview link and the site host used
// to build that link. uuid.Nil selects the current draft.
func (s *Service) Preview(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	revisionID *uuid.UUID,
) (Revision, string, error) {
	host, err := s.ensureAccess(ctx, actor.Viewer(), siteID)
	if err != nil {
		return Revision{}, "", err
	}

	target := uuid.Nil
	if revisionID != nil {
		target = *revisionID
	}

	revision, err := s.store.Revision(ctx, actor.Viewer(), siteID, pageID, target)
	if err != nil {
		return Revision{}, "", err
	}

	return revision, host, nil
}

// Revision returns one revision for the preview renderer. The signed token is
// the authorization; the caller already checked that the site matches.
func (s *Service) Revision(
	ctx context.Context,
	siteID, pageID, revisionID uuid.UUID,
) (Revision, error) {
	return s.store.Revision(ctx, Viewer{}, siteID, pageID, revisionID)
}

// PublishedByPath returns the published revision at a public path. It runs
// without a session: the caller resolved the host to the site first.
func (s *Service) PublishedByPath(
	ctx context.Context,
	siteID uuid.UUID,
	path string,
) (PublishedPage, error) {
	path, err := NormalizePath(path)
	if err != nil {
		return PublishedPage{}, ErrNotFound
	}

	return s.store.PublishedByPath(ctx, siteID, path)
}

// NormalizePath validates and normalizes a public path. It is also what the
// renderer applies to a request path.
func NormalizePath(value string) (string, error) {
	path := strings.ToLower(strings.TrimSpace(value))
	if path == "" {
		return "", ErrInvalidPath
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	for len(path) > 1 && strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}

	if len(path) > maxPathLength || strings.Contains(path, "//") {
		return "", ErrInvalidPath
	}

	for _, r := range path {
		if unicode.IsSpace(r) || unicode.IsControl(r) || r == '?' || r == '#' || r == '\\' {
			return "", ErrInvalidPath
		}
	}

	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			return "", ErrInvalidPath
		}
	}

	if reservedPath(path) {
		return "", ErrInvalidPath
	}

	return path, nil
}

func reservedPath(path string) bool {
	switch path {
	case "/api", "/assets", "/healthz", "/sitemap.xml", "/robots.txt":
		return true
	}

	for _, prefix := range []string{"/api/", "/assets/", "/_"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}

func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > maxTitleLength {
		return "", ErrInvalidTitle
	}

	return title, nil
}

func normalizeSEO(seo SEO) SEO {
	return SEO{
		Title:       strings.TrimSpace(seo.Title),
		Description: strings.TrimSpace(seo.Description),
	}
}

func (s *Service) validateBlocks(blocks []Block) ([]Block, error) {
	if blocks == nil {
		blocks = []Block{}
	}

	normalized, problems := s.validator.Validate(blocks)
	if len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}
	if normalized == nil {
		normalized = []Block{}
	}

	return normalized, nil
}

func (s *Service) ensureAccess(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
) (string, error) {
	host, allowed, err := s.access.Site(ctx, siteID, viewer.UserID, viewer.Workspace)
	if err != nil {
		return "", fmt.Errorf("checking site access: %w", err)
	}
	if !allowed {
		return "", ErrNotFound
	}

	return host, nil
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
