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

// CreatePage creates a page and the creator's first draft.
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
		blocksFromOAPI(request.Body.Blocks),
	)
	if err != nil {
		return h.createPageError(err)
	}

	return oapi.CreatePage201JSONResponse(toOAPIDetail(detail)), nil
}

// GetPage returns one page with the caller's draft.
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

// DeletePage removes a page, its drafts and versions.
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

// SavePageDraft saves the caller's personal draft.
func (h *Handler) SavePageDraft(
	ctx context.Context,
	request oapi.SavePageDraftRequestObject,
) (oapi.SavePageDraftResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.SavePageDraft401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.SavePageDraft403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.SavePageDraft400JSONResponse(apiError("invalid_request", "missing body")), nil
	}

	draft, err := h.svc.SaveDraft(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.Body.Title,
		seoFromOAPI(request.Body.Seo),
		blocksFromOAPI(&request.Body.Blocks),
		request.Body.Version,
	)
	if err != nil {
		return h.saveDraftError(err)
	}

	return oapi.SavePageDraft200JSONResponse(toOAPIDraft(draft)), nil
}

// DeletePageDraft discards the caller's personal draft.
func (h *Handler) DeletePageDraft(
	ctx context.Context,
	request oapi.DeletePageDraftRequestObject,
) (oapi.DeletePageDraftResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.DeletePageDraft401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.DeletePageDraft403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}

	err := h.svc.DeleteDraft(ctx, actorFor(principal), request.SiteID, request.PageID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.DeletePageDraft404JSONResponse(
			apiError("not_found", "no such site or page"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("deleting page draft: %w", err)
	}

	return oapi.DeletePageDraft204Response{}, nil
}

// StartDraftFromVersion replaces the caller's draft with a version.
func (h *Handler) StartDraftFromVersion(
	ctx context.Context,
	request oapi.StartDraftFromVersionRequestObject,
) (oapi.StartDraftFromVersionResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.StartDraftFromVersion401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.StartDraftFromVersion403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.StartDraftFromVersion400JSONResponse(
			apiError("invalid_request", "missing body"),
		), nil
	}

	draft, err := h.svc.StartFromVersion(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.Body.VersionId,
		request.Body.DraftVersion,
	)
	switch {
	case errors.Is(err, ErrDraftConflict):
		return oapi.StartDraftFromVersion409JSONResponse(
			apiError("draft_conflict", "the draft changed; reload and retry"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.StartDraftFromVersion404JSONResponse(
			apiError("not_found", "no such site, page or version"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("starting draft from version: %w", err)
	}

	return oapi.StartDraftFromVersion200JSONResponse(toOAPIDraft(draft)), nil
}

// ResolveDraftConflict snapshots the server draft and the local content, then
// replaces the caller's draft with the local content.
func (h *Handler) ResolveDraftConflict(
	ctx context.Context,
	request oapi.ResolveDraftConflictRequestObject,
) (oapi.ResolveDraftConflictResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ResolveDraftConflict401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.ResolveDraftConflict403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.ResolveDraftConflict400JSONResponse(
			apiError("invalid_request", "missing body"),
		), nil
	}

	message := ""
	if request.Body.Message != nil {
		message = *request.Body.Message
	}

	resolution, err := h.svc.ResolveConflict(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.Body.Title,
		seoFromOAPI(request.Body.Seo),
		blocksFromOAPI(&request.Body.Blocks),
		message,
	)
	if err != nil {
		return h.resolveConflictError(err)
	}

	return oapi.ResolveDraftConflict200JSONResponse(oapi.DraftResolution{
		Draft:         toOAPIDraft(resolution.Draft),
		ServerVersion: toOAPIVersion(resolution.ServerVersion),
		MyVersion:     toOAPIVersion(resolution.MyVersion),
	}), nil
}

// ListPageVersions returns the versions of a page, newest first.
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

// CreatePageVersion snapshots the caller's draft as a version.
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

	message := ""
	if request.Body != nil && request.Body.Message != nil {
		message = *request.Body.Message
	}

	version, err := h.svc.CreateVersion(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		message,
	)
	switch {
	case errors.Is(err, ErrInvalidMessage):
		return oapi.CreatePageVersion400JSONResponse(
			apiError("invalid_request", "the message is too long"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.CreatePageVersion404JSONResponse(
			apiError("not_found", "no such site, page or draft"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("creating page version: %w", err)
	}

	return oapi.CreatePageVersion201JSONResponse(toOAPIVersion(version)), nil
}

// DeletePageVersion removes a version.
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

	confirm := request.Params.Confirm != nil && *request.Params.Confirm
	err := h.svc.DeleteVersion(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		request.VersionID,
		confirm,
	)
	switch {
	case errors.Is(err, ErrVersionPublished):
		return oapi.DeletePageVersion409JSONResponse(
			apiError("published_version", "publish another version or unpublish the page first"),
		), nil
	case errors.Is(err, ErrConfirmationRequired):
		return oapi.DeletePageVersion409JSONResponse(
			apiError("confirmation_required", "this version has been published; confirm its deletion"),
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

// PublishPage publishes the caller's draft or an explicit version.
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

	var versionID *uuid.UUID
	if request.Body != nil && request.Body.VersionId != nil {
		id := *request.Body.VersionId
		versionID = &id
	}

	published, err := h.svc.Publish(ctx, actorFor(principal), request.SiteID, request.PageID, versionID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.PublishPage404JSONResponse(
			apiError("not_found", "no such site, page, draft or version"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("publishing page: %w", err)
	}

	return oapi.PublishPage200JSONResponse(toOAPIPage(published)), nil
}

// UnpublishPage hides a page by clearing the published pointer.
func (h *Handler) UnpublishPage(
	ctx context.Context,
	request oapi.UnpublishPageRequestObject,
) (oapi.UnpublishPageResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.UnpublishPage401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionPublish) {
		return oapi.UnpublishPage403JSONResponse(
			apiError("forbidden", "the content:publish permission is required"),
		), nil
	}

	hidden, err := h.svc.Unpublish(ctx, actorFor(principal), request.SiteID, request.PageID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.UnpublishPage404JSONResponse(apiError("not_found", "no such site or page")), nil
	case err != nil:
		return nil, fmt.Errorf("unpublishing page: %w", err)
	}

	return oapi.UnpublishPage200JSONResponse(toOAPIPage(hidden)), nil
}

// CreatePagePreview returns a short-lived link to the caller's draft or a
// version.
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

	var versionID *uuid.UUID
	if request.Body != nil && request.Body.VersionId != nil {
		id := *request.Body.VersionId
		versionID = &id
	}

	target, host, err := h.svc.Preview(ctx, actorFor(principal), request.SiteID, request.PageID, versionID)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.CreatePagePreview404JSONResponse(
			apiError("not_found", "no such site, page, draft or version"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("creating page preview: %w", err)
	}

	token, expiresAt := h.signer.Sign(request.SiteID, request.PageID, target.DraftID, target.VersionID)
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
	case errors.Is(err, ErrNotFound):
		return oapi.CreatePage404JSONResponse(apiError("not_found", "no such site")), nil
	case err != nil:
		return nil, fmt.Errorf("creating page: %w", err)
	}

	return nil, nil
}

func (h *Handler) saveDraftError(err error) (oapi.SavePageDraftResponseObject, error) {
	if response, ok := validationResponse(err); ok {
		return oapi.SavePageDraft422JSONResponse(response), nil
	}

	switch {
	case errors.Is(err, ErrInvalidTitle):
		return oapi.SavePageDraft400JSONResponse(
			apiError("invalid_request", "the title is empty or too long"),
		), nil
	case errors.Is(err, ErrDraftConflict):
		return oapi.SavePageDraft409JSONResponse(
			apiError("draft_conflict", "the draft changed; reload and retry"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.SavePageDraft404JSONResponse(
			apiError("not_found", "no such site or page"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("saving page draft: %w", err)
	}

	return nil, nil
}

func (h *Handler) resolveConflictError(err error) (oapi.ResolveDraftConflictResponseObject, error) {
	if response, ok := validationResponse(err); ok {
		return oapi.ResolveDraftConflict422JSONResponse(response), nil
	}

	switch {
	case errors.Is(err, ErrInvalidTitle):
		return oapi.ResolveDraftConflict400JSONResponse(
			apiError("invalid_request", "the title is empty or too long"),
		), nil
	case errors.Is(err, ErrInvalidMessage):
		return oapi.ResolveDraftConflict400JSONResponse(
			apiError("invalid_request", "the message is too long"),
		), nil
	case errors.Is(err, ErrDraftConflict):
		return oapi.ResolveDraftConflict409JSONResponse(
			apiError("draft_conflict", "the draft changed again; reload and retry"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.ResolveDraftConflict404JSONResponse(
			apiError("not_found", "no such site or page"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("resolving draft conflict: %w", err)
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
		return []Block{}
	}

	result := make([]Block, 0, len(*blocks))
	for _, block := range *blocks {
		result = append(result, Block{ID: block.Id, Type: block.Type, Props: block.Props})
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
		Published: page.Published(),
		CreatedAt: page.CreatedAt,
		UpdatedAt: page.UpdatedAt,
	}

	if page.PublishedVersionID != uuid.Nil {
		published := page.PublishedVersionID
		result.PublishedVersionId = &published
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
	if detail.Draft != nil {
		draft := toOAPIDraft(*detail.Draft)
		result.Draft = &draft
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

func toOAPIDraft(draft Draft) oapi.PageDraft {
	result := oapi.PageDraft{
		Id:        draft.ID,
		PageId:    draft.PageID,
		Title:     draft.Title,
		Seo:       oapi.PageSEO{Title: draft.SEO.Title, Description: draft.SEO.Description},
		Blocks:    toOAPIBlocks(draft.Blocks),
		Version:   draft.Version,
		CreatedAt: draft.CreatedAt,
		UpdatedAt: draft.UpdatedAt,
	}

	if draft.AuthorID != uuid.Nil {
		author := draft.AuthorID
		result.AuthorId = &author
	}
	if draft.BaseVersionID != uuid.Nil {
		base := draft.BaseVersionID
		result.BaseVersionId = &base
	}

	return result
}

func toOAPIVersion(version Version) oapi.PageVersion {
	result := oapi.PageVersion{
		Id:        version.ID,
		PageId:    version.PageID,
		Title:     version.Title,
		Seo:       oapi.PageSEO{Title: version.SEO.Title, Description: version.SEO.Description},
		Blocks:    toOAPIBlocks(version.Blocks),
		ActorKind: oapi.PageVersionActorKind(version.ActorKind),
		Message:   version.Message,
		CreatedAt: version.CreatedAt,
	}

	if version.AuthorID != uuid.Nil {
		author := version.AuthorID
		result.AuthorId = &author
	}
	if version.PublishedAt != nil {
		published := *version.PublishedAt
		result.PublishedAt = &published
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
		result = append(result, oapi.Block{Id: block.ID, Type: block.Type, Props: block.Props})
	}

	return result
}

func apiError(code, message string) oapi.Error {
	return oapi.Error{Code: code, Message: message}
}
