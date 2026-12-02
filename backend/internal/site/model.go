// Package site owns sites and their domains.
package site

import (
	"errors"

	"github.com/google/uuid"
)

// PermissionManage is required to manage sites in the workspace.
const PermissionManage = "site:manage"

// Errors returned by the site service.
var (
	ErrNotFound       = errors.New("site not found")
	ErrInvalidName    = errors.New("invalid site name")
	ErrInvalidHost    = errors.New("invalid host")
	ErrHostTaken      = errors.New("host already belongs to a site")
	ErrDomainNotFound = errors.New("domain not found")
	ErrLastDomain     = errors.New("a site must keep at least one domain")
)

// Site is one customer site, addressed by its primary domain.
type Site struct {
	ID   uuid.UUID
	Name string
	Host string
}

// Domain is one host of a site. The oldest domain is the primary one, so it is
// what Site.Host returns.
type Domain struct {
	Host string
}

// Viewer is the caller of a site read: the user and whether they manage the
// whole workspace.
type Viewer struct {
	UserID    uuid.UUID
	Workspace bool
}
