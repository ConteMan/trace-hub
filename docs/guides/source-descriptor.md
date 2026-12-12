# 数据源 Descriptor 指南

## 目标

- 把数据源能力、配置结构、默认值、校验规则和 GUI 提示统一收敛到一份标准契约。
- 避免把各个 source 的偶然字段直接固化到前端页面或 collector 实现里。
- 为后续 GUI 动态表单、配置校验、自测夹具和新增 connector 提供统一源头。

## 为什么需要 Descriptor

当前 `model.Source` 在持久层中只保留通用壳子：

- `type`
- `name`
- `enabled`
- `config_json`

真正的配置结构散落在各个 collector 的 `Config` 结构里。  
如果没有 descriptor：

- 前端只能暴露原始 JSON 文本框
- 后端只能在 collector 执行时才发现配置问题
- 文档、GUI、校验、自测会分别维护各自版本的字段规则

因此项目采用以下分层约定：

- 存储层：继续保留 `config_json`
- 应用层：引入 source descriptor registry
- 展示层：前端通过 descriptor 读取字段、默认值、提示和能力声明

## 标准格式

每个 source descriptor 至少包含以下信息：

- 基础标识：`type`、`name`、`description`、`supported_platforms`
- 能力声明：是否支持手动同步、是否依赖外部 token、是否依赖本地路径、是否提供默认配置
- 同步与事件：默认同步间隔、会产出的 event_type / object_type
- 配置字段：字段名、标签、类型、控件类型、是否必填、是否敏感、是否高级项、默认值、示例值、占位文案
- 校验规则：枚举选项、整数上下界、数组最小项数、是否允许 `env:` 前缀
- 运行提示：前置条件、常见失败、排查建议

当前支持的字段类型：

- `string`
- `integer`
- `boolean`
- `string_list`

当前支持的控件提示类型：

- `text`
- `secret`
- `number`
- `select`
- `path`
- `path_list`
- `checkbox`

## 当前实现约束

- `config_json` 仍是数据库中的唯一配置存储格式。
- descriptor 是机器可读契约，但不是数据库 schema。
- 创建、更新和同步 source 时，都应经过同一套 descriptor 校验。
- 未在 descriptor 中声明的字段，视为非法字段。
- 字段默认值由 descriptor 注入，collector 不再承担默认值兜底的主职责。
- 敏感字段默认通过 GUI 的 secret 控件填写；若用户不希望存入本地 SQLite，仍允许使用 `env:` 前缀。禁止在代码中硬编码 token。

## 新增数据源流程

新增一个 source 时，顺序固定为：

1. 在后端 registry 中新增 descriptor
2. 补齐字段默认值、示例值、校验规则和运行提示
3. 实现 collector / normalizer
4. 更新前端 source 入口和相关提示
5. 更新自测夹具、feature 文档和必要的 README / guides

禁止跳过 descriptor 直接新增“自由 JSON 配置”。

## 前后端协作约定

- 后端通过 `/api/source-descriptors` 暴露 descriptor
- 前端以 descriptor 为 source 配置、source 过滤和 event 过滤的唯一元数据来源
- GUI 默认优先使用结构化表单
- 原始 JSON 只作为高级模式或调试入口保留

## 与后续需求的关系

- F-009：建立 descriptor 规范、registry、后端校验和元数据接口
- F-010：补齐校验加固、统一 API 错误契约，并启动 i18n 基础
- F-011：补齐本地端口自动回退与自测端口探测，降低开发和体验环境脆弱性
- F-012：基于 descriptor 的 GUI 动态表单
- F-013：首次启动与空状态引导围绕 descriptor 展示前置条件和失败原因
- F-014：GUI 设置与 source 级同步间隔
- F-015：数据来源与错误追踪链路
- F-016：descriptor 扩展输出事件声明，前端过滤项不再硬编码 source / event 类型
- F-017 之后：descriptor 文案进一步进入 i18n 体系，并参与响应式布局和备份恢复兼容策略
