# Contributing to trace-hub

感谢你关注 trace-hub。

本项目当前的目标是把它打造成一个本地优先、单用户、可回顾的个人活动中枢，同时具备清晰、稳定、可持续演进的开源工程基础。

## 贡献原则

- 优先保持本地优先、单用户、SQLite 单文件的核心定位
- 优先提升可用性、可观测性、安装体验和回顾价值，而不是单纯堆叠功能
- GUI 是普通用户的主入口；CLI 和配置文件是补充入口
- 新增能力应尽量兼顾国际化、响应式布局和低交互负担
- 涉及 UI、fixture、自测断言或文档入口的改动，必须同步更新相关闭环材料

## 开始之前

建议先阅读：

- [README.md](README.md)
- [AGENTS.md](AGENTS.md)
- [docs/tracker.md](docs/tracker.md)
- [docs/roadmap.md](docs/roadmap.md)
- [docs/guides/development.md](docs/guides/development.md)
- [docs/guides/documentation.md](docs/guides/documentation.md)
- [docs/guides/selftest.md](docs/guides/selftest.md)
- [docs/guides/first-run.md](docs/guides/first-run.md)

## 提交流程

1. 先同步最新 `main`
2. 从 `main` 切分支
3. 完成改动并补齐相关文档
4. 运行基础检查与本地闭环自测
5. 提交、推送并发起 PR

分支命名约定：

- `feat/F-XXX-*`
- `fix/*`
- `chore/*`

提交信息格式：

```text
<type>(<scope>): <subject>
```

例如：

```text
feat(frontend): add localized source setup flow
docs(roadmap): clarify stage-two priorities
fix(selftest): persist request ids in smoke report
```

## 本地验证

最少需要通过：

```bash
cd backend && go test ./...
cd web/frontend && pnpm typecheck
cd web/frontend && pnpm lint
./scripts/selftest.sh
```

如果改动影响 UI、截图、文案、fixture 或 smoke 断言，请同步检查：

- `artifacts/selftest/<timestamp>/report.json`
- `artifacts/selftest/<timestamp>/screenshots/`
- `artifacts/selftest/<timestamp>/checklist.md`

## 提案范围建议

欢迎优先贡献以下方向：

- 安装与首次运行体验
- GUI 可用性与可观测性
- 国际化与响应式适配
- 搜索、回顾、上下文聚合
- 高价值 connector
- 文档、发布与版本治理

不建议在没有充分讨论前直接推进：

- 多用户
- 云同步
- 桌面壳
- 复杂权限系统
- 重型插件平台

## Pull Request 期待内容

PR 描述建议写清：

- 改了什么
- 为什么改
- 用户影响或开发影响
- 如何验证
- 是否涉及文档、fixture、自测、i18n 或响应式布局更新
