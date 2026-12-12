package sourceconfig

// FieldType defines the supported config field value types.
type FieldType string

const (
	FieldTypeString     FieldType = "string"
	FieldTypeInteger    FieldType = "integer"
	FieldTypeBoolean    FieldType = "boolean"
	FieldTypeStringList FieldType = "string_list"
)

// ControlType hints how a field should be rendered in GUI forms.
type ControlType string

const (
	ControlText     ControlType = "text"
	ControlSecret   ControlType = "secret"
	ControlNumber   ControlType = "number"
	ControlSelect   ControlType = "select"
	ControlPath     ControlType = "path"
	ControlPathList ControlType = "path_list"
	ControlCheckbox ControlType = "checkbox"
)

// FieldOption is an enum option for select-like controls.
type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Capabilities describes what a source can do and what it depends on.
type Capabilities struct {
	ManualSync            bool `json:"manual_sync"`
	RequiresExternalToken bool `json:"requires_external_token"`
	RequiresLocalPath     bool `json:"requires_local_path"`
	HasDefaultConfig      bool `json:"has_default_config"`
}

// RuntimeHints describes prerequisites and common troubleshooting hints.
type RuntimeHints struct {
	Prerequisites   []string `json:"prerequisites,omitempty"`
	CommonFailures  []string `json:"common_failures,omitempty"`
	Troubleshooting []string `json:"troubleshooting,omitempty"`
}

// EventDescriptor declares the normalized events produced by a source.
type EventDescriptor struct {
	EventType  string `json:"event_type"`
	ObjectType string `json:"object_type"`
	Label      string `json:"label"`
}

// FieldDescriptor describes a single config field.
type FieldDescriptor struct {
	Name         string        `json:"name"`
	Label        string        `json:"label"`
	Description  string        `json:"description"`
	Type         FieldType     `json:"type"`
	Control      ControlType   `json:"control"`
	Required     bool          `json:"required"`
	Sensitive    bool          `json:"sensitive"`
	Advanced     bool          `json:"advanced"`
	Placeholder  string        `json:"placeholder,omitempty"`
	DefaultValue any           `json:"default_value,omitempty"`
	ExampleValue any           `json:"example_value,omitempty"`
	AllowEnv     bool          `json:"allow_env"`
	Options      []FieldOption `json:"options,omitempty"`
	MinValue     *int          `json:"min_value,omitempty"`
	MaxValue     *int          `json:"max_value,omitempty"`
	MinItems     *int          `json:"min_items,omitempty"`
}

// Descriptor is the machine-readable contract for a source type.
type Descriptor struct {
	Type                       string            `json:"type"`
	Name                       string            `json:"name"`
	Description                string            `json:"description"`
	SupportedPlatforms         []string          `json:"supported_platforms"`
	Capabilities               Capabilities      `json:"capabilities"`
	Events                     []EventDescriptor `json:"events"`
	DefaultSyncIntervalMinutes int               `json:"default_sync_interval_minutes"`
	Fields                     []FieldDescriptor `json:"fields"`
	DefaultConfig              map[string]any    `json:"default_config,omitempty"`
	ExampleConfig              map[string]any    `json:"example_config,omitempty"`
	Runtime                    RuntimeHints      `json:"runtime"`
}

// FieldError is a field-level validation error.
type FieldError struct {
	Field string         `json:"field"`
	Code  string         `json:"code"`
	Meta  map[string]any `json:"meta,omitempty"`
}

// ValidationResult is returned for successful descriptor validation.
type ValidationResult struct {
	Valid            bool           `json:"valid"`
	NormalizedConfig map[string]any `json:"normalized_config"`
	NormalizedJSON   string         `json:"normalized_json"`
}

// ValidationError represents a source config validation failure.
type ValidationError struct {
	Code        string       `json:"code"`
	FieldErrors []FieldError `json:"field_errors,omitempty"`
}

func (e *ValidationError) Error() string {
	if e == nil {
		return ""
	}
	if e.Code == "" {
		return "validation_failed"
	}
	return e.Code
}
