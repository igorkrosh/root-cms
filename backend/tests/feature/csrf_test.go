package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/igorkrosh/root-cms/backend/tests"
)

// The test client sends Sec-Fetch-Site: same-origin, which skips the CSRF token
// check. Clearing the header stands for a client that sends no such header.
func TestAnExpiredInertiaFormRedirectsBackWithAStatus(t *testing.T) {
	client := tests.New(t)

	client.
		WithoutRedirects().
		WithHeader("Sec-Fetch-Site", "").
		WithHeader("X-Inertia", "true").
		From("/login").
		Post("/login", url.Values{"email": {"admin@example.com"}, "password": {"wrong"}}).
		AssertStatus(http.StatusSeeOther).
		AssertRedirect("/login").
		AssertSessionHas("status", "The page expired. Please try again.")
}

func TestACSRFMismatchOutsideInertiaKeepsTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.
		WithHeader("Sec-Fetch-Site", "").
		Post("/login", url.Values{"email": {"admin@example.com"}, "password": {"wrong"}}).
		AssertStatus(http.StatusForbidden).
		AssertHeader("X-CSRF-Error", "token-mismatch")
}
