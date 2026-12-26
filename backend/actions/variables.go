package actions

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/numeric"
	"uuid"
)

var variableKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// NormalizeVariableDefinitions checks the keys, labels and kinds shared by
// page-type variables and site-wide variables. An array field cannot contain
// nested arrays or groups.
func NormalizeVariableDefinitions(items []PageTypeVariable, allowArray bool) ([]PageTypeVariable, string) {
	seen := make(map[string]struct{}, len(items))
	closedGroups := map[string]struct{}{}
	previousGroup := ""
	variables := make([]PageTypeVariable, 0, len(items))
	for _, item := range items {
		key := strings.TrimSpace(item.Key)
		if !variableKeyPattern.MatchString(key) || len(key) > 64 {
			return nil, "Variable keys start with a letter and use a-z, 0-9 or _."
		}
		if _, duplicate := seen[key]; duplicate {
			return nil, "Variable keys must be unique."
		}
		seen[key] = struct{}{}

		label := strings.TrimSpace(item.Label)
		if label == "" {
			return nil, "Variable labels are required."
		}
		if utf8.RuneCountInString(label) > 100 {
			return nil, "The variable label is too long."
		}

		group := strings.TrimSpace(item.Group)
		if !allowArray && group != "" {
			return nil, "Array item fields cannot belong to a group."
		}
		if utf8.RuneCountInString(group) > 100 {
			return nil, "The variable group name is too long."
		}
		if group != "" {
			if _, closed := closedGroups[group]; closed {
				return nil, "Variables of a group must stay together."
			}
		}
		if previousGroup != "" && previousGroup != group {
			closedGroups[previousGroup] = struct{}{}
		}
		previousGroup = group

		kind := strings.TrimSpace(item.Type)
		if kind == "" {
			kind = "text"
		}

		defaultValue := item.Default
		var settings *VariableSettings
		switch kind {
		case "text", "textarea":
		case "number":
			var reason string
			settings, reason = normalizeNumberSettings(item.Settings)
			if reason != "" {
				return nil, reason
			}
		case "select":
			var optionsInput []VariableOption
			if item.Settings != nil {
				optionsInput = item.Settings.Options
			}
			options, reason := normalizeSelectOptions(optionsInput)
			if reason != "" {
				return nil, reason
			}
			settings = &VariableSettings{Options: options}
		case "image":
			if defaultValue != "" {
				return nil, "An image variable has no default."
			}
		case "file":
			if defaultValue != "" {
				return nil, "A file variable has no default."
			}
			var extensionsInput []string
			if item.Settings != nil {
				extensionsInput = item.Settings.Extensions
			}
			extensions, reason := NormalizeFileExtensions(extensionsInput)
			if reason != "" {
				return nil, reason
			}
			settings = &VariableSettings{Extensions: extensions}
		case "array":
			if !allowArray {
				return nil, "Nested arrays are not supported."
			}
			if defaultValue != "" {
				return nil, "An array variable has no default."
			}
			if item.Settings == nil || len(item.Settings.Fields) == 0 {
				return nil, "An array variable needs at least one field."
			}
			if len(item.Settings.Fields) > MaxArrayFields {
				return nil, "An array accepts at most 50 fields."
			}
			fields, reason := NormalizeVariableDefinitions(item.Settings.Fields, false)
			if reason != "" {
				return nil, reason
			}
			if item.Settings.MaxItems != nil &&
				(*item.Settings.MaxItems < 1 || *item.Settings.MaxItems > MaxArrayItems) {
				return nil, "The maximum number of items must be between 1 and 1000."
			}
			settings = &VariableSettings{
				MaxItems: item.Settings.MaxItems,
				Fields:   fields,
			}
		default:
			return nil, "Only text, textarea, number, select, image, file and array variables exist."
		}

		variable := PageTypeVariable{
			Key:      key,
			Label:    label,
			Type:     kind,
			Default:  defaultValue,
			Group:    group,
			Settings: settings,
		}
		if kind != "array" {
			if _, reason := variable.NormalizeValue(defaultValue); reason != "" {
				return nil, "The default of " + variable.Label + " is invalid: " + reason
			}
		}
		variables = append(variables, variable)
	}

	return variables, ""
}

// normalizeSelectOptions trims and checks the choices of a select variable.
func normalizeSelectOptions(options []VariableOption) ([]VariableOption, string) {
	if len(options) == 0 {
		return nil, "A select variable needs at least one option."
	}
	if len(options) > 100 {
		return nil, "A select accepts at most 100 options."
	}
	normalized := make([]VariableOption, 0, len(options))
	seen := make(map[string]struct{}, len(options))
	for _, option := range options {
		value := strings.TrimSpace(option.Value)
		label := strings.TrimSpace(option.Label)
		if value == "" {
			return nil, "Select option values are required."
		}
		if utf8.RuneCountInString(value) > 100 {
			return nil, "The select option value is too long."
		}
		if _, duplicate := seen[value]; duplicate {
			return nil, "Select option values must be unique."
		}
		if label == "" {
			return nil, "Select option labels are required."
		}
		if utf8.RuneCountInString(label) > 200 {
			return nil, "The select option label is too long."
		}
		seen[value] = struct{}{}
		normalized = append(normalized, VariableOption{Value: value, Label: label})
	}

	return normalized, ""
}

