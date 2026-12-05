package content

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"root-cms/internal/page"
)

// PatternType is the reserved block type that pins a pattern version. It is not
// a theme component: the renderer expands it before rendering.
const PatternType = "pattern"

// Pattern name limits.
const maxPatternNameLength = 120

// Errors returned by the pattern service.
var (
	ErrPatternNotFound        = errors.New("pattern not found")
	ErrPatternVersionNotFound = errors.New("pattern version not found")
	ErrPatternNameTaken       = errors.New("pattern name already exists")
	ErrPatternInUse           = errors.New("pattern is used by a page version")
	ErrRolloutInProgress      = errors.New("a rollout for this pattern is already active")
	ErrRolloutNotFound        = errors.New("pattern rollout not found")
	ErrInvalidPatternName     = errors.New("invalid pattern name")
)

// PatternProps is the props object of a pattern block.
type PatternProps struct {
	PatternID        string `json:"pattern_id"`
	PatternVersionID string `json:"pattern_version_id"`
}

// Pattern is a reusable composition and the version a page pins on insert.
type Pattern struct {
	ID               uuid.UUID
	SiteID           uuid.UUID
	Name             string
	CurrentVersionID uuid.UUID
	Blocks           []page.Block
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// PatternSummary is the list view: identity and the current version, no blocks.
type PatternSummary struct {
	ID               uuid.UUID
	Name             string
	CurrentVersionID uuid.UUID
	UpdatedAt        time.Time
}

// PatternUsage is one page version that references the pattern.
type PatternUsage struct {
	PageID      uuid.UUID
	Path        string
	PageStatus  page.PageStatus
	VersionID   uuid.UUID
	VersionName string
	Revision    int64
}

// Rollout statuses.
const (
	RolloutQueued    = "queued"
	RolloutRunning   = "running"
	RolloutCompleted = "completed"
	RolloutFailed    = "failed"
)

// PatternRollout tracks one background repin of every reference.
type PatternRollout struct {
	ID        uuid.UUID
	PatternID uuid.UUID
	VersionID uuid.UUID
	Status    string
	Total     int
	Processed int
	Skipped   int
	Failed    int
	Error     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Viewer is the read scope of the caller.
type Viewer struct {
	UserID    uuid.UUID
	Workspace bool
}

// Actor is the caller of a write; Kind is recorded on pattern versions.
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
