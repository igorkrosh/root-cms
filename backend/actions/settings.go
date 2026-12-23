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
)

const (
	maxSettingNameLength     = 255
	maxSettingKeyLength      = 100
	maxSettingValueLength    = 65536
	maxSettingCategoryLength = 255

	// PreviewTTLSettingKey is the settings key that overrides the lifetime of
	// signed preview links.
	PreviewTTLSettingKey = "preview.ttl"
	// DefaultPreviewTTL is used when the preview.ttl setting is missing, empty
	// or not a positive duration.
	DefaultPreviewTTL = 15 * time.Minute
)

var (
	// ErrSettingNotFound answers 404 for an unknown setting.
	ErrSettingNotFound = errors.New("setting not found")
	// ErrInvalidSettingName rejects an empty or too long name.
	ErrInvalidSettingName = errors.New("invalid setting name")
	// ErrInvalidSettingKey rejects an empty or too long key.
	ErrInvalidSettingKey = errors.New("invalid setting key")
	// ErrInvalidSettingValue rejects a value over the size limit.
	ErrInvalidSettingValue = errors.New("invalid setting value")
	// ErrInvalidSettingCategory rejects an empty or too long category.
	ErrInvalidSettingCategory = errors.New("invalid setting category")
	// ErrSettingKeyTaken rejects a key that already belongs to a setting.
	ErrSettingKeyTaken = errors.New("setting key already exists")
)

// Setting is one workspace-wide setting as the panel and the API see it.
type Setting struct {
	ID        uuid.UUID
	Name      string
	Key       string
	Value     string
	Category  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SettingChanges are the optional fields of a setting update. A nil field
// keeps the stored value.
type SettingChanges struct {
	Name     *string
	Key      *string
	Value    *string
	Category *string
}

// ListSettings returns a page of settings matching the search and category,
// the total count and every category present in the table.
func ListSettings(
	ctx context.Context,
	search, category string,
	limit, offset int,
) ([]Setting, int64, []string, error) {
	limit, offset = pageBounds(limit, offset)
	search = strings.TrimSpace(search)
	category = strings.TrimSpace(category)

	pattern := "%" + escapeLike(search) + "%"
	settings, err := db.Select[Setting](ctx, `
		SELECT id, name, key, value, category, created_at, updated_at
		FROM settings
		WHERE (? = '' OR (name ILIKE ? ESCAPE E'\\' OR key ILIKE ? ESCAPE E'\\'))
		  AND (? = '' OR category = ?)
		ORDER BY category, name, id
		LIMIT ? OFFSET ?`,
		search, pattern, pattern, category, category, limit, offset)
	if err != nil {
		return nil, 0, nil, err
	}

	total, err := db.SelectOne[int64](ctx, `
		SELECT count(*)
		FROM settings
		WHERE (? = '' OR (name ILIKE ? ESCAPE E'\\' OR key ILIKE ? ESCAPE E'\\'))
		  AND (? = '' OR category = ?)`,
		search, pattern, pattern, category, category)
	if err != nil {
		return nil, 0, nil, err
	}

	categories, err := db.Select[string](ctx, `
		SELECT DISTINCT category
		FROM settings
		ORDER BY category`)
	if err != nil {
		return nil, 0, nil, err
	}
	if categories == nil {
		categories = []string{}
	}

	return settings, total, categories, nil
}

// GetSetting returns one setting.
func GetSetting(ctx context.Context, id string) (Setting, error) {
	setting, err := db.SelectOne[Setting](ctx, `
		SELECT id, name, key, value, category, created_at, updated_at
		FROM settings
		WHERE id = ?`, id)
	if db.IsNotFound(err) {
		return Setting{}, ErrSettingNotFound
	}
	if err != nil {
		return Setting{}, err
	}

	return setting, nil
}

// GetSettingByKey returns the setting with the given key.
func GetSettingByKey(ctx context.Context, key string) (Setting, error) {
	setting, err := db.SelectOne[Setting](ctx, `
		SELECT id, name, key, value, category, created_at, updated_at
		FROM settings
		WHERE key = ?`, strings.TrimSpace(key))
	if db.IsNotFound(err) {
		return Setting{}, ErrSettingNotFound
	}
	if err != nil {
		return Setting{}, err
	}

	return setting, nil
}

// SettingValue returns the stored value of a setting, or fallback when the
// setting does not exist. A database error is returned rather than replaced
// with the fallback.
func SettingValue(ctx context.Context, key, fallback string) (string, error) {
	setting, err := GetSettingByKey(ctx, key)
	if errors.Is(err, ErrSettingNotFound) {
		return fallback, nil
	}
	if err != nil {
		return "", err
	}

	return setting.Value, nil
}

// PreviewTTL returns the lifetime of signed preview links from the preview.ttl
// setting, falling back to DefaultPreviewTTL when the setting is missing, empty,
// invalid or not positive.
func PreviewTTL(ctx context.Context) (time.Duration, error) {
	value, err := SettingValue(ctx, PreviewTTLSettingKey, DefaultPreviewTTL.String())
	if err != nil {
		return 0, err
	}

	ttl, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil || ttl <= 0 {
		return DefaultPreviewTTL, nil
	}

	return ttl, nil
}

// CreateSetting inserts a setting and returns it.
func CreateSetting(ctx context.Context, name, key, value, category string) (Setting, error) {
	name, err := normalizeSettingName(name)
	if err != nil {
		return Setting{}, err
	}
	key, err = normalizeSettingKey(key)
	if err != nil {
		return Setting{}, err
	}
	if err := validateSettingValue(value); err != nil {
		return Setting{}, err
	}
	category, err = normalizeSettingCategory(category)
	if err != nil {
		return Setting{}, err
	}

	id := uuid.NewV7()
	_, err = db.Exec(ctx, `
		INSERT INTO settings (id, name, key, value, category)
		VALUES (?, ?, ?, ?, ?)`,
		id, name, key, value, category)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return Setting{}, ErrSettingKeyTaken
		}
		return Setting{}, err
	}

	return GetSetting(ctx, id.String())
}

