package site

import (
	"context"
	"errors"
	"fmt"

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

	err := database.WithScope(ctx, r.pool, database.Scope{
		SiteID:    id,
		UserID:    viewer.UserID,
		Workspace: viewer.Workspace,
	}, func(tx pgx.Tx) error {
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

	err := database.WithScope(ctx, r.pool, database.Scope{
		SiteID:    id,
		UserID:    viewer.UserID,
		Workspace: viewer.Workspace,
	}, func(tx pgx.Tx) error {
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

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
