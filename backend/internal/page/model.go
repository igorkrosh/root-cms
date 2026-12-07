// Package page owns pages, mutable versions and publishing. The public renderer
// reads the version the page rolls out; versions never reach a visitor except
// through a signed preview link.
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

// PageStatus is the lifecycle of a page.
type PageStatus string

// Page statuses. A new page starts as a draft.
const (
	StatusDraft     PageStatus = "draft"
	StatusPublished PageStatus = "published"
	StatusHidden    PageStatus = "hidden"
)

// Errors returned by the page service.
var (
	ErrNotFound         = errors.New("page not found")
	ErrInvalidPath      = errors.New("invalid page path")
	ErrInvalidTitle     = errors.New("invalid page title")
	ErrInvalidName      = errors.New("invalid version name")
	ErrPathTaken        = errors.New("page path already exists")
	ErrVersionConflict  = errors.New("version revision conflict")
	ErrVersionInUse     = errors.New("the version is selected by the page")
	ErrTemplateNotFound = errors.New("page template not found")
)

// Block is one component instance. Props are data; the component owns their
// schema.
type Block struct {
	ID     string         `json:"id"`
	SlotID string         `json:"slot_id,omitempty"`
	Type   string         `json:"type"`
	Label  string         `json:"label,omitempty"`
	Props  map[string]any `json:"props"`
}

// SEO is the per-version search metadata.
type SEO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Page is the identity of a page, its status and the version it rolls out.
// Title is derived: the published version, then the most recently updated
// version, then the path.
type Page struct {
	ID                       uuid.UUID
	SiteID                   uuid.UUID
	Path                     string
	Title                    string
	Status                   PageStatus
	TemplateID               uuid.UUID
	TemplateName             string
	TemplateCurrentVersionID uuid.UUID
	CreatedBy                uuid.UUID
	AuthorEmail              string
	PublishedVersionID       uuid.UUID
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

// Published reports whether the page is live at its public path.
func (p Page) Published() bool {
	return p.Status == StatusPublished
}

// Content is the renderable part of a version.
type Content struct {
	Title  string
	SEO    SEO
	Layout string
	Blocks []Block
}

// Version is one mutable content document of a page.
type Version struct {
	ID                  uuid.UUID
	SiteID              uuid.UUID
	PageID              uuid.UUID
	Title               string
	SEO                 SEO
	Blocks              []Block
	OrphanBlocks        []Block
	Layout              string
	TemplateVersionID   uuid.UUID
	AuthorID            uuid.UUID
	AuthorEmail         string
	ActorKind           string
	Name                string
	ForkedFromVersionID uuid.UUID
	Revision            int64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// Content returns the renderable part of the version.
func (v Version) Content() Content {
	return Content{Title: v.Title, SEO: v.SEO, Layout: v.Layout, Blocks: v.Blocks}
}

// PageDetail is a page with the version it currently rolls out.
type PageDetail struct {
	Page             Page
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
// overlay and injected in cmd. An error is an infrastructure failure, a problem
// is invalid content.
type Validator interface {
	Validate(ctx context.Context, siteID uuid.UUID, blocks []Block) ([]Block, []Problem, error)
}

// TemplateContent is a template version with blocks instantiated from the
// component examples.
type TemplateContent struct {
	TemplateVersionID uuid.UUID
	Layout            string
	Blocks            []Block
}

// TemplateSource is the page's view of page templates. It is implemented by the
// content overlay and injected in cmd. The page feature never imports content.
type TemplateSource interface {
	// Current returns the current version of a template with every slot
	// instantiated from the component example.
	Current(ctx context.Context, siteID, templateID uuid.UUID) (TemplateContent, error)

	// Validate checks blocks against one immutable template version and returns
	// them in template order. Unknown, missing, duplicated or retyped slots are
	// problems, not infrastructure errors.
	Validate(
		ctx context.Context,
		siteID, templateVersionID uuid.UUID,
		blocks []Block,
	) ([]Block, []Problem, error)
}
