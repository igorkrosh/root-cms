package content

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"root-cms/internal/page"
	"root-cms/internal/shared/httpx"
	"root-cms/internal/shared/oapi"
)

// Handler implements the content endpoints of the generated contract.
type Handler struct {
	registry *Registry
	patterns *PatternService
}

// NewHandler binds the handler to the registry and the pattern service.
func NewHandler(registry *Registry, patterns *PatternService) *Handler {
	return &Handler{registry: registry, patterns: patterns}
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

	return oapi.ListComponents200JSONResponse(oapi.ComponentList{Items: items}), nil
}

// ListPatterns returns the pattern summaries of a site.
func (h *Handler) ListPatterns(
	ctx context.Context,
	request oapi.ListPatternsRequestObject,
) (oapi.ListPatternsResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListPatterns401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := pagination(request.Params.Limit, request.Params.Offset)
	patterns, total, err := h.patterns.List(
		ctx, viewerFor(principal), request.SiteID, limit, offset,
	)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.PatternSummary, 0, len(patterns))
	for _, pattern := range patterns {
		items = append(items, oapi.PatternSummary{
			Id:               pattern.ID,
			Name:             pattern.Name,
			CurrentVersionId: pattern.CurrentVersionID,
			UpdatedAt:        pattern.UpdatedAt,
		})
	}

	return oapi.ListPatterns200JSONResponse(oapi.PatternList{
		Items: items,
		Total: int(total),
	}), nil
}

// CreatePattern stores a pattern and its first version.
func (h *Handler) CreatePattern(
	ctx context.Context,
	request oapi.CreatePatternRequestObject,
) (oapi.CreatePatternResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.CreatePattern401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.CreatePattern403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.CreatePattern400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	pattern, err := h.patterns.Create(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.Body.Name,
		blocksFromOAPI(request.Body.Blocks),
	)
	if err != nil {
		status, body := patternError(err)
		switch status {
		case 400:
			return oapi.CreatePattern400JSONResponse(body), nil
		case 404:
			return oapi.CreatePattern404JSONResponse(body), nil
		case 409:
			return oapi.CreatePattern409JSONResponse(body), nil
		case 422:
			return oapi.CreatePattern422JSONResponse(body), nil
		default:
			return nil, err
		}
	}

	return oapi.CreatePattern201JSONResponse(toOAPIPattern(pattern)), nil
}

// GetPattern returns a pattern with its current version.
func (h *Handler) GetPattern(
	ctx context.Context,
	request oapi.GetPatternRequestObject,
) (oapi.GetPatternResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.GetPattern401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	pattern, err := h.patterns.Get(ctx, viewerFor(principal), request.SiteID, request.PatternID)
	if err != nil {
		if errors.Is(err, ErrPatternNotFound) {
			return oapi.GetPattern404JSONResponse(apiError("not_found", "no such pattern")), nil
		}
		return nil, err
	}

	return oapi.GetPattern200JSONResponse(toOAPIPattern(pattern)), nil
}

// UpdatePattern appends a new version and moves the current pointer.
func (h *Handler) UpdatePattern(
	ctx context.Context,
	request oapi.UpdatePatternRequestObject,
) (oapi.UpdatePatternResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.UpdatePattern401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.UpdatePattern403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.UpdatePattern400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	pattern, err := h.patterns.Update(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PatternID,
		request.Body.Name,
		blocksFromOAPI(request.Body.Blocks),
	)
	if err != nil {
		status, body := patternError(err)
		switch status {
		case 400:
			return oapi.UpdatePattern400JSONResponse(body), nil
		case 404:
			return oapi.UpdatePattern404JSONResponse(body), nil
		case 409:
			return oapi.UpdatePattern409JSONResponse(body), nil
		case 422:
			return oapi.UpdatePattern422JSONResponse(body), nil
		default:
			return nil, err
		}
	}

	return oapi.UpdatePattern200JSONResponse(toOAPIPattern(pattern)), nil
}

// DeletePattern removes an unreferenced pattern.
func (h *Handler) DeletePattern(
	ctx context.Context,
	request oapi.DeletePatternRequestObject,
) (oapi.DeletePatternResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.DeletePattern401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.DeletePattern403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}

	err := h.patterns.Delete(ctx, actorFor(principal), request.SiteID, request.PatternID)
	if err != nil {
		switch {
		case errors.Is(err, ErrPatternNotFound):
			return oapi.DeletePattern404JSONResponse(apiError("not_found", "no such pattern")), nil
		case errors.Is(err, ErrPatternInUse):
			return oapi.DeletePattern409JSONResponse(
				apiError("pattern_in_use", "the pattern is used by a page version"),
			), nil
		default:
			return nil, err
		}
	}

	return oapi.DeletePattern204Response{}, nil
}

