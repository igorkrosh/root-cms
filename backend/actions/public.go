package actions

import (
	"context"
	"uuid"

	"go.laravel.com/db"

	"app/support/tenant"
)

// PublicVariable is one value the page's layout renders. Type is "text",
// "number", "image" or "file"; an image or file carries its public URL in
// Value and its editor-facing name in Alt.
type PublicVariable struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
	Value string `json:"value"`
	Alt   string `json:"alt"`
}

// PublicPage is what the public renderer needs: the site name, the title and
// SEO of the version a published page rolls out, the layout to render through
// and the text values of the page type. It never carries draft or hidden
// content.
type PublicPage struct {
	SiteName  string           `json:"site_name"`
	Path      string           `json:"path"`
	Title     string           `json:"title"`
	SEO       SEO              `json:"seo"`
	Layout    string           `json:"layout"`
	Variables []PublicVariable `json:"variables"`
}

type publicPageRow struct {
	SiteName      string                      `db:"site_name"`
	Path          string                      `db:"path"`
	Title         string                      `db:"title"`
	SEO           db.JSON[SEO]                `db:"seo"`
	Layout        *string                     `db:"layout"`
	TypeVariables db.JSON[[]PageTypeVariable] `db:"type_variables"`
	Variables     db.JSON[map[string]string]  `db:"variables"`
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

// PublishedPageByPath returns the version a published page rolls out, the
// layout its type names and the text values that layout renders. Draft and
// hidden pages are not visible; the caller answers 404.
func PublishedPageByPath(ctx context.Context, siteID uuid.UUID, path string) (PublicPage, error) {
	return tenant.Value(ctx, tenant.Scope{SiteID: siteID}, func(ctx context.Context) (PublicPage, error) {
		row, err := db.SelectOne[publicPageRow](ctx, `
			SELECT s.name AS site_name, p.path, v.title, v.seo,
			       tv.layout, COALESCE(tv.variables, '[]'::jsonb) AS type_variables,
			       v.variables
			FROM pages p
			JOIN page_versions v ON v.id = p.published_version_id
			JOIN sites s ON s.id = p.site_id
			LEFT JOIN page_types t ON t.id = p.type_id AND t.site_id = p.site_id
			LEFT JOIN page_type_versions tv
			  ON tv.id = COALESCE(p.type_version_id, t.active_version_id)
			 AND tv.site_id = p.site_id
			WHERE p.site_id = ? AND p.path = ? AND p.status = 'published'`,
			siteID, path)
		if db.IsNotFound(err) {
			return PublicPage{}, ErrPageNotFound
		}
		if err != nil {
			return PublicPage{}, err
		}

		layout := ""
		if row.Layout != nil {
			layout = *row.Layout
		}

		fileIDs := make([]uuid.UUID, 0)
		for _, defined := range row.TypeVariables.V {
			if defined.Type != "image" && defined.Type != "file" {
				continue
			}
			value, ok := row.Variables.V[defined.Key]
			if !ok {
				value = defined.Default
			}
			if id, err := uuid.Parse(value); err == nil {
				fileIDs = append(fileIDs, id)
			}
		}
		files, err := listFiles(ctx, siteID, fileIDs)
		if err != nil {
			return PublicPage{}, err
		}
		filesByID := make(map[uuid.UUID]File, len(files))
		for _, file := range files {
			filesByID[file.ID] = file
		}

		variables := make([]PublicVariable, 0, len(row.TypeVariables.V))
		for _, defined := range row.TypeVariables.V {
			value, ok := row.Variables.V[defined.Key]
			if !ok {
				value = defined.Default
			}
			alt := ""
			if defined.Type == "image" || defined.Type == "file" {
				url, fileName := "", ""
				if id, err := uuid.Parse(value); err == nil {
					if file, ok := filesByID[id]; ok {
						url, fileName = file.URL(), file.Alt()
					}
				}
				value, alt = url, fileName
			}
			variables = append(variables, PublicVariable{
				Key:   defined.Key,
				Label: defined.Label,
				Type:  defined.Type,
				Value: value,
				Alt:   alt,
			})
		}

		return PublicPage{
			SiteName:  row.SiteName,
			Path:      row.Path,
			Title:     row.Title,
			SEO:       row.SEO.V,
			Layout:    layout,
			Variables: variables,
		}, nil
	})
}
