package bootstrap

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// apiError is the error body of api/openapi.yaml.
type apiError struct {
	Code     string       `json:"code"`
	Message  string       `json:"message"`
	Pointer  string       `json:"pointer,omitempty"`
	Problems []apiProblem `json:"problems,omitempty"`
}

// apiProblem is one validation failure of an API error.
type apiProblem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Pointer string `json:"pointer"`
}

// renderError sends the panel back to its form when the CSRF token no longer
// matches, and hands every other error to renderAPIError. Matching the error
// rather than the status keeps an authorization 403 on the framework's page.
func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		return web.Back().
			WithStatus(http.StatusSeeOther).
			With("status", "The page expired. Please try again.")
	}

	return renderAPIError(r, err)
}

// renderAPIError keeps every /api error on the contract: framework errors such
// as auth.Authenticate, the 404 fallback and ParseInput carry only a message.
// Web and Inertia errors keep the framework's rendering.
func renderAPIError(r *web.Request, err error) *web.Response {
	if r.URL.Path != "/api" && !strings.HasPrefix(r.URL.Path, "/api/") {
		return nil
	}

	status := web.StatusOf(err)
	body := apiError{
		Code:    apiErrorCode(status),
		Message: web.PublicMessage(r, err),
	}

	if input, ok := errors.AsType[*web.InputError](err); ok {
		body.Problems = make([]apiProblem, 0, len(input.Fields))
		for _, field := range input.Fields {
			pointer := jsonPointer(field.Field)
			for _, message := range field.Messages {
				body.Problems = append(body.Problems, apiProblem{
					Code:    "invalid",
					Message: message,
					Pointer: pointer,
				})
			}
		}
	}

	return web.JSON(body).WithStatus(status).WithHeader("Cache-Control", "no-store")
}

// apiErrorCode is the stable code agents switch on; the OpenAPI documents the
// body, not each code, so keep these names stable.
func apiErrorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "invalid_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusMethodNotAllowed:
		return "method_not_allowed"
	case http.StatusConflict:
		return "conflict"
	case http.StatusGone:
		return "gone"
	case http.StatusRequestEntityTooLarge:
		return "payload_too_large"
	case http.StatusUnprocessableEntity:
		return "validation_failed"
	case http.StatusTooManyRequests:
		return "too_many_attempts"
	case http.StatusInternalServerError:
		return "server_error"
	case http.StatusServiceUnavailable:
		return "service_unavailable"
	default:
		return "http_error"
	}
}

// jsonPointer turns a validation field path such as "blocks.2.props.heading"
// into a JSON Pointer such as "/blocks/2/props/heading".
func jsonPointer(field string) string {
	parts := strings.Split(field, ".")
	for i, part := range parts {
		part = strings.ReplaceAll(part, "~", "~0")
		parts[i] = strings.ReplaceAll(part, "/", "~1")
	}

	return "/" + strings.Join(parts, "/")
}
