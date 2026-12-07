package content

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"root-cms/internal/page"
	"root-cms/internal/shared/httpx"
	"root-cms/internal/shared/oapi"
	"root-cms/theme/layouts"
)

// Handler implements the content endpoints of the generated contract.
type Handler struct {
	registry  *Registry
	templates *TemplateService
}

// NewHandler binds the handler to the registry and the page template service.
func NewHandler(registry *Registry, templates *TemplateService) *Handler {
	return &Handler{registry: registry, templates: templates}
}

// ListComponents returns the available block types for discovery.
func (h *Handler) ListComponents(
	ctx context.Context,
	_ oapi.ListComponentsRequestObject,
) (oapi.ListComponentsResponseObject, error) {
	if _, ok := httpx.PrincipalFromContext(ctx); !ok {
		return oapi.ListComponents401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	items := make([]oapi.Component, 0, len(h.registry.Components()))
	for _, component := range h.registry.Components() {
		description := component.Description
		items = append(items, oapi.Component{
			Type:        component.Type,
			Title:       component.Title,
			Description: &description,
			Schema:      component.Schema,
			Example:     component.Example,
		})
	}

	layoutsList := make([]oapi.Layout, 0)
	for _, layout := range layouts.All() {
		layoutsList = append(layoutsList, oapi.Layout{
			Name:  layout.Name,
			Title: layout.Title,
		})
	}

	return oapi.ListComponents200JSONResponse(oapi.ComponentList{
		Items:   items,
		Layouts: layoutsList,
	}), nil
}

// ListPageTemplates returns the page template summaries of a site.
func (h *Handler) ListPageTemplates(
	ctx context.Context,
	request oapi.ListPageTemplatesRequestObject,
) (oapi.ListPageTemplatesResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListPageTemplates401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := pagination(request.Params.Limit, request.Params.Offset)
	templates, total, err := h.templates.List(
		ctx,
		viewerFor(principal),
		request.SiteID,
		limit,
		offset,
	)
	if err != nil {
		if errors.Is(err, ErrPageTemplateNotFound) {
			return oapi.ListPageTemplates404JSONResponse(
				apiError("not_found", "no such site or page template"),
			), nil
		}
		return nil, err
	}

	items := make([]oapi.PageTemplateSummary, 0, len(templates))
	for _, template := range templates {
		items = append(items, oapi.PageTemplateSummary{
			Id:               template.ID,
			Name:             template.Name,
			Layout:           template.Layout,
			CurrentVersionId: template.CurrentVersionID,
			UpdatedAt:        template.UpdatedAt,
		})
	}

	return oapi.ListPageTemplates200JSONResponse(oapi.PageTemplateList{
		Items: items,
		Total: int(total),
	}), nil
}

// CreatePageTemplate stores a page template and its first version.
func (h *Handler) CreatePageTemplate(
	ctx context.Context,
	request oapi.CreatePageTemplateRequestObject,
) (oapi.CreatePageTemplateResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.CreatePageTemplate401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.CreatePageTemplate403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.CreatePageTemplate400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	layout := ""
	if request.Body.Layout != nil {
		layout = *request.Body.Layout
	}
	versionName := ""
	if request.Body.VersionName != nil {
		versionName = *request.Body.VersionName
	}

	template, err := h.templates.Create(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.Body.Name,
		versionName,
		layout,
		slotsFromOAPI(request.Body.Blocks),
	)
	if err != nil {
		status, body := templateError(err)
		switch status {
		case 400:
			return oapi.CreatePageTemplate400JSONResponse(body), nil
		case 404:
			return oapi.CreatePageTemplate404JSONResponse(body), nil
		case 409:
			return oapi.CreatePageTemplate409JSONResponse(body), nil
		case 422:
			return oapi.CreatePageTemplate422JSONResponse(body), nil
		default:
			return nil, err
		}
	}

	return oapi.CreatePageTemplate201JSONResponse(toOAPITemplate(template)), nil
}

// GetPageTemplate returns a page template with its current version.
func (h *Handler) GetPageTemplate(
	ctx context.Context,
	request oapi.GetPageTemplateRequestObject,
) (oapi.GetPageTemplateResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.GetPageTemplate401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	template, err := h.templates.Get(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.TemplateID,
	)
	if err != nil {
		if errors.Is(err, ErrPageTemplateNotFound) {
			return oapi.GetPageTemplate404JSONResponse(apiError("not_found", "no such page template")), nil
		}
		return nil, err
	}

	return oapi.GetPageTemplate200JSONResponse(toOAPITemplate(template)), nil
}

// ListPageTemplateVersions lists the immutable versions of a template.
func (h *Handler) ListPageTemplateVersions(
	ctx context.Context,
	request oapi.ListPageTemplateVersionsRequestObject,
) (oapi.ListPageTemplateVersionsResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListPageTemplateVersions401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := pagination(request.Params.Limit, request.Params.Offset)
	versions, total, err := h.templates.ListVersions(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.TemplateID,
		limit,
		offset,
	)
	if err != nil {
		if errors.Is(err, ErrPageTemplateNotFound) {
			return oapi.ListPageTemplateVersions404JSONResponse(
				apiError("not_found", "no such site or page template"),
			), nil
		}
		return nil, err
	}

	items := make([]oapi.PageTemplateVersionSummary, 0, len(versions))
	for _, version := range versions {
		items = append(items, toOAPIVersionSummary(version))
	}

	return oapi.ListPageTemplateVersions200JSONResponse(oapi.PageTemplateVersionList{
		Items: items,
		Total: int(total),
	}), nil
}

// GetPageTemplateVersion returns one immutable template version.
func (h *Handler) GetPageTemplateVersion(
	ctx context.Context,
	request oapi.GetPageTemplateVersionRequestObject,
) (oapi.GetPageTemplateVersionResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.GetPageTemplateVersion401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	version, err := h.templates.GetVersion(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.TemplateID,
		request.VersionID,
	)
	if err != nil {
		if errors.Is(err, ErrPageTemplateVersionNotFound) ||
			errors.Is(err, ErrPageTemplateNotFound) {
			return oapi.GetPageTemplateVersion404JSONResponse(
				apiError("not_found", "no such site, page template or version"),
			), nil
		}
		return nil, err
	}

	return oapi.GetPageTemplateVersion200JSONResponse(toOAPIVersion(version)), nil
}

// SetPageTemplateCurrentVersion moves the current pointer to a version.
func (h *Handler) SetPageTemplateCurrentVersion(
	ctx context.Context,
	request oapi.SetPageTemplateCurrentVersionRequestObject,
) (oapi.SetPageTemplateCurrentVersionResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.SetPageTemplateCurrentVersion401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.SetPageTemplateCurrentVersion403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil || request.Body.VersionId == uuid.Nil {
		return oapi.SetPageTemplateCurrentVersion400JSONResponse(
			apiError("invalid_request", "version_id is required"),
		), nil
	}

	template, err := h.templates.SetCurrentVersion(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.TemplateID,
		request.Body.VersionId,
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrPageTemplateVersionNotFound),
			errors.Is(err, ErrPageTemplateNotFound):
			return oapi.SetPageTemplateCurrentVersion404JSONResponse(
				apiError("not_found", "no such site, page template or version"),
			), nil
		default:
			return nil, err
		}
	}

	return oapi.SetPageTemplateCurrentVersion200JSONResponse(toOAPITemplate(template)), nil
}