// normalizeNumberSettings checks the limits of a number variable and always
// stores a step, using 1 (integers) when the input names none.
func normalizeNumberSettings(settings *VariableSettings) (*VariableSettings, string) {
	step := numeric.FromInt(1)
	normalized := &VariableSettings{Step: &step}
	if settings != nil {
		normalized.Min, normalized.Max = settings.Min, settings.Max
		if settings.Step != nil {
			normalized.Step = settings.Step
		}
	}
	if normalized.Step.Sign() <= 0 {
		return nil, "The step must be greater than zero."
	}
	if normalized.Min != nil && normalized.Max != nil && normalized.Min.Cmp(*normalized.Max) > 0 {
		return nil, "The minimum cannot be above the maximum."
	}

	return normalized, ""
}

// CleanVariableValues keeps only declared keys and validates scalar, file and
// array values for a page version or the site-wide variables.
func CleanVariableValues(
	ctx context.Context,
	siteID uuid.UUID,
	definitions []PageTypeVariable,
	values map[string]any,
) (map[string]any, error) {
	declaredByKey := make(map[string]PageTypeVariable, len(definitions))
	for _, variable := range definitions {
		declaredByKey[variable.Key] = variable
	}

	clean := make(map[string]any, len(definitions))
	for key, raw := range values {
		variable, ok := declaredByKey[key]
		if !ok {
			return nil, &VariableError{Key: key, Reason: "The variable is not declared."}
		}
		if variable.Type == "array" {
			items, err := cleanArrayValue(ctx, siteID, key, variable, raw)
			if err != nil {
				return nil, err
			}
			clean[key] = items
			continue
		}
		normalized, reason, err := cleanScalarValue(ctx, siteID, variable, raw)
		if err != nil {
			return nil, err
		}
		if reason != "" {
			return nil, &VariableError{Key: key, Reason: reason}
		}
		clean[key] = normalized
	}

	return clean, nil
}

// cleanScalarValue validates one scalar variable value and resolves its file
// reference when the kind stores one.
func cleanScalarValue(ctx context.Context, siteID uuid.UUID, variable PageTypeVariable, raw any) (string, string, error) {
	value := ""
	if raw != nil {
		text, ok := raw.(string)
		if !ok {
			return "", "The value must be a string.", nil
		}
		value = text
	}
	normalized, reason := variable.NormalizeValue(value)
	if reason != "" {
		return "", reason, nil
	}
	if (variable.Type == "image" || variable.Type == "file") && normalized != "" {
		fileID, err := uuid.Parse(normalized)
		if err != nil {
			if variable.Type == "image" {
				return "", "Choose an image.", nil
			}

			return "", "Choose a file.", nil
		}
		file, err := fileByID(ctx, siteID, fileID)
		if err != nil {
			if errors.Is(err, ErrFileNotFound) {
				return "", "The file does not exist in this site.", nil
			}

			return "", "", err
		}
		if !variable.AcceptsFile(file) {
			if variable.Type == "image" {
				return "", "Choose an image.", nil
			}

			return "", "This file type is not allowed.", nil
		}
	}

	return normalized, "", nil
}

// cleanArrayValue validates every item of an array variable against its
// declared element fields.
func cleanArrayValue(
	ctx context.Context,
	siteID uuid.UUID,
	key string,
	variable PageTypeVariable,
	raw any,
) ([]map[string]string, error) {
	items := []map[string]string{}
	if raw == nil {
		return items, nil
	}
	input, ok := raw.([]any)
	if !ok {
		return nil, &VariableError{Key: key, Reason: "The value must be an array."}
	}
	limit := variable.Settings.ArrayMaxItems()
	if len(input) > limit {
		return nil, &VariableError{
			Key:    key,
			Reason: "The array has more than " + strconv.Itoa(limit) + " items.",
		}
	}

	fields := []PageTypeVariable{}
	if variable.Settings != nil {
		fields = variable.Settings.Fields
	}
	fieldsByKey := make(map[string]PageTypeVariable, len(fields))
	for _, field := range fields {
		fieldsByKey[field.Key] = field
	}

	for index, entry := range input {
		row, ok := entry.(map[string]any)
		if !ok {
			return nil, &VariableError{
				Key:    key + "." + strconv.Itoa(index),
				Reason: "Each item must be an object.",
			}
		}
		for fieldKey := range row {
			if _, declared := fieldsByKey[fieldKey]; !declared {
				return nil, &VariableError{
					Key:    key + "." + strconv.Itoa(index) + "." + fieldKey,
					Reason: "The array does not declare this field.",
				}
			}
		}

		clean := make(map[string]string, len(fields))
		for _, field := range fields {
			rawValue, ok := row[field.Key]
			if !ok {
				rawValue = field.Default
			}
			normalized, reason, err := cleanScalarValue(ctx, siteID, field, rawValue)
			if err != nil {
				return nil, err
			}
			if reason != "" {
				return nil, &VariableError{
					Key:    key + "." + strconv.Itoa(index) + "." + field.Key,
					Reason: reason,
				}
			}
			clean[field.Key] = normalized
		}
		items = append(items, clean)
	}

	return items, nil
}

// ResolvePublicVariables turns stored values into the shape public layouts
// render, resolving files to URLs and expanding arrays in field order.
func ResolvePublicVariables(
	definitions []PageTypeVariable,
	values map[string]any,
	files map[uuid.UUID]File,
) []PublicVariable {
	out := make([]PublicVariable, 0, len(definitions))
	for _, defined := range definitions {
		raw, ok := values[defined.Key]
		if !ok && defined.Type != "array" {
			raw = defined.Default
		}
		out = append(out, publicVariable(defined, raw, files))
	}

	return out
}
