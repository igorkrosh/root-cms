package feature_test

import (
	"net/url"
	"testing"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

const internalSecret = "test-internal-secret"

func TestCaddyMayIssueACertificateForASiteDomain(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.PostJSON("/api/v1/sites", map[string]string{
		"name": "Site A",
		"host": "site-a.localhost",
	}).AssertStatus(201)

	for _, domain := range []string{"site-a.localhost", "Site-A.LocalHost."} {
		client.Get("/api/internal/tls/allow?secret=" + internalSecret +
			"&domain=" + url.QueryEscape(domain)).
			AssertStatus(204)
	}
}

func TestCaddyIsDeniedOtherHostsAndBadSecrets(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.PostJSON("/api/v1/sites", map[string]string{
		"name": "Site A",
		"host": "site-a.localhost",
	}).AssertStatus(201)

	cases := []struct {
		name   string
		query  string
		status int
	}{
		{"unknown host", "secret=" + internalSecret + "&domain=not-a-site.localhost", 403},
		{"wrong secret", "secret=wrong&domain=site-a.localhost", 403},
		{"missing secret", "domain=site-a.localhost", 403},
		{"invalid host", "secret=" + internalSecret + "&domain=bad_host!", 400},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			client.Get("/api/internal/tls/allow?" + test.query).
				AssertStatus(test.status)
		})
	}
}
