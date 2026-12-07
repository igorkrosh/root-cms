package page

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"root-cms/internal/shared/httpx"
	"root-cms/internal/shared/oapi"
	"root-cms/internal/shared/preview"
)

// Handler implements the page endpoints of the generated contract.
type Handler struct {
	svc    *Service
	signer *preview.Signer
}

// NewHandler binds the handler to the service and the preview signer.
func NewHandler(svc *Service, signer *preview.Signer) *Handler {
	return &Handler{svc: svc, signer: signer}
}

// ListPages returns the pages of a site.
func (h *Handler) ListPages(
	ctx context.Context,
	request oapi.ListPagesRequestObject,
) (oapi.ListPagesResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListPages401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := pagination(request.Params.Limit, request.Params.Offset)
	pages, total, err := h.svc.List(ctx, viewerFor(principal), request.SiteID, limit, offset)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.ListPages404JSONResponse(apiError("not_found", "no such site")), nil
	case err != nil:
		return nil, fmt.Errorf("listing pages: %w", err)
	}

	return oapi.ListPages200JSONResponse(toOAPIList(pages, total)), nil
}

// CreatePage creates a draft page and its first version.
func (h *Handler) CreatePage(
	ctx context.Context,
	request oapi.CreatePageRequestObject,
) (oapi.CreatePageResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.CreatePage401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.CreatePage403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.CreatePage400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	detail, err := h.svc.Create(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.Body.Path,
		request.Body.Title,
		seoFromOAPI(request.Body.Seo),
		request.Body.TemplateId,
		blocksFromOAPI(request.Body.Blocks),
	)
	if err != nil {
		return h.createPageError(err)
	}

	return oapi.CreatePage201JSONResponse(toOAPIDetail(detail)), nil
}

// GetPage returns one page with the version it rolls out.
func (h *Handler) GetPage(
	ctx context.Context,
	request oapi.GetPageRequestObject,
) (oapi.GetPageResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.GetPage401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	detail, err := h.svc.Get(ctx, viewerFor(principal), request.SiteID, request.PageID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.GetPage404JSONResponse(apiError("not_found", "no such site or page")), nil
	case err != nil:
		return nil, fmt.Errorf("getting page: %w", err)
	}

	return oapi.GetPage200JSONResponse(toOAPIDetail(detail)), nil
}

