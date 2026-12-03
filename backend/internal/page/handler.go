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

// NewHandler binds the handler to the service and the preview signer. The
// signer is optional for handlers that do not create preview links.
func NewHandler(svc *Service, signers ...*preview.Signer) *Handler {
	var signer *preview.Signer
	if len(signers) > 0 {
		signer = signers[0]
	}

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
	if err != nil {
		return h.listPagesError(err)
	}

	return oapi.ListPages200JSONResponse(toOAPIList(pages, total)), nil
}

// CreatePage creates a page and its first draft revision.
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

	blocks := blocksFromOAPI(request.Body.Blocks)

	detail, err := h.svc.Create(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.Body.Path,
		request.Body.Title,
		seoFromOAPI(request.Body.Seo),
		blocks,
	)
	if err != nil {
		return h.createPageError(err)
	}

	return oapi.CreatePage201JSONResponse(toOAPIDetail(detail)), nil
}

// GetPage returns one page with its draft.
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

// DeletePage removes a page and its revisions.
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

// ListPageRevisions returns the revisions of a page, newest first.
func (h *Handler) ListPageRevisions(
	ctx context.Context,
	request oapi.ListPageRevisionsRequestObject,
) (oapi.ListPageRevisionsResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.ListPageRevisions401JSONResponse(apiError("unauthorized", "no session")), nil
	}

	limit, offset := pagination(request.Params.Limit, request.Params.Offset)

	revisions, total, err := h.svc.ListRevisions(
		ctx,
		viewerFor(principal),
		request.SiteID,
		request.PageID,
		limit,
		offset,
	)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.ListPageRevisions404JSONResponse(
			apiError("not_found", "no such site or page"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("listing page revisions: %w", err)
	}

	return oapi.ListPageRevisions200JSONResponse(toOAPIRevisionList(revisions, total)), nil
}

// SavePageRevision inserts a new draft revision.
func (h *Handler) SavePageRevision(
	ctx context.Context,
	request oapi.SavePageRevisionRequestObject,
) (oapi.SavePageRevisionResponseObject, error) {
	principal, ok := httpx.PrincipalFromContext(ctx)
	if !ok {
		return oapi.SavePageRevision401JSONResponse(apiError("unauthorized", "no session")), nil
	}
	if !principal.HasPermission(PermissionWrite) {
		return oapi.SavePageRevision403JSONResponse(
			apiError("forbidden", "the content:write permission is required"),
		), nil
	}
	if request.Body == nil {
		return oapi.SavePageRevision400JSONResponse(
			apiError("invalid_request", "missing body"),
		), nil
	}

	message := ""
	if request.Body.Message != nil {
		message = *request.Body.Message
	}

	revision, err := h.svc.SaveRevision(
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
		return h.saveRevisionError(err)
	}

	return oapi.SavePageRevision201JSONResponse(toOAPIRevision(revision)), nil
}

