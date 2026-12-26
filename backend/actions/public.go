package actions

import (
	"context"
	"uuid"

	"go.laravel.com/db"

	"github.com/igorkrosh/root-cms/backend/support/tenant"
)

// PublicVariable is one value the page's layout renders. Type is "text",
// "textarea", "number", "select", "image", "file" or "array"; an image or file
// carries its public URL in Value and its editor-facing name in Alt, a select
// carries the chosen option value in Value and its label in Alt, and an array
// carries its ordered Items.
type PublicVariable struct {
	Key   string       `json:"key"`
	Label string       `json:"label"`
	Type  string       `json:"type"`
	Value string       `json:"value"`
	Alt   string       `json:"alt"`
	Items []PublicItem `json:"items,omitempty"`
}

// PublicItem is one object of an array variable, with its fields in the order
// the page type declares them.
type PublicItem struct {
	Fields []PublicVariable `json:"fields"`
}

// PublicPage is what the public renderer needs: the site name, the title and
// SEO of the version a published page rolls out, the layout to render through
// and the values of the page type. It never carries draft or hidden content.
type PublicPage struct {
	SiteName  string                    `json:"site_name"`
	Path      string                    `json:"path"`
	Title     string                    `json:"title"`
	SEO       SEO                       `json:"seo"`
	Layout    string                    `json:"layout"`
	Variables []PublicVariable          `json:"variables"`
	Globals   map[string]PublicVariable `json:"globals"`
	Preview   bool                      `json:"preview,omitempty"`
}

type siteVariablesRow struct {
	Variables db.JSON[[]PageTypeVariable] `db:"variables"`
	Values    db.JSON[map[string]any]     `db:"values"`
}

type publicPageRow struct {
	SiteName      string                      `db:"site_name"`
	Path          string                      `db:"path"`
	Title         string                      `db:"title"`
	SEO           db.JSON[SEO]                `db:"seo"`
	Layout        *string                     `db:"layout"`
	TypeVariables db.JSON[[]PageTypeVariable] `db:"type_variables"`
	Variables     db.JSON[map[string]any]     `db:"variables"`
}

// SiteByHost resolves a public host to its site. It runs with only app.host
// set, so the RLS policy exposes the requested domain row and nothing else.
func SiteByHost(ctx context.Context, host string) (Site, error) {
	return tenant.Value(ctx, tenant.Scope{Host: host}, func(ctx context.Context) (Site, error) {
		site, err := db.SelectOne[Site](ctx, `
			SELECT s.id, s.name, s.theme, d.host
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
// layout its type names and the values that layout renders. Draft and hidden
// pages are not visible; the caller answers 404.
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

		return hydratePublicPage(ctx, siteID, row)
	})
}

// PreviewPageByVersion returns one saved version of a page, regardless of the
// page status, so a signed preview link can render it on the site host.
func PreviewPageByVersion(
	ctx context.Context,
	siteID, pageID, versionID uuid.UUID,
) (PublicPage, error) {
	page, err := tenant.Value(ctx, tenant.Scope{SiteID: siteID}, func(ctx context.Context) (PublicPage, error) {
		row, err := db.SelectOne[publicPageRow](ctx, `
			SELECT s.name AS site_name, p.path, v.title, v.seo,
			       tv.layout, COALESCE(tv.variables, '[]'::jsonb) AS type_variables,
			       v.variables
			FROM pages p
			JOIN page_versions v
			  ON v.id = ? AND v.page_id = p.id AND v.site_id = p.site_id
			JOIN sites s ON s.id = p.site_id
			LEFT JOIN page_types t ON t.id = p.type_id AND t.site_id = p.site_id
			LEFT JOIN page_type_versions tv
			  ON tv.id = COALESCE(p.type_version_id, t.active_version_id)
			 AND tv.site_id = p.site_id
			WHERE p.site_id = ? AND p.id = ?`,
			versionID, siteID, pageID)
		if db.IsNotFound(err) {
			return PublicPage{}, ErrPageNotFound
		}
		if err != nil {
			return PublicPage{}, err
		}

		return hydratePublicPage(ctx, siteID, row)
	})
	if err != nil {
		return PublicPage{}, err
	}
	page.Preview = true

	return page, nil
}

func hydratePublicPage(ctx context.Context, siteID uuid.UUID, row publicPageRow) (PublicPage, error) {
	layout := ""
	if row.Layout != nil {
		layout = *row.Layout
	}

	var globalVariables siteVariablesRow
	err := db.SelectOneInto(ctx, &globalVariables, `
		SELECT variables, values FROM site_variables WHERE site_id = ?`, siteID)
	if db.IsNotFound(err) {
		globalVariables = siteVariablesRow{}
	} else if err != nil {
		return PublicPage{}, err
	}

	fileIDs := FileIDs(row.TypeVariables.V, row.Variables.V)
	fileIDs = append(fileIDs, FileIDs(globalVariables.Variables.V, globalVariables.Values.V)...)
	files, err := listFiles(ctx, siteID, fileIDs)
	if err != nil {
		return PublicPage{}, err
	}
	filesByID := make(map[uuid.UUID]File, len(files))
	for _, file := range files {
		filesByID[file.ID] = file
	}

	globals := make(map[string]PublicVariable, len(globalVariables.Variables.V))
	for _, resolved := range ResolvePublicVariables(
		globalVariables.Variables.V, globalVariables.Values.V, filesByID,
	) {
		globals[resolved.Key] = resolved
	}

	return PublicPage{
		SiteName:  row.SiteName,
		Path:      row.Path,
		Title:     row.Title,
		SEO:       row.SEO.V,
		Layout:    layout,
		Variables: ResolvePublicVariables(row.TypeVariables.V, row.Variables.V, filesByID),
		Globals:   globals,
	}, nil
}

// publicVariable turns one stored variable value into its public shape, turning
// file ids into public URLs and expanding array items in field order.
func publicVariable(defined PageTypeVariable, raw any, files map[uuid.UUID]File) PublicVariable {
	out := PublicVariable{
		Key:   defined.Key,
		Label: defined.Label,
		Type:  defined.Type,
	}
	if defined.Type == "array" {
		out.Items = []PublicItem{}
		if defined.Settings == nil {
			return out
		}
		for _, row := range arrayRows(raw) {
			fields := make([]PublicVariable, 0, len(defined.Settings.Fields))
			for _, field := range defined.Settings.Fields {
				value, ok := row[field.Key]
				if !ok {
					value = field.Default
				}
				fields = append(fields, publicVariable(field, value, files))
			}
			out.Items = append(out.Items, PublicItem{Fields: fields})
		}

		return out
	}

	value := scalarValue(raw)
	if defined.Type == "image" || defined.Type == "file" {
		url, name := "", ""
		if id, err := uuid.Parse(value); err == nil {
			if file, ok := files[id]; ok {
				url, name = file.URL(), file.Alt()
			}
		}
		out.Value = url
		out.Alt = name

		return out
	}
	out.Value = value
	if defined.Type == "select" {
		out.Alt = defined.OptionLabel(value)
	}

	return out
}
