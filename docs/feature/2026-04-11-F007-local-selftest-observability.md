# F-007 本地闭环自测与可观测性基础建设

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-007 |

> 需求状态以 [docs/tracker.md](../tracker.md) 为准。本文只记录需求内容与实施结果。

## 背景与目标

把项目从“能跑单测和静态检查”提升到“功能开发后可在本地完成一轮闭环自测”，包括固定测试数据、请求与处理结果可追踪、关键页面截图留档，以及一次自测的产物可回看。

## 范围

**做：**
- 新增隔离自测环境，使用独立 config、SQLite 和产物目录
- 新增后端自测命令入口，支持固定夹具 seed 与 smoke 报告输出
- 新增 repo 级一键自测脚本，串起 build、启动、seed、smoke、截图、报告
- 请求日志补充 request ID，并支持 stdout + 文件双写
- 关键页面截图覆盖 Overview、Timeline、Sources、Debug
- 补充自测使用文档与截图检查清单

**不做：**
- 远程 CI 接入
- 像素级视觉回归 diff
- 真实 connector 数据采集联调自动化

## 接口或数据变更

- 新增工程命令：`go run ./cmd/selftest seed`、`go run ./cmd/selftest smoke`
- 新增响应头：`X-Request-ID`
- 新增自测产物目录约定：`artifacts/selftest/<timestamp>/`

## 验收标准

- [x] 可在隔离环境中启动单进程服务，不污染真实 `~/.trace-hub/`
- [x] 可写入固定夹具数据并稳定返回 summary、recent、events、sources、sync-runs、raw-record 数据
- [x] smoke 自检可输出结构化 `report.json`
- [x] 请求日志带有 `X-Request-ID`，可与失败检查关联
- [x] 可产出 4 个关键页面截图和检查清单
- [x] 开发指南包含功能完成后的本地闭环自测流程

## 实施计划

- [x] 新增日志双写与 request ID 中间件
- [x] 新增固定夹具与 smoke 报告逻辑
- [x] 新增 `backend/cmd/selftest` 命令入口
- [x] 新增 `scripts/selftest.sh`
- [x] 新增自测指南与截图检查清单文档
- [x] 将自测流程纳入开发文档与文档治理规则

## 实施结果

- 交付了本地闭环自测第一阶段能力，可用固定夹具数据完成 API smoke、自测报告、日志追踪和关键页面截图留档。
- 请求链路新增 request ID，后端可将日志同时输出到终端和自测会话日志文件。
- 后续功能若影响 UI 或同步链路，可基于这套固定夹具和脚本继续扩展自测闭环。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-04-11 | 创建 |
