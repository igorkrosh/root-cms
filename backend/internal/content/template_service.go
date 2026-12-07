package content

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"root-cms/internal/page"
	"root-cms/theme/layouts"
)

// TemplateService is the page template domain: access, validation and
// immutable versions.
type TemplateService struct {
	store    *TemplateStore
	access   Access
	registry *Registry
}

// NewTemplateService wires the page template service.
func NewTemplateService(
	store *TemplateStore,
	access Access,
	registry *Registry,
) *TemplateService {
	return &TemplateService{store: store, access: access, registry: registry}
}

// Create stores a page template and its first immutable version.
func (s *TemplateService) Create(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	name, versionName, layout string,
	slots []TemplateSlot,
) (PageTemplate, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return PageTemplate{}, err
	}

	name, err := normalizeTemplateName(name)
	if err != nil {
		return PageTemplate{}, err
	}
	versionName, err = normalizeTemplateVersionName(versionName)
	if err != nil {
		return PageTemplate{}, err
	}
	if versionName == "" {
		versionName = initialTemplateVersionName
	}
	layout, err = normalizeLayout(layout)
	if err != nil {
		return PageTemplate{}, err
	}
	slots, err = s.normalizeSlots(slots)
	if err != nil {
		return PageTemplate{}, err
	}

	return s.store.Create(ctx, actor, siteID, name, versionName, layout, slots)
}

// List returns a page of page template summaries.
func (s *TemplateService) List(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	limit, offset int,
) ([]PageTemplateSummary, int64, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return nil, 0, err
	}

	return s.store.List(ctx, viewer, siteID, pageLimit(limit), pageOffset(offset))
}

// Get returns one page template with its current and removed slots.
func (s *TemplateService) Get(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID uuid.UUID,
) (PageTemplate, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return PageTemplate{}, err
	}

	return s.store.Get(ctx, viewer, siteID, templateID)
}

// Update appends a new version and moves the current pointer.
func (s *TemplateService) Update(
	ctx context.Context,
	actor Actor,
	siteID, templateID uuid.UUID,
	name, versionName, layout string,
	slots []TemplateSlot,
) (PageTemplate, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return PageTemplate{}, err
	}

	name, err := normalizeTemplateName(name)
	if err != nil {
		return PageTemplate{}, err
	}
	versionName, err = normalizeTemplateVersionName(versionName)
	if err != nil {
		return PageTemplate{}, err
	}
	layout, err = normalizeLayout(layout)
	if err != nil {
		return PageTemplate{}, err
	}
	slots, err = s.normalizeSlots(slots)
	if err != nil {
		return PageTemplate{}, err
	}

	return s.store.Update(ctx, actor, siteID, templateID, name, versionName, layout, slots)
}

// ListVersions returns a page of template version summaries.
func (s *TemplateService) ListVersions(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID uuid.UUID,
	limit, offset int,
) ([]TemplateVersionSummary, int64, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return nil, 0, err
	}

	return s.store.ListVersions(
		ctx,
		viewer,
		siteID,
		templateID,
		pageLimit(limit),
		pageOffset(offset),
	)
}

// GetVersion returns one immutable template version.
func (s *TemplateService) GetVersion(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID, versionID uuid.UUID,
) (TemplateVersion, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return TemplateVersion{}, err
	}

	return s.store.VersionDetail(ctx, viewer, siteID, templateID, versionID)
}

// SetCurrentVersion makes an existing version the current one.
func (s *TemplateService) SetCurrentVersion(
	ctx context.Context,
	actor Actor,
	siteID, templateID, versionID uuid.UUID,
) (PageTemplate, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return PageTemplate{}, err
	}

	return s.store.SetCurrentVersion(ctx, actor, siteID, templateID, versionID)
}

// Delete removes a page template unless a page is bound to it.
func (s *TemplateService) Delete(
	ctx context.Context,
	actor Actor,
	siteID, templateID uuid.UUID,
) error {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return err
	}

	return s.store.Delete(ctx, actor.Viewer(), siteID, templateID)
}

