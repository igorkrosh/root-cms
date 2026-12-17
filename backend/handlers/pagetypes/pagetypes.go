// Package pagetypes implements the page type pages of the admin panel and the
// page-type endpoints of api/openapi.yaml. One handler serves both faces: an
// agent API request gets JSON, an Inertia visit gets props.
package pagetypes

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
	"app/support/layouts"
)

var variableKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Variable is one field of a page type. Default is optional; null and an
// empty string both mean the variable has none. Settings holds the options of
// a number, file or array variable and is null for text and image.
type Variable struct {
	Key      string                    `json:"key"`
	Label    string                    `json:"label"`
	Type     string                    `json:"type"`
	Default  *string                   `json:"default"`
	Group    string                    `json:"group"`
	Settings *actions.VariableSettings `json:"settings"`
}

func (f *Variable) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(64), rule.Regex(`^[a-z][a-z0-9_]*$`)),
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.Default, rule.Max(10000)),
		rule.Field(&f.Group, rule.Max(100)),
	)
}

// PageType is the API shape of a page type. Layout and Variables mirror its
// active version.
type PageType struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	ActiveVersionID uuid.UUID  `json:"active_version_id"`
	Layout          string     `json:"layout"`
	Variables       []Variable `json:"variables"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PageTypeList is the list of a site's page types.
type PageTypeList struct {
	Items []PageType `json:"items"`
	Total int64      `json:"total"`
}

// PageTypeVersion is the API shape of one version of a page type.
type PageTypeVersion struct {
	ID        uuid.UUID  `json:"id"`
	TypeID    uuid.UUID  `json:"type_id"`
	Name      string     `json:"name"`
	Comment   string     `json:"comment"`
	Layout    string     `json:"layout"`
	Variables []Variable `json:"variables"`
	Revision  int64      `json:"revision"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// PageTypeVersionList is the list of a type's versions.
type PageTypeVersionList struct {
	Items []PageTypeVersion `json:"items"`
	Total int64             `json:"total"`
}

type typeInput struct {
	Name      string     `json:"name"`
	Layout    string     `json:"layout"`
	Variables []Variable `json:"variables"`
}

func (f *typeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Layout, rule.Required, rule.Max(100)),
		rule.Field(&f.Variables, rule.Max(50)),
	)
}

type updateTypeInput struct {
	Name        string     `json:"name"`
	VersionName *string    `json:"version_name"`
	Comment     *string    `json:"comment"`
	Layout      string     `json:"layout"`
	Variables   []Variable `json:"variables"`
	Revision    int64      `json:"revision"`
}

func (f *updateTypeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.VersionName, rule.Max(500)),
		rule.Field(&f.Comment, rule.Max(2000)),
		rule.Field(&f.Layout, rule.Required, rule.Max(100)),
		rule.Field(&f.Variables, rule.Max(50)),
		rule.Field(&f.Revision, rule.Required, rule.Min(1)),
	)
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type versionFilter struct {
	Version string `json:"version"`
}

// panelPageSize is the types table size; the API keeps the shared default.
const panelPageSize = 20

// Index lists the site's types by name.
func Index(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	viewer, err := viewer(r)
	if err != nil {
		return web.Fail(err)
	}

	params, err := r.Query[pagination]()
	if err != nil {
		return web.Fail(err)
	}

	if !api.Face(r) && (params.Limit <= 0 || params.Limit > panelPageSize) {
		params.Limit = panelPageSize
	}

	found, total, err := actions.ListPageTypes(r, viewer, siteID, params.Limit, params.Offset)
	if err != nil {
		return Error(r, err)
	}

	list := PageTypeList{Items: ToPageTypes(found), Total: total}
	if api.Face(r) {
		return web.JSON(list)
	}

	canManage, err := models.Can(r, models.PermissionTypesManage)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Types"})

	return inertia.Render("PageTypes/Index", inertia.Props{
		"siteID":    siteID,
		"types":     list,
		"layouts":   layouts.Available(),
		"canManage": canManage,
		"page":      pageNumber(params.Limit, params.Offset),
		"pageSize":  params.Limit,
	})
}

