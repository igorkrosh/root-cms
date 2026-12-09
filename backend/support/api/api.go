// Package api holds the two-face helpers shared by the panel handlers: the
// JSON error body of api/openapi.yaml and the check that tells an agent API
// request from an Inertia visit.
package api

import (
	"net/http"

	"go.laravel.com/web"
)

// Error is the error body of api/openapi.yaml.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Fail answers a JSON error with the contract's body. The web face never uses
// it: a form gets a validation error or an Inertia error page instead.
func Fail(status int, code, message string) *web.Response {
	return web.JSON(Error{Code: code, Message: message}).WithStatus(status)
}

// Face reports whether the request belongs to the agent API. Inertia visits
// accept application/json too and would otherwise look like API clients; they
// carry X-Inertia, which the framework itself checks for the same reason.
func Face(r *web.Request) bool {
	return r.ExpectsJSON() && r.Header.Get("X-Inertia") == ""
}

// NotFound answers the contract's 404 on the API face and a plain 404 on the
// web face.
func NotFound(r *web.Request, message string) *web.Response {
	if Face(r) {
		return Fail(http.StatusNotFound, "not_found", message)
	}

	return web.Abort(http.StatusNotFound)
}
