# F-009 数据源标准格式与统一抽象

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-009 |

> 需求状态统一记录在 [docs/tracker.md](../tracker.md)。本文只承载需求背景、实现细节和结果记录。

## 背景与目标

当前 `Source` 的真实配置能力散落在各个 collector 的 `Config` 结构中，前端只能暴露 `config_json` 文本框。  
这会导致 GUI、校验、文档和后续扩展都缺少统一契约。

本需求的目标是：

- 建立项目级 source descriptor 规范
- 在后端落地机器可读 registry 与统一校验
- 对外暴露 descriptor API，作为前端和后续 F-012 的稳定基础
- 保留 `config_json` 存储，不在本阶段引入数据库迁移

## 范围

**做：**
- 定义 source descriptor 标准格式
- 为四类现有 source 补齐 descriptor
- 在后端新增统一 descriptor registry 与 config 校验
- 暴露 descriptor 列表、详情、校验接口
- 让 `Sources` 页开始读取 descriptor 元数据并展示字段说明
- 新增规范指南和 ADR

**不做：**
- 不在本需求中完成 GUI 动态表单
- 不在本需求中拆分 `config_json` 数据库存储
- 不在本需求中引入 i18n 或响应式重构

## 关键流程

1. 前端读取 `/api/source-descriptors`
2. 后端返回每类 source 的 descriptor 元数据
3. 创建 / 更新 source 时，后端按 descriptor 校验 `config_json`
4. 手动同步 source 时，后端再次按同一 descriptor 校验并注入默认值
5. `Sources` 页用 descriptor 展示示例配置、字段说明、前置条件和常见失败

## 接口或数据变更

- 新增 `GET /api/source-descriptors`
- 新增 `GET /api/source-descriptors/:type`
- 新增 `POST /api/source-descriptors/:type/validate`
- `POST /api/sources`、`PATCH /api/sources/:id` 在配置非法时返回字段级错误
- 数据库 schema 不变，`config_json` 继续保留

## 验收标准

- [x] 四类现有 source 都注册到统一 descriptor registry
- [x] descriptor 能表达默认值、示例值、字段类型、敏感性和运行提示
- [x] 创建、更新和同步 source 时都复用同一套 descriptor 校验
- [x] 前端可以通过 API 读取 descriptor 元数据，而不再硬编码所有 source 说明
- [x] 规范文档和 ADR 已补齐，能够指导后续新增 source

## 实施计划

- [x] 设计 descriptor 数据结构与默认 registry
- [x] 为现有四类 source 补齐 descriptor
- [x] 在 source service 与 sync service 中接入统一校验
- [x] 新增 descriptor API 与测试
- [x] 更新 `Sources` 页的元数据读取与提示展示
- [x] 补齐 guides、ADR、tracker、README 导航

## 实施结果

- 新增 `backend/internal/sourceconfig` 作为 descriptor registry 与校验骨架
- `SourceService` 在创建和更新时会统一注入默认值并校验 `config_json`
- `SyncService` 在 collector 执行前再次基于 descriptor 校验配置，避免脏配置直接进入同步链路
- `Sources` 页开始读取 descriptor API，用于展示字段说明、示例配置、前置条件和常见失败
- 文档层补齐了 descriptor 指南和 ADR，为 F-012 动态表单提供明确前提

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-04-11 | 创建 |
| 2026-04-11 | 完成 descriptor 规范、registry、API 与前端轻量接入 |
