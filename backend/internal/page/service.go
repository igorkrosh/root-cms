package page

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	maxPathLength  = 512
	maxTitleLength = 300
	maxNameLength  = 500
	defaultLimit   = 50
	maxLimit       = 100
)

// Store is what the page service needs from storage. The repository owns the
// scoped transactions; the service owns validation and access.
type Store interface {
	List(ctx context.Context, viewer Viewer, siteID uuid.UUID, limit, offset int32) ([]Page, int64, error)
	Create(ctx context.Context, viewer Viewer, page Page, version Version) (PageDetail, error)
	Get(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) (PageDetail, error)
	UpdatePath(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID, path string) (Page, error)
	Delete(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) error

	ListVersions(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID, limit, offset int32) ([]Version, int64, error)
	CreateVersion(ctx context.Context, actor Actor, siteID, pageID uuid.UUID, version Version) (Version, error)
	GetVersion(ctx context.Context, viewer Viewer, siteID, pageID, versionID uuid.UUID) (Version, error)
	SaveVersion(ctx context.Context, actor Actor, siteID, pageID, versionID uuid.UUID, version Version, expectedRevision int64) (Version, error)
	DeleteVersion(ctx context.Context, actor Actor, siteID, pageID, versionID uuid.UUID) error
	Publish(ctx context.Context, actor Actor, siteID, pageID, versionID uuid.UUID) (Page, error)
	Hide(ctx context.Context, actor Actor, siteID, pageID uuid.UUID) (Page, error)

	PreviewContent(ctx context.Context, siteID, pageID, versionID uuid.UUID) (Content, error)
	PublishedByPath(ctx context.Context, siteID uuid.UUID, path string) (PublishedPage, error)
}

// Service is the page domain: validation, access and version semantics.
type Service struct {
	store     Store
	access    Access
	validator Validator
	templates TemplateSource
}

// NewService wires the page service.
func NewService(store Store, access Access, validator Validator, templates TemplateSource) *Service {
	return &Service{store: store, access: access, validator: validator, templates: templates}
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

// Create writes a draft page and its first version in one transaction.
func (s *Service) Create(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	path, title string,
	seo SEO,
	templateID *uuid.UUID,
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

	page := Page{
		ID:        uuid.New(),
		SiteID:    siteID,
		Path:      path,
		Status:    StatusDraft,
		CreatedBy: actor.UserID,
	}
	version := Version{
		ID:        uuid.New(),
		SiteID:    siteID,
		PageID:    page.ID,
		Title:     title,
		SEO:       normalizeSEO(seo),
		Layout:    "base",
		AuthorID:  actor.UserID,
		ActorKind: actor.Kind,
		Name:      "Initial version",
	}

	if templateID != nil && *templateID != uuid.Nil {
		template, err := s.currentTemplate(ctx, siteID, *templateID)
		if err != nil {
			return PageDetail{}, err
		}
		blocks, err = s.templateBlocks(ctx, siteID, template, blocks)
		if err != nil {
			return PageDetail{}, err
		}
		page.TemplateID = *templateID
		version.TemplateVersionID = template.TemplateVersionID
		version.Layout = template.Layout
	} else {
		blocks, err = s.validateBlocks(ctx, siteID, blocks)
		if err != nil {
			return PageDetail{}, err
		}
	}

	version.Blocks = blocks
	return s.store.Create(ctx, actor.Viewer(), page, version)
}

// Get returns one page with the version it rolls out.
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

// Delete removes the page and all its versions.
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

// ListVersions returns a page of versions, most recently updated first.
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

// GetVersion returns one version.
func (s *Service) GetVersion(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID, versionID uuid.UUID,
) (Version, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return Version{}, err
	}

	return s.store.GetVersion(ctx, viewer, siteID, pageID, versionID)
}

// CreateVersion creates a version. With fromVersionID the content is copied;
// without it the caller supplies the content.
func (s *Service) CreateVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	fromVersionID *uuid.UUID,
	title string,
	seo SEO,
	blocks []Block,
	name string,
) (Version, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Version{}, err
	}

	name, err := normalizeName(name)
	if err != nil {
		return Version{}, err
	}

	version := Version{
		ID:        uuid.New(),
		SiteID:    siteID,
		PageID:    pageID,
		Layout:    "base",
		AuthorID:  actor.UserID,
		ActorKind: actor.Kind,
		Name:      name,
	}

	if fromVersionID != nil {
		source, err := s.store.GetVersion(ctx, actor.Viewer(), siteID, pageID, *fromVersionID)
		if err != nil {
			return Version{}, err
		}
		version.Title = source.Title
		version.SEO = source.SEO
		version.Blocks = source.Blocks
		version.OrphanBlocks = source.OrphanBlocks
		version.Layout = source.Layout
		version.TemplateVersionID = source.TemplateVersionID
		version.ForkedFromVersionID = source.ID
		if name == "" {
			version.Name = "Fork of " + source.Name
			if source.Name == "" {
				version.Name = "Fork of " + source.Title
			}
		}
	} else {
		title, err = normalizeTitle(title)
		if err != nil {
			return Version{}, err
		}

		page, err := s.store.Get(ctx, actor.Viewer(), siteID, pageID)
		if err != nil {
			return Version{}, err
		}

		if page.Page.TemplateID != uuid.Nil {
			template, err := s.currentTemplate(ctx, siteID, page.Page.TemplateID)
			if err != nil {
				return Version{}, err
			}
			blocks, err = s.templateBlocks(ctx, siteID, template, blocks)
			if err != nil {
				return Version{}, err
			}
			version.TemplateVersionID = template.TemplateVersionID
			version.Layout = template.Layout
		} else {
			blocks, err = s.validateBlocks(ctx, siteID, blocks)
			if err != nil {
				return Version{}, err
			}
		}

		version.Title = title
		version.SEO = normalizeSEO(seo)
		version.Blocks = blocks
	}

	return s.store.CreateVersion(ctx, actor, siteID, pageID, version)
}

