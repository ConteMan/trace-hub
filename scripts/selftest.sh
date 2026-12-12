#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TIMESTAMP="$(date '+%Y%m%d-%H%M%S')"
ARTIFACT_ROOT="$REPO_ROOT/artifacts/selftest/$TIMESTAMP"
RUNTIME_DIR="$ARTIFACT_ROOT/runtime"
LOG_DIR="$ARTIFACT_ROOT/logs"
SCREENSHOT_DIR="$ARTIFACT_ROOT/screenshots"
REPORT_FILE="$ARTIFACT_ROOT/report.json"
CHECKLIST_FILE="$ARTIFACT_ROOT/checklist.md"
CONFIG_FILE="$RUNTIME_DIR/config.yaml"
DB_FILE="$RUNTIME_DIR/data.db"
PORT="${TRACE_HUB_SELFTEST_PORT:-18423}"
PREFERRED_BASE_URL="http://127.0.0.1:${PORT}"
BASE_URL=""
BACKEND_LOG_FILE="$LOG_DIR/backend.log"
BASE_URL_FILE="$RUNTIME_DIR/base-url.txt"

mkdir -p "$RUNTIME_DIR" "$LOG_DIR" "$SCREENSHOT_DIR" "$RUNTIME_DIR/cache" "$RUNTIME_DIR/logs"
rm -f "$BASE_URL_FILE"

cleanup() {
  if [[ -n "${SERVER_PID:-}" ]] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
}
trap cleanup EXIT

cat >"$CONFIG_FILE" <<EOF
server:
  host: 127.0.0.1
  port: ${PORT}

database:
  path: ${DB_FILE}

app:
  log_level: debug

scheduler:
  enabled: false
  poll_interval_seconds: 60

sources:
  github:
    enabled: false
    token: env:GITHUB_TOKEN
    username: ""
    per_page: 100
    interval_minutes: 60

  browser_history:
    enabled: false
    browser: chrome
    profile: Default
    db_path: ""
    limit: 200
    interval_minutes: 30

  downloads:
    enabled: false
    path: ~/Downloads
    days: 7
    limit: 100
    interval_minutes: 60

  git_activity:
    enabled: false
    roots:
      - ~/Projects
    max_repos: 50
    max_commits_per_repo: 20
    interval_minutes: 30
EOF

echo "==> Building application"
"$REPO_ROOT/scripts/build.sh"

echo "==> Starting trace-hub with preferred URL $PREFERRED_BASE_URL"
(
  cd "$REPO_ROOT"
  TRACE_HUB_CONFIG="$CONFIG_FILE" TRACE_HUB_LOG_FILE="$BACKEND_LOG_FILE" TRACE_HUB_BASE_URL_FILE="$BASE_URL_FILE" ./trace-hub
) &
SERVER_PID=$!

echo "==> Waiting for health check"
for _ in $(seq 1 30); do
  if [[ -f "$BASE_URL_FILE" ]]; then
    BASE_URL="$(cat "$BASE_URL_FILE")"
  fi
  if [[ -n "$BASE_URL" ]] && curl -sf "$BASE_URL/health" >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

if [[ -z "$BASE_URL" ]] || ! curl -sf "$BASE_URL/health" >/dev/null 2>&1; then
  echo "trace-hub failed to start, see $BACKEND_LOG_FILE" >&2
  exit 1
fi

echo "==> Using trace-hub at $BASE_URL"

echo "==> Seeding deterministic fixture data"
(
  cd "$REPO_ROOT/backend"
  TRACE_HUB_CONFIG="$CONFIG_FILE" go run ./cmd/selftest seed
)

echo "==> Running smoke checks"
(
  cd "$REPO_ROOT/backend"
  go run ./cmd/selftest smoke \
    --base-url "$BASE_URL" \
    --report "$REPORT_FILE" \
    --log-file "$BACKEND_LOG_FILE" \
    --screenshot-dir "$SCREENSHOT_DIR" \
    --checklist-file "$CHECKLIST_FILE"
)

find_browser() {
  local candidates=(
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
    "/Applications/Chromium.app/Contents/MacOS/Chromium"
    "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"
    "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"
  )
  for candidate in "${candidates[@]}"; do
    if [[ -x "$candidate" ]]; then
      printf '%s' "$candidate"
      return 0
    fi
  done
  return 1
}

BROWSER_BIN="$(find_browser || true)"
if [[ -z "$BROWSER_BIN" ]]; then
  echo "No supported headless browser found under /Applications; screenshots skipped." >&2
  exit 1
fi

capture_page() {
  local route="$1"
  local filename="$2"
  "$BROWSER_BIN" \
    --headless=new \
    --disable-gpu \
    --hide-scrollbars \
    --window-size=1440,1600 \
    --virtual-time-budget=5000 \
    --screenshot="$SCREENSHOT_DIR/$filename" \
    "$BASE_URL$route" >/dev/null 2>&1
}

echo "==> Capturing screenshots"
capture_page "/" "overview.png"
capture_page "/timeline" "timeline.png"
capture_page "/sources" "sources.png"
capture_page "/diagnostics" "diagnostics.png"
capture_page "/settings" "settings.png"

cat >"$CHECKLIST_FILE" <<EOF
# 自测截图检查清单

截图目录：\`$SCREENSHOT_DIR\`

## Overview

- 统计卡片已展示“今日事件”“近 7 天”和事件类型摘要
- 热门域名列表存在，且可见 \`github.com\`
- 最近 Star / 访问 / 下载 / Git 提交四个区块均有内容

## Timeline

- sticky 工具栏包含标题、来源、类型、搜索框、时间范围、排序字段、排序方向和已显示/总数
- 页面可见 Trace Hub Logo；侧边栏底部折叠、主题、语言、后端状态排版统一
- Timeline 展示最近 365 天热力图，包含 Less/More 图例，点击日期应筛选到当天
- 当前滚动日期 sticky 提示可见，滚动到其他日期后应替换
- 时间线按日期分组，日期内按来源、类型、小时段分组展示活动流
- 事件卡片至少展示 1 条 \`visit\` 和 1 条 \`git_commit\`
- 事件卡片右上角时间标注为发生时间，详情区应展示入库时间
- 自动加载哨兵显示“接近底部时会自动加载更多活动”或“已加载全部活动”
- 来源和类型筛选应按 descriptor 联动，手动检查切换来源后类型选项会收窄
- 主要下拉控件使用 Trace Hub 样式弹层，不再显示原生 select 展开样式

## Sources

- 4 个数据源卡片均可见
- 至少 1 个数据源展示失败状态和错误文案
- “立即同步”“编辑”“删除”按钮与启用开关样式正常
- 页面包含结构化新增数据源入口，不依赖原始 JSON 作为唯一配置方式

## Diagnostics

- sync_runs 表格展示 success 与 failed 两类状态
- failed 行错误码、阶段或错误文案可见
- 原始记录按钮可见
- 原始记录查询输入框与按钮可见

## Settings

- 后台自动同步、调度扫描间隔、日志级别、监听地址、监听端口、数据库路径均可见
- 启动期配置标注“需要重启生效”
EOF

echo "==> Selftest completed"
echo "Artifacts:"
echo "  report:      $REPORT_FILE"
echo "  backend log: $BACKEND_LOG_FILE"
echo "  screenshots: $SCREENSHOT_DIR"
echo "  checklist:   $CHECKLIST_FILE"
