// Package page owns pages, their immutable revisions and the published
// pointer. The public renderer reads published content; drafts never reach a
// visitor.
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

// Actor kinds recorded on every revision.
const (
	ActorHuman = "human"
	ActorAgent = "agent"
	ActorMCP   = "mcp"
)

// Errors returned by the page service.
var (
	ErrNotFound         = errors.New("page not found")
	ErrInvalidPath      = errors.New("invalid page path")
	ErrInvalidTitle     = errors.New("invalid page title")
	ErrInvalidMessage   = errors.New("invalid revision message")
	ErrPathTaken        = errors.New("page path already exists")
	ErrNothingToPublish = errors.New("page has no draft to publish")
	ErrRevisionNotFound = errors.New("revision does not belong to the page")
)

// Block is one component instance. Props are data; the component owns their
// schema.
type Block struct {
	ID    string         `json:"id"`
	Type  string         `json:"type"`
	Props map[string]any `json:"props"`
}

// SEO is the per-revision search metadata.
type SEO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Page is the identity of a page and its pointers. The content lives in the
// revisions the pointers reference.
type Page struct {
	ID                  uuid.UUID
	SiteID              uuid.UUID
	Path                string
	Title               string
	DraftRevisionID     uuid.UUID
	PublishedRevisionID uuid.UUID
	AuthorID            uuid.UUID
	AuthorEmail         string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// Published reports whether the page has a public revision.
func (p Page) Published() bool {
	return p.PublishedRevisionID != uuid.Nil
}

// Revision is one immutable snapshot of a page.
type Revision struct {
	ID        uuid.UUID
	SiteID    uuid.UUID
	PageID    uuid.UUID
	Title     string
	SEO       SEO
	Blocks    []Block
	AuthorID  uuid.UUID
	ActorKind string
	Message   string
	CreatedAt time.Time
}

// PageDetail is a page together with its current draft.
type PageDetail struct {
	Page  Page
	Draft Revision
}

// PublishedPage is what the public renderer needs: the page identity and the
// revision the published pointer selects.
type PublishedPage struct {
	PageID   uuid.UUID
	SiteID   uuid.UUID
	Path     string
	Revision Revision
}

// Viewer is the caller of a read: the user and whether they manage the whole
// workspace.
type Viewer struct {
	UserID    uuid.UUID
	Workspace bool
}

// Actor is the caller of a write; Kind is recorded on the revision.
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
