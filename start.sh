#!/usr/bin/env bash
set -euo pipefail  # 遇到错误立即退出；未定义变量报错；管道错误传播

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_NAME="ai-visibility-scanner"

BIN_DIR="$ROOT_DIR/bin"
LOG_DIR="$ROOT_DIR/logs"
RUN_DIR="$ROOT_DIR/tmp"

BIN_PATH="$BIN_DIR/$APP_NAME"
PID_FILE="$RUN_DIR/$APP_NAME.pid"
LOG_FILE="$LOG_DIR/$APP_NAME.log"

cd "$ROOT_DIR"

mkdir -p "$BIN_DIR" "$LOG_DIR" "$RUN_DIR"

# 加载环境变量（.env）
# 这里使用 source + set -a：
# - source：执行 .env 文件（⚠️ 本质是执行 bash 代码）
# - set -a：自动将所有变量 export 到子进程 是进程变量
if [[ -f "$ROOT_DIR/.env" ]]; then
  set -a
  source "$ROOT_DIR/.env"
  set +a
fi

# PID 检查：防止重复启动
if [[ -f "$PID_FILE" ]]; then
  old_pid="$(cat "$PID_FILE")"
  # kill -0：不发送信号，只检测进程是否存在
  if [[ -n "$old_pid" ]] && kill -0 "$old_pid" >/dev/null 2>&1; then
    echo "$APP_NAME is already running, pid=$old_pid"
    echo "log: $LOG_FILE"
    exit 0
  fi

  # 旧 PID 无效则清理
  rm -f "$PID_FILE"
fi

# 编译 Go 程序
echo "building $APP_NAME..."
go build -trimpath -o "$BIN_PATH" ./main.go

# 启动服务
echo "starting $APP_NAME with nohup..."

GIN_MODE="${GIN_MODE:-release}" nohup "$BIN_PATH" >>"$LOG_FILE" 2>&1 &

pid="$!"

# 写入 PID 文件，用于后续停止/检查
echo "$pid" >"$PID_FILE"

echo "$APP_NAME started, pid=$pid"
echo "health: http://localhost:8080/api/health"
echo "log: $LOG_FILE"
echo "pid: $PID_FILE"