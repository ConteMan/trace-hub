# F-014 GUI 设置与同步调度配置

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-014 |

> 需求状态统一记录在 [docs/tracker.md](../tracker.md)。本文只承载需求背景、实现细节和结果记录。

## 背景与目标

普通用户不应通过编辑 `config.yaml` 才能调整常用运行设置。目标是在 GUI 中提供最小可用 Settings 页，并明确哪些配置需要重启。

## 范围

**做：**
- 新增 Settings 页
- 新增 `GET/PATCH /api/settings`
- GUI 管理 scheduler 开关、调度扫描间隔、日志级别、监听地址、监听端口、数据库路径
- 返回字段级 `requires_restart`
- scheduler 按 source 级同步间隔判断是否到期，扫描间隔由 `scheduler.poll_interval_seconds` 控制

**不做：**
- 不实现配置热重载所有启动期能力
- 不实现复杂配置版本迁移

## 关键流程

1. 前端读取 settings 与字段元信息
2. 用户修改配置并保存
3. 后端写回 `config.yaml` 并更新可立即生效的运行时配置
4. 前端展示是否需要重启

## 接口或数据变更

- 新增 `GET /api/settings`
- 新增 `PATCH /api/settings`
- scheduler 改为按 `source.sync_interval_minutes` 判断到期同步
- 新增 `scheduler.poll_interval_seconds`

## 验收标准

- [x] Settings 页可查看和保存常用配置
- [x] 字段明确标注立即生效或重启生效
- [x] scheduler 开关可由运行时配置控制
- [x] scheduler 扫描间隔可由 GUI 调整
- [x] source 同步间隔参与调度判断

## 实施计划

- [x] 增加 settings service 与 handler
- [x] 增加 Settings 前端页面
- [x] 调整 scheduler 到 source 级间隔
- [x] 补 settings 与 interval 测试

## 实施结果

- GUI 已可管理常用设置，后台同步开关和扫描间隔立即生效，端口和数据库路径这类启动期配置会提示重启生效。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-05-31 | 创建并完成 |
