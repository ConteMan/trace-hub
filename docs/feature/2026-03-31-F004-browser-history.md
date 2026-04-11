# F-004 Browser History Connector

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-004 |

> 需求状态以 [docs/tracker.md](../tracker.md) 为准。本文只记录需求内容与实施结果。

## 背景与目标

采集用户本地 Chromium 系浏览器（Chrome / Brave / Edge）历史记录，归一化为 `visit / webpage` 事件，并在 Dashboard 展示域名分布。

## 范围

**做：**
- `backend/internal/collector/browser_history/` — collector + normalizer
- 支持浏览器：Chrome、Brave、Edge（macOS 路径自动推断）
- 安全采集：复制 DB 到 `~/.trace-hub/cache/` 临时文件后读取，读完删除
- 域名提取（从 URL 中提取 host）
- `GET /api/dashboard/domains` 返回域名 top N

**不做：**
- Arc 浏览器（第一版）
- Firefox（第一版）
- Windows / Linux 路径支持（第一版仅 macOS）

## source.config_json 示例

```json
{
  "browser": "chrome",
  "profile": "Default",
  "db_path": "",
  "limit": 200
}
```

## macOS 浏览器历史 DB 默认路径

| 浏览器 | 路径 |
| :--- | :--- |
| Chrome | `~/Library/Application Support/Google/Chrome/{profile}/History` |
| Brave | `~/Library/Application Support/BraveSoftware/Brave-Browser/{profile}/History` |
| Edge | `~/Library/Application Support/Microsoft Edge/{profile}/History` |

`db_path` 非空时优先使用 `db_path`。

## 数据映射

| 字段 | 值 |
| :--- | :--- |
| event_type | `visit` |
| object_type | `webpage` |
| object_id | url |
| title | page title |
| summary | domain（从 url 提取 host） |
| url | url |
| occurred_at | last_visit_time（Chromium epoch：微秒，from 1601-01-01） |

## Fingerprint 公式

```
sha1("browser_history" + "|" + "visit" + "|" + url + "|" + occurred_at_rfc3339)
```

## Chromium History SQLite Schema

```sql
-- urls 表
SELECT u.id, u.url, u.title, u.visit_count, v.visit_time
FROM visits v
JOIN urls u ON v.url = u.id
ORDER BY v.visit_time DESC
LIMIT ?
```

`visit_time` 是 Chromium epoch（微秒，从 1601-01-01 00:00:00 UTC）转换方法：

```go
// Chromium epoch offset in microseconds (from 1601-01-01 to 1970-01-01)
const chromiumEpochOffset = 11644473600 * 1e6
t := time.UnixMicro(visitTime - chromiumEpochOffset)
```

## 验收标准

- [x] 手动触发同步后 events 表出现 event_type=`visit` 记录
- [x] 临时 DB 副本在采集结束后被删除
- [x] `GET /api/dashboard/domains` 返回正确域名统计
- [x] 浏览器正在运行时采集不报错（复制文件后再读）
- [x] 重复同步不产生重复 event

## 实施计划

- [x] `backend/internal/collector/browser_history/collector.go` — 路径推断、DB 复制、查询
- [x] `backend/internal/collector/browser_history/normalizer.go` — Chromium timestamp 转换、域名提取
- [x] `backend/internal/repository/event_repository.go` 补充 `CountByDomain()` 方法
- [x] `backend/internal/api/dashboard_handler.go` 补充 `/api/dashboard/domains` 实现
- [x] 注册 browser_history collector 到 container

## 实施结果

- 交付了 Chromium 系浏览器历史采集链路，包含路径推断、临时副本读取和采集后清理。
- 同步补齐域名统计查询，供 dashboard 聚合展示使用。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-03-31 | 创建 |
| 2026-04-11 | 按文档治理规则移除重复状态字段，补齐完成态记录 |
