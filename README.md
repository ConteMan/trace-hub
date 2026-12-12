# trace-hub

本地优先的个人活动采集与展示系统。

从多个数据源（GitHub Stars、浏览器历史、下载目录、本地 Git 活动）采集数据，归一化为统一事件流，在本地 Web UI 中按时间线和统计面板展示。

**无账号系统，无云同步，数据完全在本地 SQLite。**

trace-hub 当前的目标不是成为一个通用数据平台，而是成为一个**本地优先、单用户、可回顾的个人活动中枢**。

---

## 产品方向

- Local-first：数据默认只保留在本地
- Single-user：围绕个人使用体验优化
- GUI-first：常见操作优先在界面中完成
- Review-first：优先帮助用户回看、理解和整理自己的活动
- Open-source-ready：安装、贡献、排查和发布都要有清晰入口

后续产品体验要求已明确纳入路线：

- 支持国际化（第一阶段目标为中英双语）
- UI 自适应布局，覆盖桌面与移动设备
- 交互尽量简洁，降低使用门槛
- 高级能力保留，但通过渐进式方式暴露

---

## 技术栈

| 组件 | 技术 |
| :--- | :--- |
| 后端 | Go 1.25 / Gin / GORM / SQLite (WAL) |
| 前端 | Vue 3 / TypeScript / Vite 5 / Pinia |
| 包管理 | pnpm 9 |

---

## 快速启动

### 前置条件

- Go 1.25+
- Node.js 20+
- pnpm 9+

### 开发模式

```bash
# 1. 安装前端依赖
cd web/frontend && pnpm install && cd ../..

# 2. 启动后端（含 SQLite 自动建表）
cd backend
go run ./cmd/agent/

# 3. 另一个终端，启动前端开发服务器
cd web/frontend && pnpm dev
```

- 前端开发服务器：http://localhost:5173（自动 proxy → 后端）
- 后端默认优先监听：http://127.0.0.1:18423

若 `18423` 已被占用，trace-hub 会自动顺延到下一个可用端口，并在启动日志中打印实际地址。  
若开发模式下后端没有使用默认端口，请在启动前端时指定代理目标：

```bash
cd web/frontend
TRACE_HUB_DEV_PROXY_TARGET=http://127.0.0.1:18424 pnpm dev
```

### 生产构建

```bash
# 构建前端 + 后端
./scripts/build.sh

# 运行
./trace-hub
```

访问启动日志中打印的实际地址（默认优先 `http://127.0.0.1:18423`，若被占用会自动顺延）。

---

## 配置

首次运行自动生成 `~/.trace-hub/config.yaml`，数据库在 `~/.trace-hub/data.db`。

常见配置可以直接在 GUI 中完成：

- Sources：按 descriptor 生成结构化表单，支持新增、编辑、启用、同步间隔和手动同步
- Settings：管理后台同步开关、调度扫描间隔、日志级别、监听地址、监听端口和数据库路径
- Diagnostics：查看同步记录、失败阶段、错误码、request_id 和 raw record

`config_json` 仍是数据库中的存储格式，但普通使用路径不再需要手写 JSON。

```yaml
server:
  host: 127.0.0.1
  port: 18423

database:
  path: ~/.trace-hub/data.db

scheduler:
  enabled: true
  poll_interval_seconds: 60

sources:
  github:
    enabled: false
    token: ""                 # 推荐在 GUI 的 Sources 中填写；也支持 env: 前缀
    username: YOUR_USERNAME
    per_page: 100
    interval_minutes: 60

  browser_history:
    enabled: true
    browser: chrome           # chrome | brave | edge
    profile: Default
    limit: 200
    interval_minutes: 30

  downloads:
    enabled: true
    path: ~/Downloads
    days: 7
    limit: 100
    interval_minutes: 60

  git_activity:
    enabled: true
    roots:
      - ~/Projects
    max_repos: 50
    max_commits_per_repo: 20
    interval_minutes: 30
```

