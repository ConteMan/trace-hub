# F-016 新增 connector 的结构化扩展契约

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-016 |

> 需求状态统一记录在 [docs/tracker.md](../tracker.md)。本文只承载需求背景、实现细节和结果记录。

## 背景与目标

后续新增 connector 时，前端不应继续硬编码 source 类型和 event 类型。目标是把新增数据源所需的展示元数据继续收敛到 descriptor。

## 范围

**做：**
- descriptor 增加输出事件声明
- Timeline 过滤项从 descriptor 生成
- Sources 继续只依赖 descriptor 渲染表单
- 新增 connector 必须更新 descriptor、collector、normalizer、i18n/selftest

**不做：**
- 不引入插件系统
- 不实现通用网页采集 DSL

## 关键流程

1. 新增 connector 时先注册 descriptor
2. descriptor 声明配置字段、默认同步间隔和输出事件
3. 前端自动获得 source 与 event 过滤选项
4. 自测覆盖 descriptor 元数据是否完整

## 接口或数据变更

- `SourceDescriptor` 增加 `events`
- `SourceDescriptor` 增加 `default_sync_interval_minutes`

## 验收标准

- [x] descriptor 能描述 source 输出事件
- [x] Timeline source/event 过滤不再硬编码当前四类 source
- [x] smoke 校验 descriptor 事件与默认间隔
- [x] source descriptor guide 更新新增 connector 流程

## 实施计划

- [x] 扩展 descriptor 类型与 registry
- [x] 调整 Timeline 动态过滤
- [x] 扩展 selftest smoke
- [x] 更新 source descriptor 指南

## 实施结果

- 后续新增 connector 的前端展示契约更清晰，不需要再为过滤项改一批硬编码。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-05-31 | 创建并完成 |