// UpdatePageTemplate appends a new version and moves the current pointer.
func (h *Handler) UpdatePageTemplate(
	ctx context.Context,
	request oapi.UpdatePageTemplateRequestObject,
) (oapi.UpdatePageTemplateResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.UpdatePageTemplate401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.UpdatePageTemplate403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.UpdatePageTemplate400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	layout := ""
	if request.Body.Layout != nil {
		layout = *request.Body.Layout
	}
	versionName := ""
	if request.Body.VersionName != nil {
		versionName = *request.Body.VersionName
	}

	template, err := h.templates.Update(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.TemplateID,
		request.Body.Name,
		versionName,
		layout,
		slotsFromOAPI(request.Body.Blocks),
	)
	if err != nil {
		status, body := templateError(err)
		switch status {
		case 400:
			return oapi.UpdatePageTemplate400JSONResponse(body), nil
		case 404:
			return oapi.UpdatePageTemplate404JSONResponse(body), nil
		case 409:
			return oapi.UpdatePageTemplate409JSONResponse(body), nil
		case 422:
			return oapi.UpdatePageTemplate422JSONResponse(body), nil
		default:
			return nil, err
		}
	}

	return oapi.UpdatePageTemplate200JSONResponse(toOAPITemplate(template)), nil
}

// DeletePageTemplate removes an unused page template.
func (h *Handler) DeletePageTemplate(
	ctx context.Context,
	request oapi.DeletePageTemplateRequestObject,
) (oapi.DeletePageTemplateResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.DeletePageTemplate401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.DeletePageTemplate403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}

	err := h.templates.Delete(ctx, actorFor(principal), request.SiteID, request.TemplateID)
	if err != nil {
		switch {
		case errors.Is(err, ErrPageTemplateNotFound):
			return oapi.DeletePageTemplate404JSONResponse(
				apiError("not_found", "no such page template"),
			), nil
		case errors.Is(err, ErrPageTemplateInUse):
			return oapi.DeletePageTemplate409JSONResponse(
				apiError("template_in_use", "the page template is used by a page"),
			), nil
		default:
			return nil, err
		}
	}

	return oapi.DeletePageTemplate204Response{}, nil
}