---

## API 概览

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| GET | `/health` | 健康检查 |
| GET | `/api/sources` | 列出所有数据源 |
| POST | `/api/sources` | 创建数据源 |
| PATCH | `/api/sources/:id` | 局部更新数据源 |
| DELETE | `/api/sources/:id` | 删除数据源 |
| POST | `/api/sources/:id/sync` | 手动触发同步 |
| GET | `/api/source-descriptors` | 列出所有数据源 descriptor |
| GET | `/api/source-descriptors/:type` | 查看单个数据源 descriptor |
| POST | `/api/source-descriptors/:type/validate` | 校验 source config_json |
| GET | `/api/settings` | 查看 GUI 可管理设置 |
| PATCH | `/api/settings` | 更新 GUI 可管理设置 |
| GET | `/api/events` | 事件列表（分页，支持多维过滤） |
| GET | `/api/events/:id` | 事件详情 |
| GET | `/api/events/:id/detail` | 事件来源详情（source + raw record） |
| GET | `/api/dashboard/summary` | 统计摘要（今日/7日事件数、Top sources/types） |
| GET | `/api/dashboard/domains` | 热门域名（来自浏览器历史） |
| GET | `/api/dashboard/recent` | 每种 event_type 最近 N 条事件 |
| GET | `/api/sync-runs` | 同步运行历史 |
| GET | `/api/sync-runs/:id` | 单条同步运行详情 |
| GET | `/api/sync-runs/:id/raw-records` | 查看某次同步写入的原始记录 |
| GET | `/api/raw-records/:id` | 原始采集记录详情 |

所有 API 错误响应统一返回：

```json
{
  "error_code": "validation_failed",
  "message": "Request validation failed.",
  "request_id": "req-xxx",
  "field_errors": [
    {
      "field": "name",
      "code": "required",
      "message": "This field is required."
    }
  ]
}
```

`message` 和 `field_errors.message` 会根据 `Accept-Language` 返回中英版本。

### 端口回退

- `server.port` 表示首选端口，而不是唯一可用端口
- 若首选端口被占用，服务会自动向后尝试递增端口
- 可通过 `TRACE_HUB_PORT_FALLBACK_ATTEMPTS` 控制最多尝试次数，默认 `10`

### Events 过滤参数

| 参数 | 类型 | 说明 |
| :--- | :--- | :--- |
| `source_type` | string | 按数据源类型过滤 |
| `event_type` | string | 按事件类型过滤（star/visit/download/git_commit） |
| `q` | string | 标题/摘要模糊搜索 |
| `from` | RFC3339 | 起始时间 |
| `to` | RFC3339 | 结束时间 |
| `page` | int | 页码（默认 1） |
| `page_size` | int | 每页条数（默认 20，最大 100） |

---

## 使用示例

### 1. 添加 GitHub Stars 数据源

推荐直接在 GUI 的 Sources 页面添加。若使用 API，也可以直接传入 token；`env:GITHUB_TOKEN` 仍作为高级用法保留。

```bash
curl -X POST http://127.0.0.1:18423/api/sources \
  -H 'Content-Type: application/json' \
  -d '{"type":"github_stars","name":"My GitHub Stars","enabled":true,"sync_interval_minutes":60,"config_json":"{\"username\":\"YOUR_NAME\",\"token\":\"your_github_pat_here\",\"per_page\":100}"}'
```

### 2. 手动触发同步

```bash
curl -X POST http://127.0.0.1:18423/api/sources/1/sync
```

### 3. 查询事件

```bash
# 最近 Git 提交
curl "http://127.0.0.1:18423/api/events?event_type=git_commit&page_size=10"

# 搜索浏览器历史
curl "http://127.0.0.1:18423/api/events?source_type=browser_history&q=github"
```

### 4. 查看统计面板

```bash
curl http://127.0.0.1:18423/api/dashboard/summary
```

