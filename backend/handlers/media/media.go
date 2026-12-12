// Package media implements the image uploads of api/openapi.yaml. The admin
// panel calls the same endpoints the API agents do.
package media

import (
	"errors"
	"time"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

type uploadInput struct {
	File *web.Upload `json:"file"`
	Name string      `json:"name"`
}

func (f *uploadInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Max(8192), rule.Mimes(
			"image/jpeg", "image/png", "image/gif", "image/bmp", "image/webp", "image/svg+xml",
		)),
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

// Media is the API shape of one uploaded image.
type Media struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	Name        string    `json:"name"`
	Alt         string    `json:"alt"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
}

// Store uploads an image for the site and answers 201.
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

	created, err := actions.CreateMedia(r, actor, siteID, form.File, form.Name)
	if err != nil {
		return Error(r, err)
	}

	return web.Created(ToMedia(created))
}

// Update renames an image, which is what the layout renders as its alt text.
func Update(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	mediaID, err := mediaID(r)
	if err != nil {
		return api.NotFound(r, "no such image")
	}

	actor, err := actor(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[renameInput]()
	if err != nil {
		return web.Fail(err)
	}

	updated, err := actions.RenameMedia(r, actor, siteID, mediaID, form.Name)
	if err != nil {
		return Error(r, err)
	}

	return web.JSON(ToMedia(updated))
}

// Error maps the media action errors to the API contract.
func Error(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrSiteNotFound):
		return api.NotFound(r, "no such site")
	case errors.Is(err, actions.ErrMediaNotFound):
		return api.NotFound(r, "no such image")
	}

	var invalid *actions.MediaInvalidError
	if errors.As(err, &invalid) {
		field := invalid.Field
		if field == "" {
			field = "file"
		}

		return web.Invalid(field, invalid.Reason)
	}

	return web.Fail(err)
}

// ToMedia converts one stored image to its API shape.
func ToMedia(found actions.Media) Media {
	return Media{
		ID:          found.ID.String(),
		URL:         found.URL(),
		Name:        found.Name,
		Alt:         found.Alt(),
		ContentType: found.ContentType,
		Size:        found.Size,
		CreatedAt:   found.CreatedAt,
	}
}

// ToMediaList converts stored images to their API shape.
func ToMediaList(found []actions.Media) []Media {
	out := make([]Media, 0, len(found))
	for _, item := range found {
		out = append(out, ToMedia(item))
	}

	return out
}

func actor(r *web.Request) (actions.Actor, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return actions.Actor{}, errors.New("media: no signed-in user")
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

func mediaID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("media"))
}
