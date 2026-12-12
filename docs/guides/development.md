# 开发流程指南

## 本地启动

### 前置条件

- Go 1.25+
- Node.js 20+
- pnpm 9+（`npm install -g pnpm`）
- SQLite3（macOS 系统自带）
- git（用于 Git Activity connector）

### 开发模式（前后端分离）

```bash
# 1. 克隆项目
git clone https://github.com/conteman/trace-hub.git
cd trace-hub

# 2. 安装前端依赖
cd web/frontend && pnpm install && cd ../..

# 3. 启动后端（首次运行自动创建 ~/.trace-hub/config.yaml 和 data.db）
cd backend
go run ./cmd/agent/

# 4. 另开终端，启动前端开发服务器（含 /api proxy）
cd web/frontend && pnpm dev
```

访问 http://localhost:5173

后端默认优先监听 `http://127.0.0.1:18423`。若端口被占用，会自动顺延到下一个可用端口，并在启动日志中打印实际地址。

若开发模式下后端没有使用默认 `18423`，启动前端时请显式指定代理目标：

```bash
cd web/frontend
TRACE_HUB_DEV_PROXY_TARGET=http://127.0.0.1:18424 pnpm dev
```

后端日志在终端输出，数据库在 `~/.trace-hub/data.db`。

### 生产模式（Gin 托管静态文件）

```bash
./scripts/build.sh    # 前端 build + go build
./trace-hub           # 启动
```

访问启动日志中打印的实际地址。默认优先为 `http://127.0.0.1:18423`，若端口被占用会自动顺延到下一个可用端口。

---

## 环境变量

| 变量 | 说明 | 必须 |
| :--- | :--- | :--- |
| `GITHUB_TOKEN` | GitHub Personal Access Token（classic，需要 `user` scope），仅当 GitHub source 使用 `env:GITHUB_TOKEN` 时需要 | 否 |
| `TRACE_HUB_CONFIG` | 自定义 config.yaml 路径（默认 `~/.trace-hub/config.yaml`） | 否 |
| `TRACE_HUB_LOG_LEVEL` | 日志级别：`debug`/`info`/`warn`/`error`（默认 `info`） | 否 |
| `TRACE_HUB_PORT_FALLBACK_ATTEMPTS` | 端口占用时最多向后尝试多少个递增端口（默认 10） | 否 |
| `TRACE_HUB_DEV_PROXY_TARGET` | 前端开发代理目标地址，后端未监听 18423 时使用 | 否 |

---

## 配置文件

路径：`~/.trace-hub/config.yaml`（首次启动自动写入默认值）

```yaml
server:
  host: 127.0.0.1
  port: 18423

database:
  path: ~/.trace-hub/data.db

app:
  log_level: info

scheduler:
  enabled: true
  poll_interval_seconds: 60

sources:
  github:
    enabled: false
    token: ""
    username: ""
    interval_minutes: 60

  browser_history:
    enabled: true
    browser: chrome        # chrome | brave | edge
    profile: Default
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
      - ~/code
    max_repos: 50
    max_commits_per_repo: 20
    interval_minutes: 30
```

常见配置现在也可以在 GUI 中完成：

- Sources：新增、编辑、启用、同步间隔和手动同步
- Settings：后台同步开关、调度扫描间隔、日志级别、监听地址、监听端口、数据库路径
- Diagnostics：同步失败、错误阶段、request_id 和 raw record 排查

---

## 分支策略

- `main`：稳定分支，仅接受 PR 合入
- `feat/F-XXX-*`：需求功能分支
- `fix/short-description`：缺陷修复
- `chore/short-description`：非功能性变更

每个需求对应一个分支，完成后通过 PR 合入 main，合入前确认 `docs/tracker.md` 状态已更新。

开源协作约定、贡献范围和 PR 期待内容见 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 文档更新顺序

- 需求状态以 `docs/tracker.md` 为唯一事实来源。
- 更新需求相关文档时，按以下顺序执行：
- 先更新对应的 `docs/feature/*.md`，补齐实现结果、变更记录和完成态清单。
- 再更新 `docs/tracker.md` 的状态或完成日期。
- 最后检查 `docs/feature/README.md`、`README.md` 等导航入口是否需要同步调整。
- 详细规则见 [docs/guides/documentation.md](documentation.md)。

---

## 提交规范

格式：`<type>(<scope>): <subject>`

```
feat(collector): add github stars connector
fix(db): handle sqlite busy timeout correctly
chore(deps): upgrade gin to v1.10.1
docs(tracker): mark F-001 as done
```

type：`feat` / `fix` / `chore` / `docs` / `test` / `refactor`

---

## 测试

```bash
# 后端单元测试
cd backend && go test ./...

# 前端类型检查
cd web/frontend && pnpm typecheck

# 前端 lint
cd web/frontend && pnpm lint
```

## 功能完成后的本地闭环自测

推荐在功能开发完成、提交前执行以下流程：

1. 先同步最新 `main`
2. 从 `main` 切功能分支并完成开发
3. 运行基础检查：`cd backend && go test ./...`、`cd web/frontend && pnpm typecheck && pnpm lint`
4. 运行闭环自测：`./scripts/selftest.sh`
5. 查看 `artifacts/selftest/<timestamp>/report.json`、`logs/backend.log`、`screenshots/`、`checklist.md`
6. 自测通过后再提交并发起 PR

说明：

- 自测默认优先使用 18423；若该端口已被占用，会自动等待服务回退到下一个可用端口
- 实际使用的地址会写入自测报告中的 `base_url`

详细产物说明见 [docs/guides/selftest.md](selftest.md)。

---

## 常见问题

### 浏览器历史采集报错 "unable to open database"

浏览器正在运行时，History DB 被锁。collector 会先复制 DB 到临时目录，不应报这个错误。  
若仍报错，检查 `~/.trace-hub/cache/` 目录权限。

### GitHub API 报 403

检查 Sources 页面中填写的 GitHub Token 是否有效，以及是否具有 `user` scope（starred list 接口需要认证才能获取完整数据）。若使用 `env:GITHUB_TOKEN`，再检查环境变量是否已设置。

### SQLite 报 "database is locked"

busy_timeout 已默认设置为 5000ms。若仍出现，检查是否有其他进程占用 `data.db`。

### Git Activity 扫描为空

确认 `~/.trace-hub/config.yaml` 中 `sources.git_activity.roots` 包含有效的 Git 仓库根目录，且路径中已展开 `~`。
