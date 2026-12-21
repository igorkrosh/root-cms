// Package files implements the file uploads of api/openapi.yaml. The admin
// panel calls the same endpoints the API agents do.
package files

import (
	"errors"
	"time"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/api"
)

type uploadInput struct {
	File *web.Upload `json:"file"`
	Name string      `json:"name"`
}

func (f *uploadInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Max(8192)),
		rule.Field(&f.Name, rule.Max(200)),
	)
}

type renameInput struct {
	Name string `json:"name"`
}

func (f *renameInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(200)),
	)
}

// File is the API shape of one uploaded file.
type File struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	Name        string    `json:"name"`
	Alt         string    `json:"alt"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
}

// Store uploads a file for the site and answers 201.
func Store(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	actor, err := actor(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[uploadInput]()
	if err != nil {
		return web.Fail(err)
	}

	created, err := actions.CreateFile(r, actor, siteID, form.File, form.Name)
	if err != nil {
		return Error(r, err)
	}

	return web.Created(ToFile(created))
}

// Update renames a file, which is what a layout renders as its link text or
// an image as its alt text.
func Update(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	fileID, err := fileID(r)
	if err != nil {
		return api.NotFound(r, "no such file")
	}

	actor, err := actor(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[renameInput]()
	if err != nil {
		return web.Fail(err)
	}

	updated, err := actions.RenameFile(r, actor, siteID, fileID, form.Name)
	if err != nil {
		return Error(r, err)
	}

	return web.JSON(ToFile(updated))
}

// Error maps the file action errors to the API contract.
func Error(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrSiteNotFound):
		return api.NotFound(r, "no such site")
	case errors.Is(err, actions.ErrFileNotFound):
		return api.NotFound(r, "no such file")
	}

	var invalid *actions.FileInvalidError
	if errors.As(err, &invalid) {
		field := invalid.Field
		if field == "" {
			field = "file"
		}

		return web.Invalid(field, invalid.Reason)
	}

	return web.Fail(err)
}

// ToFile converts one stored file to its API shape.
func ToFile(found actions.File) File {
	return File{
		ID:          found.ID.String(),
		URL:         found.URL(),
		Name:        found.Name,
		Alt:         found.Alt(),
		ContentType: found.ContentType,
		Size:        found.Size,
		CreatedAt:   found.CreatedAt,
	}
}

// ToFileList converts stored files to their API shape.
func ToFileList(found []actions.File) []File {
	out := make([]File, 0, len(found))
	for _, item := range found {
		out = append(out, ToFile(item))
	}

	return out
}

func actor(r *web.Request) (actions.Actor, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return actions.Actor{}, errors.New("files: no signed-in user")
	}

	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return actions.Actor{}, err
	}

	return actions.Actor{UserID: user.ID, Workspace: workspace, Kind: actions.ActorHuman}, nil
}

func siteID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("site"))
}

func fileID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("file"))
}
