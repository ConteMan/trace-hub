package sourceconfig

import (
	"math"
	"math/bits"
	"strings"
)

func normalizeField(field FieldDescriptor, value any) (any, *FieldError) {
	switch field.Type {
	case FieldTypeString:
		return normalizeString(field, value)
	case FieldTypeInteger:
		return normalizeInteger(field, value)
	case FieldTypeBoolean:
		return normalizeBoolean(field, value)
	case FieldTypeStringList:
		return normalizeStringList(field, value)
	default:
		return nil, &FieldError{Field: field.Name, Code: "unknown_field"}
	}
}

func normalizeString(field FieldDescriptor, value any) (any, *FieldError) {
	s, ok := value.(string)
	if !ok {
		return nil, &FieldError{Field: field.Name, Code: "string_expected"}
	}

	trimmed := strings.TrimSpace(s)
	if field.Required && trimmed == "" {
		return nil, &FieldError{Field: field.Name, Code: "required"}
	}

	if trimmed != "" && strings.HasPrefix(trimmed, "env:") && !field.AllowEnv {
		return nil, &FieldError{Field: field.Name, Code: "env_not_allowed"}
	}

	if trimmed != "" && len(field.Options) > 0 && !(field.AllowEnv && strings.HasPrefix(trimmed, "env:")) && !matchesOption(trimmed, field.Options) {
		return nil, &FieldError{Field: field.Name, Code: "option_not_allowed"}
	}

	return trimmed, nil
}

func normalizeInteger(field FieldDescriptor, value any) (any, *FieldError) {
	var normalized64 int64
	switch number := value.(type) {
	case float64:
		if math.Trunc(number) != number {
			return nil, &FieldError{Field: field.Name, Code: "integer_expected"}
		}
		if number < math.MinInt64 || number > math.MaxInt64 {
			return nil, &FieldError{Field: field.Name, Code: "integer_expected"}
		}
		normalized64 = int64(number)
	case int:
		normalized64 = int64(number)
	case int32:
		normalized64 = int64(number)
	case int64:
		normalized64 = number
	default:
		return nil, &FieldError{Field: field.Name, Code: "integer_expected"}
	}

	maxInt := int64(^uint(0) >> 1)
	minInt := -maxInt - 1
	if bits.UintSize == 32 {
		maxInt = math.MaxInt32
		minInt = math.MinInt32
	}
	if normalized64 < minInt || normalized64 > maxInt {
		return nil, &FieldError{Field: field.Name, Code: "integer_expected"}
	}

	normalized := int(normalized64)
	if field.MinValue != nil && normalized < *field.MinValue {
		return nil, &FieldError{Field: field.Name, Code: "min_value", Meta: map[string]any{"min": *field.MinValue}}
	}
	if field.MaxValue != nil && normalized > *field.MaxValue {
		return nil, &FieldError{Field: field.Name, Code: "max_value", Meta: map[string]any{"max": *field.MaxValue}}
	}
	return normalized, nil
}

func normalizeBoolean(field FieldDescriptor, value any) (any, *FieldError) {
	boolean, ok := value.(bool)
	if !ok {
		return nil, &FieldError{Field: field.Name, Code: "boolean_expected"}
	}
	return boolean, nil
}

func normalizeStringList(field FieldDescriptor, value any) (any, *FieldError) {
	var items []string
	switch rawItems := value.(type) {
	case []any:
		items = make([]string, 0, len(rawItems))
		for _, raw := range rawItems {
			item, ok := raw.(string)
			if !ok {
				return nil, &FieldError{Field: field.Name, Code: "string_list_item_expected"}
			}
			item = strings.TrimSpace(item)
			if item == "" {
				return nil, &FieldError{Field: field.Name, Code: "string_list_item_empty"}
			}
			items = append(items, item)
		}
	case []string:
		items = make([]string, 0, len(rawItems))
		for _, item := range rawItems {
			item = strings.TrimSpace(item)
			if item == "" {
				return nil, &FieldError{Field: field.Name, Code: "string_list_item_empty"}
			}
			items = append(items, item)
		}
	default:
		return nil, &FieldError{Field: field.Name, Code: "string_list_expected"}
	}

	if field.MinItems != nil && len(items) < *field.MinItems {
		return nil, &FieldError{Field: field.Name, Code: "min_items", Meta: map[string]any{"min_items": *field.MinItems}}
	}

	return items, nil
}

func matchesOption(value string, options []FieldOption) bool {
	for _, option := range options {
		if option.Value == value {
			return true
		}
	}
	return false
}
