package site

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"root-cms/internal/shared/database"
	"root-cms/internal/shared/sqlc"
)

// Repository reads and writes sites over sqlc. Every call runs in a scoped
// transaction, so RLS filters what the role can see.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository binds the repository to the shared pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Create inserts the site, its primary domain and the creator's membership in
// one transaction.
func (r *Repository) Create(
	ctx context.Context,
	userID uuid.UUID,
	name, host string,
) (Site, error) {
	created := Site{ID: uuid.New(), Name: name, Host: host}

	err := database.WithScope(ctx, r.pool, database.Scope{
		SiteID: created.ID,
		UserID: userID,
		Host:   host,
	}, func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.CreateSite(ctx, sqlc.CreateSiteParams{
			ID:   created.ID,
			Name: name,
		}); err != nil {
			return fmt.Errorf("creating site: %w", err)
		}

		if err := q.AddSiteDomain(ctx, sqlc.AddSiteDomainParams{
			SiteID: created.ID,
			Host:   host,
		}); err != nil {
			return fmt.Errorf("adding domain: %w", err)
		}

		if err := q.AddMembership(ctx, sqlc.AddMembershipParams{
			SiteID: created.ID,
			UserID: userID,
		}); err != nil {
			return fmt.Errorf("adding membership: %w", err)
		}

		return nil
	})
	if err != nil {
		if isUniqueViolation(err) {
			return Site{}, ErrHostTaken
		}
		return Site{}, err
	}

	return created, nil
}