// ListPatternUsages lists the page versions that reference the pattern.
func (h *Handler) ListPatternUsages(
	ctx context.Context,
	request oapi.ListPatternUsagesRequestObject,
) (oapi.ListPatternUsagesResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListPatternUsages401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := pagination(request.Params.Limit, request.Params.Offset)
	usages, total, err := h.patterns.Usages(
		ctx, viewerFor(principal), request.SiteID, request.PatternID, limit, offset,
	)
	if err != nil {
		if errors.Is(err, ErrPatternNotFound) {
			return oapi.ListPatternUsages404JSONResponse(apiError("not_found", "no such pattern")), nil
		}
		return nil, err
	}

	items := make([]oapi.PatternUsage, 0, len(usages))
	for _, usage := range usages {
		items = append(items, oapi.PatternUsage{
			PageId:      usage.PageID,
			Path:        usage.Path,
			PageStatus:  oapi.PatternUsagePageStatus(usage.PageStatus),
			VersionId:   usage.VersionID,
			VersionName: usage.VersionName,
			Revision:    usage.Revision,
		})
	}

	return oapi.ListPatternUsages200JSONResponse(oapi.PatternUsageList{
		Items: items,
		Total: int(total),
	}), nil
}

// CreatePatternRollout queues a background repin of every reference.
func (h *Handler) CreatePatternRollout(
	ctx context.Context,
	request oapi.CreatePatternRolloutRequestObject,
) (oapi.CreatePatternRolloutResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.CreatePatternRollout401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(page.PermissionWrite) {
		return oapi.CreatePatternRollout403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil || request.Body.VersionId == uuid.Nil {
		return oapi.CreatePatternRollout400JSONResponse(
			apiError("invalid_request", "version_id is required"),
		), nil
	}

	rollout, err := h.patterns.CreateRollout(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PatternID,
		request.Body.VersionId,
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrPatternNotFound),
			errors.Is(err, ErrPatternVersionNotFound):
			return oapi.CreatePatternRollout404JSONResponse(
				apiError("not_found", "no such pattern or pattern version"),
			), nil
		case errors.Is(err, ErrRolloutInProgress):
			return oapi.CreatePatternRollout409JSONResponse(
				apiError("rollout_in_progress", "another rollout for this pattern is active"),
			), nil
		default:
			return nil, err
		}
	}

	return oapi.CreatePatternRollout202JSONResponse(toOAPIRollout(rollout)), nil
}

// GetPatternRollout returns the progress of one roll-out.
func (h *Handler) GetPatternRollout(
	ctx context.Context,
	request oapi.GetPatternRolloutRequestObject,
) (oapi.GetPatternRolloutResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.GetPatternRollout401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	rollout, err := h.patterns.GetRollout(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.PatternID,
		request.RolloutID,
	)
	if err != nil {
		if errors.Is(err, ErrRolloutNotFound) || errors.Is(err, ErrPatternNotFound) {
			return oapi.GetPatternRollout404JSONResponse(apiError("not_found", "no such rollout")), nil
		}
		return nil, err
	}

	return oapi.GetPatternRollout200JSONResponse(toOAPIRollout(rollout)), nil
}

func patternError(err error) (int, oapi.Error) {
	var invalid *page.ValidationError
	switch {
	case errors.As(err, &invalid):
		body := validationErrorBody(invalid)
		return 422, body
	case errors.Is(err, ErrInvalidPatternName):
		return 400, apiError("invalid_name", "the pattern name is required and at most 120 characters")
	case errors.Is(err, ErrPatternNameTaken):
		return 409, apiError("name_taken", "a pattern with this name already exists")
	case errors.Is(err, ErrPatternNotFound):
		return 404, apiError("not_found", "no such pattern")
	case errors.Is(err, ErrPatternVersionNotFound):
		return 404, apiError("not_found", "no such pattern version")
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

func toOAPIPattern(pattern Pattern) oapi.Pattern {
	return oapi.Pattern{
		Id:               pattern.ID,
		Name:             pattern.Name,
		CurrentVersionId: pattern.CurrentVersionID,
		Blocks:           toOAPIBlocks(pattern.Blocks),
		CreatedAt:        pattern.CreatedAt,
		UpdatedAt:        pattern.UpdatedAt,
	}
}

func toOAPIRollout(rollout PatternRollout) oapi.PatternRollout {
	var message *string
	if rollout.Error != "" {
		message = &rollout.Error
	}

	return oapi.PatternRollout{
		Id:        rollout.ID,
		PatternId: rollout.PatternID,
		VersionId: rollout.VersionID,
		Status:    oapi.PatternRolloutStatus(rollout.Status),
		Total:     rollout.Total,
		Processed: rollout.Processed,
		Skipped:   rollout.Skipped,
		Failed:    rollout.Failed,
		Error:     message,
		CreatedAt: rollout.CreatedAt,
		UpdatedAt: rollout.UpdatedAt,
	}
}

func blocksFromOAPI(blocks []oapi.Block) []page.Block {
	result := make([]page.Block, 0, len(blocks))
	for _, block := range blocks {
		label := ""
		if block.Label != nil {
			label = *block.Label
		}
		result = append(result, page.Block{
			ID:    block.Id,
			Type:  block.Type,
			Label: label,
			Props: block.Props,
		})
	}
	return result
}

func toOAPIBlocks(blocks []page.Block) []oapi.Block {
	result := make([]oapi.Block, 0, len(blocks))
	for _, block := range blocks {
		var label *string
		if block.Label != "" {
			label = &block.Label
		}
		result = append(result, oapi.Block{
			Id:    block.ID,
			Type:  block.Type,
			Label: label,
			Props: block.Props,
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
