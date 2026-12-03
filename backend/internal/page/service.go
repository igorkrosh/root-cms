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
	Create(ctx context.Context, viewer Viewer, page Page, draft Draft) (PageDetail, error)
	Get(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) (PageDetail, error)
	UpdatePath(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID, path string) (Page, error)
	Delete(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) error

	SaveDraft(ctx context.Context, actor Actor, siteID, pageID uuid.UUID, draft Draft, expectedVersion int64) (Draft, error)
	DeleteDraft(ctx context.Context, actor Actor, siteID, pageID uuid.UUID) error
	GetDraft(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) (Draft, error)
	DraftFromVersion(ctx context.Context, actor Actor, siteID, pageID, versionID uuid.UUID, expectedVersion int64) (Draft, error)
	ResolveConflict(ctx context.Context, actor Actor, siteID, pageID uuid.UUID, content Draft, message string) (Draft, Version, Version, error)

	ListVersions(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID, limit, offset int32) ([]Version, int64, error)
	CreateVersion(ctx context.Context, actor Actor, siteID, pageID uuid.UUID, version Version) (Version, error)
	GetVersion(ctx context.Context, viewer Viewer, siteID, pageID, versionID uuid.UUID) (Version, error)
	DeleteVersion(ctx context.Context, actor Actor, siteID, pageID, versionID uuid.UUID, confirm bool) error
	PublishDraft(ctx context.Context, actor Actor, siteID, pageID uuid.UUID) (Page, error)
	PublishVersion(ctx context.Context, actor Actor, siteID, pageID, versionID uuid.UUID) (Page, error)
	Unpublish(ctx context.Context, actor Actor, siteID, pageID uuid.UUID) (Page, error)

	PreviewContent(ctx context.Context, siteID, pageID, draftID, versionID uuid.UUID) (Content, error)
	PublishedByPath(ctx context.Context, siteID uuid.UUID, path string) (PublishedPage, error)
}

// PreviewTarget points at either a draft or a version.
type PreviewTarget struct {
	DraftID   uuid.UUID
	VersionID uuid.UUID
}

// DraftResolution is the result of resolving a same-user draft conflict.
type DraftResolution struct {
	Draft         Draft
	ServerVersion Version
	MyVersion     Version
}

// Service is the page domain: validation, access and draft/version semantics.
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

// Create writes the page and the creator's first draft in one transaction.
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

	page := Page{
		ID:        uuid.New(),
		SiteID:    siteID,
		Path:      path,
		CreatedBy: actor.UserID,
	}
	draft := Draft{
		ID:       uuid.New(),
		SiteID:   siteID,
		PageID:   page.ID,
		AuthorID: actor.UserID,
		Title:    title,
		SEO:      normalizeSEO(seo),
		Blocks:   blocks,
	}

	return s.store.Create(ctx, actor.Viewer(), page, draft)
}

// Get returns one page with the caller's draft and the published version.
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

// Delete removes the page, its drafts and versions.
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

// SaveDraft overwrites the caller's personal draft.
func (s *Service) SaveDraft(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	title string,
	seo SEO,
	blocks []Block,
	expectedVersion int64,
) (Draft, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Draft{}, err
	}

	title, err := normalizeTitle(title)
	if err != nil {
		return Draft{}, err
	}
	blocks, err = s.validateBlocks(blocks)
	if err != nil {
		return Draft{}, err
	}

	return s.store.SaveDraft(ctx, actor, siteID, pageID, Draft{
		SiteID:   siteID,
		PageID:   pageID,
		AuthorID: actor.UserID,
		Title:    title,
		SEO:      normalizeSEO(seo),
		Blocks:   blocks,
	}, expectedVersion)
}

// DeleteDraft discards the caller's personal draft.
func (s *Service) DeleteDraft(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) error {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return err
	}

	return s.store.DeleteDraft(ctx, actor, siteID, pageID)
}

// StartFromVersion replaces the caller's draft with a version.
func (s *Service) StartFromVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
	expectedVersion int64,
) (Draft, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Draft{}, err
	}

	return s.store.DraftFromVersion(ctx, actor, siteID, pageID, versionID, expectedVersion)
}