// pageNumber turns an offset into the 1-based page the table shows.
func pageNumber(limit, offset int) int {
	if limit <= 0 || offset < 0 {
		return 1
	}

	return offset/limit + 1
}

// Show answers one type: JSON for the API, the editor page for the panel.
func Show(r *web.Request) *web.Response {
	siteID, typeID, viewer, err := scope(r)
	if err != nil {
		return Error(r, err)
	}

	found, err := actions.GetPageType(r, viewer, siteID, typeID)
	if err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(ToPageType(found))
	}

	canManage, err := models.Can(r, models.PermissionTypesManage)
	if err != nil {
		return web.Fail(err)
	}

	// shortcut: the editor loads up to 100 versions without paging; add query
	// paging when a type grows past that.
	versions, total, err := actions.ListPageTypeVersions(r, viewer, siteID, typeID, 100, 0)
	if err != nil {
		return Error(r, err)
	}

	selected := selectVersion(r, versions, found.ActiveVersionID)

	head.Merge(r, head.Head{Title: found.Name})

	return inertia.Render("PageTypes/Show", inertia.Props{
		"siteID":    siteID,
		"type":      ToPageType(found),
		"versions":  PageTypeVersionList{Items: ToPageTypeVersions(versions), Total: total},
		"version":   ToPageTypeVersionPtr(selected),
		"layouts":   layouts.Available(),
		"canManage": canManage,
	})
}

// Store creates a type.
func Store(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	actor, err := actor(r)
	if err != nil {
		return web.Fail(err)
	}

	name, layout, variables, invalid := input(r)
	if invalid != nil {
		return invalid
	}

	found, err := actions.CreatePageType(r, actor, siteID, name, layout, variables)
	if err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.Created(ToPageType(found))
	}

	return web.Redirect(typeURL(siteID, found.ID))
}

// Update renames a type and saves its active version in place.
func Update(r *web.Request) *web.Response {
	siteID, typeID, actor, err := actionScope(r)
	if err != nil {
		return Error(r, err)
	}

	form, err := r.Validate[updateTypeInput]()
	if err != nil {
		return web.Fail(err)
	}

	name, layout, variables, invalid := normalize(form.Name, form.Layout, form.Variables)
	if invalid != nil {
		return invalid
	}

	found, err := actions.UpdatePageType(
		r, actor, siteID, typeID,
		name, form.VersionName, form.Comment, layout, variables, form.Revision,
	)
	if err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(ToPageType(found))
	}

	return web.Redirect(typeURL(siteID, typeID))
}

// Destroy deletes a type no page uses.
func Destroy(r *web.Request) *web.Response {
	siteID, typeID, actor, err := actionScope(r)
	if err != nil {
		return Error(r, err)
	}

	if err := actions.DeletePageType(r, actor, siteID, typeID); err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.NoContent()
	}

	return web.Redirect(typesURL(siteID))
}

// input validates and normalizes a type form.
func input(r *web.Request) (string, string, []actions.PageTypeVariable, *web.Response) {
	form, err := r.Validate[typeInput]()
	if err != nil {
		return "", "", nil, web.Fail(err)
	}

	return normalize(form.Name, form.Layout, form.Variables)
}

// NormalizeLayout trims a layout name and requires one the code ships.
func NormalizeLayout(layout string) (string, *web.Response) {
	layout = strings.TrimSpace(layout)
	if layout == "" {
		return "", web.Invalid("layout", "The layout is required.")
	}
	if !layouts.Exists(layout) {
		return "", web.Invalid("layout", "Choose a layout the code ships.")
	}

	return layout, nil
}

