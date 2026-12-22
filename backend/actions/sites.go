// Package actions holds the domain operations the handlers call. Every site
// query runs in a transaction with the Postgres RLS scope applied.
package actions

import (
	"context"
	"errors"
	"net"
	"strings"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/db"

	"github.com/igorkrosh/root-cms/backend/support/tenant"
	"github.com/igorkrosh/root-cms/backend/support/themes"
)

const (
	maxSiteNameLength = 120
	defaultLimit      = 50
	maxLimit          = 100
)

var (
	// ErrSiteNotFound answers 404: the site does not exist, or the caller is
	// not a member of it.
	ErrSiteNotFound = errors.New("site not found")
	// ErrInvalidName rejects an empty or too long name.
	ErrInvalidName = errors.New("invalid site name")
	// ErrInvalidHost rejects a value that is not a DNS name.
	ErrInvalidHost = errors.New("invalid host")
	// ErrUnknownTheme rejects a theme the code does not install.
	ErrUnknownTheme = errors.New("unknown theme")
	// ErrHostTaken rejects a domain that already belongs to a site.
	ErrHostTaken = errors.New("host already belongs to a site")
	// ErrDomainNotFound answers 404 for an unknown domain of a known site.
	ErrDomainNotFound = errors.New("domain not found")
	// ErrLastDomain refuses to remove the only domain of a site.
	ErrLastDomain = errors.New("a site must keep at least one domain")
)

// Viewer is the caller of a site read: the user and whether they manage the
// whole workspace.
type Viewer struct {
	UserID    string
	Workspace bool
}

// Site is the API shape of a site: the identity, the name, the theme and the
// primary domain.
type Site struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Theme string    `json:"theme"`
	Host  string    `json:"host"`
}

// SiteChanges are the optional fields of a site update. A nil field keeps the
// stored value.
type SiteChanges struct {
	Name  *string
	Theme *string
}

// Domain is one host of a site.
type Domain struct {
	Host string
}

type sitePage struct {
	Items []Site
	Total int64
}

type domainPage struct {
	Items []Domain
	Total int64
}

// List returns a page of sites visible to the viewer and the total count.
func List(ctx context.Context, viewer Viewer, limit, offset int) ([]Site, int64, error) {
	limit, offset = pageBounds(limit, offset)

	page, err := tenant.Value(ctx, scopeFor(viewer), func(ctx context.Context) (sitePage, error) {
		sites, err := db.Select[Site](ctx, `
			SELECT s.id, s.name, s.theme,
			       COALESCE((
			           SELECT d.host
			           FROM site_domains d
			           WHERE d.site_id = s.id
			           ORDER BY d.created_at, d.host
			           LIMIT 1
			       ), '') AS host
			FROM sites s
			WHERE ?::boolean OR EXISTS (
			    SELECT 1 FROM memberships m
			    WHERE m.site_id = s.id AND m.user_id = ?
			)
			ORDER BY s.created_at, s.id
			LIMIT ? OFFSET ?`,
			viewer.Workspace, viewer.UserID, limit, offset,
		)
		if err != nil {
			return sitePage{}, err
		}

		total, err := db.SelectOne[int64](ctx, `
			SELECT count(*)
			FROM sites s
			WHERE ?::boolean OR EXISTS (
			    SELECT 1 FROM memberships m
			    WHERE m.site_id = s.id AND m.user_id = ?
			)`,
			viewer.Workspace, viewer.UserID,
		)
		if err != nil {
			return sitePage{}, err
		}

		return sitePage{Items: sites, Total: total}, nil
	})
	if err != nil {
		return nil, 0, err
	}

	return page.Items, page.Total, nil
}

// Get returns one site the viewer can access.
func Get(ctx context.Context, viewer Viewer, id uuid.UUID) (Site, error) {
	return tenant.Value(ctx, scopeFor(viewer), func(ctx context.Context) (Site, error) {
		return get(ctx, viewer, id)
	})
}

