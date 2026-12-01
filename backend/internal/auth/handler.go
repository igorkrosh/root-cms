package auth

import (
	"context"
	"errors"

	"root-cms/internal/shared/oapi"
)

// Handler implements the auth endpoints of the generated contract.
type Handler struct {
	svc *Service
}

// NewHandler binds the handler to the service.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

var _ oapi.StrictServerInterface = (*Handler)(nil)

// LoginAdmin verifies credentials and sets the session cookie.
func (h *Handler) LoginAdmin(
	ctx context.Context,
	request oapi.LoginAdminRequestObject,
) (oapi.LoginAdminResponseObject, error) {
	if request.Body == nil {
		return oapi.LoginAdmin400JSONResponse{
			Code:    "invalid_request",
			Message: "missing request body",
		}, nil
	}

	session, token, err := h.svc.Login(
		ctx,
		string(request.Body.Email),
		request.Body.Password,
		ClientIP(ctx),
		UserAgent(ctx),
	)
	switch {
	case errors.Is(err, ErrInvalidRequest):
		return oapi.LoginAdmin400JSONResponse{
			Code:    "invalid_request",
			Message: "email and password are required",
		}, nil
	case errors.Is(err, ErrInvalidCredentials):
		return oapi.LoginAdmin401JSONResponse{
			Code:    "invalid_credentials",
			Message: "wrong email or password",
		}, nil
	case errors.Is(err, ErrNoAccess):
		return oapi.LoginAdmin403JSONResponse{
			Code:    "no_access",
			Message: "this account cannot enter the admin panel",
		}, nil
	case errors.Is(err, ErrRateLimited):
		retryAfter := int(h.svc.RetryAfter().Seconds())
		return oapi.LoginAdmin429JSONResponse{
			Body: oapi.Error{
				Code:    "too_many_attempts",
				Message: "too many attempts, try again later",
			},
			Headers: oapi.LoginAdmin429ResponseHeaders{RetryAfter: &retryAfter},
		}, nil
	case err != nil:
		return nil, err
	}

	cookie := Cookie(token, h.svc.SessionTTL())
	noStore := "no-store"

	return oapi.LoginAdmin200JSONResponse{
		Body: toOAPI(session),
		Headers: oapi.LoginAdmin200ResponseHeaders{
			SetCookie:    &cookie,
			CacheControl: &noStore,
		},
	}, nil
}

// LogoutAdmin clears the session and the cookie; it is idempotent.
func (h *Handler) LogoutAdmin(
	ctx context.Context,
	_ oapi.LogoutAdminRequestObject,
) (oapi.LogoutAdminResponseObject, error) {
	if err := h.svc.Logout(ctx, Token(ctx)); err != nil {
		return nil, err
	}

	cookie := ClearCookie()

	return oapi.LogoutAdmin204Response{
		Headers: oapi.LogoutAdmin204ResponseHeaders{SetCookie: &cookie},
	}, nil
}

// GetSession reports the current user and permissions.
func (h *Handler) GetSession(
	ctx context.Context,
	_ oapi.GetSessionRequestObject,
) (oapi.GetSessionResponseObject, error) {
	session, ok := SessionFromContext(ctx)
	if !ok {
		return oapi.GetSession401JSONResponse{
			Code:    "unauthorized",
			Message: "no session",
		}, nil
	}

	noStore := "no-store"

	return oapi.GetSession200JSONResponse{
		Body:    toOAPI(session),
		Headers: oapi.GetSession200ResponseHeaders{CacheControl: &noStore},
	}, nil
}

func toOAPI(session Session) oapi.Session {
	permissions := session.Permissions
	if permissions == nil {
		permissions = []string{}
	}

	return oapi.Session{
		User:        oapi.User{Id: session.User.ID, Email: session.User.Email},
		Permissions: permissions,
	}
}
