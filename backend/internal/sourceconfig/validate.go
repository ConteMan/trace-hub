package sourceconfig

import (
	"fmt"
	"math"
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
		return nil, &FieldError{Field: field.Name, Message: "未知字段类型"}
	}
}

func normalizeString(field FieldDescriptor, value any) (any, *FieldError) {
	s, ok := value.(string)
	if !ok {
		return nil, &FieldError{Field: field.Name, Message: "应为字符串"}
	}

	trimmed := strings.TrimSpace(s)
	if field.Required && trimmed == "" {
		return nil, &FieldError{Field: field.Name, Message: "必填字段不能为空"}
	}

	if trimmed != "" && !field.AllowEnv && len(field.Options) > 0 && !matchesOption(trimmed, field.Options) {
		return nil, &FieldError{Field: field.Name, Message: "值不在允许的枚举范围内"}
	}

	if trimmed != "" && field.AllowEnv && !strings.HasPrefix(trimmed, "env:") && len(field.Options) > 0 && !matchesOption(trimmed, field.Options) {
		return nil, &FieldError{Field: field.Name, Message: "值不在允许的枚举范围内"}
	}

	return s, nil
}

func normalizeInteger(field FieldDescriptor, value any) (any, *FieldError) {
	var normalized int
	switch number := value.(type) {
	case float64:
		if math.Trunc(number) != number {
			return nil, &FieldError{Field: field.Name, Message: "应为整数"}
		}
		normalized = int(number)
	case int:
		normalized = number
	case int32:
		normalized = int(number)
	case int64:
		normalized = int(number)
	default:
		return nil, &FieldError{Field: field.Name, Message: "应为整数"}
	}
	if field.MinValue != nil && normalized < *field.MinValue {
		return nil, &FieldError{Field: field.Name, Message: fmt.Sprintf("不能小于 %d", *field.MinValue)}
	}
	if field.MaxValue != nil && normalized > *field.MaxValue {
		return nil, &FieldError{Field: field.Name, Message: fmt.Sprintf("不能大于 %d", *field.MaxValue)}
	}
	return normalized, nil
}

func normalizeBoolean(field FieldDescriptor, value any) (any, *FieldError) {
	boolean, ok := value.(bool)
	if !ok {
		return nil, &FieldError{Field: field.Name, Message: "应为布尔值"}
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
				return nil, &FieldError{Field: field.Name, Message: "数组项必须全部为字符串"}
			}
			if strings.TrimSpace(item) == "" {
				return nil, &FieldError{Field: field.Name, Message: "数组项不能为空字符串"}
			}
			items = append(items, item)
		}
	case []string:
		items = make([]string, 0, len(rawItems))
		for _, item := range rawItems {
			if strings.TrimSpace(item) == "" {
				return nil, &FieldError{Field: field.Name, Message: "数组项不能为空字符串"}
			}
			items = append(items, item)
		}
	default:
		return nil, &FieldError{Field: field.Name, Message: "应为字符串数组"}
	}

	if field.MinItems != nil && len(items) < *field.MinItems {
		return nil, &FieldError{Field: field.Name, Message: fmt.Sprintf("至少需要 %d 项", *field.MinItems)}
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