// List returns a page of sites visible to the viewer and the total count.
func (r *Repository) List(
	ctx context.Context,
	viewer Viewer,
	limit, offset int32,
) ([]Site, int64, error) {
	sites := []Site{}
	var total int64

	err := database.WithScope(ctx, r.pool, database.Scope{
		UserID:    viewer.UserID,
		Workspace: viewer.Workspace,
	}, func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if viewer.Workspace {
			rows, err := q.ListSites(ctx, sqlc.ListSitesParams{
				Limit:  limit,
				Offset: offset,
			})
			if err != nil {
				return fmt.Errorf("listing sites: %w", err)
			}
			for _, row := range rows {
				sites = append(sites, Site{ID: row.ID, Name: row.Name, Host: row.Host})
			}

			total, err = q.CountSites(ctx)
			if err != nil {
				return fmt.Errorf("counting sites: %w", err)
			}
			return nil
		}

		rows, err := q.ListMemberSites(ctx, sqlc.ListMemberSitesParams{
			UserID: viewer.UserID,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return fmt.Errorf("listing member sites: %w", err)
		}
		for _, row := range rows {
			sites = append(sites, Site{ID: row.ID, Name: row.Name, Host: row.Host})
		}

		total, err = q.CountMemberSites(ctx, viewer.UserID)
		if err != nil {
			return fmt.Errorf("counting member sites: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return sites, total, nil
}

// Get returns one site the viewer can access.
func (r *Repository) Get(ctx context.Context, viewer Viewer, id uuid.UUID) (Site, error) {
	var found Site

	err := database.WithScope(ctx, r.pool, scopeFor(viewer, id), func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetSite(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("getting site: %w", err)
		}

		found = Site{ID: row.ID, Name: row.Name, Host: row.Host}
		return nil
	})
	if err != nil {
		return Site{}, err
	}

	return found, nil
}

// Rename changes a site name.
func (r *Repository) Rename(
	ctx context.Context,
	viewer Viewer,
	id uuid.UUID,
	name string,
) (Site, error) {
	var renamed Site

	err := database.WithScope(ctx, r.pool, scopeFor(viewer, id), func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).RenameSite(ctx, sqlc.RenameSiteParams{
			ID:   id,
			Name: name,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("renaming site: %w", err)
		}

		renamed = Site{ID: row.ID, Name: row.Name, Host: row.Host}
		return nil
	})
	if err != nil {
		return Site{}, err
	}

	return renamed, nil
}

// Delete removes a site; domains and memberships go with it by cascade.
func (r *Repository) Delete(ctx context.Context, viewer Viewer, id uuid.UUID) error {
	return database.WithScope(ctx, r.pool, scopeFor(viewer, id), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if err := ensureSite(ctx, q, id); err != nil {
			return err
		}

		affected, err := q.DeleteSite(ctx, id)
		if err != nil {
			return fmt.Errorf("deleting site: %w", err)
		}
		if affected == 0 {
			return ErrNotFound
		}

		return nil
	})
}

// ListDomains returns a page of the site's domains and the total count.
func (r *Repository) ListDomains(
	ctx context.Context,
	viewer Viewer,
	id uuid.UUID,
	limit, offset int32,
) ([]Domain, int64, error) {
	domains := []Domain{}
	var total int64

	err := database.WithScope(ctx, r.pool, scopeFor(viewer, id), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if err := ensureSite(ctx, q, id); err != nil {
			return err
		}

		hosts, err := q.ListSiteDomains(ctx, sqlc.ListSiteDomainsParams{
			SiteID: id,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return fmt.Errorf("listing domains: %w", err)
		}
		for _, host := range hosts {
			domains = append(domains, Domain{Host: host})
		}

		total, err = q.CountSiteDomains(ctx, id)
		if err != nil {
			return fmt.Errorf("counting domains: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return domains, total, nil
}

// AddDomain attaches a host to the site.
func (r *Repository) AddDomain(
	ctx context.Context,
	viewer Viewer,
	id uuid.UUID,
	host string,
) (Domain, error) {
	err := database.WithScope(ctx, r.pool, scopeFor(viewer, id), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if err := ensureSite(ctx, q, id); err != nil {
			return err
		}

		if err := q.AddSiteDomain(ctx, sqlc.AddSiteDomainParams{
			SiteID: id,
			Host:   host,
		}); err != nil {
			return fmt.Errorf("adding domain: %w", err)
		}

		return nil
	})
	if err != nil {
		if isUniqueViolation(err) {
			return Domain{}, ErrHostTaken
		}
		return Domain{}, err
	}

	return Domain{Host: host}, nil
}

// RemoveDomain detaches a host from the site. The domain rows are locked so two
// removals cannot leave a site without a domain.
func (r *Repository) RemoveDomain(
	ctx context.Context,
	viewer Viewer,
	id uuid.UUID,
	host string,
) error {
	return database.WithScope(ctx, r.pool, scopeFor(viewer, id), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if err := ensureSite(ctx, q, id); err != nil {
			return err
		}

		hosts, err := q.LockSiteDomains(ctx, id)
		if err != nil {
			return fmt.Errorf("locking domains: %w", err)
		}
		if !slices.Contains(hosts, host) {
			return ErrDomainNotFound
		}
		if len(hosts) <= 1 {
			return ErrLastDomain
		}

		affected, err := q.DeleteSiteDomain(ctx, sqlc.DeleteSiteDomainParams{
			SiteID: id,
			Host:   host,
		})
		if err != nil {
			return fmt.Errorf("deleting domain: %w", err)
		}
		if affected == 0 {
			return ErrDomainNotFound
		}

		return nil
	})
}

// FindByHost resolves the site that owns the host. It is also the public host
// lookup, so it runs without a user.
func (r *Repository) FindByHost(ctx context.Context, host string) (Site, error) {
	var found Site

	err := database.WithScope(ctx, r.pool, database.Scope{Host: host}, func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetSiteByHost(ctx, host)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("resolving site host: %w", err)
		}

		found = Site{ID: row.ID, Name: row.Name, Host: host}
		return nil
	})
	if err != nil {
		return Site{}, err
	}

	return found, nil
}

func scopeFor(viewer Viewer, id uuid.UUID) database.Scope {
	return database.Scope{
		SiteID:    id,
		UserID:    viewer.UserID,
		Workspace: viewer.Workspace,
	}
}

// ensureSite applies the same visibility rule as Get without reading the row.
func ensureSite(ctx context.Context, q *sqlc.Queries, id uuid.UUID) error {
	_, err := q.GetSite(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("checking site: %w", err)
	}

	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
