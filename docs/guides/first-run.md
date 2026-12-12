# 首次使用指南

## 适合谁

如果你希望在本地统一回看自己的数字活动，例如：

- GitHub Star
- 浏览器访问历史
- 下载记录
- 本地 Git 提交

那么可以先用 trace-hub 的 demo / selftest 模式快速体验，再决定是否接入真实数据。

## 当前平台支持

| 平台 | 状态 | 说明 |
| :--- | :--- | :--- |
| macOS | 推荐 | 当前优先支持，浏览器历史路径与自测流程已验证 |
| Linux | 实验性 | 后端和前端理论可运行，但未完整验证浏览器历史路径 |
| Windows | 实验性 | 后端和前端理论可运行，但未完整验证浏览器历史路径 |

## 最快体验路径

如果你只想先看产品长什么样、怎么工作，推荐直接运行：

```bash
./scripts/selftest.sh
```

它会：

- 构建前后端
- 启动隔离环境
- 写入固定演示数据
- 生成 API smoke 报告
- 截取关键页面截图

体验完成后，可查看：

- `artifacts/selftest/<timestamp>/report.json`
- `artifacts/selftest/<timestamp>/screenshots/`
- `artifacts/selftest/<timestamp>/checklist.md`

## 接入真实数据前的最小配置

首次运行会生成：

- `~/.trace-hub/config.yaml`
- `~/.trace-hub/data.db`

一个典型配置示例如下：

```yaml
server:
  host: 127.0.0.1
  port: 18423

database:
  path: ~/.trace-hub/data.db

app:
  log_level: info

scheduler:
  enabled: true
  poll_interval_seconds: 60
```

默认优先监听 `127.0.0.1:18423`。若该端口已被占用，trace-hub 会自动顺延到下一个可用端口，并在启动日志中打印实际地址。

## GUI 优先的建议操作路径

1. 启动服务并打开首页
2. 如果 Overview 显示空状态，点击“配置数据源”
3. 在 Sources 页选择数据源类型，通过结构化表单填写配置
4. 设置同步间隔并保存
5. 使用“立即同步”触发一次同步
6. 如果失败，从 source 卡片进入 Diagnostics 查看失败阶段、错误码、request_id 和 raw record
7. 需要调整后台同步、调度扫描间隔、日志级别或端口时，到 Settings 页操作

## 常见 source 配置示例

### GitHub Stars

```json
{"username":"YOUR_NAME","token":"your_github_pat_here","per_page":100}
```

### Browser History

```json
{"browser":"chrome","profile":"Default","limit":200}
```

### Downloads

```json
{"path":"~/Downloads","days":7,"limit":100}
```

### Git Activity

```json
{"roots":["~/Projects"],"max_repos":50,"max_commits_per_repo":20}
```

## 后续体验要求

trace-hub 后续会持续朝以下方向打磨：

- 中英双语国际化
- 桌面与移动设备自适应布局
- GUI 完成核心操作，高级能力渐进式暴露