// UpdateSetting changes the provided fields of a setting. A nil field keeps
// the stored value.
func UpdateSetting(ctx context.Context, id string, changes SettingChanges) (Setting, error) {
	current, err := GetSetting(ctx, id)
	if err != nil {
		return Setting{}, err
	}

	if changes.Name != nil {
		name, err := normalizeSettingName(*changes.Name)
		if err != nil {
			return Setting{}, err
		}
		current.Name = name
	}
	if changes.Key != nil {
		key, err := normalizeSettingKey(*changes.Key)
		if err != nil {
			return Setting{}, err
		}
		current.Key = key
	}
	if changes.Value != nil {
		if err := validateSettingValue(*changes.Value); err != nil {
			return Setting{}, err
		}
		current.Value = *changes.Value
	}
	if changes.Category != nil {
		category, err := normalizeSettingCategory(*changes.Category)
		if err != nil {
			return Setting{}, err
		}
		current.Category = category
	}

	_, err = db.Exec(ctx, `
		UPDATE settings
		SET name = ?, key = ?, value = ?, category = ?, updated_at = now()
		WHERE id = ?`,
		current.Name, current.Key, current.Value, current.Category, id)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return Setting{}, ErrSettingKeyTaken
		}
		return Setting{}, err
	}

	return GetSetting(ctx, id)
}

// DeleteSetting removes one setting.
func DeleteSetting(ctx context.Context, id string) error {
	result, err := db.Exec(ctx, `DELETE FROM settings WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrSettingNotFound
	}

	return nil
}

func normalizeSettingName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxSettingNameLength {
		return "", ErrInvalidSettingName
	}

	return name, nil
}

func normalizeSettingKey(key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" || utf8.RuneCountInString(key) > maxSettingKeyLength {
		return "", ErrInvalidSettingKey
	}

	return key, nil
}

func normalizeSettingCategory(category string) (string, error) {
	category = strings.TrimSpace(category)
	if category == "" || utf8.RuneCountInString(category) > maxSettingCategoryLength {
		return "", ErrInvalidSettingCategory
	}

	return category, nil
}

func validateSettingValue(value string) error {
	if utf8.RuneCountInString(value) > maxSettingValueLength {
		return fmt.Errorf("%w: at most %d characters", ErrInvalidSettingValue, maxSettingValueLength)
	}

	return nil
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

	return replacer.Replace(value)
}
