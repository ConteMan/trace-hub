# F-001 项目骨架

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-001 |

> 需求状态以 [docs/tracker.md](../tracker.md) 为准。本文只记录需求内容与实施结果。

## 背景与目标

从零建立 trace-hub 可运行的项目骨架：后端 Go + Gin 启动，SQLite 自动建表，前端 Vue + Vite 页面骨架，Gin 托管前端静态文件（生产模式），开发模式前后端分离并 proxy。

## 范围

**做：**
- `backend/go.mod` 初始化（模块名 `github.com/conteman/trace-hub`，Go 1.25）
- Gin 单进程运行，`GET /health` 返回 200
- GORM + SQLite 初始化（WAL + busy_timeout）
- AutoMigrate 空调用占位（具体 model 在 F-002 添加）
- 配置文件加载（`~/.trace-hub/config.yaml`，默认写入）
- 前端 Vue 3 + TypeScript + Vite 页面骨架，4 个空视图路由
- `vite.config.ts` 代理 `/api` 和 `/health` 到 `http://127.0.0.1:18423`
- Gin 静态文件托管 `build/frontend-dist`（生产模式）
- `scripts/dev.sh`（启动后端）
- `scripts/build.sh`（前端 build + go build）
- `.gitignore`

**不做：**
- 具体数据模型（F-002）
- 任何 connector（F-003~F-005）
- 完整前端页面内容（F-006）

## 验收标准

- [x] `cd backend && go build ./cmd/agent/` 无错误
- [x] 运行后 `curl http://127.0.0.1:18423/health` 返回 `{"status":"ok"}`
- [x] `~/.trace-hub/config.yaml` 自动生成
- [x] `~/.trace-hub/data.db` 自动创建
- [x] `cd web/frontend && pnpm dev` 后访问 `http://localhost:5173` 可看到页面骨架
- [x] `scripts/build.sh` 执行成功，前端产物输出到 `build/frontend-dist/`
- [x] 生产模式下访问 `http://127.0.0.1:18423/` 可看到前端页面

## 实施计划

- [x] 创建文档骨架（README、AGENTS、tracker、feature docs、guides、ADR）
- [x] `backend/go.mod` + 核心 Go 依赖
- [x] `backend/cmd/agent/main.go` 程序入口
- [x] `backend/internal/config/` 配置加载
- [x] `backend/internal/db/gorm.go` SQLite 初始化
- [x] `backend/internal/db/migrations.go` AutoMigrate 占位
- [x] `backend/internal/app/bootstrap.go` + `container.go`
- [x] `backend/internal/server/router.go` + `middleware.go` + `static.go`
- [x] `GET /health` handler
- [x] 前端 `package.json` + `vite.config.ts` + `tsconfig.json`
- [x] 前端 `src/main.ts` + `App.vue` + 4 个空视图 + router
- [x] `scripts/dev.sh` + `scripts/build.sh`
- [x] `.gitignore`

## 实施结果

- 建立了后端 Gin + GORM + SQLite 骨架和前端 Vue + Vite 骨架。
- 补齐了健康检查、基础构建脚本、默认配置生成和静态文件托管链路。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-03-31 | 创建 |
| 2026-04-11 | 按文档治理规则移除重复状态字段，补齐完成态记录 |
