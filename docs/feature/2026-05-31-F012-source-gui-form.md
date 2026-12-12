# F-012 基于 descriptor 的数据源结构化配置 GUI

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-012 |

> 需求状态统一记录在 [docs/tracker.md](../tracker.md)。本文只承载需求背景、实现细节和结果记录。

## 背景与目标

F-009 已建立 source descriptor，但 Sources 页仍以 `config_json` 文本框为主。普通用户不应手写 JSON 才能添加数据源。

目标是让新增、编辑数据源默认使用 descriptor 驱动的结构化表单，并保留原始 JSON 作为高级入口。

## 范围

**做：**
- Sources 页使用 descriptor 渲染 `text`、`secret`、`number`、`select`、`path`、`path_list`、`checkbox`
- 支持新增、编辑、启用/禁用、删除、手动同步
- 支持默认配置、示例配置、高级字段折叠和字段级错误
- GitHub Token 可直接通过 GUI secret 字段填写，`env:` 仅作为高级可选用法
- Source 增加 `sync_interval_minutes`

**不做：**
- 不引入外部 UI 组件库
- 不改变 `config_json` 作为数据库存储格式

## 关键流程

1. 前端读取 `/api/source-descriptors`
2. 选择 source 类型后按 descriptor 生成表单
3. 提交前把结构化配置序列化为 `config_json`
4. 后端按 descriptor 校验并保存归一化 JSON
5. 字段级错误回填到对应表单项

## 接口或数据变更

- `Source` 增加 `sync_interval_minutes`
- `POST/PATCH /api/sources` 支持 `sync_interval_minutes`
- `SourceDescriptor` 增加 `default_sync_interval_minutes`

## 验收标准

- [x] Sources 页默认展示结构化表单
- [x] 所有现有 descriptor 控件类型均可渲染
- [x] 新增和编辑 source 共用 descriptor 配置逻辑
- [x] 原始 JSON 仅作为高级模式保留
- [x] 字段级错误可显示在表单中

## 实施计划

- [x] 扩展 Source 模型与 API 请求类型
- [x] 扩展 descriptor 默认同步间隔
- [x] 重写 Sources 页动态表单
- [x] 补自测夹具与后端测试

## 实施结果

- Sources 页已支持结构化配置、编辑、同步间隔和高级 JSON 模式。
- 后端创建 source 时会按 descriptor 注入默认同步间隔。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-05-31 | 创建并完成 |
