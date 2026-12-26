package actions

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"github.com/igorkrosh/root-cms/backend/support/tenant"
)

var extensionPattern = regexp.MustCompile(`^[a-z0-9]+$`)

const (
	// DefaultArrayMaxItems is the item cap when an array variable sets none.
	DefaultArrayMaxItems = 100
	// MaxArrayItems is the highest cap an array variable may set.
	MaxArrayItems = 1000
	// MaxArrayFields is the number of fields one array element may declare.
	MaxArrayFields = 50
)

// PageTypeVariable is one field a page type asks the editor to fill. Type is
// "text", "textarea", "number", "select", "image", "file" or "array"; Settings
// holds the kind's options and is nil for text and image. Default is optional:
// a page version without a value for the key renders it.
type PageTypeVariable struct {
	Key      string            `json:"key"`
	Label    string            `json:"label"`
	Type     string            `json:"type"`
	Default  string            `json:"default"`
	Group    string            `json:"group"`
	Settings *VariableSettings `json:"settings"`
}

// VariableOption is one choice of a select variable: Value is stored in the
// version and compared by layouts, Label is what editors and visitors see.
type VariableOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// VariableSettings are the options of a number, select, file or array
// variable: numeric bounds and step for a number, choices for a select,
// allowed extensions for a file, the item fields and item cap for an array. An
// empty extension list accepts any safe file.
type VariableSettings struct {
	Min        *numeric.Decimal   `json:"min"`
	Max        *numeric.Decimal   `json:"max"`
	Step       *numeric.Decimal   `json:"step"`
	Options    []VariableOption   `json:"options,omitempty"`
	Extensions []string           `json:"extensions,omitempty"`
	MaxItems   *int               `json:"maxItems,omitempty"`
	Fields     []PageTypeVariable `json:"fields,omitempty"`
}

// ArrayMaxItems returns the item cap of an array variable.
func (s *VariableSettings) ArrayMaxItems() int {
	if s != nil && s.MaxItems != nil {
		return *s.MaxItems
	}

	return DefaultArrayMaxItems
}

// scalarValue reads a stored string variable value; other JSON kinds are empty.
func scalarValue(raw any) string {
	if value, ok := raw.(string); ok {
		return value
	}

	return ""
}

// arrayRows reads a stored array variable value as a list of objects.
func arrayRows(raw any) []map[string]any {
	items, ok := raw.([]any)
	if !ok {
		return []map[string]any{}
	}
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		rows = append(rows, row)
	}

	return rows
}

// FileIDs collects the unique file ids referenced by image, file and array
// variables in a version.
func FileIDs(variables []PageTypeVariable, values map[string]any) []uuid.UUID {
	ids := []uuid.UUID{}
	seen := map[uuid.UUID]struct{}{}
	add := func(raw any) {
		id, err := uuid.Parse(scalarValue(raw))
		if err != nil {
			return
		}
		if _, duplicate := seen[id]; duplicate {
			return
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	for _, variable := range variables {
		raw, ok := values[variable.Key]
		if !ok {
			raw = variable.Default
		}
		switch variable.Type {
		case "image", "file":
			add(raw)
		case "array":
			if variable.Settings == nil {
				continue
			}
			for _, item := range arrayRows(raw) {
				for _, field := range variable.Settings.Fields {
					if field.Type != "image" && field.Type != "file" {
						continue
					}
					value, ok := item[field.Key]
					if !ok {
						value = field.Default
					}
					add(value)
				}
			}
		}
	}

	return ids
}

// NormalizeFileExtensions trims, lower-cases and validates the accepted
// extensions of a file variable. Active content types cannot be accepted.
func NormalizeFileExtensions(values []string) ([]string, string) {
	normalized := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		extension := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(value)), ".")
		if extension == "" {
			continue
		}
		if len(extension) > 16 || !extensionPattern.MatchString(extension) {
			return nil, "File extensions use a-z and 0-9."
		}
		if extension == "svg" || isActiveContent("", extension) {
			return nil, "The extension " + extension + " is not allowed."
		}
		if _, duplicate := seen[extension]; duplicate {
			continue
		}
		seen[extension] = struct{}{}
		normalized = append(normalized, extension)
	}
	if len(normalized) > 50 {
		return nil, "A file variable accepts at most 50 extensions."
	}

	return normalized, ""
}

