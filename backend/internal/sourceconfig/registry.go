package sourceconfig

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Registry stores descriptors for all supported source types.
type Registry struct {
	descriptors map[string]Descriptor
}

// NewRegistry creates the built-in source descriptor registry.
func NewRegistry() *Registry {
	return &Registry{
		descriptors: map[string]Descriptor{
			"github_stars": {
				Type:               "github_stars",
				Name:               "GitHub Stars",
				Description:        "同步 GitHub 已 star 的仓库，并归一化为 repo star 事件。",
				SupportedPlatforms: []string{"macOS", "Linux", "Windows"},
				Capabilities: Capabilities{
					ManualSync:            true,
					RequiresExternalToken: true,
					RequiresLocalPath:     false,
					HasDefaultConfig:      true,
				},
				Events: []EventDescriptor{
					{EventType: "star", ObjectType: "repo", Label: "Repo Star"},
				},
				DefaultSyncIntervalMinutes: 60,
				Fields: []FieldDescriptor{
					{
						Name:         "username",
						Label:        "GitHub 用户名",
						Description:  "用于拉取目标账号的 starred 列表。",
						Type:         FieldTypeString,
						Control:      ControlText,
						Required:     true,
						Placeholder:  "conteman",
						ExampleValue: "conteman",
					},
					{
						Name:         "token",
						Label:        "GitHub Token",
						Description:  "可直接在 GUI 中填写 token；也支持 env: 前缀引用环境变量。",
						Type:         FieldTypeString,
						Control:      ControlSecret,
						Required:     true,
						Sensitive:    true,
						AllowEnv:     true,
						Placeholder:  "ghp_your_token_here 或 env:GITHUB_TOKEN",
						ExampleValue: "ghp_your_token_here",
					},
					{
						Name:         "per_page",
						Label:        "每页条数",
						Description:  "GitHub API 分页大小，默认 100。",
						Type:         FieldTypeInteger,
						Control:      ControlNumber,
						Advanced:     true,
						DefaultValue: 100,
						ExampleValue: 100,
						MinValue:     intPtr(1),
						MaxValue:     intPtr(100),
					},
				},
				DefaultConfig: map[string]any{
					"per_page": 100,
				},
				ExampleConfig: map[string]any{
					"username": "conteman",
					"token":    "ghp_your_token_here",
					"per_page": 100,
				},
				Runtime: RuntimeHints{
					Prerequisites: []string{
						"在 GUI 中填写可用的 GitHub Token，或使用 env:GITHUB_TOKEN 引用环境变量。",
						"确认 username 对应账号存在且可访问。",
					},
					CommonFailures: []string{
						"token 无效或缺失时可能触发 GitHub API 403。",
						"username 为空时无法构造 starred 请求。",
					},
					Troubleshooting: []string{
						"如果不想把 token 存入本地 SQLite，可填写 env:GITHUB_TOKEN。",
						"若命中速率限制，先检查 token scope 和登录状态。",
					},
				},
			},
			"browser_history": {
				Type:               "browser_history",
				Name:               "Browser History",
				Description:        "读取 Chromium 系浏览器历史记录，并归一化为 visit 事件。",
				SupportedPlatforms: []string{"macOS"},
				Capabilities: Capabilities{
					ManualSync:            true,
					RequiresExternalToken: false,
					RequiresLocalPath:     true,
					HasDefaultConfig:      true,
				},
				Events: []EventDescriptor{
					{EventType: "visit", ObjectType: "webpage", Label: "Web Visit"},
				},
				DefaultSyncIntervalMinutes: 30,
				Fields: []FieldDescriptor{
					{
						Name:         "browser",
						Label:        "浏览器",
						Description:  "内置支持的 Chromium 系浏览器。",
						Type:         FieldTypeString,
						Control:      ControlSelect,
						DefaultValue: "chrome",
						ExampleValue: "chrome",
						Options: []FieldOption{
							{Value: "chrome", Label: "Google Chrome"},
							{Value: "brave", Label: "Brave"},
							{Value: "edge", Label: "Microsoft Edge"},
						},
					},
					{
						Name:         "profile",
						Label:        "浏览器 Profile",
						Description:  "默认读取 Default profile。",
						Type:         FieldTypeString,
						Control:      ControlText,
						DefaultValue: "Default",
						ExampleValue: "Default",
					},
					{
						Name:         "db_path",
						Label:        "History 数据库路径",
						Description:  "可选。为空时使用内置浏览器默认路径。",
						Type:         FieldTypeString,
						Control:      ControlPath,
						Advanced:     true,
						Placeholder:  "~/Library/Application Support/Google/Chrome/Default/History",
						ExampleValue: "~/Library/Application Support/Google/Chrome/Default/History",
					},
					{
						Name:         "limit",
						Label:        "读取条数",
						Description:  "每次最多读取多少条 visit 记录。",
						Type:         FieldTypeInteger,
						Control:      ControlNumber,
						DefaultValue: 200,
						ExampleValue: 200,
						MinValue:     intPtr(1),
						MaxValue:     intPtr(1000),
					},
				},
				DefaultConfig: map[string]any{
					"browser": "chrome",
					"profile": "Default",
					"limit":   200,
				},
				ExampleConfig: map[string]any{
					"browser": "chrome",
					"profile": "Default",
					"limit":   200,
				},
				Runtime: RuntimeHints{
					Prerequisites: []string{
						"本机存在受支持浏览器的 History 数据库。",
						"trace-hub 进程具备读取浏览器配置目录的权限。",
					},
					CommonFailures: []string{
						"browser 不是受支持枚举值时无法推导默认路径。",
						"db_path 不存在时同步会报 DB not found。",
					},
					Troubleshooting: []string{
						"如默认路径不适用，可显式填写 db_path。",
						"浏览器占用数据库时，collector 会自动复制副本后读取。",
					},
				},
			},
			"downloads": {
				Type:               "downloads",
				Name:               "Downloads",
				Description:        "扫描下载目录中的新文件，并归一化为 download 事件。",
				SupportedPlatforms: []string{"macOS", "Linux", "Windows"},
				Capabilities: Capabilities{
					ManualSync:            true,
					RequiresExternalToken: false,
					RequiresLocalPath:     true,
					HasDefaultConfig:      true,
				},
				Events: []EventDescriptor{
					{EventType: "download", ObjectType: "file", Label: "File Download"},
				},
				DefaultSyncIntervalMinutes: 60,
				Fields: []FieldDescriptor{
					{
						Name:         "path",
						Label:        "下载目录路径",
						Description:  "默认读取 ~/Downloads。",
						Type:         FieldTypeString,
						Control:      ControlPath,
						DefaultValue: "~/Downloads",
						ExampleValue: "~/Downloads",
						Placeholder:  "~/Downloads",
					},
					{
						Name:         "days",
						Label:        "最近天数",
						Description:  "只读取最近多少天内修改过的文件。",
						Type:         FieldTypeInteger,
						Control:      ControlNumber,
						DefaultValue: 7,
						ExampleValue: 7,
						MinValue:     intPtr(1),
						MaxValue:     intPtr(365),
					},
					{
						Name:         "limit",
						Label:        "最大文件数",
						Description:  "读取结果按时间倒序截断。",
						Type:         FieldTypeInteger,
						Control:      ControlNumber,
						DefaultValue: 100,
						ExampleValue: 100,
						MinValue:     intPtr(1),
						MaxValue:     intPtr(1000),
					},
				},
				DefaultConfig: map[string]any{
					"path":  "~/Downloads",
					"days":  7,
					"limit": 100,
				},
				ExampleConfig: map[string]any{
					"path":  "~/Downloads",
					"days":  7,
					"limit": 100,
				},
				Runtime: RuntimeHints{
					Prerequisites: []string{
						"本机存在可访问的下载目录。",
					},
					CommonFailures: []string{
						"path 不存在时无法读取目录。",
						"目录权限不足时会导致读取失败。",
					},
					Troubleshooting: []string{
						"如默认 ~/Downloads 不适用，可改成自定义目录。",
					},
				},
			},
			"git_activity": {
				Type:               "git_activity",
				Name:               "Git Activity",
				Description:        "扫描本地 Git 仓库并读取近期提交，归一化为 git_commit 事件。",
				SupportedPlatforms: []string{"macOS", "Linux", "Windows"},
				Capabilities: Capabilities{
					ManualSync:            true,
					RequiresExternalToken: false,
					RequiresLocalPath:     true,
					HasDefaultConfig:      true,
				},
				Events: []EventDescriptor{
					{EventType: "git_commit", ObjectType: "commit", Label: "Git Commit"},
				},
				DefaultSyncIntervalMinutes: 30,
				Fields: []FieldDescriptor{
					{
						Name:         "roots",
						Label:        "仓库根目录列表",
						Description:  "会在这些目录下递归查找 Git 仓库。",
						Type:         FieldTypeStringList,
						Control:      ControlPathList,
						Required:     true,
						Placeholder:  "~/code",
						ExampleValue: []string{"~/code"},
						MinItems:     intPtr(1),
					},
					{
						Name:         "max_repos",
						Label:        "最大仓库数",
						Description:  "最多扫描多少个仓库。",
						Type:         FieldTypeInteger,
						Control:      ControlNumber,
						DefaultValue: 50,
						ExampleValue: 50,
						MinValue:     intPtr(1),
						MaxValue:     intPtr(500),
					},
					{
						Name:         "max_commits_per_repo",
						Label:        "每仓库最大提交数",
						Description:  "git log 最多读取多少条 commit。",
						Type:         FieldTypeInteger,
						Control:      ControlNumber,
						DefaultValue: 20,
						ExampleValue: 20,
						MinValue:     intPtr(1),
						MaxValue:     intPtr(200),
					},
				},
				DefaultConfig: map[string]any{
					"roots":                []string{"~/code"},
					"max_repos":            50,
					"max_commits_per_repo": 20,
				},
				ExampleConfig: map[string]any{
					"roots":                []string{"~/code"},
					"max_repos":            50,
					"max_commits_per_repo": 20,
				},
				Runtime: RuntimeHints{
					Prerequisites: []string{
						"本机 PATH 中可找到 git 可执行文件。",
						"roots 至少包含一个可访问的代码目录。",
					},
					CommonFailures: []string{
						"roots 为空时不会扫描任何仓库。",
						"git 不在 PATH 中时同步会直接失败。",
					},
					Troubleshooting: []string{
						"建议把常用工作区根目录放入 roots，而不是逐个仓库配置。",
					},
				},
			},
		},
	}
}

