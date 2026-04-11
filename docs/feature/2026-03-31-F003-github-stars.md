# F-003 GitHub Stars Connector

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-003 |

> 需求状态以 [docs/tracker.md](../tracker.md) 为准。本文只记录需求内容与实施结果。

## 背景与目标

采集用户在 GitHub 上 star 的 repo，归一化为 `star / repo` 事件，在 Timeline 和 Overview 展示。

## 范围

**做：**
- `backend/internal/collector/github/` — collector（调用 GitHub REST API）
- `backend/internal/collector/github/dto.go` — GitHub API 响应结构
- `backend/internal/collector/github/normalizer.go` — 归一化到 Event
- `backend/internal/service/sync_service.go` — 完整 9 步同步流程实现
- `backend/internal/scheduler/scheduler.go` — 每 60 分钟定时同步
- source.config_json 中 `env:GITHUB_TOKEN` 占位符解析
- Collector / Normalizer 通用接口定义（`backend/internal/collector/collector.go`）

**不做：**
- 增量 cursor（第一版靠 fingerprint 去重）
- star 以外的 GitHub 事件（watch、fork 等）
- GitHub GraphQL API

## 数据映射

| 字段 | 值 |
| :--- | :--- |
| event_type | `star` |
| object_type | `repo` |
| object_id | `full_name`（如 `torvalds/linux`） |
| title | `full_name` |
| summary | repo description |
| url | `html_url` |
| occurred_at | `starred_at` |

## source.config_json 示例

```json
{
  "token": "env:GITHUB_TOKEN",
  "username": "your_github_name",
  "per_page": 100
}
```

## Fingerprint 公式

```
sha1("github" + "|" + "star" + "|" + full_name + "|" + starred_at_rfc3339)
```

## 验收标准

- [x] 手动触发 `POST /api/sources/:id/sync` 后 sync_run 状态变为 `success`
- [x] events 表中出现 event_type=`star` 的记录
- [x] 重复同步不产生重复 event（fingerprint 幂等）
- [x] 无效 token 时 sync_run.error_message 有明确错误信息
- [x] `GET /api/dashboard/summary` 中 top_sources 包含 github 条目

## 实施计划

- [x] `backend/internal/collector/collector.go` 通用接口（Collector、Normalizer、CollectedItem、EventInput、RawRecordInput、SourceConfig）
- [x] `backend/internal/collector/github/dto.go` GitHub API 响应 struct
- [x] `backend/internal/collector/github/collector.go` 调用 `GET /users/{username}/starred`
- [x] `backend/internal/collector/github/normalizer.go`
- [x] `backend/internal/service/sync_service.go` 9 步流程（创建 sync_run → collect → normalize → raw_records → events → 去重 → 入库 → 更新 sync_run → 更新 source）
- [x] `backend/internal/scheduler/scheduler.go` 定时任务（`time.Ticker`）
- [x] 注册 GitHub collector 到 container

## 实施结果

- 交付 GitHub Stars 采集与归一化链路，并将其接入通用同步流程和调度器。
- 支持 `env:GITHUB_TOKEN` 解析、错误回填和 fingerprint 去重。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-03-31 | 创建 |
| 2026-04-11 | 按文档治理规则移除重复状态字段，补齐完成态记录 |