// Usages lists the pages bound to the template.
func (s *TemplateService) Usages(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID uuid.UUID,
	limit, offset int,
) ([]PageTemplateUsage, int64, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return nil, 0, err
	}

	return s.store.Usages(
		ctx,
		viewer,
		siteID,
		templateID,
		pageLimit(limit),
		pageOffset(offset),
	)
}

// CreateRollout queues a job that repins every bound page to the version.
func (s *TemplateService) CreateRollout(
	ctx context.Context,
	actor Actor,
	siteID, templateID, versionID uuid.UUID,
) (PageTemplateRollout, error) {
	if _, err := s.ensureAccess(ctx, actor.Viewer(), siteID); err != nil {
		return PageTemplateRollout{}, err
	}

	return s.store.CreateRollout(ctx, actor, siteID, templateID, versionID)
}

// GetRollout returns the progress of one roll-out.
func (s *TemplateService) GetRollout(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID, rolloutID uuid.UUID,
) (PageTemplateRollout, error) {
	if _, err := s.ensureAccess(ctx, viewer, siteID); err != nil {
		return PageTemplateRollout{}, err
	}

	return s.store.GetRollout(ctx, viewer, siteID, templateID, rolloutID)
}

// Current implements page.TemplateSource: it returns the current version with
// every slot instantiated from the component example.
func (s *TemplateService) Current(
	ctx context.Context,
	siteID, templateID uuid.UUID,
) (page.TemplateContent, error) {
	version, err := s.store.Current(ctx, siteID, templateID)
	if err != nil {
		if errors.Is(err, ErrPageTemplateNotFound) {
			return page.TemplateContent{}, page.ErrTemplateNotFound
		}
		return page.TemplateContent{}, err
	}

	blocks := make([]page.Block, 0, len(version.Slots))
	for _, slot := range version.Slots {
		props, ok := s.registry.Example(slot.Type)
		if !ok {
			// The component left the theme; skip it like an unknown block.
			continue
		}
		blocks = append(blocks, page.Block{
			ID:     uuid.NewString(),
			SlotID: slot.SlotID,
			Type:   slot.Type,
			Label:  slot.Label,
			Props:  props,
		})
	}

	return page.TemplateContent{
		TemplateVersionID: version.ID,
		Layout:            version.Layout,
		Blocks:            blocks,
	}, nil
}

// Validate implements page.TemplateSource: it checks blocks against one
// immutable template version and returns them in template order.
func (s *TemplateService) Validate(
	ctx context.Context,
	siteID, templateVersionID uuid.UUID,
	blocks []page.Block,
) ([]page.Block, []page.Problem, error) {
	version, err := s.store.Version(ctx, siteID, templateVersionID)
	if err != nil {
		if errors.Is(err, ErrPageTemplateVersionNotFound) {
			return nil, nil, page.ErrTemplateNotFound
		}
		return nil, nil, err
	}

	return validateTemplateBlocks(ctx, s.registry, version, blocks)
}

