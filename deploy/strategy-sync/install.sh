#!/bin/bash
# RustDesk API 策略同步/访问控制 安装脚本
# 用法:
#   DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh /path/to/apimain
set -euo pipefail

SRC_BIN="${1:-./apimain}"
DEST_DIR="${DEST_DIR:-/opt/rustdesk-api}"
DEST_BIN="$DEST_DIR/apimain"
SERVICE="${SERVICE:-rustdesk-api}"
STAMP=$(date +%Y%m%d-%H%M%S)
BAK_DIR="$DEST_DIR/.backup-$STAMP"

has_systemd() {
  [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1
}

if [ ! -f "$SRC_BIN" ]; then
  echo "[ERROR] 可执行文件不存在: $SRC_BIN" >&2
  exit 1
fi

if ! file "$SRC_BIN" | grep -q ELF; then
  echo "[ERROR] $SRC_BIN 不是 Linux ELF 可执行文件" >&2
  exit 1
fi

echo "[1/5] 备份现有二进制与数据库 -> $BAK_DIR"
mkdir -p "$BAK_DIR"
if [ -f "$DEST_BIN" ]; then cp -a "$DEST_BIN" "$BAK_DIR/apimain"; fi
if [ -f "$DEST_DIR/data/rustdeskapi.db" ]; then
  mkdir -p "$BAK_DIR/data"
  cp -a "$DEST_DIR/data/rustdeskapi.db" "$BAK_DIR/data/rustdeskapi.db"
fi
echo "$STAMP" > "$DEST_DIR/.last-backup"

echo "[2/5] 停止服务"
if has_systemd; then systemctl stop "$SERVICE" || true; fi

echo "[3/5] 替换二进制"
install -m 0755 "$SRC_BIN" "$DEST_BIN"

if id rustdesk-api >/dev/null 2>&1; then
  chown rustdesk-api:rustdesk-api "$DEST_BIN" 2>/dev/null || true
fi

# 配置页面（策略/访问控制），随包一起装上，无需改前端
UI_SRC="$(cd "$(dirname "$0")" && pwd)/strategy.html"
if [ -f "$UI_SRC" ]; then
  mkdir -p "$DEST_DIR/resources/admin"
  install -m 0644 "$UI_SRC" "$DEST_DIR/resources/admin/strategy.html"
  echo "    配置页面已安装: http://<服务器地址>:21114/_admin/strategy.html"
fi

echo "[4/5] 启动服务"
if has_systemd; then
  systemctl start "$SERVICE"
  sleep 2
  systemctl is-active --quiet "$SERVICE" && echo "服务状态: active" || {
    echo "[ERROR] 服务启动失败，自动回滚" >&2
    cp -a "$BAK_DIR/apimain" "$DEST_BIN"
    systemctl start "$SERVICE" || true
    exit 1
  }
else
  echo "未检测到 systemd，请手动启动 $DEST_BIN"
fi

echo "[5/5] 自检"
sleep 1
PORT=$(grep -E '^\s*api-addr' /etc/rustdesk-api/config.yaml 2>/dev/null | sed -E 's/.*://;s/"//g' | tr -d ' ' || true)
PORT=${PORT:-21114}
if command -v curl >/dev/null 2>&1; then
  CODE=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$PORT/api/version" || true)
  echo "GET /api/version -> HTTP $CODE"
fi
echo "完成。备份位于 $BAK_DIR（如需回滚执行 ./rollback.sh $BAK_DIR）"
