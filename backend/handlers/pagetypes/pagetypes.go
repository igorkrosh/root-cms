// Package pagetypes implements the page type pages of the admin panel and the
// page-type endpoints of api/openapi.yaml. One handler serves both faces: an
// agent API request gets JSON, an Inertia visit gets props.
package pagetypes

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
	"app/support/layouts"
)

// Variable is one text field of a page type.
type Variable struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

// PageType is the API shape of a page type.
type PageType struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Layout    string     `json:"layout"`
	Variables []Variable `json:"variables"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// PageTypeList is the list of a site's page types.
type PageTypeList struct {
	Items []PageType `json:"items"`
	Total int64      `json:"total"`
}

type variable struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

func (f *variable) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(64), rule.Regex(`^[a-z][a-z0-9_]*$`)),
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
	)
}

type typeInput struct {
	Name      string     `json:"name"`
	Layout    string     `json:"layout"`
	Variables []variable `json:"variables"`
}

func (f *typeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Layout, rule.Required, rule.Max(100)),
		rule.Field(&f.Variables, rule.Max(50)),
	)
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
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

	head.Merge(r, head.Head{Title: found.Name})

	return inertia.Render("PageTypes/Show", inertia.Props{
		"siteID":    siteID,
		"type":      ToPageType(found),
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

// Update replaces a type.
func Update(r *web.Request) *web.Response {
	siteID, typeID, actor, err := actionScope(r)
	if err != nil {
		return Error(r, err)
	}

	name, layout, variables, invalid := input(r)
	if invalid != nil {
		return invalid
	}

	found, err := actions.UpdatePageType(r, actor, siteID, typeID, name, layout, variables)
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

	name := strings.TrimSpace(form.Name)
	layout := strings.TrimSpace(form.Layout)
	if name == "" {
		return "", "", nil, web.Invalid("name", "The name is required.")
	}
	if layout == "" {
		return "", "", nil, web.Invalid("layout", "The layout is required.")
	}
	if !layouts.Exists(layout) {
		return "", "", nil, web.Invalid("layout", "Choose a layout the code ships.")
	}

	seen := make(map[string]struct{}, len(form.Variables))
	variables := make([]actions.PageTypeVariable, 0, len(form.Variables))
	for _, item := range form.Variables {
		key := strings.TrimSpace(item.Key)
		if _, duplicate := seen[key]; duplicate {
			return "", "", nil, web.Invalid("variables", "Variable keys must be unique.")
		}
		seen[key] = struct{}{}

		kind := strings.TrimSpace(item.Type)
		if kind == "" {
			kind = "text"
		}
		if kind != "text" {
			return "", "", nil, web.Invalid("variables", "Only text variables exist.")
		}

		variables = append(variables, actions.PageTypeVariable{
			Key:   key,
			Label: strings.TrimSpace(item.Label),
			Type:  kind,
		})
	}

	return name, layout, variables, nil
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

func ToPageType(found actions.PageType) PageType {
	variables := make([]Variable, 0, len(found.Variables))
	for _, variable := range found.Variables {
		variables = append(variables, Variable{Key: variable.Key, Label: variable.Label, Type: variable.Type})
	}

	return PageType{
		ID:        found.ID,
		Name:      found.Name,
		Layout:    found.Layout,
		Variables: variables,
		CreatedAt: found.CreatedAt,
		UpdatedAt: found.UpdatedAt,
	}
}

func ToPageTypes(types []actions.PageType) []PageType {
	out := make([]PageType, 0, len(types))
	for _, found := range types {
		out = append(out, ToPageType(found))
	}

	return out
}