// ResolveConflict keeps both sides: the server draft and the local content are
// snapshotted as versions, then the caller's draft becomes the local content.
func (s *Service) ResolveConflict(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	title string,
	seo SEO,
	blocks []Block,
	message string,
) (DraftResolution, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return DraftResolution{}, err
	}

	title, err := normalizeTitle(title)
	if err != nil {
		return DraftResolution{}, err
	}
	blocks, err = s.validateBlocks(blocks)
	if err != nil {
		return DraftResolution{}, err
	}
	message, err = normalizeMessage(message)
	if err != nil {
		return DraftResolution{}, err
	}

	draft, serverVersion, myVersion, err := s.store.ResolveConflict(
		ctx,
		actor,
		siteID,
		pageID,
		Draft{
			SiteID:   siteID,
			PageID:   pageID,
			AuthorID: actor.UserID,
			Title:    title,
			SEO:      normalizeSEO(seo),
			Blocks:   blocks,
		},
		message,
	)
	if err != nil {
		return DraftResolution{}, err
	}

	return DraftResolution{
		Draft:         draft,
		ServerVersion: serverVersion,
		MyVersion:     myVersion,
	}, nil
}

// ListVersions returns a page of versions, newest first.
func (s *Service) ListVersions(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
	limit, offset int,
) ([]Version, int64, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return nil, 0, err
	}

	return s.store.ListVersions(ctx, viewer, siteID, pageID, pageLimit(limit), pageOffset(offset))
}

// CreateVersion snapshots the caller's draft as an immutable version.
func (s *Service) CreateVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	message string,
) (Version, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Version{}, err
	}

	message, err := normalizeMessage(message)
	if err != nil {
		return Version{}, err
	}

	draft, err := s.store.GetDraft(ctx, actor.Viewer(), siteID, pageID)
	if err != nil {
		return Version{}, err
	}

	return s.store.CreateVersion(ctx, actor, siteID, pageID, Version{
		ID:        uuid.New(),
		SiteID:    siteID,
		PageID:    pageID,
		Title:     draft.Title,
		SEO:       draft.SEO,
		Blocks:    draft.Blocks,
		AuthorID:  actor.UserID,
		ActorKind: actor.Kind,
		Message:   message,
	})
}

// Publish publishes the caller's draft or one explicit version.
func (s *Service) Publish(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	versionID *uuid.UUID,
) (Page, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Page{}, err
	}

	if versionID != nil {
		return s.store.PublishVersion(ctx, actor, siteID, pageID, *versionID)
	}

	return s.store.PublishDraft(ctx, actor, siteID, pageID)
}

// Unpublish hides a page: the published pointer is cleared.
func (s *Service) Unpublish(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) (Page, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Page{}, err
	}

	return s.store.Unpublish(ctx, actor, siteID, pageID)
}

// DeleteVersion removes a version; the current published version and a
// previously published version without confirmation are protected.
func (s *Service) DeleteVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
	confirm bool,
) error {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return err
	}

	return s.store.DeleteVersion(ctx, actor, siteID, pageID, versionID, confirm)
}

// Preview resolves the preview target and the site host.
func (s *Service) Preview(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	versionID *uuid.UUID,
) (PreviewTarget, string, error) {
	host, err := s.ensureAccess(ctx, actor.Viewer(), siteID)
	if err != nil {
		return PreviewTarget{}, "", err
	}

	if versionID != nil {
		if _, err := s.store.GetVersion(ctx, actor.Viewer(), siteID, pageID, *versionID); err != nil {
			return PreviewTarget{}, "", err
		}
		return PreviewTarget{VersionID: *versionID}, host, nil
	}

	draft, err := s.store.GetDraft(ctx, actor.Viewer(), siteID, pageID)
	if err != nil {
		return PreviewTarget{}, "", err
	}

	return PreviewTarget{DraftID: draft.ID}, host, nil
}

// PreviewContent returns the content behind a signed preview token.
func (s *Service) PreviewContent(
	ctx context.Context,
	siteID, pageID, draftID, versionID uuid.UUID,
) (Content, error) {
	return s.store.PreviewContent(ctx, siteID, pageID, draftID, versionID)
}

// PublishedByPath returns the published version at a public path. It runs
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

func normalizeMessage(message string) (string, error) {
	message = strings.TrimSpace(message)
	if utf8.RuneCountInString(message) > maxMessageLength {
		return "", ErrInvalidMessage
	}

	return message, nil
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
