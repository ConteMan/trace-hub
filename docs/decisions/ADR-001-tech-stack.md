# ADR-001 技术栈选型

| 字段 | 值 |
| :--- | :--- |
| 编号 | ADR-001 |
| 状态 | accepted |
| 日期 | 2026-03-31 |

## 背景

需要选定 trace-hub MVP 的完整技术栈。项目约束：本地运行，单进程，无需账号体系，优先开发效率。

## 决策

| 组件 | 选型 | 理由 |
| :--- | :--- | :--- |
| 后端语言 | **Go 1.22** | 单二进制部署，并发模型适合定时采集，标准库丰富 |
| HTTP 框架 | **Gin v1.10** | 路由清晰，中间件生态完整，本地 REST 服务标准选择 |
| ORM | **GORM v2** | 官方支持 SQLite，AutoMigrate 加速 MVP |
| 数据库 | **SQLite** | 零运维，单文件，满足本地单用户场景；后续可无缝升级至 PostgreSQL |
| 前端框架 | **Vue 3** | 组件化，配合 Vite 开发体验流畅；官方文档质量高 |
| 构建工具 | **Vite 5** | 官方推荐配合 Vue 3，HMR 极快，proxy 配置简单 |
| 前端状态管理 | **Pinia 2** | Vue 3 官方推荐，TypeScript 支持好 |
| 前端包管理 | **pnpm 9** | 磁盘友好，workspace 支持好 |

## 考虑过的替代方案

| 组件 | 备选 | 排除原因 |
| :--- | :--- | :--- |
| HTTP 框架 | Echo, Chi | Gin 生态更大，文档更丰富 |
| ORM | sqlx, ent | GORM AutoMigrate 对 MVP 更快；ent 代码生成引入额外复杂度 |
| 数据库 | PostgreSQL, DuckDB | PostgreSQL 需要独立进程；DuckDB 更适合分析，GORM 支持有限 |
| 前端框架 | React, Svelte | Vue 3 + Vite 官方组合，入门成本低 |
| 前端 UI 库 | Element Plus, Ant Design Vue | MVP 阶段自定义样式更灵活，避免引入过重依赖 |

## 影响

- 所有 connector 必须以 Go 实现，通过 `os/exec` 调用 `git` 命令或直接读取系统文件
- SQLite 单文件在高并发写入时有性能上限；本项目定时采集场景不会触及此上限
- Vite 开发模式通过 proxy 透传 API，生产模式由 Gin 托管静态文件——两种模式行为一致