// NormalizeVariables checks the keys, labels and kinds of a type's variables.
func NormalizeVariables(items []Variable) ([]actions.PageTypeVariable, *web.Response) {
	if len(items) > 50 {
		return nil, web.Invalid("variables", "A page type accepts at most 50 variables.")
	}
	normalized := make([]actions.PageTypeVariable, 0, len(items))
	for _, item := range items {
		defaultValue := ""
		if item.Default != nil {
			defaultValue = *item.Default
		}
		normalized = append(normalized, actions.PageTypeVariable{
			Key:      item.Key,
			Label:    item.Label,
			Type:     item.Type,
			Default:  defaultValue,
			Group:    item.Group,
			Settings: item.Settings,
		})
	}

	return normalizeVariableList(normalized, true)
}

func normalizeVariableList(items []actions.PageTypeVariable, allowArray bool) ([]actions.PageTypeVariable, *web.Response) {
	seen := make(map[string]struct{}, len(items))
	closedGroups := map[string]struct{}{}
	previousGroup := ""
	variables := make([]actions.PageTypeVariable, 0, len(items))
	for _, item := range items {
		key := strings.TrimSpace(item.Key)
		if !variableKeyPattern.MatchString(key) || len(key) > 64 {
			return nil, web.Invalid("variables", "Variable keys start with a letter and use a-z, 0-9 or _.")
		}
		if _, duplicate := seen[key]; duplicate {
			return nil, web.Invalid("variables", "Variable keys must be unique.")
		}
		seen[key] = struct{}{}

		label := strings.TrimSpace(item.Label)
		if label == "" {
			return nil, web.Invalid("variables", "Variable labels are required.")
		}
		if utf8.RuneCountInString(label) > 100 {
			return nil, web.Invalid("variables", "The variable label is too long.")
		}

		group := strings.TrimSpace(item.Group)
		if !allowArray && group != "" {
			return nil, web.Invalid("variables", "Array item fields cannot belong to a group.")
		}
		if utf8.RuneCountInString(group) > 100 {
			return nil, web.Invalid("variables", "The variable group name is too long.")
		}
		if group != "" {
			if _, closed := closedGroups[group]; closed {
				return nil, web.Invalid("variables", "Variables of a group must stay together.")
			}
		}
		if previousGroup != "" && previousGroup != group {
			closedGroups[previousGroup] = struct{}{}
		}
		previousGroup = group

		kind := strings.TrimSpace(item.Type)
		if kind == "" {
			kind = "text"
		}

		defaultValue := item.Default
		var settings *actions.VariableSettings
		switch kind {
		case "text":
			// Text variables have no settings.
		case "number":
			var reason string
			settings, reason = normalizeNumberSettings(item.Settings)
			if reason != "" {
				return nil, web.Invalid("variables", reason)
			}
		case "image":
			if defaultValue != "" {
				return nil, web.Invalid("variables", "An image variable has no default.")
			}
		case "file":
			if defaultValue != "" {
				return nil, web.Invalid("variables", "A file variable has no default.")
			}
			var extensionsInput []string
			if item.Settings != nil {
				extensionsInput = item.Settings.Extensions
			}
			extensions, reason := actions.NormalizeFileExtensions(extensionsInput)
			if reason != "" {
				return nil, web.Invalid("variables", reason)
			}
			settings = &actions.VariableSettings{Extensions: extensions}
		case "array":
			if !allowArray {
				return nil, web.Invalid("variables", "Nested arrays are not supported.")
			}
			if defaultValue != "" {
				return nil, web.Invalid("variables", "An array variable has no default.")
			}
			if item.Settings == nil || len(item.Settings.Fields) == 0 {
				return nil, web.Invalid("variables", "An array variable needs at least one field.")
			}
			if len(item.Settings.Fields) > actions.MaxArrayFields {
				return nil, web.Invalid("variables", "An array accepts at most 50 fields.")
			}
			fields, invalid := normalizeVariableList(item.Settings.Fields, false)
			if invalid != nil {
				return nil, invalid
			}
			if item.Settings.MaxItems != nil &&
				(*item.Settings.MaxItems < 1 || *item.Settings.MaxItems > actions.MaxArrayItems) {
				return nil, web.Invalid("variables", "The maximum number of items must be between 1 and 1000.")
			}
			settings = &actions.VariableSettings{
				MaxItems: item.Settings.MaxItems,
				Fields:   fields,
			}
		default:
			return nil, web.Invalid("variables", "Only text, number, image, file and array variables exist.")
		}

		variable := actions.PageTypeVariable{
			Key:      key,
			Label:    label,
			Type:     kind,
			Default:  defaultValue,
			Group:    group,
			Settings: settings,
		}
		if kind != "array" {
			if _, reason := variable.NormalizeValue(defaultValue); reason != "" {
				return nil, web.Invalid("variables", "The default of "+variable.Label+" is invalid: "+reason)
			}
		}
		variables = append(variables, variable)
	}

	return variables, nil
}

