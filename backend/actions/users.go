package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"github.com/igorkrosh/root-cms/backend/models"
)

// MinUserPasswordLength is the minimum length of a password set from the panel.
const MinUserPasswordLength = 12

var (
	// ErrUserNotFound answers 404 for an unknown account.
	ErrUserNotFound = errors.New("user not found")
	// ErrEmailTaken rejects an email that already belongs to an account.
	ErrEmailTaken = errors.New("email already in use")
	// ErrInvalidEmail rejects an empty or too long email.
	ErrInvalidEmail = errors.New("invalid email")
	// ErrInvalidPassword rejects a password outside the allowed length.
	ErrInvalidPassword = errors.New("invalid password")
	// ErrInvalidRole rejects a role outside the predefined roles.
	ErrInvalidRole = errors.New("invalid role")
	// ErrLastAdmin refuses to leave the workspace without an active admin.
	ErrLastAdmin = errors.New("the last active administrator cannot be demoted or blocked")
	// ErrSelfBlock refuses to let a user block their own account.
	ErrSelfBlock = errors.New("a user cannot block their own account")
)

// User is an account as the panel and the API see it, including its role.
type User struct {
	ID        uuid.UUID
	Email     string
	Role      string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UserUpdate is the editable state of an account. An empty Password keeps the
// current password.
type UserUpdate struct {
	Email    string
	Password string
	Role     string
	IsActive bool
}

// ListUsers returns a page of accounts with their role and the total count.
func ListUsers(ctx context.Context, limit, offset int) ([]User, int64, error) {
	limit, offset = pageBounds(limit, offset)

	users, err := db.Select[User](ctx, `
		SELECT u.id, u.email, u.is_active, u.created_at, u.updated_at,
		       COALESCE((
		           SELECT r.name
		           FROM user_roles ur
		           JOIN roles r ON r.id = ur.role_id
		           WHERE ur.user_id = u.id
		           ORDER BY CASE WHEN r.name = ? THEN 0 ELSE 1 END, r.name
		           LIMIT 1
		       ), '') AS role
		FROM users u
		ORDER BY u.created_at, u.id
		LIMIT ? OFFSET ?`,
		models.RoleAdmin, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := db.SelectOne[int64](ctx, `SELECT count(*) FROM users`)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetUser returns one account with its role.
func GetUser(ctx context.Context, id string) (User, error) {
	user, err := db.SelectOne[User](ctx, `
		SELECT u.id, u.email, u.is_active, u.created_at, u.updated_at,
		       COALESCE((
		           SELECT r.name
		           FROM user_roles ur
		           JOIN roles r ON r.id = ur.role_id
		           WHERE ur.user_id = u.id
		           ORDER BY CASE WHEN r.name = ? THEN 0 ELSE 1 END, r.name
		           LIMIT 1
		       ), '') AS role
		FROM users u
		WHERE u.id = ?`,
		models.RoleAdmin, id)
	if db.IsNotFound(err) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}

	return user, nil
}

// CreateUser creates an active account with one role.
func CreateUser(ctx context.Context, email, password, role string) (User, error) {
	email, err := cleanUserEmail(email)
	if err != nil {
		return User{}, err
	}
	if err := validateUserPassword(password); err != nil {
		return User{}, err
	}
	if err := validateRole(role); err != nil {
		return User{}, err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return User{}, err
	}

	var created User
	err = db.Transaction(ctx, func(ctx context.Context) error {
		roleID, err := userRoleID(ctx, role)
		if err != nil {
			return err
		}

		user := models.User{Email: email, Password: hashed, IsActive: true}
		if err := model.Create(ctx, &user); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrEmailTaken
			}
			return err
		}

		if _, err := db.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			VALUES (?, ?)`, user.ID, roleID); err != nil {
			return err
		}

		id, err := uuid.Parse(user.ID)
		if err != nil {
			return fmt.Errorf("parsing the created user id: %w", err)
		}
		created = User{
			ID:        id,
			Email:     user.Email,
			Role:      role,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		}

		return nil
	})
	if err != nil {
		return User{}, err
	}

	return created, nil
}

// UpdateUser changes an account's email, role, active state and optional
// password. The last active admin cannot be demoted or blocked, and nobody can
// block their own account. A new password or a block ends the account's
// existing sessions.
func UpdateUser(ctx context.Context, actorID, userID string, update UserUpdate) (User, error) {
	email, err := cleanUserEmail(update.Email)
	if err != nil {
		return User{}, err
	}
	if err := validateRole(update.Role); err != nil {
		return User{}, err
	}

	var hashed string
	if update.Password != "" {
		if err := validateUserPassword(update.Password); err != nil {
			return User{}, err
		}
		hashed, err = hash.Make(ctx, update.Password)
		if err != nil {
			return User{}, err
		}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		admins, err := db.Select[string](ctx, `
			SELECT u.id
			FROM users u
			JOIN user_roles ur ON ur.user_id = u.id
			JOIN roles r ON r.id = ur.role_id
			WHERE u.is_active AND r.name = ?
			ORDER BY u.id
			FOR UPDATE OF u`, models.RoleAdmin)
		if err != nil {
			return err
		}

		target, err := userForUpdate(ctx, userID)
		if err != nil {
			return err
		}

		if userID == actorID && !update.IsActive {
			return ErrSelfBlock
		}
		wasActiveAdmin := target.Role == models.RoleAdmin && target.IsActive
		staysActiveAdmin := update.Role == models.RoleAdmin && update.IsActive
		if wasActiveAdmin && !staysActiveAdmin && len(admins) <= 1 {
			return ErrLastAdmin
		}

		roleID, err := userRoleID(ctx, update.Role)
		if err != nil {
			return err
		}

		if hashed != "" {
			_, err = db.Exec(ctx, `
				UPDATE users
				SET email = ?, password = ?, is_active = ?, updated_at = now()
				WHERE id = ?`, email, hashed, update.IsActive, userID)
		} else {
			_, err = db.Exec(ctx, `
				UPDATE users
				SET email = ?, is_active = ?, updated_at = now()
				WHERE id = ?`, email, update.IsActive, userID)
		}
		if err != nil {
			if db.IsUniqueViolation(err) {
				return ErrEmailTaken
			}
			return err
		}

		if _, err := db.Exec(ctx, `DELETE FROM user_roles WHERE user_id = ?`, userID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			VALUES (?, ?)`, userID, roleID); err != nil {
			return err
		}

		if !update.IsActive || hashed != "" {
			if _, err := db.Exec(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return User{}, err
	}

	return GetUser(ctx, userID)
}

func userForUpdate(ctx context.Context, id string) (User, error) {
	user, err := db.SelectOne[User](ctx, `
		SELECT u.id, u.email, u.is_active, u.created_at, u.updated_at,
		       COALESCE((
		           SELECT r.name
		           FROM user_roles ur
		           JOIN roles r ON r.id = ur.role_id
		           WHERE ur.user_id = u.id
		           ORDER BY CASE WHEN r.name = ? THEN 0 ELSE 1 END, r.name
		           LIMIT 1
		       ), '') AS role
		FROM users u
		WHERE u.id = ?
		FOR UPDATE`,
		models.RoleAdmin, id)
	if db.IsNotFound(err) {
		return User{}, ErrUserNotFound
	}

	return user, err
}

func userRoleID(ctx context.Context, role string) (string, error) {
	var id string
	err := db.From(ctx).QueryRowContext(ctx, `SELECT id FROM roles WHERE name = $1`, role).Scan(&id)
	if db.IsNotFound(err) {
		return "", ErrInvalidRole
	}
	if err != nil {
		return "", err
	}

	return id, nil
}

func cleanUserEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 255 {
		return "", ErrInvalidEmail
	}

	return email, nil
}

func validateUserPassword(password string) error {
	if utf8.RuneCountInString(password) < MinUserPasswordLength || len(password) > hash.MaxBytes {
		return ErrInvalidPassword
	}

	return nil
}

func validateRole(role string) error {
	if role != models.RoleAdmin && role != models.RoleUser {
		return ErrInvalidRole
	}

	return nil
}
