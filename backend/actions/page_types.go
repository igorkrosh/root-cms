package actions

import (
	"context"
	"errors"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/db"

	"app/support/tenant"
)

// PageTypeVariable is one text field a page type asks the editor to fill.
type PageTypeVariable struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

// PageType is the site-scoped structure of a page: the code layout it renders
// through and the text variables its versions fill.
type PageType struct {
	ID        uuid.UUID
	SiteID    uuid.UUID
	Name      string
	Layout    string
	Variables []PageTypeVariable
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ErrPageTypeNotFound answers 404 for an unknown type of the site.
var ErrPageTypeNotFound = errors.New("page type not found")

// ErrPageTypeNameTaken rejects a name already used in the site.
var ErrPageTypeNameTaken = errors.New("page type name already exists")

// ErrPageTypeInUse refuses to delete a type a page pins.
var ErrPageTypeInUse = errors.New("the page type is used by pages")

type pageTypeRow struct {
	ID        uuid.UUID
	SiteID    uuid.UUID
	Name      string
	Layout    string
	Variables db.JSON[[]PageTypeVariable]
	CreatedAt time.Time
	UpdatedAt time.Time
}

type pageTypeList struct {
	Items []PageType
	Total int64
}

// ListPageTypes returns one page of the site's types by name, and the total.
func ListPageTypes(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	limit, offset int,
) ([]PageType, int64, error) {
	limit, offset = pageBounds(limit, offset)

	result, err := tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (pageTypeList, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return pageTypeList{}, err
		}

		rows, err := db.Select[pageTypeRow](ctx, `
			SELECT id, site_id, name, layout, variables, created_at, updated_at
			FROM page_types
			WHERE site_id = ?
			ORDER BY lower(name), id
			LIMIT ? OFFSET ?`, siteID, limit, offset)
		if err != nil {
			return pageTypeList{}, err
		}

		total, err := db.SelectOne[int64](ctx,
			`SELECT count(*) FROM page_types WHERE site_id = ?`, siteID)
		if err != nil {
			return pageTypeList{}, err
		}

		types := make([]PageType, 0, len(rows))
		for _, row := range rows {
			types = append(types, pageTypeFromRow(row))
		}

		return pageTypeList{Items: types, Total: total}, nil
	})
	if err != nil {
		return nil, 0, err
	}

	return result.Items, result.Total, nil
}

// GetPageType returns one type of the site.
func GetPageType(ctx context.Context, viewer Viewer, siteID, typeID uuid.UUID) (PageType, error) {
	return tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (PageType, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return PageType{}, err
		}

		return getPageType(ctx, siteID, typeID)
	})
}

// CreatePageType writes a new type.
func CreatePageType(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	name, layout string,
	variables []PageTypeVariable,
) (PageType, error) {
	name = strings.TrimSpace(name)
	layout = strings.TrimSpace(layout)

	typeID := uuid.NewV7()
	err := tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		if _, err := db.Exec(ctx, `
			INSERT INTO page_types (id, site_id, name, layout, variables)
			VALUES (?, ?, ?, ?, ?)`,
			typeID, siteID, name, layout, db.NewJSON(variables)); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrPageTypeNameTaken
			}

			return err
		}

		return nil
	})
	if err != nil {
		return PageType{}, err
	}

	return GetPageType(ctx, actor.Viewer(), siteID, typeID)
}

// UpdatePageType replaces the name, layout and variables of a type.
func UpdatePageType(
	ctx context.Context,
	actor Actor,
	siteID, typeID uuid.UUID,
	name, layout string,
	variables []PageTypeVariable,
) (PageType, error) {
	name = strings.TrimSpace(name)
	layout = strings.TrimSpace(layout)

	err := tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		result, err := db.Exec(ctx, `
			UPDATE page_types
			SET name = ?, layout = ?, variables = ?, updated_at = now()
			WHERE id = ? AND site_id = ?`,
			name, layout, db.NewJSON(variables), typeID, siteID)
		if err != nil {
			if db.IsUniqueViolation(err) {
				return ErrPageTypeNameTaken
			}

			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrPageTypeNotFound
		}

		return nil
	})
	if err != nil {
		return PageType{}, err
	}

	return GetPageType(ctx, actor.Viewer(), siteID, typeID)
}

// DeletePageType removes a type no page pins.
func DeletePageType(ctx context.Context, actor Actor, siteID, typeID uuid.UUID) error {
	return tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		var pinned uuid.UUID
		err := db.SelectOneInto(ctx, &pinned,
			`SELECT id FROM pages WHERE type_id = ? AND site_id = ? LIMIT 1`, typeID, siteID)
		if err == nil {
			return ErrPageTypeInUse
		}
		if !db.IsNotFound(err) {
			return err
		}

		result, err := db.Exec(ctx,
			`DELETE FROM page_types WHERE id = ? AND site_id = ?`, typeID, siteID)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrPageTypeNotFound
		}

		return nil
	})
}

func getPageType(ctx context.Context, siteID, typeID uuid.UUID) (PageType, error) {
	row, err := db.SelectOne[pageTypeRow](ctx, `
		SELECT id, site_id, name, layout, variables, created_at, updated_at
		FROM page_types
		WHERE id = ? AND site_id = ?`, typeID, siteID)
	if db.IsNotFound(err) {
		return PageType{}, ErrPageTypeNotFound
	}
	if err != nil {
		return PageType{}, err
	}

	return pageTypeFromRow(row), nil
}

func pageTypeFromRow(row pageTypeRow) PageType {
	variables := row.Variables.V
	if variables == nil {
		variables = []PageTypeVariable{}
	}
	for index := range variables {
		if variables[index].Type == "" {
			variables[index].Type = "text"
		}
	}

	return PageType{
		ID:        row.ID,
		SiteID:    row.SiteID,
		Name:      row.Name,
		Layout:    row.Layout,
		Variables: variables,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