// AcceptsFile reports whether a stored file satisfies the variable's kind and
// allowed extensions.
func (v PageTypeVariable) AcceptsFile(file File) bool {
	if v.Type == "image" {
		return strings.HasPrefix(file.ContentType, "image/")
	}
	if strings.EqualFold(file.Extension(), "svg") || isActiveContent(file.ContentType, file.Extension()) {
		return false
	}
	if v.Settings == nil || len(v.Settings.Extensions) == 0 {
		return true
	}

	return slices.Contains(v.Settings.Extensions, file.Extension())
}

// OptionLabel returns the label of the select option with the given value.
func (v PageTypeVariable) OptionLabel(value string) string {
	if v.Settings == nil {
		return ""
	}
	for _, option := range v.Settings.Options {
		if option.Value == value {
			return option.Label
		}
	}

	return ""
}

// NormalizeValue validates a value against the variable and returns its
// canonical text, or a reason when the value is invalid. An empty value is
// always valid.
func (v PageTypeVariable) NormalizeValue(value string) (string, string) {
	switch v.Type {
	case "number":
		return normalizeNumberValue(v.Settings, value)
	case "select":
		if value == "" {
			return "", ""
		}
		if v.OptionLabel(value) == "" {
			return "", "Choose one of the options."
		}

		return value, ""
	case "image":
		if value == "" {
			return "", ""
		}
		id, err := uuid.Parse(value)
		if err != nil {
			return "", "Choose an image."
		}

		return id.String(), ""
	case "file":
		if value == "" {
			return "", ""
		}
		id, err := uuid.Parse(value)
		if err != nil {
			return "", "Choose a file."
		}

		return id.String(), ""
	}
	if utf8.RuneCountInString(value) > maxVariableLength {
		return "", "The value is too long."
	}

	return value, ""
}

func normalizeNumberValue(settings *VariableSettings, value string) (string, string) {
	if value == "" {
		return "", ""
	}
	number, err := numeric.Parse(value)
	if err != nil {
		return "", "Enter a number."
	}

	step := numeric.FromInt(1)
	if settings != nil {
		if settings.Min != nil && number.Cmp(*settings.Min) < 0 {
			return "", "The value is below the minimum."
		}
		if settings.Max != nil && number.Cmp(*settings.Max) > 0 {
			return "", "The value is above the maximum."
		}
		if settings.Step != nil {
			step = *settings.Step
		}
	}
	if step.Sign() <= 0 {
		return "", "The step must be greater than zero."
	}
	// The grid starts at zero: a value is allowed when it is a whole number of
	// steps away from it.
	quotient := number.Div(step, 0)
	if !quotient.Mul(step).Equal(number) {
		return "", "The value must be a multiple of " + step.String() + "."
	}

	return number.String(), ""
}

