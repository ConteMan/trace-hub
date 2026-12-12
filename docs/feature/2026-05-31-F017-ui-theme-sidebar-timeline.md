# F-017 UI 主题、侧边栏折叠与现代时间线

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-017 |

> 需求状态统一记录在 [docs/tracker.md](../tracker.md)。本文只承载需求背景、实现细节和结果记录。

## 背景与目标

当前前端使用单一暗色主题，侧边栏在桌面端固定展开，Timeline 仍是普通列表加上一页/下一页。目标是让 UI 更接近普通用户可持续使用的本地应用：可切换主题，浅色环境可读；侧边栏可折叠；Timeline 改为更自然的活动流。

## 范围

**做：**
- 新增 `system` / `light` / `dark` 三种主题模式
- 新增浅色主题，并用 CSS 变量统一颜色 token
- 桌面侧边栏支持展开/折叠并持久化
- Timeline 按日期分组展示活动流
- Timeline 使用加载更多追加现有分页 API 结果
- 更新 selftest 截图清单

**不做：**
- 不引入新的 UI 框架、图标库或设计工具依赖
- 不改后端事件分页 API 为 cursor
- 不实现视觉回归 diff

## 关键流程

1. 前端启动后读取主题与侧边栏状态
2. 主题模式写入 `document.documentElement.dataset.theme`
3. `system` 模式监听系统深浅色变化
4. Timeline 首次加载第一页事件
5. 用户点击“加载更多”时追加下一页事件
6. 过滤条件变化后清空活动流并重新加载第一页

## 接口或数据变更

- 无后端接口变更
- 前端新增本地存储键：
  - `trace-hub-theme-mode`
  - `trace-hub-sidebar-collapsed`

## 验收标准

- [x] 可在 GUI 中选择跟随系统、浅色、深色主题
- [x] 浅色主题下 Overview / Timeline / Sources / Diagnostics / Settings 均可读
- [x] 侧边栏可折叠，折叠后导航仍可用
- [x] Timeline 按日期分组展示事件卡片
- [x] Timeline 使用“加载更多”替代上一页/下一页
- [x] 过滤条件变化后重新加载活动流
- [x] selftest 截图清单更新为活动流口径

## 实施计划

- [x] 扩展 app store 的主题与侧边栏状态
- [x] 重构全局 CSS token 并增加浅色主题
- [x] 调整 AppLayout 侧边栏结构
- [x] 重构 TimelineView 为分组活动流
- [x] 补充中英文 i18n
- [x] 更新文档与 selftest 清单

## 实施结果

- 前端 UI 具备基础主题模式，默认跟随系统。
- 侧边栏折叠状态会保存在浏览器本地。
- Timeline 保留现有分页 API，但用户体验变为连续活动流。
- 本轮没有接入 open-design；后续若需要完整视觉探索，可作为独立设计任务评估。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-05-31 | 创建并完成 |