// List returns all registered descriptors in a stable order.
func (r *Registry) List() []Descriptor {
	descriptors := make([]Descriptor, 0, len(r.descriptors))
	for _, descriptor := range r.descriptors {
		descriptors = append(descriptors, descriptor)
	}
	sort.Slice(descriptors, func(i, j int) bool {
		return descriptors[i].Type < descriptors[j].Type
	})
	return descriptors
}

// Get returns a descriptor by source type.
func (r *Registry) Get(sourceType string) (Descriptor, bool) {
	descriptor, ok := r.descriptors[sourceType]
	return descriptor, ok
}

// DefaultSyncIntervalMinutes returns the descriptor interval fallback.
func (r *Registry) DefaultSyncIntervalMinutes(sourceType string) int {
	descriptor, ok := r.Get(sourceType)
	if !ok || descriptor.DefaultSyncIntervalMinutes <= 0 {
		return 60
	}
	return descriptor.DefaultSyncIntervalMinutes
}

// Validate parses and validates raw config_json for a source type.
func (r *Registry) Validate(sourceType, rawJSON string) (*ValidationResult, error) {
	descriptor, ok := r.Get(sourceType)
	if !ok {
		return nil, &ValidationError{
			Code: "validation_failed",
			FieldErrors: []FieldError{
				{Field: "type", Code: "source_type_unsupported"},
			},
		}
	}

	cfg, err := decodeObject(rawJSON)
	if err != nil {
		return nil, err
	}

	fieldMap := make(map[string]FieldDescriptor, len(descriptor.Fields))
	for _, field := range descriptor.Fields {
		fieldMap[field.Name] = field
	}

	var fieldErrors []FieldError
	for key := range cfg {
		if _, ok := fieldMap[key]; !ok {
			fieldErrors = append(fieldErrors, FieldError{
				Field: key,
				Code:  "unknown_field",
			})
		}
	}

	normalized := make(map[string]any, len(descriptor.Fields))
	for _, field := range descriptor.Fields {
		value, ok := cfg[field.Name]
		if !ok && field.DefaultValue != nil {
			value = field.DefaultValue
			ok = true
		}
		if !ok {
			if field.Required {
				fieldErrors = append(fieldErrors, FieldError{
					Field: field.Name,
					Code:  "required",
				})
			}
			continue
		}

		normalizedValue, ferr := normalizeField(field, value)
		if ferr != nil {
			fieldErrors = append(fieldErrors, *ferr)
			continue
		}
		normalized[field.Name] = normalizedValue
	}

	if len(fieldErrors) > 0 {
		return nil, &ValidationError{
			Code:        "validation_failed",
			FieldErrors: fieldErrors,
		}
	}

	normalizedJSON, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("marshal normalized config: %w", err)
	}

	return &ValidationResult{
		Valid:            true,
		NormalizedConfig: normalized,
		NormalizedJSON:   string(normalizedJSON),
	}, nil
}

func decodeObject(rawJSON string) (map[string]any, error) {
	if strings.TrimSpace(rawJSON) == "" {
		return map[string]any{}, nil
	}

	var decoded any
	if err := json.Unmarshal([]byte(rawJSON), &decoded); err != nil {
		return nil, &ValidationError{
			Code: "validation_failed",
			FieldErrors: []FieldError{
				{Field: "config_json", Code: "invalid_json"},
			},
		}
	}

	obj, ok := decoded.(map[string]any)
	if !ok {
		return nil, &ValidationError{
			Code: "validation_failed",
			FieldErrors: []FieldError{
				{Field: "config_json", Code: "json_object_required"},
			},
		}
	}

	return obj, nil
}

func intPtr(v int) *int { return &v }