// normalizeNumberSettings checks the limits of a number variable and always
// stores a step, using 1 (integers) when the input names none.
func normalizeNumberSettings(settings *actions.VariableSettings) (*actions.VariableSettings, string) {
	step := numeric.FromInt(1)
	normalized := &actions.VariableSettings{Step: &step}
	if settings != nil {
		normalized.Min, normalized.Max = settings.Min, settings.Max
		if settings.Step != nil {
			normalized.Step = settings.Step
		}
	}
	if normalized.Step.Sign() <= 0 {
		return nil, "The step must be greater than zero."
	}
	if normalized.Min != nil && normalized.Max != nil && normalized.Min.Cmp(*normalized.Max) > 0 {
		return nil, "The minimum cannot be above the maximum."
	}

	return normalized, ""
}

func normalize(name, layout string, items []Variable) (string, string, []actions.PageTypeVariable, *web.Response) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", nil, web.Invalid("name", "The name is required.")
	}

	layout, invalid := NormalizeLayout(layout)
	if invalid != nil {
		return "", "", nil, invalid
	}

	variables, invalid := NormalizeVariables(items)
	if invalid != nil {
		return "", "", nil, invalid
	}

	return name, layout, variables, nil
}

// selectVersion picks the version the editor opens: the requested one, then
// the active one, then the most recently updated.
func selectVersion(r *web.Request, versions []actions.PageTypeVersion, active uuid.UUID) *actions.PageTypeVersion {
	filter, err := r.Query[versionFilter]()
	if err == nil && filter.Version != "" {
		if id, err := uuid.Parse(filter.Version); err == nil {
			for i := range versions {
				if versions[i].ID == id {
					return &versions[i]
				}
			}
		}
	}

	for i := range versions {
		if versions[i].ID == active {
			return &versions[i]
		}
	}
	if len(versions) > 0 {
		return &versions[0]
	}

	return nil
}

// Error maps the action errors of this resource to both faces.
func Error(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrSiteNotFound):
		return api.NotFound(r, "no such site")
	case errors.Is(err, actions.ErrPageTypeNotFound):
		return api.NotFound(r, "no such page type")
	case errors.Is(err, actions.ErrPageTypeNameTaken):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "name_taken", "a page type with this name already exists")
		}
		return web.Invalid("name", "A type with this name already exists.")
	case errors.Is(err, actions.ErrPageTypeInUse):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "type_in_use", "a page uses this type")
		}
		return web.Invalid("type", "A page uses this type; change those pages first.")
	case errors.Is(err, actions.ErrPageTypeVersionNotFound):
		return api.NotFound(r, "no such page type version")
	case errors.Is(err, actions.ErrPageTypeVersionConflict):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "version_conflict", "the version changed since it was read")
		}
		return web.Invalid("revision", "This version changed in another tab. Reload and try again.")
	case errors.Is(err, actions.ErrPageTypeVersionActive):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "version_in_use", "the active version cannot be deleted")
		}
		return web.Invalid("version", "The active version cannot be deleted; roll out another one first.")
	case errors.Is(err, actions.ErrPageTypeVersionInUse):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "version_in_use", "a page pins this version")
		}
		return web.Invalid("version", "A page pins this version; change those pages first.")
	}

	return web.Fail(err)
}