// PageType is the site-scoped identity of a page shape. Layout and Variables
// mirror its active version, which pages follow unless they pin another.
type PageType struct {
	ID              uuid.UUID
	SiteID          uuid.UUID
	Name            string
	ActiveVersionID uuid.UUID
	Layout          string
	Variables       []PageTypeVariable
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// PageTypeVersion is one editable structure of a page type: the code layout
// its pages render through and the text variables its versions fill.
type PageTypeVersion struct {
	ID        uuid.UUID
	SiteID    uuid.UUID
	TypeID    uuid.UUID
	Name      string
	Comment   string
	Layout    string
	Variables []PageTypeVariable
	Revision  int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

var (
	// ErrPageTypeNotFound answers 404 for an unknown type of the site.
	ErrPageTypeNotFound = errors.New("page type not found")
	// ErrPageTypeNameTaken rejects a name already used in the site.
	ErrPageTypeNameTaken = errors.New("page type name already exists")
	// ErrPageTypeInUse refuses to delete a type a page pins.
	ErrPageTypeInUse = errors.New("the page type is used by pages")
	// ErrPageTypeVersionNotFound answers 404 for an unknown version of a type.
	ErrPageTypeVersionNotFound = errors.New("page type version not found")
	// ErrPageTypeVersionConflict rejects a save with a stale revision.
	ErrPageTypeVersionConflict = errors.New("page type version revision conflict")
	// ErrPageTypeVersionActive refuses to delete the active version.
	ErrPageTypeVersionActive = errors.New("the page type version is active")
	// ErrPageTypeVersionInUse refuses to delete a version a page pins.
	ErrPageTypeVersionInUse = errors.New("a page pins the page type version")
)

type pageTypeRow struct {
	ID              uuid.UUID
	SiteID          uuid.UUID
	Name            string
	ActiveVersionID uuid.UUID
	Layout          string
	Variables       db.JSON[[]PageTypeVariable]
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type pageTypeVersionRow struct {
	ID        uuid.UUID
	SiteID    uuid.UUID
	TypeID    uuid.UUID
	Name      string
	Comment   string
	Layout    string
	Variables db.JSON[[]PageTypeVariable]
	Revision  int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type pageTypeList struct {
	Items []PageType
	Total int64
}

type pageTypeVersionList struct {
	Items []PageTypeVersion
	Total int64
}

// ListPageTypes returns one page of the site's types by name, and the total.
// Each type carries the layout and variables of its active version.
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
			SELECT t.id, t.site_id, t.name, t.active_version_id,
			       v.layout, v.variables, t.created_at, t.updated_at
			FROM page_types t
			JOIN page_type_versions v
			  ON v.id = t.active_version_id AND v.site_id = t.site_id
			WHERE t.site_id = ?
			ORDER BY lower(t.name), t.id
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

// CreatePageType writes a new type and its first version, which becomes active.
func CreatePageType(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	name, layout string,
	variables []PageTypeVariable,
) (PageType, error) {
	name = strings.TrimSpace(name)
	layout = strings.TrimSpace(layout)

	typeID, versionID := uuid.NewV7(), uuid.NewV7()
	err := tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		if _, err := db.Exec(ctx, `
			INSERT INTO page_types (id, site_id, name, active_version_id)
			VALUES (?, ?, ?, ?)`, typeID, siteID, name, versionID); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrPageTypeNameTaken
			}

			return err
		}

		if _, err := db.Exec(ctx, `
			INSERT INTO page_type_versions (id, site_id, type_id, name, layout, variables)
			VALUES (?, ?, ?, ?, ?, ?)`,
			versionID, siteID, typeID, "Initial version", layout, db.NewJSON(variables)); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return PageType{}, err
	}

	return GetPageType(ctx, actor.Viewer(), siteID, typeID)
}

// UpdatePageType renames a type and saves its active version in place, so the
// change reaches every page that follows the active version.
func UpdatePageType(
	ctx context.Context,
	actor Actor,
	siteID, typeID uuid.UUID,
	name string,
	versionName, comment *string,
	layout string,
	variables []PageTypeVariable,
	expectedRevision int64,
) (PageType, error) {
	name = strings.TrimSpace(name)
	layout = strings.TrimSpace(layout)

	var versionNameArg any
	if versionName != nil {
		normalized, err := normalizeVersionName(*versionName)
		if err != nil {
			return PageType{}, err
		}
		versionNameArg = normalized
	}
	var commentArg any
	if comment != nil {
		normalized, err := normalizeComment(*comment)
		if err != nil {
			return PageType{}, err
		}
		commentArg = normalized
	}
	if expectedRevision < 1 {
		return PageType{}, ErrPageTypeVersionConflict
	}

	err := tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		result, err := db.Exec(ctx, `
			UPDATE page_types
			SET name = ?, updated_at = now()
			WHERE id = ? AND site_id = ?`, name, typeID, siteID)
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

		result, err = db.Exec(ctx, `
			UPDATE page_type_versions
			SET name = COALESCE(?, name), comment = COALESCE(?, comment),
			    layout = ?, variables = ?,
			    revision = revision + 1, updated_at = now()
			WHERE id = (SELECT active_version_id FROM page_types WHERE id = ? AND site_id = ?)
			  AND site_id = ? AND revision = ?`,
			versionNameArg, commentArg, layout, db.NewJSON(variables),
			typeID, siteID, siteID, expectedRevision)
		if err != nil {
			return err
		}
		affected, err = result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrPageTypeVersionConflict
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

// ListPageTypeVersions returns one page of a type's versions, most recently
// updated first, and the total.
func ListPageTypeVersions(
	ctx context.Context,
	viewer Viewer,
	siteID, typeID uuid.UUID,
	limit, offset int,
) ([]PageTypeVersion, int64, error) {
	limit, offset = pageBounds(limit, offset)

	result, err := tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (pageTypeVersionList, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return pageTypeVersionList{}, err
		}
		if err := requirePageType(ctx, siteID, typeID); err != nil {
			return pageTypeVersionList{}, err
		}

		rows, err := db.Select[pageTypeVersionRow](ctx, `
			SELECT id, site_id, type_id, name, comment, layout, variables, revision, created_at, updated_at
			FROM page_type_versions
			WHERE site_id = ? AND type_id = ?
			ORDER BY updated_at DESC, id
			LIMIT ? OFFSET ?`, siteID, typeID, limit, offset)
		if err != nil {
			return pageTypeVersionList{}, err
		}

		total, err := db.SelectOne[int64](ctx, `
			SELECT count(*) FROM page_type_versions
			WHERE site_id = ? AND type_id = ?`, siteID, typeID)
		if err != nil {
			return pageTypeVersionList{}, err
		}

		versions := make([]PageTypeVersion, 0, len(rows))
		for _, row := range rows {
			versions = append(versions, pageTypeVersionFromRow(row))
		}

		return pageTypeVersionList{Items: versions, Total: total}, nil
	})
	if err != nil {
		return nil, 0, err
	}

	return result.Items, result.Total, nil
}