func validateTemplateBlocks(
	ctx context.Context,
	registry *Registry,
	version TemplateVersion,
	blocks []page.Block,
) ([]page.Block, []page.Problem, error) {
	bySlot := make(map[string]TemplateSlot, len(version.Slots))
	for _, slot := range version.Slots {
		bySlot[slot.SlotID] = slot
	}

	problems := make([]page.Problem, 0)
	provided := make(map[string]int, len(blocks))
	covered := make(map[string]bool, len(blocks))

	for index, block := range blocks {
		prefix := fmt.Sprintf("/blocks/%d", index)

		if block.SlotID == "" {
			problems = append(problems, page.Problem{
				Code:    "invalid_block",
				Message: "the block does not fill a template slot",
				Pointer: prefix + "/slot_id",
			})
			continue
		}

		slot, ok := bySlot[block.SlotID]
		if !ok {
			problems = append(problems, page.Problem{
				Code:    "invalid_block",
				Message: fmt.Sprintf("slot %q is not in this template version", block.SlotID),
				Pointer: prefix + "/slot_id",
			})
			continue
		}
		covered[slot.SlotID] = true

		if block.Type != slot.Type {
			problems = append(problems, page.Problem{
				Code:    "invalid_block",
				Message: fmt.Sprintf("slot %q expects type %q", slot.SlotID, slot.Type),
				Pointer: prefix + "/type",
			})
			continue
		}
		if _, exists := provided[slot.SlotID]; exists {
			problems = append(problems, page.Problem{
				Code:    "invalid_block",
				Message: fmt.Sprintf("slot %q is filled more than once", slot.SlotID),
				Pointer: prefix + "/slot_id",
			})
			continue
		}
		provided[slot.SlotID] = index
	}

	for _, slot := range version.Slots {
		if covered[slot.SlotID] {
			continue
		}
		problems = append(problems, page.Problem{
			Code:    "invalid_block",
			Message: fmt.Sprintf("missing slot %q of type %q", slot.SlotID, slot.Type),
			Pointer: "/blocks",
		})
	}

	if len(problems) > 0 {
		return nil, problems, nil
	}

	ordered := make([]page.Block, 0, len(version.Slots))
	for _, slot := range version.Slots {
		block := blocks[provided[slot.SlotID]]
		block.SlotID = slot.SlotID
		block.Type = slot.Type
		ordered = append(ordered, block)
	}

	normalized, propsProblems, err := registry.Validate(ctx, uuid.Nil, ordered)
	if err != nil {
		return nil, nil, err
	}
	if len(propsProblems) > 0 {
		return nil, propsProblems, nil
	}

	return normalized, nil, nil
}

func (s *TemplateService) normalizeSlots(slots []TemplateSlot) ([]TemplateSlot, error) {
	if slots == nil {
		slots = []TemplateSlot{}
	}

	normalized := make([]TemplateSlot, 0, len(slots))
	problems := make([]page.Problem, 0)
	seen := make(map[string]bool, len(slots))

	for index, slot := range slots {
		prefix := fmt.Sprintf("/blocks/%d", index)

		slotID := strings.TrimSpace(slot.SlotID)
		if slotID == "" {
			slotID = uuid.NewString()
		}
		if seen[slotID] {
			problems = append(problems, page.Problem{
				Code:    "invalid_block",
				Message: fmt.Sprintf("duplicate slot id %q", slotID),
				Pointer: prefix + "/slot_id",
			})
		}
		seen[slotID] = true

		componentType := strings.TrimSpace(slot.Type)
		if !s.registry.HasType(componentType) {
			problems = append(problems, page.Problem{
				Code:    "unknown_component",
				Message: fmt.Sprintf("unknown component type %q", componentType),
				Pointer: prefix + "/type",
			})
		}

		label := strings.TrimSpace(slot.Label)
		if utf8.RuneCountInString(label) > maxBlockLabelLength {
			problems = append(problems, page.Problem{
				Code:    "invalid_label",
				Message: fmt.Sprintf("slot label is longer than %d characters", maxBlockLabelLength),
				Pointer: prefix + "/label",
			})
		}

		normalized = append(normalized, TemplateSlot{
			SlotID: slotID,
			Type:   componentType,
			Label:  label,
		})
	}

	if len(problems) > 0 {
		return nil, &page.ValidationError{Problems: problems}
	}

	return normalized, nil
}

func (s *TemplateService) ensureAccess(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
) (string, error) {
	host, allowed, err := s.access.Site(ctx, siteID, viewer.UserID, viewer.Workspace)
	if err != nil {
		return "", fmt.Errorf("checking site access: %w", err)
	}
	if !allowed {
		return "", ErrPageTemplateNotFound
	}

	return host, nil
}

func normalizeTemplateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrInvalidPageTemplateName
	}
	if utf8.RuneCountInString(name) > maxPageTemplateNameLength {
		return "", ErrInvalidPageTemplateName
	}
	return name, nil
}

func normalizeTemplateVersionName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > maxPageTemplateVersionNameLength {
		return "", ErrInvalidPageTemplateVersionName
	}
	return name, nil
}

func normalizeLayout(layout string) (string, error) {
	layout = strings.TrimSpace(layout)
	if layout == "" {
		return defaultLayout, nil
	}
	if _, ok := layouts.Lookup(layout); !ok {
		return "", ErrInvalidPageTemplateLayout
	}
	return layout, nil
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
