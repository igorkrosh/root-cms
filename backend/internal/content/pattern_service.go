package content

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"root-cms/internal/page"
)

// PatternService is the pattern domain: access, validation and versions.
type PatternService struct {
	store    *PatternStore
	access   Access
	registry *Registry
}

// NewPatternService wires the pattern service.
func NewPatternService(store *PatternStore, access Access, registry *Registry) *PatternService {
	return &PatternService{store: store, access: access, registry: registry}
}

// Create stores a pattern and its first immutable version.
func (s *PatternService) Create(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	name string,
	blocks []page.Block,
) (Pattern, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Pattern{}, err
	}

	name, err := normalizePatternName(name)
	if err != nil {
		return Pattern{}, err
	}

	blocks, err = s.validateForPattern(ctx, siteID, blocks)
	if err != nil {
		return Pattern{}, err
	}

	return s.store.Create(ctx, actor, siteID, name, blocks)
}

// List returns a page of pattern summaries.
func (s *PatternService) List(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	limit, offset int,
) ([]PatternSummary, int64, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return nil, 0, err
	}

	return s.store.List(ctx, viewer, siteID, pageLimit(limit), pageOffset(offset))
}

// Get returns one pattern with its current version.
func (s *PatternService) Get(
	ctx context.Context,
	viewer Viewer,
	siteID, patternID uuid.UUID,
) (Pattern, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return Pattern{}, err
	}

	return s.store.Get(ctx, viewer, siteID, patternID)
}

// Update appends a new version and moves the current pointer.
func (s *PatternService) Update(
	ctx context.Context,
	actor Actor,
	siteID, patternID uuid.UUID,
	name string,
	blocks []page.Block,
) (Pattern, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return Pattern{}, err
	}

	name, err := normalizePatternName(name)
	if err != nil {
		return Pattern{}, err
	}

	blocks, err = s.validateForPattern(ctx, siteID, blocks)
	if err != nil {
		return Pattern{}, err
	}

	return s.store.Update(ctx, actor, siteID, patternID, name, blocks)
}

// Delete removes a pattern unless a page version references it.
func (s *PatternService) Delete(
	ctx context.Context,
	actor Actor,
	siteID, patternID uuid.UUID,
) error {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return err
	}

	return s.store.Delete(ctx, actor.Viewer(), siteID, patternID)
}

// Usages lists the page versions that reference the pattern.
func (s *PatternService) Usages(
	ctx context.Context,
	viewer Viewer,
	siteID, patternID uuid.UUID,
	limit, offset int,
) ([]PatternUsage, int64, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return nil, 0, err
	}

	return s.store.Usages(ctx, viewer, siteID, patternID, pageLimit(limit), pageOffset(offset))
}

// CreateRollout queues a job that repins every reference to the version.
func (s *PatternService) CreateRollout(
	ctx context.Context,
	actor Actor,
	siteID, patternID, versionID uuid.UUID,
) (PatternRollout, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return PatternRollout{}, err
	}

	return s.store.CreateRollout(ctx, actor, siteID, patternID, versionID)
}

// GetRollout returns the progress of one roll-out.
func (s *PatternService) GetRollout(
	ctx context.Context,
	viewer Viewer,
	siteID, patternID, rolloutID uuid.UUID,
) (PatternRollout, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return PatternRollout{}, err
	}

	return s.store.GetRollout(ctx, viewer, siteID, patternID, rolloutID)
}

func (s *PatternService) validateForPattern(
	ctx context.Context,
	siteID uuid.UUID,
	blocks []page.Block,
) ([]page.Block, error) {
	if blocks == nil {
		blocks = []page.Block{}
	}

	normalized, problems, err := s.registry.ValidateForPattern(ctx, siteID, blocks)
	if err != nil {
		return nil, fmt.Errorf("validating pattern blocks: %w", err)
	}
	if len(problems) > 0 {
		return nil, &page.ValidationError{Problems: problems}
	}
	if normalized == nil {
		normalized = []page.Block{}
	}

	return normalized, nil
}

func (s *PatternService) ensureAccess(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
) (string, error) {
	host, allowed, err := s.access.Site(ctx, siteID, viewer.UserID, viewer.Workspace)
	if err != nil {
		return "", fmt.Errorf("checking site access: %w", err)
	}
	if !allowed {
		return "", ErrPatternNotFound
	}

	return host, nil
}

func normalizePatternName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrInvalidPatternName
	}
	if utf8.RuneCountInString(name) > maxPatternNameLength {
		return "", ErrInvalidPatternName
	}
	return name, nil
}

func pageLimit(limit int) int32 {
	switch {
	case limit <= 0:
		return 50
	case limit > 100:
		return 100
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