// GetPageTypeVersion returns one version of a type.
func GetPageTypeVersion(
	ctx context.Context,
	viewer Viewer,
	siteID, typeID, versionID uuid.UUID,
) (PageTypeVersion, error) {
	return tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (PageTypeVersion, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return PageTypeVersion{}, err
		}

		return getPageTypeVersion(ctx, siteID, typeID, versionID)
	})
}

// PageTypeVersionForPage returns the type version a page follows: the version
// it pins, otherwise its type's active version. A page without a type has none.
func PageTypeVersionForPage(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
) (*PageTypeVersion, error) {
	return tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (*PageTypeVersion, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return nil, err
		}

		row, err := db.SelectOne[pageTypeVersionRow](ctx, `
			SELECT v.id, v.site_id, v.type_id, v.name, v.comment, v.layout, v.variables,
			       v.revision, v.created_at, v.updated_at
			FROM pages p
			JOIN page_types t ON t.id = p.type_id AND t.site_id = p.site_id
			JOIN page_type_versions v
			  ON v.id = COALESCE(p.type_version_id, t.active_version_id)
			 AND v.site_id = p.site_id
			WHERE p.id = ? AND p.site_id = ?`, pageID, siteID)
		if db.IsNotFound(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		version := pageTypeVersionFromRow(row)

		return &version, nil
	})
}

