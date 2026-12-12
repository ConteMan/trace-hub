# F-019 品牌、导航与 Timeline 深度浏览体验优化

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-019 |

> 需求状态统一记录在 [docs/tracker.md](../tracker.md)。本文只承载需求背景、实现细节和结果记录。

## 背景与目标

F-017 和 F-018 已完成主题、侧边栏折叠、Timeline sticky 工具栏与无限滚动，但界面仍存在品牌识别弱、侧边栏图标不统一、原生下拉割裂、Timeline 宽度受限和日期浏览能力不足的问题。

本需求目标是让 Trace Hub 更像一个普通人可长期使用的本地活动浏览工作台：品牌明确、导航安静、筛选控件统一、Timeline 支持按日期快速定位、按日内语义分组浏览，并明确事件发生时间与入库时间。

## 范围

**做：**
- 新增 Trace Hub SVG Logo，并应用到 favicon 与侧边栏品牌位
- 侧边导航移除大小不一的 Unicode 图标
- 折叠按钮移到底部工具区
- 侧边栏底部主题、语言、后端状态重排
- 新增轻量 `BaseSelect`，替换主要原生下拉
- Timeline 全宽展示
- Timeline 增加最近 365 天热力图，点击日期筛选当天
- Timeline 增加当前滚动日期 sticky 提示
- Timeline 按 `source + event_type + hour` 做日内分组
- Timeline 增加时间范围、排序字段和排序方向筛选
- `GET /api/events` 支持排序白名单
- 新增 `GET /api/events/calendar` 按日计数接口

**不做：**
- 不引入 UI 框架、图标库、滚动库或设计工具
- 不做虚拟列表
- 不把热力图做成独立分析报表
- 不把排序扩展成任意字段排序

## 关键流程

1. 页面加载 descriptor、sources、第一页事件和最近 365 天日计数
2. 来源与类型仍按 descriptor 联动
3. 时间范围变更后，前端转为 RFC3339 `from/to` 并重新加载第一页
4. 排序字段和方向变更后，前端重新请求事件列表
5. 热力图点击某日后，将时间范围切为“指定日期”，并筛选当天事件
6. 页面滚动时，根据当前可见日期组更新 sticky 日期提示
7. 每个日期内按来源、事件类型和小时段分组展示

## 接口或数据变更

### `GET /api/events`

保留原有参数，新增：

- `sort_by=occurred_at|created_at`，默认 `occurred_at`
- `sort_dir=desc|asc`，默认 `desc`

非法值采用默认值策略。repository 内部通过白名单生成排序字段，禁止透传任意 SQL。

### `GET /api/events/calendar`

参数：

- `from`
- `to`
- `source_type`
- `event_type`
- `q`

返回：

```json
[
  { "date": "2026-05-31", "count": 40 }
]
```

未提供 `from/to` 时默认聚合最近 365 天，避免全表聚合。

## 验收标准

- [x] 侧边栏品牌位和浏览器 favicon 使用 Trace Hub SVG Logo
- [x] 侧边导航不再使用大小不一的 Unicode 图标
- [x] 折叠按钮位于侧边栏底部工具区
- [x] 侧边栏底部主题、语言、后端状态对齐展示
- [x] Timeline、侧边栏、Settings、Sources 的主要下拉使用 `BaseSelect`
- [x] Timeline 内容区全宽展示，不再限制为 1180px
- [x] Timeline 工具栏包含时间范围、排序字段和排序方向
- [x] 热力图展示最近 365 天活动数量，点击日期可筛选当天
- [x] 当前滚动日期有 sticky 提示
- [x] 某日内事件按来源、类型和小时段分组
- [x] 卡片时间明确标注为发生时间，详情区展示入库时间
- [x] 后端支持事件排序和按日计数接口
- [x] selftest smoke 与截图清单覆盖新增接口和 UI 口径

## 实施计划

- [x] 新增 SVG favicon 与侧边栏品牌标识
- [x] 新增 `BaseSelect` 并迁移主要下拉
- [x] 调整侧边栏导航与底部设置区
- [x] 扩展事件 repository、handler 与路由
- [x] 补排序和 calendar 测试
- [x] 重构 Timeline 日期导航、筛选、排序和分组
- [x] 更新 i18n、CSS、自测脚本与文档索引

## 实施结果

- Trace Hub 获得统一 SVG 标识，品牌位和 favicon 使用同一资产。
- 侧边栏从“图标 + 文本”改为展开态文字导航、折叠态短标签，底部控制区视觉权重更低。
- 原生 select 的主要入口替换为轻量 listbox 风格控件。
- Timeline 变成全宽活动浏览工作台，支持热力图按日跳转、当前日期提示、日内分组和排序筛选。
- 后端事件查询新增排序白名单与 calendar 聚合接口，保持分页和分层约束。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-05-31 | 创建并完成 |
