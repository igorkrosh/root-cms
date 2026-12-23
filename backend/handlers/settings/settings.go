// Package settings implements the Settings page of the admin panel and the
// settings endpoints of api/openapi.yaml. One handler serves both faces: an
// Inertia visit gets props, an agent API request gets JSON.
package settings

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

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/support/api"
)

const (
	maxNameLength     = 255
	maxKeyLength      = 100
	maxValueLength    = 65536
	maxCategoryLength = 255
	panelPageSize     = 20
)

// Setting is the API shape of one workspace-wide setting.
type Setting struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SettingList is a page of settings.
type SettingList struct {
	Items      []Setting `json:"items"`
	Total      int64     `json:"total"`
	Categories []string  `json:"categories"`
}

type newSetting struct {
	Name     string `json:"name"`
	Key      string `json:"key"`
	Value    string `json:"value"`
	Category string `json:"category"`
}

func (f *newSetting) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(maxNameLength)),
		rule.Field(&f.Key, rule.Required, rule.Max(maxKeyLength)),
		rule.Field(&f.Value, rule.Max(maxValueLength)),
		rule.Field(&f.Category, rule.Required, rule.Max(maxCategoryLength)),
	)
}

type updateSetting struct {
	Name     validation.Sometimes[string]  `json:"name"`
	Key      validation.Sometimes[string]  `json:"key"`
	Value    validation.Sometimes[*string] `json:"value"`
	Category validation.Sometimes[string]  `json:"category"`
}

func (f *updateSetting) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(maxNameLength)),
		rule.Field(&f.Key, rule.Required, rule.Max(maxKeyLength)),
		rule.Field(&f.Value, rule.Max(maxValueLength)),
		rule.Field(&f.Category, rule.Required, rule.Max(maxCategoryLength)),
	)
}

type filters struct {
	Search   string `json:"search"`
	Category string `json:"category"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

// Index lists settings with an optional name/key search and category filter.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}

	if !api.Face(r) && (params.Limit <= 0 || params.Limit > panelPageSize) {
		params.Limit = panelPageSize
	}
	if params.Offset < 0 {
		params.Offset = 0
	}

	found, total, categories, err := actions.ListSettings(
		r, params.Search, params.Category, params.Limit, params.Offset,
	)
	if err != nil {
		return web.Fail(err)
	}

	list := SettingList{Items: toSettings(found), Total: total, Categories: categories}
	if api.Face(r) {
		return web.JSON(list)
	}

	head.Merge(r, head.Head{Title: "Settings"})

	return inertia.Render("Settings/Index", inertia.Props{
		"settings": list,
		"filters": map[string]string{
			"search":   strings.TrimSpace(params.Search),
			"category": strings.TrimSpace(params.Category),
		},
		"page":     pageNumber(params.Limit, params.Offset),
		"pageSize": params.Limit,
	})
}

// Store creates a setting.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newSetting]()
	if err != nil {
		return web.Fail(err)
	}

	setting, err := actions.CreateSetting(r, form.Name, form.Key, form.Value, form.Category)
	if err != nil {
		return settingError(r, err)
	}

	if api.Face(r) {
		return web.Created(toSetting(setting))
	}

	return web.Redirect("/settings")
}

// Update changes the provided fields of a setting.
func Update(r *web.Request) *web.Response {
	id, err := uuid.Parse(r.PathValue("setting"))
	if err != nil {
		return api.NotFound(r, "no such setting")
	}

	form, err := r.Validate[updateSetting]()
	if err != nil {
		return web.Fail(err)
	}

	changes := actions.SettingChanges{}
	if name, present := form.Name.Get(); present {
		changes.Name = &name
	}
	if key, present := form.Key.Get(); present {
		changes.Key = &key
	}
	if value, present := form.Value.Get(); present {
		if value == nil {
			empty := ""
			changes.Value = &empty
		} else {
			changes.Value = value
		}
	}
	if category, present := form.Category.Get(); present {
		changes.Category = &category
	}

	setting, err := actions.UpdateSetting(r, id.String(), changes)
	if err != nil {
		return settingError(r, err)
	}

	if api.Face(r) {
		return web.JSON(toSetting(setting))
	}

	return web.Redirect("/settings")
}

// Destroy deletes a setting.
func Destroy(r *web.Request) *web.Response {
	id, err := uuid.Parse(r.PathValue("setting"))
	if err != nil {
		return api.NotFound(r, "no such setting")
	}

	if err := actions.DeleteSetting(r, id.String()); err != nil {
		return settingError(r, err)
	}

	if api.Face(r) {
		return web.NoContent()
	}

	return web.Redirect("/settings")
}

func pageNumber(limit, offset int) int {
	if limit <= 0 || offset < 0 {
		return 1
	}

	return offset/limit + 1
}

func settingError(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrSettingNotFound):
		return api.NotFound(r, "no such setting")
	case errors.Is(err, actions.ErrInvalidSettingName):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the name is empty or too long")
		}
		return web.Invalid("name", "The name is required and must be at most 255 characters.")
	case errors.Is(err, actions.ErrInvalidSettingKey):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the key is empty or too long")
		}
		return web.Invalid("key", "The key is required and must be at most 100 characters.")
	case errors.Is(err, actions.ErrInvalidSettingValue):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the value is too long")
		}
		return web.Invalid("value", "The value must be at most 65536 characters.")
	case errors.Is(err, actions.ErrInvalidSettingCategory):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the category is empty or too long")
		}
		return web.Invalid("category", "The category is required and must be at most 255 characters.")
	case errors.Is(err, actions.ErrSettingKeyTaken):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "key_taken", "this key already belongs to a setting")
		}
		return web.Invalid("key", "This key already belongs to a setting.")
	}

	return web.Fail(err)
}

func toSetting(setting actions.Setting) Setting {
	return Setting{
		ID:        setting.ID,
		Name:      setting.Name,
		Key:       setting.Key,
		Value:     setting.Value,
		Category:  setting.Category,
		CreatedAt: setting.CreatedAt,
		UpdatedAt: setting.UpdatedAt,
	}
}

func toSettings(settings []actions.Setting) []Setting {
	out := make([]Setting, 0, len(settings))
	for _, setting := range settings {
		out = append(out, toSetting(setting))
	}

	return out
}