// UpdatePage changes the path of a page.
func (h *Handler) UpdatePage(
	ctx context.Context,
	request oapi.UpdatePageRequestObject,
) (oapi.UpdatePageResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.UpdatePage401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.UpdatePage403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.UpdatePage400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	updated, err := h.svc.UpdatePath(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.Body.Path,
	)
	switch {
	case errors.Is(err, ErrInvalidPath):
		return oapi.UpdatePage400JSONResponse(
			apiError("invalid_request", "the path is not valid"),
		), nil
	case errors.Is(err, ErrPathTaken):
		return oapi.UpdatePage409JSONResponse(
			apiError("path_taken", "a page with this path already exists"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.UpdatePage404JSONResponse(apiError("not_found", "no such site or page")), nil
	case err != nil:
		return nil, fmt.Errorf("updating page: %w", err)
	}

	return oapi.UpdatePage200JSONResponse(toOAPIPage(updated)), nil
}

// DeletePage removes a page and all its versions.
func (h *Handler) DeletePage(
	ctx context.Context,
	request oapi.DeletePageRequestObject,
) (oapi.DeletePageResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.DeletePage401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.DeletePage403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}

	err := h.svc.Delete(ctx, actorFor(principal), request.SiteID, request.PageID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.DeletePage404JSONResponse(apiError("not_found", "no such site or page")), nil
	case err != nil:
		return nil, fmt.Errorf("deleting page: %w", err)
	}

	return oapi.DeletePage204Response{}, nil
}

// ListPageVersions returns the versions of a page.
func (h *Handler) ListPageVersions(
	ctx context.Context,
	request oapi.ListPageVersionsRequestObject,
) (oapi.ListPageVersionsResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListPageVersions401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := pagination(request.Params.Limit, request.Params.Offset)
	versions, total, err := h.svc.ListVersions(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.PageID,
		limit,
		offset,
	)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.ListPageVersions404JSONResponse(
			apiError("not_found", "no such site or page"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("listing page versions: %w", err)
	}

	return oapi.ListPageVersions200JSONResponse(toOAPIListVersions(versions, total)), nil
}

// CreatePageVersion creates a version, optionally by copying another one.
func (h *Handler) CreatePageVersion(
	ctx context.Context,
	request oapi.CreatePageVersionRequestObject,
) (oapi.CreatePageVersionResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.CreatePageVersion401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.CreatePageVersion403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.CreatePageVersion400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	name := ""
	if request.Body.Name != nil {
		name = *request.Body.Name
	}
	title := ""
	if request.Body.Title != nil {
		title = *request.Body.Title
	}

	version, err := h.svc.CreateVersion(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.Body.FromVersionId,
		title,
		seoFromOAPI(request.Body.Seo),
		blocksFromOAPI(request.Body.Blocks),
		name,
	)
	switch {
	case errors.Is(err, ErrInvalidTitle):
		return oapi.CreatePageVersion400JSONResponse(
			apiError("invalid_request", "the title is empty or too long"),
		), nil
	case errors.Is(err, ErrInvalidName):
		return oapi.CreatePageVersion400JSONResponse(
			apiError("invalid_request", "the name is too long"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.CreatePageVersion404JSONResponse(
			apiError("not_found", "no such site, page or source version"),
		), nil
	case errors.Is(err, ErrTemplateNotFound):
		return oapi.CreatePageVersion422JSONResponse(
			apiError("invalid_template", "the pinned page template version is missing"),
		), nil
	case err != nil:
		if response, ok := validationResponse(err); ok {
			return oapi.CreatePageVersion422JSONResponse(response), nil
		}
		return nil, fmt.Errorf("creating page version: %w", err)
	}

	return oapi.CreatePageVersion201JSONResponse(toOAPIVersion(version)), nil
}

// GetPageVersion returns one version.
func (h *Handler) GetPageVersion(
	ctx context.Context,
	request oapi.GetPageVersionRequestObject,
) (oapi.GetPageVersionResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.GetPageVersion401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	version, err := h.svc.GetVersion(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.PageID,
		request.VersionID,
	)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.GetPageVersion404JSONResponse(
			apiError("not_found", "no such site, page or version"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("getting page version: %w", err)
	}

	return oapi.GetPageVersion200JSONResponse(toOAPIVersion(version)), nil
}

// SavePageVersion saves a version in place.
func (h *Handler) SavePageVersion(
	ctx context.Context,
	request oapi.SavePageVersionRequestObject,
) (oapi.SavePageVersionResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.SavePageVersion401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.SavePageVersion403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.SavePageVersion400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	version, err := h.svc.SaveVersion(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.VersionID,
		request.Body.Title,
		seoFromOAPI(request.Body.Seo),
		blocksFromOAPI(&request.Body.Blocks),
		request.Body.Name,
		request.Body.Revision,
	)
	if err != nil {
		return h.saveVersionError(err)
	}

	return oapi.SavePageVersion200JSONResponse(toOAPIVersion(version)), nil
}

// DeletePageVersion removes a version unless the page selects it.
func (h *Handler) DeletePageVersion(
	ctx context.Context,
	request oapi.DeletePageVersionRequestObject,
) (oapi.DeletePageVersionResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.DeletePageVersion401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionPublish) {
		return oapi.DeletePageVersion403JSONResponse(
			apiError("forbidden", "the content:publish permission is required"),
		), nil
	}

	err := h.svc.DeleteVersion(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.VersionID,
	)
	switch {
	case errors.Is(err, ErrVersionInUse):
		return oapi.DeletePageVersion409JSONResponse(
			apiError("version_in_use", "publish another version or hide the page first"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.DeletePageVersion404JSONResponse(
			apiError("not_found", "no such site, page or version"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("deleting page version: %w", err)
	}

	return oapi.DeletePageVersion204Response{}, nil
}

// PublishPage rolls out one version.
func (h *Handler) PublishPage(
	ctx context.Context,
	request oapi.PublishPageRequestObject,
) (oapi.PublishPageResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.PublishPage401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionPublish) {
		return oapi.PublishPage403JSONResponse(
			apiError("forbidden", "the content:publish permission is required"),
		), nil
	}
	if request.Body == nil || request.Body.VersionId == uuid.Nil {
		return oapi.PublishPage400JSONResponse(
			apiError("invalid_request", "version_id is required"),
		), nil
	}

	published, err := h.svc.Publish(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.Body.VersionId,
	)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.PublishPage404JSONResponse(
			apiError("not_found", "no such site, page or version"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("publishing page: %w", err)
	}

	return oapi.PublishPage200JSONResponse(toOAPIPage(published)), nil
}

// HidePage sets the page status to hidden and keeps the selected version.
func (h *Handler) HidePage(
	ctx context.Context,
	request oapi.HidePageRequestObject,
) (oapi.HidePageResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.HidePage401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionPublish) {
		return oapi.HidePage403JSONResponse(
			apiError("forbidden", "the content:publish permission is required"),
		), nil
	}

	hidden, err := h.svc.Hide(ctx, actorFor(principal), request.SiteID, request.PageID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.HidePage404JSONResponse(apiError("not_found", "no such site or page")), nil
	case err != nil:
		return nil, fmt.Errorf("hiding page: %w", err)
	}

	return oapi.HidePage200JSONResponse(toOAPIPage(hidden)), nil
}

// CreatePagePreview returns a short-lived link to a version.
func (h *Handler) CreatePagePreview(
	ctx context.Context,
	request oapi.CreatePagePreviewRequestObject,
) (oapi.CreatePagePreviewResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.CreatePagePreview401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if h.signer == nil {
		return nil, errors.New("preview signer is not configured")
	}
	if request.Body == nil || request.Body.VersionId == uuid.Nil {
		return oapi.CreatePagePreview400JSONResponse(
			apiError("invalid_request", "version_id is required"),
		), nil
	}

	host, err := h.svc.Preview(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.Body.VersionId,
	)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.CreatePagePreview404JSONResponse(
			apiError("not_found", "no such site, page or version"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("creating page preview: %w", err)
	}

	token, expiresAt := h.signer.Sign(request.SiteID, request.PageID, request.Body.VersionId)
	path := "/_preview/" + token

	return oapi.CreatePagePreview200JSONResponse(oapi.PreviewLink{
		Url:       "https://" + host + path,
		Path:      path,
		ExpiresAt: expiresAt,
	}), nil
}

func (h *Handler) createPageError(err error) (oapi.CreatePageResponseObject, error) {
	if response, ok := validationResponse(err); ok {
		return oapi.CreatePage422JSONResponse(response), nil
	}

	switch {
	case errors.Is(err, ErrInvalidPath):
		return oapi.CreatePage400JSONResponse(
			apiError("invalid_request", "the path is not valid"),
		), nil
	case errors.Is(err, ErrInvalidTitle):
		return oapi.CreatePage400JSONResponse(
			apiError("invalid_request", "the title is empty or too long"),
		), nil
	case errors.Is(err, ErrPathTaken):
		return oapi.CreatePage409JSONResponse(
			apiError("path_taken", "a page with this path already exists"),
		), nil
	case errors.Is(err, ErrTemplateNotFound):
		return oapi.CreatePage422JSONResponse(
			apiError("invalid_template", "no such page template in this site"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.CreatePage404JSONResponse(apiError("not_found", "no such site")), nil
	case err != nil:
		return nil, fmt.Errorf("creating page: %w", err)
	}

	return nil, nil
}

func (h *Handler) saveVersionError(err error) (oapi.SavePageVersionResponseObject, error) {
	if response, ok := validationResponse(err); ok {
		return oapi.SavePageVersion422JSONResponse(response), nil
	}

	switch {
	case errors.Is(err, ErrInvalidTitle):
		return oapi.SavePageVersion400JSONResponse(
			apiError("invalid_request", "the title is empty or too long"),
		), nil
	case errors.Is(err, ErrInvalidName):
		return oapi.SavePageVersion400JSONResponse(
			apiError("invalid_request", "the name is too long"),
		), nil
	case errors.Is(err, ErrVersionConflict):
		return oapi.SavePageVersion409JSONResponse(
			apiError("version_conflict", "the version changed; reload and retry"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.SavePageVersion404JSONResponse(
			apiError("not_found", "no such site, page or version"),
		), nil
	case errors.Is(err, ErrTemplateNotFound):
		return oapi.SavePageVersion422JSONResponse(
			apiError("invalid_template", "the pinned page template version is missing"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("saving page version: %w", err)
	}

	return nil, nil
}

func validationResponse(err error) (oapi.Error, bool) {
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		return oapi.Error{}, false
	}

	problems := make([]oapi.ValidationProblem, 0, len(invalid.Problems))
	for _, problem := range invalid.Problems {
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

	return response, true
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
		Kind:      ActorHuman,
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

func blocksFromOAPI(blocks *[]oapi.Block) []Block {
	if blocks == nil {
		return nil
	}

	result := make([]Block, 0, len(*blocks))
	for _, block := range *blocks {
		label := ""
		if block.Label != nil {
			label = *block.Label
		}
		slotID := ""
		if block.SlotId != nil {
			slotID = *block.SlotId
		}
		result = append(result, Block{
			ID:     block.Id,
			SlotID: slotID,
			Type:   block.Type,
			Label:  label,
			Props:  block.Props,
		})
	}

	return result
}

func seoFromOAPI(seo *oapi.PageSEO) SEO {
	if seo == nil {
		return SEO{}
	}

	return SEO{Title: seo.Title, Description: seo.Description}
}

func toOAPIPage(page Page) oapi.Page {
	result := oapi.Page{
		Id:        page.ID,
		Path:      page.Path,
		Title:     page.Title,
		Status:    oapi.PageStatus(page.Status),
		CreatedAt: page.CreatedAt,
		UpdatedAt: page.UpdatedAt,
	}

	if page.PublishedVersionID != uuid.Nil {
		published := page.PublishedVersionID
		result.PublishedVersionId = &published
	}
	if page.TemplateID != uuid.Nil {
		templateID := page.TemplateID
		result.TemplateId = &templateID
	}
	if page.TemplateName != "" {
		name := page.TemplateName
		result.TemplateName = &name
	}
	if page.TemplateCurrentVersionID != uuid.Nil {
		current := page.TemplateCurrentVersionID
		result.TemplateCurrentVersionId = &current
	}
	if page.CreatedBy != uuid.Nil && page.AuthorEmail != "" {
		result.Author = &oapi.User{Id: page.CreatedBy, Email: page.AuthorEmail}
	}

	return result
}

func toOAPIDetail(detail PageDetail) oapi.PageDetail {
	result := oapi.PageDetail{
		Page: toOAPIPage(detail.Page),
	}
	if detail.PublishedVersion != nil {
		version := toOAPIVersion(*detail.PublishedVersion)
		result.PublishedVersion = &version
	}

	return result
}

func toOAPIList(pages []Page, total int64) oapi.PageList {
	items := make([]oapi.Page, 0, len(pages))
	for _, page := range pages {
		items = append(items, toOAPIPage(page))
	}

	return oapi.PageList{Items: items, Total: int(total)}
}

func toOAPIVersion(version Version) oapi.PageVersion {
	result := oapi.PageVersion{
		Id:        version.ID,
		PageId:    version.PageID,
		Title:     version.Title,
		Seo:       oapi.PageSEO{Title: version.SEO.Title, Description: version.SEO.Description},
		Blocks:    toOAPIBlocks(version.Blocks),
		ActorKind: oapi.PageVersionActorKind(version.ActorKind),
		Name:      version.Name,
		Layout:    version.Layout,
		Revision:  version.Revision,
		CreatedAt: version.CreatedAt,
		UpdatedAt: version.UpdatedAt,
	}

	if version.TemplateVersionID != uuid.Nil {
		templateVersionID := version.TemplateVersionID
		result.TemplateVersionId = &templateVersionID
	}
	if version.AuthorID != uuid.Nil && version.AuthorEmail != "" {
		result.Author = &oapi.User{Id: version.AuthorID, Email: version.AuthorEmail}
	}
	if version.ForkedFromVersionID != uuid.Nil {
		source := version.ForkedFromVersionID
		result.ForkedFromVersionId = &source
	}

	return result
}

func toOAPIListVersions(versions []Version, total int64) oapi.PageVersionList {
	items := make([]oapi.PageVersion, 0, len(versions))
	for _, version := range versions {
		items = append(items, toOAPIVersion(version))
	}

	return oapi.PageVersionList{Items: items, Total: int(total)}
}

func toOAPIBlocks(blocks []Block) []oapi.Block {
	result := make([]oapi.Block, 0, len(blocks))
	for _, block := range blocks {
		item := oapi.Block{Id: block.ID, Type: block.Type, Props: block.Props}
		if block.SlotID != "" {
			slotID := block.SlotID
			item.SlotId = &slotID
		}
		if block.Label != "" {
			label := block.Label
			item.Label = &label
		}
		result = append(result, item)
	}

	return result
}

func apiError(code, message string) oapi.Error {
	return oapi.Error{Code: code, Message: message}
}
