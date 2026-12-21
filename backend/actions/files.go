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

	"github.com/igorkrosh/root-cms/backend/support/svg"
	"github.com/igorkrosh/root-cms/backend/support/tenant"
)

const (
	// maxFileName caps the editor-facing name of a file.
	maxFileName = 200
	// fileURLPrefix is where the public disk mounts uploads.
	fileURLPrefix = "/storage/"
	// maxFileBytes matches the upload rule's 8192 kilobytes.
	maxFileBytes = 8192 << 10
)

var (
	// ErrFileNotFound answers 404 for an unknown file of the site.
	ErrFileNotFound = errors.New("file not found")
)

// FileInvalidError names an upload or a rename the action rejected after
// validation. Field is the request field the panel shows the reason under.
type FileInvalidError struct {
	Field  string
	Reason string
}

func (e *FileInvalidError) Error() string { return e.Reason }

// File is one uploaded file of a site. Images are files whose content type is
// image/*.
type File struct {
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
func (f File) URL() string { return fileURLPrefix + f.Path }

// Alt is the editor-facing name, falling back to the stored file's uuid.
func (f File) Alt() string {
	if name := strings.TrimSpace(f.Name); name != "" {
		return name
	}

	base := path.Base(f.Path)

	return strings.TrimSuffix(base, path.Ext(base))
}

// Extension is the detected file extension stored with the file, lower-case.
func (f File) Extension() string {
	return strings.ToLower(strings.TrimPrefix(path.Ext(f.Path), "."))
}

// CreateFile validates and stores an uploaded file for the site. Active
// content that could execute on a site host is rejected; SVG is allowed only
// after passing the drawing-only allowlist.
func CreateFile(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	upload *web.Upload,
	name string,
) (File, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > maxFileName {
		return File{}, &FileInvalidError{Field: "name", Reason: "The name is too long."}
	}
	if upload == nil || upload.Size <= 0 || upload.Size > maxFileBytes {
		return File{}, &FileInvalidError{Field: "file", Reason: "The file is too large."}
	}

	contentType := upload.ContentType()
	extension := upload.Extension()
	isSVG := contentType == "image/svg+xml" || strings.EqualFold(path.Ext(upload.Name), ".svg")
	if isSVG {
		document, err := upload.Open()
		if err != nil {
			return File{}, err
		}
		invalid := svg.Validate(document)
		document.Close()
		if invalid != nil {
			return File{}, &FileInvalidError{Field: "file", Reason: "The SVG contains content that is not allowed."}
		}
	} else if isActiveContent(contentType, extension) {
		return File{}, &FileInvalidError{Field: "file", Reason: "This file type is not allowed."}
	}

	return tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (File, error) {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return File{}, err
		}

		fileID := uuid.NewV7()
		filename := fileID.String()
		if extension != "" {
			filename += "." + extension
		}
		directory := "files/" + siteID.String()
		disk := storage.From(ctx).Disk("public")
		stored, err := upload.StoreAs(ctx, disk, directory, filename)
		if err != nil {
			return File{}, err
		}

		created := File{
			ID:          fileID,
			SiteID:      siteID,
			Path:        stored,
			Name:        name,
			ContentType: contentType,
			Size:        upload.Size,
			CreatedAt:   time.Now(),
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO files (id, site_id, path, name, content_type, size, created_by, actor_kind)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			created.ID, created.SiteID, created.Path, created.Name,
			created.ContentType, created.Size, actor.UserID, actor.Kind); err != nil {
			// Best effort: do not leave a file no row points at.
			_ = disk.Delete(ctx, stored)
			return File{}, err
		}

		return created, nil
	})
}

// RenameFile changes the editor-facing name of a file.
func RenameFile(
	ctx context.Context,
	actor Actor,
	siteID, fileID uuid.UUID,
	name string,
) (File, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > maxFileName {
		return File{}, &FileInvalidError{Field: "name", Reason: "The name is too long."}
	}

	return tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (File, error) {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return File{}, err
		}
		result, err := db.Exec(ctx, `
			UPDATE files SET name = ?
			WHERE id = ? AND site_id = ?`, name, fileID, siteID)
		if err != nil {
			return File{}, err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return File{}, err
		}
		if affected == 0 {
			return File{}, ErrFileNotFound
		}

		return fileByID(ctx, siteID, fileID)
	})
}

// ListFilesByID returns the site's files among ids, in no particular order.
func ListFilesByID(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	ids []uuid.UUID,
) ([]File, error) {
	if len(ids) == 0 {
		return []File{}, nil
	}

	return tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) ([]File, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return nil, err
		}

		return listFiles(ctx, siteID, ids)
	})
}

// listFiles assumes the caller already runs inside the site's tenant scope.
func listFiles(ctx context.Context, siteID uuid.UUID, ids []uuid.UUID) ([]File, error) {
	if len(ids) == 0 {
		return []File{}, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, 0, len(ids)+1)
	args = append(args, siteID)
	for _, id := range ids {
		args = append(args, id)
	}

	return db.Select[File](ctx, `
		SELECT id, site_id, path, name, content_type, size, created_at
		FROM files
		WHERE site_id = ? AND id IN (`+placeholders+`)`, args...)
}

func fileByID(ctx context.Context, siteID, fileID uuid.UUID) (File, error) {
	row, err := db.SelectOne[File](ctx, `
		SELECT id, site_id, path, name, content_type, size, created_at
		FROM files
		WHERE id = ? AND site_id = ?`, fileID, siteID)
	if db.IsNotFound(err) {
		return File{}, ErrFileNotFound
	}

	return row, err
}

// isActiveContent reports whether a non-SVG upload could execute on a site
// host when served from /storage.
func isActiveContent(contentType, extension string) bool {
	switch contentType {
	case "text/html", "application/xhtml+xml", "application/javascript", "text/javascript",
		"application/ecmascript", "text/ecmascript", "application/xml", "text/xml":
		return true
	}

	switch strings.ToLower(extension) {
	case "html", "htm", "xhtml", "shtml", "js", "mjs", "cjs", "xml", "xsl", "xslt":
		return true
	}

	return false
}