func scope(r *web.Request) (uuid.UUID, uuid.UUID, actions.Viewer, error) {
	siteID, typeID, actor, err := actionScope(r)

	return siteID, typeID, actor.Viewer(), err
}

func actionScope(r *web.Request) (uuid.UUID, uuid.UUID, actions.Actor, error) {
	siteID, err := siteID(r)
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, actions.Actor{}, actions.ErrSiteNotFound
	}
	typeID, err := typeID(r)
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, actions.Actor{}, actions.ErrPageTypeNotFound
	}
	actor, err := actor(r)
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, actions.Actor{}, err
	}

	return siteID, typeID, actor, nil
}

func actor(r *web.Request) (actions.Actor, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return actions.Actor{}, errors.New("pagetypes: no signed-in user")
	}

	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return actions.Actor{}, err
	}

	return actions.Actor{UserID: user.ID, Workspace: workspace, Kind: actions.ActorHuman}, nil
}

func viewer(r *web.Request) (actions.Viewer, error) {
	a, err := actor(r)
	if err != nil {
		return actions.Viewer{}, err
	}

	return a.Viewer(), nil
}

func siteID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("site"))
}

func typeID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("type"))
}

func typesURL(siteID uuid.UUID) string {
	return "/sites/" + siteID.String() + "/page-types"
}

func typeURL(siteID, typeID uuid.UUID) string {
	return typesURL(siteID) + "/" + typeID.String()
}

// variableJSON converts one stored variable for both faces. The default is
// always present in the response, an empty string meaning none.
func variableJSON(variable actions.PageTypeVariable) Variable {
	defaultValue := variable.Default

	return Variable{
		Key: variable.Key, Label: variable.Label, Type: variable.Type,
		Default: &defaultValue, Group: variable.Group, Settings: variable.Settings,
	}
}

func ToPageType(found actions.PageType) PageType {
	variables := make([]Variable, 0, len(found.Variables))
	for _, variable := range found.Variables {
		variables = append(variables, variableJSON(variable))
	}

	return PageType{
		ID:              found.ID,
		Name:            found.Name,
		ActiveVersionID: found.ActiveVersionID,
		Layout:          found.Layout,
		Variables:       variables,
		CreatedAt:       found.CreatedAt,
		UpdatedAt:       found.UpdatedAt,
	}
}

func ToPageTypes(types []actions.PageType) []PageType {
	out := make([]PageType, 0, len(types))
	for _, found := range types {
		out = append(out, ToPageType(found))
	}

	return out
}

// ToPageTypeVersion converts one version to its API shape.
func ToPageTypeVersion(found actions.PageTypeVersion) PageTypeVersion {
	variables := make([]Variable, 0, len(found.Variables))
	for _, variable := range found.Variables {
		variables = append(variables, variableJSON(variable))
	}

	return PageTypeVersion{
		ID:        found.ID,
		TypeID:    found.TypeID,
		Name:      found.Name,
		Comment:   found.Comment,
		Layout:    found.Layout,
		Variables: variables,
		Revision:  found.Revision,
		CreatedAt: found.CreatedAt,
		UpdatedAt: found.UpdatedAt,
	}
}

// ToPageTypeVersions converts the versions to their API shape.
func ToPageTypeVersions(versions []actions.PageTypeVersion) []PageTypeVersion {
	out := make([]PageTypeVersion, 0, len(versions))
	for _, version := range versions {
		out = append(out, ToPageTypeVersion(version))
	}

	return out
}

// ToPageTypeVersionPtr converts a version pointer, keeping nil as nil.
func ToPageTypeVersionPtr(version *actions.PageTypeVersion) *PageTypeVersion {
	if version == nil {
		return nil
	}

	converted := ToPageTypeVersion(*version)

	return &converted
}
