# 本地闭环自测指南

## 目标

在功能开发完成后，用固定夹具数据完成一轮本地闭环验证，确认：

- 后端接口返回符合预期
- 请求与处理日志可追踪
- 关键页面可截图留档
- 自测产物可回看、可复核

## 运行方式

```bash
./scripts/selftest.sh
```

该脚本会完成以下动作：

1. 构建前后端产物
2. 使用隔离配置启动单进程服务，并在端口被占用时自动探测实际监听地址
3. 向隔离数据库写入固定夹具数据
4. 对核心 API 执行 smoke 校验并输出 `report.json`
5. 截取 Overview、Timeline、Sources、Debug 四个页面
6. 生成截图检查清单

## 自测产物

每次运行都会生成独立目录：

```text
artifacts/selftest/<timestamp>/
├─ report.json
├─ logs/backend.log
├─ screenshots/
└─ checklist.md
```

## 排查顺序

1. 先看 `report.json` 中哪条检查失败，以及对应 `request_id`
2. 再到 `logs/backend.log` 中搜索该 `request_id`
3. 若接口通过但页面异常，再查看 `screenshots/` 和 `checklist.md`
4. 若服务未启动成功，优先检查 `logs/backend.log` 的启动阶段输出

## 端口说明

- 自测默认优先尝试 `127.0.0.1:18423`
- 若默认端口被占用，服务会自动回退到后续可用端口
- 自测脚本会读取实际 base URL，并把它记录进 `report.json`
