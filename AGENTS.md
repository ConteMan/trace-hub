# AGENTS.md — trace-hub AI 约束入口

> 每次开始工作前必读此文件，再按需读取具体需求或指南。

---

## 项目定位

本地优先的个人活动采集与展示系统。单进程，无账号体系，数据全在本地 SQLite。

---

## 技术栈与版本

| 组件 | 技术 | 版本 |
| :--- | :--- | :--- |
| 后端语言 | Go | 1.25 |
| HTTP 框架 | Gin | v1.10 |
| ORM | GORM | v2 |
| 数据库 | SQLite | via gorm.io/driver/sqlite |
| 前端框架 | Vue | 3.x |
| 构建工具 | Vite | 5.x |
| 前端状态管理 | Pinia | 2.x |
| 前端路由 | Vue Router | 4.x |
| HTTP 客户端(FE) | axios | 1.x |
| 包管理器(FE) | pnpm | 9.x |

Go 模块名：`github.com/conteman/trace-hub`

---

## 开始前必读文档

1. 本文件（AGENTS.md）
2. [docs/tracker.md](docs/tracker.md) — 当前任务状态
3. 当前要实施的需求文档（见 tracker）
4. [docs/guides/development.md](docs/guides/development.md) — 本地启动与分支规范
5. [docs/guides/documentation.md](docs/guides/documentation.md) — 文档治理与承接规则（涉及需求或文档变更时必读）
6. [docs/roadmap.md](docs/roadmap.md) — 产品方向与阶段路线（涉及产品规划或开源定位时必读）
7. [docs/guides/source-descriptor.md](docs/guides/source-descriptor.md) — 数据源 descriptor 规范（涉及 source 或 GUI 配置时必读）

---

## 目录结构速查

```text
trace-hub/
├─ backend/
│  ├─ cmd/agent/main.go         ← 程序入口
│  ├─ internal/
│  │  ├─ app/                   ← 启动与 DI 容器
│  │  ├─ config/                ← 配置加载（YAML + 环境变量）
│  │  ├─ server/                ← Gin 路由、中间件、静态文件托管
│  │  ├─ db/                    ← GORM 初始化、迁移
│  │  ├─ model/                 ← 持久化实体（仅与 GORM 绑定）
│  │  ├─ repository/            ← DB 读写，不含业务逻辑
│  │  ├─ collector/             ← 各数据源采集逻辑
│  │  │  ├─ github/
│  │  │  ├─ browser_history/
│  │  │  ├─ downloads/
│  │  │  └─ git_activity/
│  │  ├─ service/               ← 业务流程（sync、dashboard、source）
│  │  ├─ scheduler/             ← 定时任务
│  │  ├─ api/                   ← Gin handler（仅参数解析+响应输出）
│  │  └─ pkg/                   ← 公共工具（fingerprint、timeutil、fsutil）
│  ├─ go.mod
│  └─ go.sum
├─ web/frontend/                ← Vue + Vite 前端
│  └─ src/
│     ├─ api/                   ← axios 接口封装
│     ├─ views/                 ← 4 个页面组件
│     ├─ components/            ← 复用组件
│     ├─ stores/                ← Pinia store
│     ├─ router/                ← Vue Router
│     └─ types/                 ← API 响应类型定义
├─ build/frontend-dist/         ← 前端构建输出（Gin 静态托管）
├─ scripts/                     ← dev.sh / build.sh
├─ docs/
│  ├─ feature/                  ← 需求文档
│  ├─ decisions/                ← ADR
│  ├─ guides/                   ← 开发流程
│  ├─ roadmap.md                ← 产品路线图
│  └─ tracker.md                ← 需求状态唯一事实来源
└─ README.md
```

运行时数据目录：`~/.trace-hub/`（config.yaml、data.db、logs/、cache/）

---

## 文档治理补充

- `docs/tracker.md` 是需求状态唯一事实来源。
- `docs/feature/README.md` 只作为需求文档索引，不维护状态字段。
- 更新需求文档时，顺序固定为：先更新对应 feature 文档内容，再更新 tracker 状态，最后检查 README/索引入口。
- 若新增产品路线、开源规范、首次使用体验或平台支持说明，应同步更新 `docs/roadmap.md`、README 与相关 guides。

---

## 强制规则

### 分层约束

1. **model 层**：只定义持久化实体，只与 GORM 绑定，不引入任何 service/api 包
2. **repository 层**：只做 DB 读写，不写业务逻辑，不引入 service/api 包
3. **collector 层**：只负责采集原始数据，不写 DB，不写 event 模型
4. **api（handler）层**：只做参数解析和响应输出，不直接操作 DB
5. **service 层**：orchestrate collector + normalizer + repository，是唯一能跨层调用的地方

### GORM 约束

- 所有列表查询必须分页（`Limit` + `Offset` 或 `cursor`），禁止返回全表
- 批量写入用 `db.CreateInBatches()`
- SQLite 初始化必须开启 WAL 模式：`PRAGMA journal_mode=WAL`
- SQLite 初始化必须设置 busy_timeout：`PRAGMA busy_timeout=5000`
- AutoMigrate 仅用于 MVP 阶段

### Fingerprint 公式

所有 connector 必须用以下公式生成确定性去重 ID：

```
sha1(source_type + "|" + event_type + "|" + object_id + "|" + occurred_at_rfc3339)
```

若对象无稳定 ID，退化为：

```
sha1(source_type + "|" + event_type + "|" + title + "|" + url + "|" + occurred_at_rfc3339)
```

### 统一 Event 语义

所有 connector 最终必须归一化到 `Event` 模型：

| connector | source_type | event_type | object_type |
| :--- | :--- | :--- | :--- |
| GitHub Stars | `github_stars` | `star` | `repo` |
| Browser History | `browser_history` | `visit` | `webpage` |
| Downloads | `downloads` | `download` | `file` |
| Git Activity | `git_activity` | `git_commit` | `commit` |

### 配置中的密钥处理

密钥解析发生在两个地方：
1. **config.yaml** 中的 `env:` 前缀在 `config.Load()` 时解析
2. **source.config_json**（DB 中）的 `env:` 前缀在 `SyncService.runPipeline()` 同步执行时解析

禁止在代码中硬编码 token。

### Browser History 安全采集

浏览器历史 DB 文件正在被浏览器进程占用，collector 必须：
1. 先复制 DB 到 `~/.trace-hub/cache/` 临时目录
2. 读取副本
3. 读完立即删除临时文件

---

## 不做的事（禁止越权实现）

- 用户登录 / 注册 / 多用户
- 云同步
- 桌面壳
- 通用网页采集 DSL
- AI 总结
- WebSocket 实时推送
- 复杂权限系统
- Arc 浏览器支持（第一版）

---

## 冲突解决策略

当发现以下任一情况，**立即停止并上报**，禁止私自绕过：

1. 文档要求与技术栈能力冲突
2. 两份需求文档相互矛盾
3. 现有约束下无法在合理成本内实现

处理步骤：
1. 停止编码
2. 明确指出冲突点和受影响文档
3. 等待用户确认处理方向
4. 文档更新后再继续
