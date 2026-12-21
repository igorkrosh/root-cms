package actions

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"uuid"

	"github.com/igorkrosh/root-cms/backend/support/tenant"
)

// SiteVariableSet is the site-wide variable definitions and their current
// values. Revision 0 means the site has never saved any.
type SiteVariableSet struct {
	SiteID    uuid.UUID
	Variables []PageTypeVariable
	Values    map[string]any
	Revision  int64
	UpdatedAt time.Time
}

type siteVariableRow struct {
	SiteID    uuid.UUID
	Variables db.JSON[[]PageTypeVariable]
	Values    db.JSON[map[string]any]
	Revision  int64
	UpdatedAt time.Time
}

// ErrSiteVariablesConflict rejects a save with a stale revision.
var ErrSiteVariablesConflict = errors.New("site variables revision conflict")

// GetSiteVariables returns the current site-wide variables.
func GetSiteVariables(ctx context.Context, viewer Viewer, siteID uuid.UUID) (SiteVariableSet, error) {
	return tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (SiteVariableSet, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return SiteVariableSet{}, err
		}

		return getSiteVariables(ctx, siteID)
	})
}

func getSiteVariables(ctx context.Context, siteID uuid.UUID) (SiteVariableSet, error) {
	row, err := db.SelectOne[siteVariableRow](ctx, `
		SELECT site_id, variables, values, revision, updated_at
		FROM site_variables WHERE site_id = ?`, siteID)
	if db.IsNotFound(err) {
		return SiteVariableSet{
			SiteID:    siteID,
			Variables: []PageTypeVariable{},
			Values:    map[string]any{},
		}, nil
	}
	if err != nil {
		return SiteVariableSet{}, err
	}

	return SiteVariableSet{
		SiteID:    row.SiteID,
		Variables: normalizePageTypeVariables(row.Variables.V),
		Values:    row.Values.V,
		Revision:  row.Revision,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// SaveSiteVariables replaces the definitions and values. A stale revision is
// a conflict; revision 0 inserts the first row for the site.
func SaveSiteVariables(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	variables []PageTypeVariable,
	values map[string]any,
	expectedRevision int64,
) (SiteVariableSet, error) {
	err := tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		clean, err := CleanVariableValues(ctx, siteID, variables, values)
		if err != nil {
			return err
		}
		if err := requireSiteVariableValues(variables, clean); err != nil {
			return err
		}

		if expectedRevision == 0 {
			result, err := db.Exec(ctx, `
				INSERT INTO site_variables
				    (site_id, variables, values, revision, updated_by, actor_kind)
				VALUES (?, ?, ?, 1, ?, ?)
				ON CONFLICT (site_id) DO NOTHING`,
				siteID, db.NewJSON(variables), db.NewJSON(clean), actor.UserID, actor.Kind)
			if err != nil {
				return err
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if affected == 0 {
				return ErrSiteVariablesConflict
			}

			return nil
		}

		result, err := db.Exec(ctx, `
			UPDATE site_variables
			SET variables = ?, values = ?, revision = revision + 1,
			    updated_by = ?, actor_kind = ?, updated_at = now()
			WHERE site_id = ? AND revision = ?`,
			db.NewJSON(variables), db.NewJSON(clean), actor.UserID, actor.Kind,
			siteID, expectedRevision)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrSiteVariablesConflict
		}

		return nil
	})
	if err != nil {
		return SiteVariableSet{}, err
	}

	return GetSiteVariables(ctx, actor.Viewer(), siteID)
}

// requireSiteVariableValues rejects a missing or empty value: global
// variables are filled for the site, so every declared key needs a value.
func requireSiteVariableValues(definitions []PageTypeVariable, values map[string]any) error {
	for _, definition := range definitions {
		raw, ok := values[definition.Key]
		if !ok {
			return &VariableError{Key: definition.Key, Reason: "The value is required."}
		}
		if definition.Type == "array" {
			items, ok := raw.([]map[string]string)
			if !ok || len(items) == 0 {
				return &VariableError{Key: definition.Key, Reason: "The value is required."}
			}
			continue
		}
		text, ok := raw.(string)
		if !ok || strings.TrimSpace(text) == "" {
			return &VariableError{Key: definition.Key, Reason: "The value is required."}
		}
	}

	return nil
}