// ListPageTemplateUsages lists the pages bound to the template.
func (h *Handler) ListPageTemplateUsages(
	ctx context.Context,
	request oapi.ListPageTemplateUsagesRequestObject,
) (oapi.ListPageTemplateUsagesResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListPageTemplateUsages401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := pagination(request.Params.Limit, request.Params.Offset)
	usages, total, err := h.templates.Usages(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.TemplateID,
		limit,
		offset,
	)
	if err != nil {
		if errors.Is(err, ErrPageTemplateNotFound) {
			return oapi.ListPageTemplateUsages404JSONResponse(
				apiError("not_found", "no such page template"),
			), nil
		}
		return nil, err
	}

	items := make([]oapi.PageTemplateUsage, 0, len(usages))
	for _, usage := range usages {
		items = append(items, oapi.PageTemplateUsage{
			PageId:       usage.PageID,
			Path:         usage.Path,
			PageStatus:   oapi.PageTemplateUsagePageStatus(usage.PageStatus),
			VersionCount: int(usage.VersionCount),
			UpdatedAt:    usage.UpdatedAt,
		})
	}

	return oapi.ListPageTemplateUsages200JSONResponse(oapi.PageTemplateUsageList{
		Items: items,
		Total: int(total),
	}), nil
}

// CreatePageTemplateRollout queues a background repin of every bound page.
func (h *Handler) CreatePageTemplateRollout(
	ctx context.Context,
	request oapi.CreatePageTemplateRolloutRequestObject,
) (oapi.CreatePageTemplateRolloutResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.CreatePageTemplateRollout401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.CreatePageTemplateRollout403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil || request.Body.VersionId == uuid.Nil {
		return oapi.CreatePageTemplateRollout400JSONResponse(
			apiError("invalid_request", "version_id is required"),
		), nil
	}

	rollout, err := h.templates.CreateRollout(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.TemplateID,
		request.Body.VersionId,
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrPageTemplateNotFound),
			errors.Is(err, ErrPageTemplateVersionNotFound):
			return oapi.CreatePageTemplateRollout404JSONResponse(
				apiError("not_found", "no such page template or template version"),
			), nil
		case errors.Is(err, ErrTemplateRolloutInProgress):
			return oapi.CreatePageTemplateRollout409JSONResponse(
				apiError("rollout_in_progress", "another rollout for this template is active"),
			), nil
		default:
			return nil, err
		}
	}

	return oapi.CreatePageTemplateRollout202JSONResponse(toOAPIRollout(rollout)), nil
}

