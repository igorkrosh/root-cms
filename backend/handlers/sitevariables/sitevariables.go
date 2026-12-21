// Package sitevariables serves the site-wide variables screen and API. The
// values are live: saving them changes every public layout at once.
package sitevariables

import (
	"errors"
	"net/http"
	"uuid"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/handlers/files"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/api"
)

type Variable struct {
	Key      string                    `json:"key"`
	Label    string                    `json:"label"`
	Type     string                    `json:"type"`
	Default  *string                   `json:"default"`
	Group    string                    `json:"group"`
	Settings *actions.VariableSettings `json:"settings"`
	Value    any                       `json:"value"`
}

func (f *Variable) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(64), rule.Regex(`^[a-z][a-z0-9_]*$`)),
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.Default, rule.Max(10000)),
		rule.Field(&f.Group, rule.Max(100)),
	)
}

type VariableList struct {
	Items    []Variable `json:"items"`
	Revision int64      `json:"revision"`
}

type saveInput struct {
	Variables []Variable `json:"variables"`
	Revision  int64      `json:"revision"`
}

func (f *saveInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Variables, rule.Max(50)),
		rule.Field(&f.Revision, rule.Min(0)),
	)
}

type saveForm struct {
	Variables []Variable
	Revision  int64
}

// Show returns the site's variables: JSON for agents, the editor for the panel.
func Show(r *web.Request) *web.Response {
	siteID, viewer, err := scope(r)
	if err != nil {
		return Error(r, err)
	}

	set, err := actions.GetSiteVariables(r, viewer, siteID)
	if err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(ToVariableList(set))
	}

	canWrite, err := models.Can(r, models.PermissionContentWrite)
	if err != nil {
		return web.Fail(err)
	}

	fileIDs := actions.FileIDs(set.Variables, set.Values)
	storedFiles, err := actions.ListFilesByID(r, viewer, siteID, fileIDs)
	if err != nil {
		return Error(r, err)
	}

	head.Merge(r, head.Head{Title: "Global variables"})

	return inertia.Render("Variables/Show", inertia.Props{
		"siteID":    siteID,
		"variables": ToVariableList(set),
		"files":     files.ToFileList(storedFiles),
		"canWrite":  canWrite,
	})
}

// Update replaces the variable definitions and current values.
func Update(r *web.Request) *web.Response {
	siteID, actor, err := actionScope(r)
	if err != nil {
		return Error(r, err)
	}

	form, err := r.Validate[saveInput]()
	if err != nil {
		return web.Fail(err)
	}

	variables, invalid := normalize(form.Variables)
	if invalid != nil {
		return invalid
	}
	values := make(map[string]any, len(form.Variables))
	for _, item := range form.Variables {
		if item.Value != nil {
			values[item.Key] = item.Value
		}
	}

	set, err := actions.SaveSiteVariables(r, actor, siteID, variables, values, form.Revision)
	if err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(ToVariableList(set))
	}

	return web.Redirect("/sites/" + siteID.String() + "/variables")
}

func normalize(items []Variable) ([]actions.PageTypeVariable, *web.Response) {
	if len(items) > 50 {
		return nil, web.Invalid("variables", "A site accepts at most 50 global variables.")
	}
	definitions := make([]actions.PageTypeVariable, 0, len(items))
	for _, item := range items {
		defaultValue := ""
		if item.Default != nil {
			defaultValue = *item.Default
		}
		definitions = append(definitions, actions.PageTypeVariable{
			Key:      item.Key,
			Label:    item.Label,
			Type:     item.Type,
			Default:  defaultValue,
			Group:    item.Group,
			Settings: item.Settings,
		})
	}
	variables, reason := actions.NormalizeVariableDefinitions(definitions, true)
	if reason != "" {
		return nil, web.Invalid("variables", reason)
	}

	return variables, nil
}

// ToVariableList joins definitions with their stored values for the editor.
func ToVariableList(set actions.SiteVariableSet) VariableList {
	items := make([]Variable, 0, len(set.Variables))
	for _, definition := range set.Variables {
		value, ok := set.Values[definition.Key]
		if !ok {
			if definition.Type == "array" {
				value = []any{}
			} else {
				value = definition.Default
			}
		}
		items = append(items, Variable{
			Key:      definition.Key,
			Label:    definition.Label,
			Type:     definition.Type,
			Default:  pointer(definition.Default),
			Group:    definition.Group,
			Settings: definition.Settings,
			Value:    value,
		})
	}

	return VariableList{Items: items, Revision: set.Revision}
}

func pointer(value string) *string {
	return &value
}

// Error maps the action errors to both faces.
func Error(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrSiteNotFound):
		return api.NotFound(r, "no such site")
	case errors.Is(err, actions.ErrSiteVariablesConflict):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "revision_conflict", "the variables changed since they were read")
		}
		return web.Invalid("revision", "The variables changed in another tab. Reload and try again.")
	}

	var variableErr *actions.VariableError
	if errors.As(err, &variableErr) {
		return web.Invalid("variables."+variableErr.Key, variableErr.Reason)
	}

	return web.Fail(err)
}

func scope(r *web.Request) (uuid.UUID, actions.Viewer, error) {
	siteID, actor, err := actionScope(r)

	return siteID, actor.Viewer(), err
}

func actionScope(r *web.Request) (uuid.UUID, actions.Actor, error) {
	siteID, err := uuid.Parse(r.PathValue("site"))
	if err != nil {
		return uuid.Nil(), actions.Actor{}, actions.ErrSiteNotFound
	}

	user := models.CurrentUser(r)
	if user == nil {
		return uuid.Nil(), actions.Actor{}, actions.ErrSiteNotFound
	}

	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return uuid.Nil(), actions.Actor{}, err
	}

	return siteID, actions.Actor{
		UserID:    user.ID,
		Workspace: workspace,
		Kind:      actions.ActorHuman,
	}, nil
}
