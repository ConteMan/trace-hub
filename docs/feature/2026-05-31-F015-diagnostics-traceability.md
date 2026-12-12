# F-015 数据来源与错误追踪链路

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-015 |

> 需求状态统一记录在 [docs/tracker.md](../tracker.md)。本文只承载需求背景、实现细节和结果记录。

## 背景与目标

已有 Debug 页能查看同步记录和 raw record，但链路不完整。目标是让数据来源、失败阶段、请求 ID 和原始记录可追踪。

## 范围

**做：**
- Debug 升级为 Diagnostics
- `SyncRun` 记录 `trigger`、`request_id`、`error_code`、`error_phase`
- `RawRecord` 增加 `sync_run_id`
- 诊断页支持 source/status 过滤和按 sync_run 查看 raw records
- 事件详情可返回 source 与 raw record 摘要

**不做：**
- 不实现日志文件全文浏览器
- 不引入 WebSocket 实时推送

## 关键流程

1. 手动或调度触发同步
2. SyncRun 记录触发方式、request_id 和失败阶段
3. RawRecord 关联到本次 SyncRun
4. 前端 Diagnostics 从失败 source 或过滤器进入对应记录

## 接口或数据变更

- `SyncRun` 增加 `trigger`、`request_id`、`error_code`、`error_phase`
- `RawRecord` 增加 `sync_run_id`
- `GET /api/sync-runs` 支持 `source_id`、`status`
- 新增 `GET /api/sync-runs/:id`
- 新增 `GET /api/sync-runs/:id/raw-records`
- 新增 `GET /api/events/:id/detail`

## 验收标准

- [x] 同步失败记录错误阶段和错误码
- [x] 手动同步记录 request_id
- [x] raw record 可按 sync_run 追踪
- [x] Diagnostics 页面可按来源和状态过滤
- [x] Timeline 可打开事件来源详情

## 实施计划

- [x] 扩展模型与 repository
- [x] 扩展 sync service 诊断信息
- [x] 增加诊断 API
- [x] 新增 Diagnostics 页面
- [x] 扩展 smoke 检查

## 实施结果

- 数据来源、同步失败和原始记录之间已有可点击、可过滤的追踪链路。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-05-31 | 创建并完成 |
