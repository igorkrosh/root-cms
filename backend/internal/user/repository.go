package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"root-cms/internal/shared/sqlc"
)

// ErrNotFound is returned when the user does not exist.
var ErrNotFound = errors.New("user not found")

// Repository reads and writes users over sqlc.
type Repository struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

// NewRepository binds the repository to the shared pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, q: sqlc.New(pool)}
}

// FindByEmail looks a user up by their normalized email.
func (r *Repository) FindByEmail(ctx context.Context, email string) (User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("finding user by email: %w", err)
	}

	return User{
		ID:           row.ID,
		Email:        row.Email,
		PasswordHash: row.PasswordHash,
		IsActive:     row.IsActive,
	}, nil
}

// Permissions lists the permission names of a user.
func (r *Repository) Permissions(ctx context.Context, userID uuid.UUID) ([]string, error) {
	names, err := r.q.ListPermissionsForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("listing permissions: %w", err)
	}

	return names, nil
}

// ActiveAdminCount counts active users that hold admin:access.
func (r *Repository) ActiveAdminCount(ctx context.Context) (int64, error) {
	count, err := r.q.CountActiveAdmins(ctx)
	if err != nil {
		return 0, fmt.Errorf("counting active admins: %w", err)
	}

	return count, nil
}

// CreateWithRole creates a user and attaches a role in one transaction.
func (r *Repository) CreateWithRole(
	ctx context.Context,
	email, passwordHash, roleName string,
) (User, error) {
	var created User

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)

		row, err := q.CreateUser(ctx, sqlc.CreateUserParams{
			Email:        email,
			PasswordHash: passwordHash,
		})
		if err != nil {
			return fmt.Errorf("creating user: %w", err)
		}

		role, err := q.GetRoleByName(ctx, roleName)
		if err != nil {
			return fmt.Errorf("looking up role %q: %w", roleName, err)
		}

		if err := q.AddUserRole(ctx, sqlc.AddUserRoleParams{
			UserID: row.ID,
			RoleID: role.ID,
		}); err != nil {
			return fmt.Errorf("attaching role %q: %w", roleName, err)
		}

		created = User{
			ID:           row.ID,
			Email:        row.Email,
			PasswordHash: row.PasswordHash,
			IsActive:     row.IsActive,
		}

		return nil
	})
	if err != nil {
		return User{}, err
	}

	return created, nil
}
