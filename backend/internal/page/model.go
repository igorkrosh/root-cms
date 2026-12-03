// Package page owns pages, personal drafts, immutable versions and the
// published pointer. The public renderer reads published content; drafts never
// reach a visitor except through a signed preview link.
package page

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Permissions required by page mutations.
const (
	PermissionWrite   = "content:write"
	PermissionPublish = "content:publish"
)

// Actor kinds recorded on versions.
const (
	ActorHuman = "human"
	ActorAgent = "agent"
	ActorMCP   = "mcp"
)

// Errors returned by the page service.
var (
	ErrNotFound             = errors.New("page not found")
	ErrInvalidPath          = errors.New("invalid page path")
	ErrInvalidTitle         = errors.New("invalid page title")
	ErrInvalidMessage       = errors.New("invalid version message")
	ErrPathTaken            = errors.New("page path already exists")
	ErrDraftConflict        = errors.New("draft version conflict")
	ErrVersionPublished     = errors.New("the version is currently published")
	ErrConfirmationRequired = errors.New("version deletion requires confirmation")
)

// Block is one component instance. Props are data; the component owns their
// schema.
type Block struct {
	ID    string         `json:"id"`
	Type  string         `json:"type"`
	Props map[string]any `json:"props"`
}

// SEO is the per-draft and per-version search metadata.
type SEO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Page is the identity of a page and the published pointer. Title is derived
// for the viewer: their draft, then the published version, then the path.
type Page struct {
	ID                 uuid.UUID
	SiteID             uuid.UUID
	Path               string
	Title              string
	CreatedBy          uuid.UUID
	AuthorEmail        string
	PublishedVersionID uuid.UUID
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Published reports whether the page has a public version.
func (p Page) Published() bool {
	return p.PublishedVersionID != uuid.Nil
}

// Draft is one user's mutable working copy of a page.
type Draft struct {
	ID            uuid.UUID
	SiteID        uuid.UUID
	PageID        uuid.UUID
	AuthorID      uuid.UUID
	BaseVersionID uuid.UUID
	Title         string
	SEO           SEO
	Blocks        []Block
	Version       int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Content is the part shared by a draft and a version, used by previews.
type Content struct {
	Title  string
	SEO    SEO
	Blocks []Block
}

// Version is one immutable snapshot of a page.
type Version struct {
	ID          uuid.UUID
	SiteID      uuid.UUID
	PageID      uuid.UUID
	Title       string
	SEO         SEO
	Blocks      []Block
	AuthorID    uuid.UUID
	ActorKind   string
	Message     string
	PublishedAt *time.Time
	CreatedAt   time.Time
}

// Content returns the renderable part of the version.
func (v Version) Content() Content {
	return Content{Title: v.Title, SEO: v.SEO, Blocks: v.Blocks}
}

// PageDetail is a page with the caller's draft and the published version.
type PageDetail struct {
	Page             Page
	Draft            *Draft
	PublishedVersion *Version
}

// PublishedPage is what the public renderer needs: the page identity and the
// version the published pointer selects.
type PublishedPage struct {
	PageID  uuid.UUID
	SiteID  uuid.UUID
	Path    string
	Version Version
}

// Viewer is the caller of a read: the user and whether they manage the whole
// workspace.
type Viewer struct {
	UserID    uuid.UUID
	Workspace bool
}

// Actor is the caller of a write; Kind is recorded on versions.
type Actor struct {
	UserID    uuid.UUID
	Workspace bool
	Kind      string
}

// Viewer projects the actor to the read scope.
func (a Actor) Viewer() Viewer {
	return Viewer{UserID: a.UserID, Workspace: a.Workspace}
}

// Problem is one machine-readable validation failure.
type Problem struct {
	Code    string
	Message string
	Pointer string
}

// ValidationError carries every block problem, not only the first one.
type ValidationError struct {
	Problems []Problem
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid blocks: %d problem(s)", len(e.Problems))
}

// Access decides whether a user may work on a site and returns its primary
// host for preview links. It is implemented by the site feature and injected in
// cmd.
type Access interface {
	Site(ctx context.Context, siteID, userID uuid.UUID, workspace bool) (host string, ok bool, err error)
}

// Validator validates and normalizes blocks. It is implemented by the content
// overlay and injected in cmd.
type Validator interface {
	Validate(blocks []Block) ([]Block, []Problem)
}