// PublishPage moves the published pointer to a revision.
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

	var revisionID *uuid.UUID
	if request.Body != nil && request.Body.RevisionId != nil {
		id := *request.Body.RevisionId
		revisionID = &id
	}

	published, err := h.svc.Publish(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		revisionID,
	)
	switch {
	case errors.Is(err, ErrRevisionNotFound):
		return oapi.PublishPage400JSONResponse(
			apiError("invalid_request", "the revision does not belong to this page"),
		), nil
	case errors.Is(err, ErrNothingToPublish):
		return oapi.PublishPage409JSONResponse(
			apiError("nothing_to_publish", "the page has no draft to publish"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.PublishPage404JSONResponse(apiError("not_found", "no such site or page")), nil
	case err != nil:
		return nil, fmt.Errorf("publishing page: %w", err)
	}

	return oapi.PublishPage200JSONResponse(toOAPIPage(published)), nil
}

// CreatePagePreview returns a short-lived link to an unpublished revision.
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

	var revisionID *uuid.UUID
	if request.Body != nil && request.Body.RevisionId != nil {
		id := *request.Body.RevisionId
		revisionID = &id
	}

	revision, host, err := h.svc.Preview(
		ctx,
		actorFor(principal),
		request.SiteID,
		request.PageID,
		revisionID,
	)
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.CreatePagePreview404JSONResponse(
			apiError("not_found", "no such site, page or revision"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("creating page preview: %w", err)
	}

	token, expiresAt := h.signer.Sign(request.SiteID, request.PageID, revision.ID)
	path := "/_preview/" + token

	return oapi.CreatePagePreview200JSONResponse(oapi.PreviewLink{
		Url:       "https://" + host + path,
		Path:      path,
		ExpiresAt: expiresAt,
	}), nil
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

func (h *Handler) listPagesError(err error) (oapi.ListPagesResponseObject, error) {
	switch {
	case errors.Is(err, ErrNotFound):
		return oapi.ListPages404JSONResponse(apiError("not_found", "no such site")), nil
	case err != nil:
		return nil, fmt.Errorf("listing pages: %w", err)
	}

	return nil, nil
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

func (h *Handler) saveRevisionError(err error) (oapi.SavePageRevisionResponseObject, error) {
	if response, ok := validationResponse(err); ok {
		return oapi.SavePageRevision422JSONResponse(response), nil
	}

	switch {
	case errors.Is(err, ErrInvalidTitle):
		return oapi.SavePageRevision400JSONResponse(
			apiError("invalid_request", "the title is empty or too long"),
		), nil
	case errors.Is(err, ErrInvalidMessage):
		return oapi.SavePageRevision400JSONResponse(
			apiError("invalid_request", "the revision message is too long"),
		), nil
	case errors.Is(err, ErrNotFound):
		return oapi.SavePageRevision404JSONResponse(
			apiError("not_found", "no such site or page"),
		), nil
	case err != nil:
		return nil, fmt.Errorf("saving page revision: %w", err)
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
		Id:              page.ID,
		Path:            page.Path,
		Title:           page.Title,
		DraftRevisionId: page.DraftRevisionID,
		Published:       page.Published(),
		CreatedAt:       page.CreatedAt,
		UpdatedAt:       page.UpdatedAt,
	}

	if page.PublishedRevisionID != uuid.Nil {
		published := page.PublishedRevisionID
		result.PublishedRevisionId = &published
	}
	if page.AuthorID != uuid.Nil && page.AuthorEmail != "" {
		result.Author = &oapi.User{Id: page.AuthorID, Email: page.AuthorEmail}
	}

	return result
}

func toOAPIDetail(detail PageDetail) oapi.PageDetail {
	return oapi.PageDetail{
		Page:  toOAPIPage(detail.Page),
		Draft: toOAPIRevision(detail.Draft),
	}
}

func toOAPIList(pages []Page, total int64) oapi.PageList {
	items := make([]oapi.Page, 0, len(pages))
	for _, page := range pages {
		items = append(items, toOAPIPage(page))
	}

	return oapi.PageList{Items: items, Total: int(total)}
}

func toOAPIRevision(revision Revision) oapi.PageRevision {
	result := oapi.PageRevision{
		Id:        revision.ID,
		PageId:    revision.PageID,
		Title:     revision.Title,
		Seo:       oapi.PageSEO{Title: revision.SEO.Title, Description: revision.SEO.Description},
		Blocks:    toOAPIBlocks(revision.Blocks),
		ActorKind: oapi.PageRevisionActorKind(revision.ActorKind),
		Message:   revision.Message,
		CreatedAt: revision.CreatedAt,
	}

	if revision.AuthorID != uuid.Nil {
		author := revision.AuthorID
		result.AuthorId = &author
	}

	return result
}

func toOAPIRevisionList(revisions []Revision, total int64) oapi.PageRevisionList {
	items := make([]oapi.PageRevision, 0, len(revisions))
	for _, revision := range revisions {
		items = append(items, toOAPIRevision(revision))
	}

	return oapi.PageRevisionList{Items: items, Total: int(total)}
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