// CreatePageTypeVersion writes a version. With a source version the layout and
// variables are copied; otherwise the caller supplies them.
func CreatePageTypeVersion(
	ctx context.Context,
	actor Actor,
	siteID, typeID uuid.UUID,
	fromVersionID *uuid.UUID,
	name, comment, layout string,
	variables []PageTypeVariable,
) (PageTypeVersion, error) {
	name, err := normalizeVersionName(name)
	if err != nil {
		return PageTypeVersion{}, err
	}
	comment, err = normalizeComment(comment)
	if err != nil {
		return PageTypeVersion{}, err
	}

	versionID := uuid.NewV7()
	err = tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}
		if err := requirePageType(ctx, siteID, typeID); err != nil {
			return err
		}

		if fromVersionID != nil {
			source, err := getPageTypeVersion(ctx, siteID, typeID, *fromVersionID)
			if err != nil {
				return err
			}

			layout, variables = source.Layout, source.Variables
			if name == "" {
				name = "Fork of " + source.Name
				if source.Name == "" {
					name = "Fork of a version"
				}
			}
		}

		if _, err := db.Exec(ctx, `
			INSERT INTO page_type_versions (id, site_id, type_id, name, comment, layout, variables)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			versionID, siteID, typeID, name, comment, layout, db.NewJSON(variables)); err != nil {
			return err
		}

		_, err := db.Exec(ctx, `
			UPDATE page_types SET updated_at = now()
			WHERE id = ? AND site_id = ?`, typeID, siteID)

		return err
	})
	if err != nil {
		return PageTypeVersion{}, err
	}

	return GetPageTypeVersion(ctx, actor.Viewer(), siteID, typeID, versionID)
}

// UpdatePageTypeVersion writes a version in place. A stale revision is a
// conflict, so two editors do not overwrite each other.
func UpdatePageTypeVersion(
	ctx context.Context,
	actor Actor,
	siteID, typeID, versionID uuid.UUID,
	name, comment *string,
	layout string,
	variables []PageTypeVariable,
	expectedRevision int64,
) (PageTypeVersion, error) {
	if expectedRevision < 1 {
		return PageTypeVersion{}, ErrPageTypeVersionConflict
	}

	err := tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}
		if err := requirePageType(ctx, siteID, typeID); err != nil {
			return err
		}
		current, err := getPageTypeVersion(ctx, siteID, typeID, versionID)
		if err != nil {
			return err
		}

		nextName := current.Name
		if name != nil {
			nextName, err = normalizeVersionName(*name)
			if err != nil {
				return err
			}
		}
		nextComment := current.Comment
		if comment != nil {
			nextComment, err = normalizeComment(*comment)
			if err != nil {
				return err
			}
		}

		result, err := db.Exec(ctx, `
			UPDATE page_type_versions
			SET name = ?, comment = ?, layout = ?, variables = ?,
			    revision = revision + 1, updated_at = now()
			WHERE id = ? AND type_id = ? AND site_id = ? AND revision = ?`,
			nextName, nextComment, layout, db.NewJSON(variables),
			versionID, typeID, siteID, expectedRevision)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrPageTypeVersionConflict
		}

		_, err = db.Exec(ctx, `
			UPDATE page_types SET updated_at = now()
			WHERE id = ? AND site_id = ?`, typeID, siteID)

		return err
	})
	if err != nil {
		return PageTypeVersion{}, err
	}

	return GetPageTypeVersion(ctx, actor.Viewer(), siteID, typeID, versionID)
}

// PublishPageTypeVersion makes a version active, so every page that follows
// the active version picks it up. Force also clears every per-page pin.
func PublishPageTypeVersion(
	ctx context.Context,
	actor Actor,
	siteID, typeID, versionID uuid.UUID,
	force bool,
) (PageType, error) {
	err := tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}
		if err := requirePageType(ctx, siteID, typeID); err != nil {
			return err
		}

		var found uuid.UUID
		err := db.SelectOneInto(ctx, &found, `
			SELECT id FROM page_type_versions
			WHERE id = ? AND type_id = ? AND site_id = ?`, versionID, typeID, siteID)
		if db.IsNotFound(err) {
			return ErrPageTypeVersionNotFound
		}
		if err != nil {
			return err
		}

		if _, err := db.Exec(ctx, `
			UPDATE page_types SET active_version_id = ?, updated_at = now()
			WHERE id = ? AND site_id = ?`, versionID, typeID, siteID); err != nil {
			return err
		}

		if force {
			if _, err := db.Exec(ctx, `
				UPDATE pages SET type_version_id = NULL, updated_at = now()
				WHERE type_id = ? AND site_id = ? AND type_version_id IS NOT NULL`,
				typeID, siteID); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return PageType{}, err
	}

	return GetPageType(ctx, actor.Viewer(), siteID, typeID)
}

// DeletePageTypeVersion removes a version that is neither active nor pinned by
// a page.
func DeletePageTypeVersion(
	ctx context.Context,
	actor Actor,
	siteID, typeID, versionID uuid.UUID,
) error {
	return tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		var active uuid.UUID
		err := db.SelectOneInto(ctx, &active, `
			SELECT active_version_id FROM page_types
			WHERE id = ? AND site_id = ?`, typeID, siteID)
		if db.IsNotFound(err) {
			return ErrPageTypeNotFound
		}
		if err != nil {
			return err
		}
		if active == versionID {
			return ErrPageTypeVersionActive
		}

		var pinned uuid.UUID
		err = db.SelectOneInto(ctx, &pinned, `
			SELECT id FROM pages
			WHERE type_version_id = ? AND site_id = ? LIMIT 1`, versionID, siteID)
		if err == nil {
			return ErrPageTypeVersionInUse
		}
		if !db.IsNotFound(err) {
			return err
		}

		result, err := db.Exec(ctx, `
			DELETE FROM page_type_versions
			WHERE id = ? AND type_id = ? AND site_id = ?`, versionID, typeID, siteID)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrPageTypeVersionNotFound
		}

		_, err = db.Exec(ctx, `
			UPDATE page_types SET updated_at = now()
			WHERE id = ? AND site_id = ?`, typeID, siteID)

		return err
	})
}

func getPageType(ctx context.Context, siteID, typeID uuid.UUID) (PageType, error) {
	row, err := db.SelectOne[pageTypeRow](ctx, `
		SELECT t.id, t.site_id, t.name, t.active_version_id,
		       v.layout, v.variables, t.created_at, t.updated_at
		FROM page_types t
		JOIN page_type_versions v
		  ON v.id = t.active_version_id AND v.site_id = t.site_id
		WHERE t.id = ? AND t.site_id = ?`, typeID, siteID)
	if db.IsNotFound(err) {
		return PageType{}, ErrPageTypeNotFound
	}
	if err != nil {
		return PageType{}, err
	}

	return pageTypeFromRow(row), nil
}

func getPageTypeVersion(ctx context.Context, siteID, typeID, versionID uuid.UUID) (PageTypeVersion, error) {
	row, err := db.SelectOne[pageTypeVersionRow](ctx, `
		SELECT id, site_id, type_id, name, comment, layout, variables, revision, created_at, updated_at
		FROM page_type_versions
		WHERE id = ? AND type_id = ? AND site_id = ?`, versionID, typeID, siteID)
	if db.IsNotFound(err) {
		return PageTypeVersion{}, ErrPageTypeVersionNotFound
	}
	if err != nil {
		return PageTypeVersion{}, err
	}

	return pageTypeVersionFromRow(row), nil
}

func requirePageType(ctx context.Context, siteID, typeID uuid.UUID) error {
	var found uuid.UUID
	err := db.SelectOneInto(ctx, &found,
		`SELECT id FROM page_types WHERE id = ? AND site_id = ?`, typeID, siteID)
	if db.IsNotFound(err) {
		return ErrPageTypeNotFound
	}

	return err
}

func pageTypeFromRow(row pageTypeRow) PageType {
	return PageType{
		ID:              row.ID,
		SiteID:          row.SiteID,
		Name:            row.Name,
		ActiveVersionID: row.ActiveVersionID,
		Layout:          row.Layout,
		Variables:       normalizePageTypeVariables(row.Variables.V),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func pageTypeVersionFromRow(row pageTypeVersionRow) PageTypeVersion {
	return PageTypeVersion{
		ID:        row.ID,
		SiteID:    row.SiteID,
		TypeID:    row.TypeID,
		Name:      row.Name,
		Comment:   row.Comment,
		Layout:    row.Layout,
		Variables: normalizePageTypeVariables(row.Variables.V),
		Revision:  row.Revision,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func normalizePageTypeVariables(variables []PageTypeVariable) []PageTypeVariable {
	if variables == nil {
		variables = []PageTypeVariable{}
	}
	for index := range variables {
		if variables[index].Type == "" {
			variables[index].Type = "text"
		}
	}

	return variables
}
