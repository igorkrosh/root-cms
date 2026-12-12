package actions

import (
	"context"
	"errors"
	"path"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/support/svg"
	"app/support/tenant"
)

const (
	// maxMediaName caps the editor-facing name of an image.
	maxMediaName = 200
	// mediaURLPrefix is where the public disk mounts uploads.
	mediaURLPrefix = "/storage/"
	// maxMediaBytes matches the upload rule's 8192 kilobytes.
	maxMediaBytes = 8192 << 10
)

var (
	// ErrMediaNotFound answers 404 for an unknown image of the site.
	ErrMediaNotFound = errors.New("media not found")
)

// MediaInvalidError names an upload or a rename the action rejected after
// validation. Field is the request field the panel shows the reason under.
type MediaInvalidError struct {
	Field  string
	Reason string
}

func (e *MediaInvalidError) Error() string { return e.Reason }

// Media is one uploaded image of a site.
type Media struct {
	ID          uuid.UUID
	SiteID      uuid.UUID
	Path        string
	Name        string
	ContentType string
	Size        int64
	CreatedAt   time.Time
}

// URL is the public path of the file. It is relative so the same value works
// on the admin host and on every site host.
func (m Media) URL() string { return mediaURLPrefix + m.Path }

// Alt is the editor-facing name, falling back to the stored file's uuid.
func (m Media) Alt() string {
	if name := strings.TrimSpace(m.Name); name != "" {
		return name
	}

	base := path.Base(m.Path)

	return strings.TrimSuffix(base, path.Ext(base))
}

// CreateMedia validates and stores an uploaded image for the site.
func CreateMedia(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	upload *web.Upload,
	name string,
) (Media, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > maxMediaName {
		return Media{}, &MediaInvalidError{Field: "name", Reason: "The name is too long."}
	}
	if upload == nil || upload.Size <= 0 || upload.Size > maxMediaBytes {
		return Media{}, &MediaInvalidError{Field: "file", Reason: "The image is too large."}
	}

	contentType := upload.ContentType()
	if contentType == "image/svg+xml" {
		document, err := upload.Open()
		if err != nil {
			return Media{}, err
		}
		invalid := svg.Validate(document)
		document.Close()
		if invalid != nil {
			return Media{}, &MediaInvalidError{Field: "file", Reason: "The SVG contains content that is not allowed."}
		}
	}

	return tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (Media, error) {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return Media{}, err
		}

		mediaID := uuid.NewV7()
		filename := mediaID.String()
		if extension := upload.Extension(); extension != "" {
			filename += "." + extension
		}
		directory := "media/" + siteID.String()
		disk := storage.From(ctx).Disk("public")
		stored, err := upload.StoreAs(ctx, disk, directory, filename)
		if err != nil {
			return Media{}, err
		}

		created := Media{
			ID:          mediaID,
			SiteID:      siteID,
			Path:        stored,
			Name:        name,
			ContentType: contentType,
			Size:        upload.Size,
			CreatedAt:   time.Now(),
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO media (id, site_id, path, name, content_type, size, created_by, actor_kind)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			created.ID, created.SiteID, created.Path, created.Name,
			created.ContentType, created.Size, actor.UserID, actor.Kind); err != nil {
			// Best effort: do not leave a file no row points at.
			_ = disk.Delete(ctx, stored)
			return Media{}, err
		}

		return created, nil
	})
}

// RenameMedia changes the editor-facing name of an image.
func RenameMedia(
	ctx context.Context,
	actor Actor,
	siteID, mediaID uuid.UUID,
	name string,
) (Media, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > maxMediaName {
		return Media{}, &MediaInvalidError{Field: "name", Reason: "The name is too long."}
	}

	return tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (Media, error) {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return Media{}, err
		}
		result, err := db.Exec(ctx, `
			UPDATE media SET name = ?
			WHERE id = ? AND site_id = ?`, name, mediaID, siteID)
		if err != nil {
			return Media{}, err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return Media{}, err
		}
		if affected == 0 {
			return Media{}, ErrMediaNotFound
		}

		return mediaByID(ctx, siteID, mediaID)
	})
}

// ListMediaByID returns the site's images among ids, in no particular order.
func ListMediaByID(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	ids []uuid.UUID,
) ([]Media, error) {
	if len(ids) == 0 {
		return []Media{}, nil
	}

	return tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) ([]Media, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return nil, err
		}

		return listMedia(ctx, siteID, ids)
	})
}

// listMedia assumes the caller already runs inside the site's tenant scope.
func listMedia(ctx context.Context, siteID uuid.UUID, ids []uuid.UUID) ([]Media, error) {
	if len(ids) == 0 {
		return []Media{}, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, 0, len(ids)+1)
	args = append(args, siteID)
	for _, id := range ids {
		args = append(args, id)
	}

	return db.Select[Media](ctx, `
		SELECT id, site_id, path, name, content_type, size, created_at
		FROM media
		WHERE site_id = ? AND id IN (`+placeholders+`)`, args...)
}

func mediaByID(ctx context.Context, siteID, mediaID uuid.UUID) (Media, error) {
	row, err := db.SelectOne[Media](ctx, `
		SELECT id, site_id, path, name, content_type, size, created_at
		FROM media
		WHERE id = ? AND site_id = ?`, mediaID, siteID)
	if db.IsNotFound(err) {
		return Media{}, ErrMediaNotFound
	}

	return row, err
}

// requireMedia reports whether the site holds the image a page version names.
func requireMedia(ctx context.Context, siteID, mediaID uuid.UUID) error {
	var found uuid.UUID
	err := db.SelectOneInto(ctx, &found,
		`SELECT id FROM media WHERE id = ? AND site_id = ?`, mediaID, siteID)
	if db.IsNotFound(err) {
		return ErrMediaNotFound
	}

	return err
}
