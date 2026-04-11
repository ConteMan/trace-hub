# F-006 前端四视图

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-006 |

> 需求状态以 [docs/tracker.md](../tracker.md) 为准。本文只记录需求内容与实施结果。

## 背景与目标

实现 Overview / Timeline / Sources / Debug 四个前端视图，完成 MVP 的用户界面层。

## 范围

**做：**
- Overview：今日事件数、最近 7 天事件数、最近 Star、最近访问网页、最近下载、最近 Git 提交
- Timeline：统一事件流，按时间倒序，支持 source_type / event_type 过滤和标题搜索
- Sources：source 列表，显示最近同步时间和状态，支持启用/禁用，手动同步按钮
- Debug：最近 sync_runs 列表，raw_record 内容查看，错误信息展示
- 全局 layout（侧边导航）
- API 层封装（`src/api/`）
- Pinia store（dashboard、app）
- 响应式基础样式（无需复杂 UI 框架，Tailwind CSS 或直接 CSS 均可）

**不做：**
- 图表（第一版用数字卡片即可）
- 暗色模式
- 国际化
- 移动端适配

## 视图详情

### OverviewView

- 卡片：今日事件数、7 天事件数
- 卡片：各 source 最近同步时间
- 列表：最近 5 条 star 事件
- 列表：最近 5 条 visit 事件
- 列表：最近 5 条 download 事件
- 列表：最近 5 条 git_commit 事件

### TimelineView

- 顶部过滤栏：source_type 下拉、event_type 下拉、搜索框（debounce 300ms）
- 事件列表：时间 + icon + title + summary + source badge
- 分页（page_size=20）

### SourcesView

- source 列表：类型、名称、enabled 开关、last_sync_at、last_status、手动同步按钮
- 新增 source 表单（type 下拉 + 名称 + config JSON textarea）

### DebugView

- sync_runs 表格：source、status、started_at、finished_at、items_fetched、items_written、error_message
- 点击 sync_run 中关联的 raw_record 可查看 payload JSON

## API 对接

所有 API 调用通过 `src/api/http.ts`（axios 实例，baseURL 根据环境自动切换）。

## 验收标准

- [x] 四个视图路由均可访问，无控制台错误
- [x] OverviewView 正确展示各 source 最近事件
- [x] TimelineView 过滤和搜索有效，分页正确
- [x] SourcesView 手动同步按钮触发后状态更新
- [x] DebugView 展示最近 sync_runs 和错误信息
- [x] 生产构建（`pnpm build`）无报错，产物可由 Gin 正常托管

## 实施计划

- [x] `src/types/api.ts` 所有 API 响应类型
- [x] `src/api/http.ts` axios 实例
- [x] `src/api/events.ts` + `sources.ts` + `dashboard.ts`
- [x] `src/router/index.ts` 四路由注册
- [x] `src/stores/dashboard.ts` + `app.ts`
- [x] `src/components/layout/AppLayout.vue` 侧边导航
- [x] `src/views/OverviewView.vue`
- [x] `src/views/TimelineView.vue`
- [x] `src/views/SourcesView.vue`
- [x] `src/views/DebugView.vue`
- [x] 基础样式

## 实施结果

- 交付 Overview、Timeline、Sources、Debug 四个前端视图和全局布局。
- 补齐前端 API 封装、Pinia store、路由注册和生产构建托管链路。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-03-31 | 创建 |
| 2026-04-11 | 按文档治理规则移除重复状态字段，补齐完成态记录 |