// Create inserts the site, its primary domain and the creator's membership in
// one transaction.
func Create(ctx context.Context, userID, name, host string) (Site, error) {
	name, err := normalizeName(name)
	if err != nil {
		return Site{}, err
	}
	host, ok := NormalizeHost(host)
	if !ok {
		return Site{}, ErrInvalidHost
	}

	created := Site{ID: uuid.NewV7(), Name: name, Theme: "default", Host: host}
	err = tenant.Run(ctx, tenant.Scope{
		SiteID: created.ID,
		UserID: userID,
		Host:   host,
	}, func(ctx context.Context) error {
		_, err := db.Exec(ctx,
			`INSERT INTO sites (id, name) VALUES (?, ?)`,
			created.ID, created.Name,
		)
		if err != nil {
			return err
		}

		if _, err := db.Exec(ctx,
			`INSERT INTO site_domains (host, site_id) VALUES (?, ?)`,
			host, created.ID,
		); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrHostTaken
			}

			return err
		}

		_, err = db.Exec(ctx,
			`INSERT INTO memberships (site_id, user_id) VALUES (?, ?)`,
			created.ID, userID,
		)

		return err
	})
	if err != nil {
		return Site{}, err
	}

	return created, nil
}

// Update changes a site's name and theme. The caller must manage the workspace.
func Update(ctx context.Context, viewer Viewer, id uuid.UUID, changes SiteChanges) (Site, error) {
	var name, theme string
	if changes.Name != nil {
		normalized, err := normalizeName(*changes.Name)
		if err != nil {
			return Site{}, err
		}
		name = normalized
	}
	if changes.Theme != nil {
		theme = strings.ToLower(strings.TrimSpace(*changes.Theme))
		if !themes.Exists(theme) {
			return Site{}, ErrUnknownTheme
		}
	}

	return tenant.Value(ctx, scopeFor(viewer), func(ctx context.Context) (Site, error) {
		current, err := get(ctx, viewer, id)
		if err != nil {
			return Site{}, err
		}
		if changes.Name != nil {
			current.Name = name
		}
		if changes.Theme != nil {
			current.Theme = theme
		}

		_, err = db.Exec(ctx,
			`UPDATE sites SET name = ?, theme = ?, updated_at = now() WHERE id = ?`,
			current.Name, current.Theme, id,
		)
		if err != nil {
			return Site{}, err
		}

		return get(ctx, viewer, id)
	})
}

// Delete removes a site and, by cascade, its domains and memberships. The
// caller must manage the workspace.
func Delete(ctx context.Context, viewer Viewer, id uuid.UUID) error {
	return tenant.Run(ctx, scopeFor(viewer), func(ctx context.Context) error {
		result, err := db.Exec(ctx, `DELETE FROM sites WHERE id = ?`, id)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrSiteNotFound
		}

		return nil
	})
}

// Domains returns a page of the site's domains, oldest first, and the total
// count. The caller must manage the workspace.
func Domains(ctx context.Context, viewer Viewer, id uuid.UUID, limit, offset int) ([]Domain, int64, error) {
	limit, offset = pageBounds(limit, offset)

	page, err := tenant.Value(ctx, scopeFor(viewer), func(ctx context.Context) (domainPage, error) {
		if err := requireSite(ctx, id); err != nil {
			return domainPage{}, err
		}

		hosts, err := db.Select[string](ctx, `
			SELECT host FROM site_domains
			WHERE site_id = ?
			ORDER BY created_at, host
			LIMIT ? OFFSET ?`, id, limit, offset)
		if err != nil {
			return domainPage{}, err
		}

		total, err := db.SelectOne[int64](ctx,
			`SELECT count(*) FROM site_domains WHERE site_id = ?`, id)
		if err != nil {
			return domainPage{}, err
		}

		domains := make([]Domain, 0, len(hosts))
		for _, host := range hosts {
			domains = append(domains, Domain{Host: host})
		}

		return domainPage{Items: domains, Total: total}, nil
	})
	if err != nil {
		return nil, 0, err
	}

	return page.Items, page.Total, nil
}