// GetPageTemplateRollout returns the progress of one roll-out.
func (h *Handler) GetPageTemplateRollout(
	ctx context.Context,
	request oapi.GetPageTemplateRolloutRequestObject,
) (oapi.GetPageTemplateRolloutResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.GetPageTemplateRollout401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	rollout, err := h.templates.GetRollout(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.TemplateID,
		request.RolloutID,
	)
	if err != nil {
		if errors.Is(err, ErrTemplateRolloutNotFound) ||
			errors.Is(err, ErrPageTemplateNotFound) {
			return oapi.GetPageTemplateRollout404JSONResponse(
				apiError("not_found", "no such rollout"),
			), nil
		}
		return nil, err
	}

	return oapi.GetPageTemplateRollout200JSONResponse(toOAPIRollout(rollout)), nil
}

func templateError(err error) (int, oapi.Error) {
	var invalid *page.ValidationError
	switch {
	case errors.As(err, &invalid):
		return 422, validationErrorBody(invalid)
	case errors.Is(err, ErrInvalidPageTemplateName):
		return 400, apiError(
			"invalid_name",
			"the page template name is required and at most 120 characters",
		)
	case errors.Is(err, ErrInvalidPageTemplateVersionName):
		return 400, apiError("invalid_version_name", "the version name is at most 500 characters")
	case errors.Is(err, ErrInvalidPageTemplateLayout):
		return 400, apiError("invalid_layout", "the layout is not in the theme")
	case errors.Is(err, ErrPageTemplateNameTaken):
		return 409, apiError("name_taken", "a page template with this name already exists")
	case errors.Is(err, ErrPageTemplateNotFound):
		return 404, apiError("not_found", "no such page template")
	case errors.Is(err, ErrPageTemplateVersionNotFound):
		return 404, apiError("not_found", "no such page template version")
	case errors.Is(err, ErrPageTemplateInUse):
		return 409, apiError("template_in_use", "the page template is used by a page")
	default:
		return 500, apiError("internal", "internal error")
	}
}

func validationErrorBody(err *page.ValidationError) oapi.Error {
	problems := make([]oapi.ValidationProblem, 0, len(err.Problems))
	for _, problem := range err.Problems {
		problems = append(problems, oapi.ValidationProblem{
			Code:    problem.Code,
			Message: problem.Message,
			Pointer: problem.Pointer,
		})
	}

	response := oapi.Error{
		Code:     "validation_failed",
		Message:  "the blocks are not valid",
		Problems: &problems,
	}
	if len(problems) > 0 {
		response.Pointer = &problems[0].Pointer
	}

	return response
}

func toOAPITemplate(template PageTemplate) oapi.PageTemplate {
	blocks := make([]oapi.PageTemplateBlock, 0, len(template.Blocks))
	for _, slot := range template.Blocks {
		blocks = append(blocks, toOAPITemplateBlock(slot))
	}

	removed := make([]oapi.PageTemplateBlock, 0, len(template.RemovedBlocks))
	for _, slot := range template.RemovedBlocks {
		removed = append(removed, toOAPITemplateBlock(slot))
	}

	return oapi.PageTemplate{
		Id:               template.ID,
		Name:             template.Name,
		VersionName:      template.VersionName,
		Layout:           template.Layout,
		CurrentVersionId: template.CurrentVersionID,
		Blocks:           blocks,
		RemovedBlocks:    removed,
		CreatedAt:        template.CreatedAt,
		UpdatedAt:        template.UpdatedAt,
	}
}

