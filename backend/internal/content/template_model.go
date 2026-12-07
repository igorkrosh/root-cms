package content

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"root-cms/internal/page"
)

// Page template limits.
const (
	maxPageTemplateNameLength        = 120
	maxPageTemplateVersionNameLength = 500
	defaultLayout                    = "base"
	initialTemplateVersionName       = "Initial version"
)

// Errors returned by the page template service.
var (
	ErrPageTemplateNotFound           = errors.New("page template not found")
	ErrPageTemplateVersionNotFound    = errors.New("page template version not found")
	ErrPageTemplateNameTaken          = errors.New("page template name already exists")
	ErrPageTemplateInUse              = errors.New("page template is used by a page")
	ErrInvalidPageTemplateName        = errors.New("invalid page template name")
	ErrInvalidPageTemplateVersionName = errors.New("invalid page template version name")
	ErrInvalidPageTemplateLayout      = errors.New("invalid page template layout")
	ErrTemplateRolloutInProgress      = errors.New("a rollout for this page template is already active")
	ErrTemplateRolloutNotFound        = errors.New("page template rollout not found")
)

// TemplateSlot is one position in a template version. It has no content: the
// page supplies props.
type TemplateSlot struct {
	SlotID string `json:"slot_id"`
	Type   string `json:"type"`
	Label  string `json:"label,omitempty"`
}

// PageTemplate is a reusable page structure and the current version pages pin
// when they are created from it.
type PageTemplate struct {
	ID               uuid.UUID
	SiteID           uuid.UUID
	Name             string
	VersionName      string
	Layout           string
	CurrentVersionID uuid.UUID
	Blocks           []TemplateSlot
	RemovedBlocks    []TemplateSlot
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// PageTemplateSummary is the list view: identity, layout and current version.
type PageTemplateSummary struct {
	ID               uuid.UUID
	Name             string
	Layout           string
	CurrentVersionID uuid.UUID
	UpdatedAt        time.Time
}

// TemplateVersion is one immutable structure snapshot.
type TemplateVersion struct {
	ID          uuid.UUID
	TemplateID  uuid.UUID
	Name        string
	Layout      string
	Slots       []TemplateSlot
	AuthorID    uuid.UUID
	AuthorEmail string
	ActorKind   string
	CreatedAt   time.Time
}

// TemplateVersionSummary is the version table row.
type TemplateVersionSummary struct {
	ID                     uuid.UUID
	Name                   string
	Layout                 string
	SlotCount              int
	IsCurrent              bool
	PinnedPageVersionCount int64
	AuthorID               uuid.UUID
	AuthorEmail            string
	ActorKind              string
	CreatedAt              time.Time
}

// PageTemplateUsage is one page bound to the template.
type PageTemplateUsage struct {
	PageID       uuid.UUID
	Path         string
	PageStatus   page.PageStatus
	VersionCount int64
	UpdatedAt    time.Time
}

// Template rollout statuses.
const (
	TemplateRolloutQueued    = "queued"
	TemplateRolloutRunning   = "running"
	TemplateRolloutCompleted = "completed"
	TemplateRolloutFailed    = "failed"
)

// PageTemplateRollout tracks one background repin of every bound page.
type PageTemplateRollout struct {
	ID         uuid.UUID
	TemplateID uuid.UUID
	VersionID  uuid.UUID
	Status     string
	Total      int
	Processed  int
	Skipped    int
	Failed     int
	Error      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Viewer is the read scope of the caller.
type Viewer struct {
	UserID    uuid.UUID
	Workspace bool
}

// Actor is the caller of a write; Kind is recorded on template versions.
type Actor struct {
	UserID    uuid.UUID
	Workspace bool
	Kind      string
}

// Viewer projects the actor to the read scope.
func (a Actor) Viewer() Viewer {
	return Viewer{UserID: a.UserID, Workspace: a.Workspace}
}

// Access decides whether a user may work on a site. It is implemented by the
// site feature and injected in cmd.
type Access interface {
	Site(ctx context.Context, siteID, userID uuid.UUID, workspace bool) (host string, ok bool, err error)
}