// SaveVersion writes the version in place. A stale revision is a conflict.
func (s *Service) SaveVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
	title string,
	seo SEO,
	blocks []Block,
	name *string,
	revision int64,
) (Version, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Version{}, err
	}

	title, err := normalizeTitle(title)
	if err != nil {
		return Version{}, err
	}
	if revision < 1 {
		return Version{}, ErrVersionConflict
	}

	current, err := s.store.GetVersion(ctx, actor.Viewer(), siteID, pageID, versionID)
	if err != nil {
		return Version{}, err
	}

	blocks, err = s.saveBlocks(ctx, siteID, current, blocks)
	if err != nil {
		return Version{}, err
	}

	// Without a name the existing one stays; an explicit empty string clears it.
	label := current.Name
	if name != nil {
		label, err = normalizeName(*name)
		if err != nil {
			return Version{}, err
		}
	}

	return s.store.SaveVersion(ctx, actor, siteID, pageID, versionID, Version{
		Title:  title,
		SEO:    normalizeSEO(seo),
		Blocks: blocks,
		Name:   label,
	}, revision)
}

// DeleteVersion removes a version unless the page selects it.
func (s *Service) DeleteVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
) error {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return err
	}

	return s.store.DeleteVersion(ctx, actor, siteID, pageID, versionID)
}

// Publish rolls out one version at the public path.
func (s *Service) Publish(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
) (Page, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Page{}, err
	}

	return s.store.Publish(ctx, actor, siteID, pageID, versionID)
}

// Hide hides a published page and keeps the selected version.
func (s *Service) Hide(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) (Page, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Page{}, err
	}

	return s.store.Hide(ctx, actor, siteID, pageID)
}

// Preview verifies the target version and returns the site host for the link.
func (s *Service) Preview(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
) (string, error) {
	host, err := s.ensureAccess(ctx, actor.Viewer(), siteID)
	if err != nil {
		return "", err
	}

	if _, err := s.store.GetVersion(ctx, actor.Viewer(), siteID, pageID, versionID); err != nil {
		return "", err
	}

	return host, nil
}

// PreviewContent returns the content behind a signed preview token.
func (s *Service) PreviewContent(
	ctx context.Context,
	siteID, pageID, versionID uuid.UUID,
) (Content, error) {
	return s.store.PreviewContent(ctx, siteID, pageID, versionID)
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

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > maxNameLength {
		return "", ErrInvalidName
	}

	return name, nil
}

func normalizeSEO(seo SEO) SEO {
	return SEO{
		Title:       strings.TrimSpace(seo.Title),
		Description: strings.TrimSpace(seo.Description),
	}
}

func (s *Service) currentTemplate(
	ctx context.Context,
	siteID, templateID uuid.UUID,
) (TemplateContent, error) {
	if s.templates == nil {
		return TemplateContent{}, ErrTemplateNotFound
	}

	content, err := s.templates.Current(ctx, siteID, templateID)
	if err != nil {
		if errors.Is(err, ErrTemplateNotFound) {
			return TemplateContent{}, ErrTemplateNotFound
		}
		return TemplateContent{}, fmt.Errorf("resolving page template: %w", err)
	}

	return content, nil
}

// templateBlocks returns the instantiated slots when the caller omitted blocks,
// or validates the caller's blocks against the pinned structure.
func (s *Service) templateBlocks(
	ctx context.Context,
	siteID uuid.UUID,
	template TemplateContent,
	blocks []Block,
) ([]Block, error) {
	if blocks == nil {
		return template.Blocks, nil
	}

	normalized, problems, err := s.templates.Validate(
		ctx,
		siteID,
		template.TemplateVersionID,
		blocks,
	)
	if err != nil {
		return nil, fmt.Errorf("validating template blocks: %w", err)
	}
	if len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}

	return normalized, nil
}

func (s *Service) saveBlocks(
	ctx context.Context,
	siteID uuid.UUID,
	current Version,
	blocks []Block,
) ([]Block, error) {
	if current.TemplateVersionID == uuid.Nil {
		return s.validateBlocks(ctx, siteID, blocks)
	}
	if s.templates == nil {
		return nil, ErrTemplateNotFound
	}

	normalized, problems, err := s.templates.Validate(
		ctx,
		siteID,
		current.TemplateVersionID,
		blocks,
	)
	if err != nil {
		return nil, fmt.Errorf("validating template blocks: %w", err)
	}
	if len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}

	return normalized, nil
}

func (s *Service) validateBlocks(ctx context.Context, siteID uuid.UUID, blocks []Block) ([]Block, error) {
	if blocks == nil {
		blocks = []Block{}
	}

	normalized, problems, err := s.validator.Validate(ctx, siteID, blocks)
	if err != nil {
		return nil, fmt.Errorf("validating blocks: %w", err)
	}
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