func toOAPITemplateBlock(slot TemplateSlot) oapi.PageTemplateBlock {
	item := oapi.PageTemplateBlock{
		SlotId: slot.SlotID,
		Type:   slot.Type,
	}
	if slot.Label != "" {
		label := slot.Label
		item.Label = &label
	}
	return item
}

func toOAPIVersionSummary(version TemplateVersionSummary) oapi.PageTemplateVersionSummary {
	item := oapi.PageTemplateVersionSummary{
		Id:                     version.ID,
		Name:                   version.Name,
		Layout:                 version.Layout,
		SlotCount:              version.SlotCount,
		IsCurrent:              version.IsCurrent,
		PinnedPageVersionCount: int(version.PinnedPageVersionCount),
		ActorKind:              oapi.PageTemplateVersionSummaryActorKind(version.ActorKind),
		CreatedAt:              version.CreatedAt,
	}
	if version.AuthorID != uuid.Nil && version.AuthorEmail != "" {
		item.Author = &oapi.User{Id: version.AuthorID, Email: version.AuthorEmail}
	}
	return item
}

func toOAPIVersion(version TemplateVersion) oapi.PageTemplateVersion {
	blocks := make([]oapi.PageTemplateBlock, 0, len(version.Slots))
	for _, slot := range version.Slots {
		blocks = append(blocks, toOAPITemplateBlock(slot))
	}

	item := oapi.PageTemplateVersion{
		Id:         version.ID,
		TemplateId: version.TemplateID,
		Name:       version.Name,
		Layout:     version.Layout,
		Blocks:     blocks,
		ActorKind:  oapi.PageTemplateVersionActorKind(version.ActorKind),
		CreatedAt:  version.CreatedAt,
	}
	if version.AuthorID != uuid.Nil && version.AuthorEmail != "" {
		item.Author = &oapi.User{Id: version.AuthorID, Email: version.AuthorEmail}
	}
	return item
}

func toOAPIRollout(rollout PageTemplateRollout) oapi.PageTemplateRollout {
	var message *string
	if rollout.Error != "" {
		message = &rollout.Error
	}

	return oapi.PageTemplateRollout{
		Id:         rollout.ID,
		TemplateId: rollout.TemplateID,
		VersionId:  rollout.VersionID,
		Status:     oapi.PageTemplateRolloutStatus(rollout.Status),
		Total:      rollout.Total,
		Processed:  rollout.Processed,
		Skipped:    rollout.Skipped,
		Failed:     rollout.Failed,
		Error:      message,
		CreatedAt:  rollout.CreatedAt,
		UpdatedAt:  rollout.UpdatedAt,
	}
}

func slotsFromOAPI(blocks []oapi.PageTemplateBlock) []TemplateSlot {
	result := make([]TemplateSlot, 0, len(blocks))
	for _, block := range blocks {
		label := ""
		if block.Label != nil {
			label = *block.Label
		}
		result = append(result, TemplateSlot{
			SlotID: block.SlotId,
			Type:   block.Type,
			Label:  label,
		})
	}
	return result
}

func viewerFor(principal httpx.Principal) Viewer {
	return Viewer{
		UserID:    principal.UserID,
		Workspace: principal.HasPermission("site:manage"),
	}
}

func actorFor(principal httpx.Principal) Actor {
	return Actor{
		UserID:    principal.UserID,
		Workspace: principal.HasPermission("site:manage"),
		Kind:      page.ActorHuman,
	}
}

func pagination(limit, offset *int) (int, int) {
	valueLimit, valueOffset := 0, 0
	if limit != nil {
		valueLimit = *limit
	}
	if offset != nil {
		valueOffset = *offset
	}
	return valueLimit, valueOffset
}

func apiError(code, message string) oapi.Error {
	return oapi.Error{Code: code, Message: message}
}
