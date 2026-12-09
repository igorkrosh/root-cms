package models

import (
	"time"
	"uuid"
)

// Site is one customer site. It is workspace metadata: the table has no
// site_id of its own, and reads are filtered by membership or site:manage.
type Site struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SiteDomain is one host of a site. The oldest one is the primary domain.
type SiteDomain struct {
	Host      string    `json:"host"`
	SiteID    uuid.UUID `json:"site_id"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName names the table explicitly; the type would derive `site_domains`
// anyway, and the comment keeps the mapping visible.
func (SiteDomain) TableName() string {
	return "site_domains"
}

// Membership grants a user access to a site.
type Membership struct {
	SiteID    uuid.UUID `json:"site_id"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName names the join table explicitly.
func (Membership) TableName() string {
	return "memberships"
}
