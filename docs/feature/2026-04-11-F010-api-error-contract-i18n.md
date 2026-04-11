# F-010 API 错误契约、校验加固与国际化起步

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-010 |

> 需求状态统一记录在 [docs/tracker.md](../tracker.md)。本文只承载需求背景、实现细节和结果记录。

## 背景与目标

PR #2 的 review 暴露了 descriptor 校验器的两个问题：

- `allow_env=false` 对部分字符串字段没有真正生效
- 字符串只在校验时 `trim`，保存时却返回原始值，导致运行时行为和校验承诺不一致

同时，后端错误响应仍然缺少统一契约，且面向用户的错误提示中英混杂，难以支撑后续 GUI 和国际化。

本需求的目标是：

- 收紧 descriptor 校验行为，保证校验结果与运行时一致
- 建立统一 API 错误响应结构
- 正式启动前端 i18n，让核心页面和错误提示支持中英切换

## 范围

**做：**
- 修复 descriptor 校验器中的 `allow_env`、trim 和整数边界问题
- 建立统一 API 错误响应：`error_code`、`message`、`request_id`、`field_errors`
- 后端错误 message 根据 `Accept-Language` 返回中英版本
- 前端引入 `vue-i18n`
- 导航、Overview、Timeline、Sources、Debug 进入 i18n 体系
- 日期格式和 API 错误提示跟随当前语言切换

**不做：**
- 不在本需求中完成 descriptor 全量文案国际化
- 不在本需求中完成 GUI 动态表单
- 不在本需求中完成响应式布局重构

## 关键流程

1. 前端选择当前语言并保存到本地
2. axios 在请求中自动带上 `Accept-Language`
3. 后端 handler 把内部错误转换为统一错误响应结构
4. `message` 和 `field_errors.message` 由后端按语言本地化
5. 前端 UI 与错误提示一起随当前语言切换

## 接口或数据变更

- API 错误响应结构统一为：
  - `error_code`
  - `message`
  - `request_id`
  - `field_errors`
- descriptor 校验字段错误增加稳定 `code`
- 前端引入 `vue-i18n` 作为正式国际化依赖

## 验收标准

- [x] `allow_env=false` 对所有字符串字段生效
- [x] 字符串校验返回归一化后的 trim 值
- [x] 整数类型转换在边界上安全，不再隐式溢出
- [x] API 错误响应统一为标准结构，并带有 `request_id`
- [x] 后端错误消息支持中英返回
- [x] 主导航与四个主页面支持中英切换

## 实施计划

- [x] 修复 descriptor 校验器 review 问题并补测试
- [x] 引入统一 API 错误响应写入器
- [x] 将 `source`、`event`、`dashboard`、`sync` handler 切到统一错误契约
- [x] 接入 `vue-i18n`
- [x] 迁移核心页面文案、状态与日期格式
- [x] 更新 ADR、tracker、README 和后续需求编号

## 实施结果

- `sourceconfig` 现在使用稳定错误代码和字段级元信息，校验和运行时语义对齐
- 后端错误响应统一为标准结构，不再依赖裸露 `err.Error()`
- 错误 message 与字段错误可根据语言环境返回中英版本
- 前端正式接入 `vue-i18n`，支持 `zh-CN / en` 切换，并把当前语言同步给后端错误响应
- 原先预留的后续编号顺延：
  - 基于 descriptor 的 GUI 动态表单改为 F-011
  - 首次启动与空状态引导改为 F-012

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-04-11 | 创建 |
| 2026-04-11 | 完成校验加固、错误契约与 i18n 起步 |