---

## 测试

```bash
cd backend && go test ./...

# 前端类型检查
cd web/frontend && pnpm typecheck

# 前端 lint
cd web/frontend && pnpm lint
```

### 本地闭环自测

```bash
./scripts/selftest.sh
```

该脚本会在隔离环境中完成 build、seed、smoke、日志留档和关键页面截图。详见 [docs/guides/selftest.md](docs/guides/selftest.md)。

---

## 平台支持

| 平台 | 状态 | 说明 |
| :--- | :--- | :--- |
| macOS | 推荐 | 当前优先支持，浏览器历史路径与自测流程已验证 |
| Linux | 实验性 | 核心服务可运行，但浏览器历史路径与首次体验仍需补齐 |
| Windows | 实验性 | 核心服务可运行，但浏览器历史路径与首次体验仍需补齐 |

---

## 目录结构

```text
trace-hub/
├─ backend/                # Go 服务端模块
│  ├─ cmd/agent/
│  ├─ internal/
│  ├─ go.mod
│  └─ go.sum
├─ web/frontend/           # Vue 前端
├─ docs/                   # 项目文档
├─ scripts/                # 仓库级脚本
└─ build/frontend-dist/    # 前端构建产物
```

---

## 前端视图

| 页面 | 路径 | 功能 |
| :--- | :--- | :--- |
| Overview | `/` | 统计卡片 + 最近事件流 |
| Timeline | `/timeline` | 全事件时间线，支持搜索和筛选 |
| Sources | `/sources` | 数据源管理 + 手动触发同步 |
| Debug | `/debug` | sync_runs 历史 + raw_records 查看 |

---

## 项目状态

当前 MVP、闭环自测基础、开源标准化基础、数据源 descriptor 基础、错误契约 / i18n 基础和端口自动回退能力已完成（F-001 ~ F-011）。详见 [docs/tracker.md](docs/tracker.md)。

---

## 文档导航

| 文档 | 说明 |
| :--- | :--- |
| [LICENSE](LICENSE) | 开源许可证（MIT） |
| [CONTRIBUTING.md](CONTRIBUTING.md) | 贡献指南 |
| [CHANGELOG.md](CHANGELOG.md) | 变更记录 |
| [AGENTS.md](AGENTS.md) | AI 约束入口 |
| [docs/tracker.md](docs/tracker.md) | 需求状态唯一事实来源 |
| [docs/feature/README.md](docs/feature/README.md) | 需求文档索引（仅导航，不维护状态） |
| [docs/guides/development.md](docs/guides/development.md) | 本地开发流程 |
| [docs/guides/documentation.md](docs/guides/documentation.md) | 文档治理与承接规则 |
| [docs/guides/first-run.md](docs/guides/first-run.md) | 首次使用指南 |
| [docs/guides/selftest.md](docs/guides/selftest.md) | 本地闭环自测流程 |
| [docs/guides/source-descriptor.md](docs/guides/source-descriptor.md) | 数据源 descriptor 规范 |
| [docs/roadmap.md](docs/roadmap.md) | 产品路线图 |
| [docs/decisions/ADR-001-tech-stack.md](docs/decisions/ADR-001-tech-stack.md) | 技术栈选型决策 |
| [docs/decisions/ADR-002-source-descriptor.md](docs/decisions/ADR-002-source-descriptor.md) | 数据源 descriptor 抽象决策 |
| [docs/decisions/ADR-003-api-error-contract-and-i18n.md](docs/decisions/ADR-003-api-error-contract-and-i18n.md) | API 错误契约与国际化起步 |

需求状态以 `docs/tracker.md` 为准，`docs/feature/README.md` 仅作为需求详情入口。

---

## 不做的事

- 用户登录 / 多用户
- 云同步
- 桌面壳（Electron 等）
- 通用网页采集 DSL
- AI 总结
- WebSocket 实时推送
- 复杂权限系统
