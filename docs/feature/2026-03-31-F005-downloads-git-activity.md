# F-005 Downloads + Git Activity Connector

| 字段 | 值 |
| :--- | :--- |
| 编号 | F-005 |

> 需求状态以 [docs/tracker.md](../tracker.md) 为准。本文只记录需求内容与实施结果。

## 背景与目标

- **Downloads**：扫描 `~/Downloads` 目录，按文件修改时间归一化为 `download / file` 事件
- **Git Activity**：扫描指定根目录下所有 `.git` repo，读取最近 commit 归一化为 `git_commit / commit` 事件

## 范围

**做：**
- `backend/internal/collector/downloads/` — collector + normalizer
- `backend/internal/collector/git_activity/` — collector + normalizer（调用 `git log` 命令）
- 两个 connector 注册到 container 和 scheduler

**不做：**
- 系统级最近文件数据库（MRU/MFU）
- git fetch/pull 时间记录（第一版）
- git blame / diff 分析

## Downloads source.config_json 示例

```json
{
  "path": "~/Downloads",
  "days": 7,
  "limit": 100
}
```

## Downloads 数据映射

| 字段 | 值 |
| :--- | :--- |
| event_type | `download` |
| object_type | `file` |
| object_id | 文件绝对路径 |
| title | 文件名（basename） |
| summary | 扩展名 + 文件大小（人类可读，如 `PDF · 2.3 MB`） |
| url | `file://` + 绝对路径 |
| occurred_at | 文件 ModTime |

## Downloads Fingerprint 公式

```
sha1("downloads" + "|" + "download" + "|" + abs_path + "|" + mod_time_rfc3339)
```

## Git Activity source.config_json 示例

```json
{
  "roots": ["~/code", "~/work"],
  "max_repos": 50,
  "max_commits_per_repo": 20
}
```

## Git Activity 数据映射

| 字段 | 值 |
| :--- | :--- |
| event_type | `git_commit` |
| object_type | `commit` |
| object_id | commit hash（full SHA） |
| title | commit subject（第一行） |
| summary | repo_name + ` · ` + author_name |
| url | 空字符串 |
| occurred_at | commit author date |

## Git Activity 扫描方式

```bash
# 用 git log 读取最近 commit
git -C <repo_path> log \
  --format="%H|%ae|%an|%ai|%s" \
  -n <max_commits_per_repo> \
  --no-merges
```

repo 扫描：递归查找 `roots` 下的 `.git` 目录（深度限制 3 层，避免嵌套 submodule 爆炸）。

## Git Activity Fingerprint 公式

```
sha1("git_activity" + "|" + "git_commit" + "|" + commit_hash + "|" + author_date_rfc3339)
```

## 验收标准

- [x] Downloads：手动同步后 events 表出现最近 N 天的下载文件记录
- [x] Downloads：文件大小和扩展名在 summary 字段正确格式化
- [x] Git Activity：手动同步后 events 表出现 event_type=`git_commit` 记录
- [x] Git Activity：`git` 命令不存在时 collector 返回错误而非 panic
- [x] 重复同步不产生重复 event

## 实施计划

- [x] `backend/internal/collector/downloads/collector.go` — 目录扫描，按 mtime 过滤
- [x] `backend/internal/collector/downloads/normalizer.go` — 文件大小格式化
- [x] `backend/internal/collector/git_activity/collector.go` — `.git` 目录扫描 + `git log` 调用
- [x] `backend/internal/collector/git_activity/normalizer.go` — log 行解析
- [x] 注册两个 collector 到 container 和 scheduler

## 实施结果

- 交付了 Downloads 和 Git Activity 两条本地采集链路，并接入统一调度流程。
- Downloads 侧完成文件元数据格式化，Git Activity 侧完成仓库扫描与 `git log` 解析。

## 变更记录

| 日期 | 变更 |
| :--- | :--- |
| 2026-03-31 | 创建 |
| 2026-04-11 | 按文档治理规则移除重复状态字段，补齐完成态记录 |
