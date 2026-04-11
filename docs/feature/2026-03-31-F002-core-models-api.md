# F-002 核心数据模型 + REST API

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-002 |

> 需求状态以 [docs/tracker.md](../tracker.md) 为准。本文只记录需求内容与实施结果。

## 背景与目标

在 F-001 骨架基础上，建立 4 张核心表（Source / Event / RawRecord / SyncRun）和对应的 repository、API handler。这是所有 connector 共用的底座。

## 范围

**做：**
- 4 个 model（含 GORM tag 和索引）
- 4 个 repository（所有列表查询强制分页）
- API handler：Source CRUD、Events 列表（含 7 个过滤参数）、Dashboard summary/recent/domains、手动触发 sync（桩）、SyncRun 列表、RawRecord 查看
- `GET /api/system/status`
- `backend/internal/pkg/fingerprint/` — sha1 计算工具
- `backend/internal/pkg/timeutil/` — 时间工具
- `backend/internal/pkg/fsutil/` — 文件系统工具（路径展开）
- SyncService 接口定义（实现留空，connector 阶段填充）

**不做：**
- 具体 connector 实现（F-003~F-005）
- 前端页面内容（F-006）

## 数据模型

### sources

```go
type Source struct {
    ID         uint           `gorm:"primaryKey"`
    Type       string         `gorm:"size:64;index;not null"`
    Name       string         `gorm:"size:128;not null"`
    Enabled    bool           `gorm:"default:true"`
    ConfigJSON string         `gorm:"type:text"`
    LastSyncAt *time.Time
    LastStatus string         `gorm:"size:32"`
    LastError  string         `gorm:"type:text"`
    CreatedAt  time.Time
    UpdatedAt  time.Time
    DeletedAt  gorm.DeletedAt `gorm:"index"`
}
```

### events

```go
type Event struct {
    ID           uint           `gorm:"primaryKey"`
    SourceID     uint           `gorm:"index;not null"`
    EventType    string         `gorm:"size:64;index;not null"`
    Actor        string         `gorm:"size:64;default:'me'"`
    ObjectType   string         `gorm:"size:64;index;not null"`
    ObjectID     string         `gorm:"size:255;index"`
    Title        string         `gorm:"size:500"`
    Summary      string         `gorm:"type:text"`
    URL          string         `gorm:"size:1000"`
    OccurredAt   time.Time      `gorm:"index;not null"`
    Fingerprint  string         `gorm:"size:255;uniqueIndex;not null"`
    RawRefID     *uint          `gorm:"index"`
    MetadataJSON string         `gorm:"type:text"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
    DeletedAt    gorm.DeletedAt `gorm:"index"`
}
```

### raw_records

```go
type RawRecord struct {
    ID          uint           `gorm:"primaryKey"`
    SourceID    uint           `gorm:"index;not null"`
    ExternalID  string         `gorm:"size:255;index"`
    PayloadJSON string         `gorm:"type:text;not null"`
    FetchedAt   time.Time      `gorm:"index;not null"`
    CreatedAt   time.Time
    DeletedAt   gorm.DeletedAt `gorm:"index"`
}
```

### sync_runs

```go
type SyncRun struct {
    ID           uint           `gorm:"primaryKey"`
    SourceID     uint           `gorm:"index;not null"`
    Status       string         `gorm:"size:32;index;not null"`
    StartedAt    time.Time      `gorm:"index;not null"`
    FinishedAt   *time.Time
    ItemsFetched int
    ItemsWritten int
    ErrorMessage string         `gorm:"type:text"`
    CreatedAt    time.Time
    DeletedAt    gorm.DeletedAt `gorm:"index"`
}
```

## API

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| GET | /health | 健康检查 |
| GET | /api/system/status | 系统状态 |
| GET | /api/sources | 数据源列表 |
| POST | /api/sources | 新建数据源 |
| PATCH | /api/sources/:id | 更新数据源 |
| POST | /api/sources/:id/sync | 手动触发同步 |
| GET | /api/events | 事件列表（分页+过滤） |
| GET | /api/events/:id | 事件详情 |
| GET | /api/dashboard/summary | 统计摘要 |
| GET | /api/dashboard/recent | 最近事件 |
| GET | /api/dashboard/domains | 域名统计 |
| GET | /api/sync-runs | 同步记录列表 |
| GET | /api/raw-records/:id | 原始记录详情 |

### GET /api/events 查询参数

`source_type`、`event_type`、`q`（标题模糊搜索）、`page`（默认 1）、`page_size`（默认 20，最大 100）、`from`（RFC3339）、`to`（RFC3339）

## 验收标准

- [x] `cd backend && go build ./cmd/agent/` 无错误
- [x] AutoMigrate 后 4 张表正常创建
- [x] `POST /api/sources` 创建 source 成功
- [x] `GET /api/events` 返回分页结构 `{"items":[],"page":1,"page_size":20,"total":0}`
- [x] `GET /api/dashboard/summary` 返回正确结构
- [x] fingerprint 工具单元测试通过

## 实施计划

- [x] `backend/internal/model/` 4 个 model 文件
- [x] `backend/internal/db/migrations.go` 调用 AutoMigrate
- [x] `backend/internal/repository/` 4 个 repository
- [x] `backend/internal/pkg/fingerprint/` sha1 工具
- [x] `backend/internal/pkg/timeutil/` 时间工具
- [x] `backend/internal/pkg/fsutil/` 路径展开（`~` → home dir）
- [x] `backend/internal/service/sync_service.go` 接口定义
- [x] `backend/internal/api/` 4 个 handler
- [x] 路由注册到 `backend/internal/server/router.go`

## 实施结果

- 交付了 Source、Event、RawRecord、SyncRun 四个核心模型及其 repository。
- 建立了分页 API、dashboard 查询接口和通用 fingerprint/time/fs 工具，作为后续 connector 底座。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-03-31 | 创建 |
| 2026-04-11 | 按文档治理规则移除重复状态字段，补齐完成态记录 |
