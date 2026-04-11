# ADR-002 数据源 Descriptor 抽象

| 字段 | 值 |
| :--- | :--- |
| 编号 | ADR-002 |
| 状态 | accepted |
| 日期 | 2026-04-11 |

## 背景

trace-hub 的 `Source` 持久层模型只包含通用字段和 `config_json`。  
随着 source 类型增加，如果继续让配置规则散落在各个 collector 中，会导致：

- 前端只能使用 JSON 文本框
- 配置错误只能在同步时暴露
- 默认值、示例值、字段说明和校验逻辑无法复用
- 文档、GUI、自测和后端逻辑容易逐渐分叉

## 决策

项目保留 `config_json` 作为数据库存储格式，但在应用层引入 **source descriptor registry**。

descriptor 负责统一声明：

- source 的基础标识和能力
- 配置字段模型
- 默认值与示例值
- 校验规则
- GUI 控件提示
- 运行前置条件与排查提示

创建、更新和同步 source 时，都复用同一套 descriptor 校验逻辑。  
前端通过 descriptor API 读取元数据，而不是继续硬编码各类 source 的字段规则。

## 考虑过的替代方案

| 方案 | 排除原因 |
| :--- | :--- |
| 继续使用自由 `config_json` + 前端手写 JSON | 维护成本高，普通用户门槛高，后续扩展易分叉 |
| 立刻把 source 配置拆成多张数据库表 | 当前 source 类型还少，迁移成本和复杂度都偏高 |
| 每个 collector 各自暴露一套表单定义 | 规范分散，难以成为统一扩展标准 |

## 影响

- 数据库 schema 暂不变更，避免引入立即迁移成本
- source 配置拥有统一契约，后续 GUI 表单和校验可以复用
- 新增 source 的最低要求从“实现 collector”升级为“先补 descriptor 再补 collector”
- 后续 i18n、响应式 GUI、备份恢复和自测都可以围绕 descriptor 扩展
