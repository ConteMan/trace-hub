# 需求状态看板

> 需求完成状态的唯一事实来源。状态变更必须在此文件同步更新。
> 本文件只保留摘要状态和阶段信息；需求细节见 `docs/feature/`，文档治理规则见 `docs/guides/documentation.md`。

---

## 当前状态

| 编号 | 名称 | 状态 | 完成日期 |
| :--- | :--- | :--- | :--- |
| F-001 | 项目骨架（Gin + SQLite + Vue） | done | 2026-04-01 |
| F-002 | 核心数据模型 + REST API | done | 2026-04-01 |
| F-003 | GitHub Stars connector | done | 2026-04-01 |
| F-004 | Browser History connector | done | 2026-04-01 |
| F-005 | Downloads + Git Activity connector | done | 2026-04-01 |
| F-006 | 前端四视图（Overview/Timeline/Sources/Debug） | done | 2026-04-01 |
| F-007 | 本地闭环自测与可观测性基础建设 | done | 2026-04-11 |
| F-008 | 开源标准化与产品路线基础建设 | done | 2026-04-11 |
| F-009 | 数据源标准格式与统一抽象 | done | 2026-04-11 |
| F-010 | API 错误契约、校验加固与国际化起步 | done | 2026-04-11 |
| F-011 | 服务端口自动回退与自测端口探测 | done | 2026-04-11 |
| F-012 | 基于 descriptor 的数据源结构化配置 GUI | done | 2026-05-31 |
| F-013 | 首次启动与空状态引导 | done | 2026-05-31 |
| F-014 | GUI 设置与同步调度配置 | done | 2026-05-31 |
| F-015 | 数据来源与错误追踪链路 | done | 2026-05-31 |
| F-016 | 新增 connector 的结构化扩展契约 | done | 2026-05-31 |
| F-017 | UI 主题、侧边栏折叠与现代时间线 | done | 2026-05-31 |
| F-018 | Timeline 筛选与无限滚动体验优化 | done | 2026-05-31 |
| F-019 | 品牌、导航与 Timeline 深度浏览体验优化 | done | 2026-05-31 |

---

## 状态定义

- `not-started`：未开始
- `in-progress`：正在实施
- `done`：已完成，验收标准全部通过
- `blocked`：被阻塞，需要人工介入

---

## 阶段目标

**MVP**（F-001 ~ F-006 全部 done）：  
本地启动单进程，默认优先监听 `http://127.0.0.1:18423`，若端口被占用则自动顺延到下一个可用端口，并可看到 GitHub Stars、浏览器历史、下载文件、本地 Git 提交的统一事件流。

**后续方向**（暂不排期）：
- Arc 浏览器支持
- 增量同步 cursor（GitHub connector）
- 更多 connector（Readwise、Obsidian 等）
- 视觉回归自动 diff
- 本地闭环自测接入 CI