// AddDomain attaches a normalized host to the site. The caller must manage the
// workspace.
func AddDomain(ctx context.Context, viewer Viewer, id uuid.UUID, raw string) (Domain, error) {
	host, ok := NormalizeHost(raw)
	if !ok {
		return Domain{}, ErrInvalidHost
	}

	err := tenant.Run(ctx, scopeFor(viewer), func(ctx context.Context) error {
		if err := requireSite(ctx, id); err != nil {
			return err
		}

		_, err := db.Exec(ctx,
			`INSERT INTO site_domains (host, site_id) VALUES (?, ?)`,
			host, id,
		)
		if db.IsUniqueViolation(err) {
			return ErrHostTaken
		}

		return err
	})
	if err != nil {
		return Domain{}, err
	}

	return Domain{Host: host}, nil
}

// RemoveDomain detaches a host from the site; the last domain is protected.
// The caller must manage the workspace.
func RemoveDomain(ctx context.Context, viewer Viewer, id uuid.UUID, raw string) error {
	host, ok := NormalizeHost(raw)
	if !ok {
		return ErrInvalidHost
	}

	return tenant.Run(ctx, scopeFor(viewer), func(ctx context.Context) error {
		var locked uuid.UUID
		err := db.SelectOneInto(ctx, &locked,
			`SELECT id FROM sites WHERE id = ? FOR UPDATE`, id)
		if db.IsNotFound(err) {
			return ErrSiteNotFound
		}
		if err != nil {
			return err
		}

		var existing string
		err = db.SelectOneInto(ctx, &existing,
			`SELECT host FROM site_domains WHERE site_id = ? AND host = ?`, id, host)
		if db.IsNotFound(err) {
			return ErrDomainNotFound
		}
		if err != nil {
			return err
		}

		total, err := db.SelectOne[int64](ctx,
			`SELECT count(*) FROM site_domains WHERE site_id = ?`, id)
		if err != nil {
			return err
		}
		if total <= 1 {
			return ErrLastDomain
		}

		_, err = db.Exec(ctx,
			`DELETE FROM site_domains WHERE site_id = ? AND host = ?`, id, host)

		return err
	})
}

// NormalizeHost accepts lowercase DNS names, optionally with a port or a
// trailing dot; SNI may carry either. Anything else is rejected.
func NormalizeHost(raw string) (string, bool) {
	host := strings.TrimSpace(raw)
	if withoutPort, _, err := net.SplitHostPort(host); err == nil {
		host = withoutPort
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" || len(host) > 253 {
		return "", false
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", false
		}
		for _, r := range label {
			switch {
			case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			default:
				return "", false
			}
		}
	}

	return host, true
}

func get(ctx context.Context, viewer Viewer, id uuid.UUID) (Site, error) {
	site, err := db.SelectOne[Site](ctx, `
		SELECT s.id, s.name, s.theme,
		       COALESCE((
		           SELECT d.host
		           FROM site_domains d
		           WHERE d.site_id = s.id
		           ORDER BY d.created_at, d.host
		           LIMIT 1
		       ), '') AS host
		FROM sites s
		WHERE s.id = ? AND (?::boolean OR EXISTS (
		    SELECT 1 FROM memberships m
		    WHERE m.site_id = s.id AND m.user_id = ?
		))`,
		id, viewer.Workspace, viewer.UserID,
	)
	if db.IsNotFound(err) {
		return Site{}, ErrSiteNotFound
	}
	if err != nil {
		return Site{}, err
	}

	return site, nil
}

func requireSite(ctx context.Context, id uuid.UUID) error {
	var found uuid.UUID
	err := db.SelectOneInto(ctx, &found, `SELECT id FROM sites WHERE id = ?`, id)
	if db.IsNotFound(err) {
		return ErrSiteNotFound
	}

	return err
}

func scopeFor(viewer Viewer) tenant.Scope {
	return tenant.Scope{UserID: viewer.UserID, Workspace: viewer.Workspace}
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxSiteNameLength {
		return "", ErrInvalidName
	}

	return name, nil
}

func pageBounds(limit, offset int) (int, int) {
	switch {
	case limit <= 0:
		limit = defaultLimit
	case limit > maxLimit:
		limit = maxLimit
	}
	if offset < 0 {
		offset = 0
	}

	return limit, offset
}
