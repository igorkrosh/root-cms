package actions

import (
	"context"
	"uuid"

	"go.laravel.com/db"

	"app/support/tenant"
)

// PublicPage is what the public renderer needs: the site name and the title and
// SEO of the version a published page rolls out. It never carries draft or
// hidden content.
type PublicPage struct {
	SiteName string `json:"site_name"`
	Path     string `json:"path"`
	Title    string `json:"title"`
	SEO      SEO    `json:"seo"`
}

type publicPageRow struct {
	SiteName string       `db:"site_name"`
	Path     string       `db:"path"`
	Title    string       `db:"title"`
	SEO      db.JSON[SEO] `db:"seo"`
}

// SiteByHost resolves a public host to its site. It runs with only app.host
// set, so the RLS policy exposes the requested domain row and nothing else.
func SiteByHost(ctx context.Context, host string) (Site, error) {
	return tenant.Value(ctx, tenant.Scope{Host: host}, func(ctx context.Context) (Site, error) {
		site, err := db.SelectOne[Site](ctx, `
			SELECT s.id, s.name, d.host
			FROM sites s
			JOIN site_domains d ON d.site_id = s.id
			WHERE d.host = ?`, host)
		if db.IsNotFound(err) {
			return Site{}, ErrSiteNotFound
		}

		return site, err
	})
}

// PublishedPageByPath returns the version a published page rolls out. Draft and
// hidden pages are not visible; the caller answers 404.
func PublishedPageByPath(ctx context.Context, siteID uuid.UUID, path string) (PublicPage, error) {
	return tenant.Value(ctx, tenant.Scope{SiteID: siteID}, func(ctx context.Context) (PublicPage, error) {
		row, err := db.SelectOne[publicPageRow](ctx, `
			SELECT s.name AS site_name, p.path, v.title, v.seo
			FROM pages p
			JOIN page_versions v ON v.id = p.published_version_id
			JOIN sites s ON s.id = p.site_id
			WHERE p.site_id = ? AND p.path = ? AND p.status = 'published'`,
			siteID, path)
		if db.IsNotFound(err) {
			return PublicPage{}, ErrPageNotFound
		}
		if err != nil {
			return PublicPage{}, err
		}

		return PublicPage{
			SiteName: row.SiteName,
			Path:     row.Path,
			Title:    row.Title,
			SEO:      row.SEO.V,
		}, nil
	})
}
