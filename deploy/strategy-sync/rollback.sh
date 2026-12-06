#!/bin/bash
# 回滚到安装前的二进制与数据库
# 用法: ./rollback.sh [备份目录]，不传则读取 $DEST_DIR/.last-backup
set -euo pipefail

DEST_DIR="${DEST_DIR:-/opt/rustdesk-api}"
SERVICE="${SERVICE:-rustdesk-api}"

has_systemd() {
  [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1
}

BAK="${1:-}"
if [ -z "$BAK" ]; then
  if [ -f "$DEST_DIR/.last-backup" ]; then
    BAK="$DEST_DIR/.backup-$(cat "$DEST_DIR/.last-backup")"
  else
    BAK=$(ls -1d "$DEST_DIR"/.backup-* 2>/dev/null | tail -n 1 || true)
  fi
fi

if [ -z "$BAK" ] || [ ! -d "$BAK" ]; then
  echo "[ERROR] 未找到备份目录" >&2
  exit 1
fi

echo "[1/3] 停止服务"
if has_systemd; then systemctl stop "$SERVICE" || true; fi

echo "[2/3] 恢复文件 from $BAK"
if [ -f "$BAK/apimain" ]; then install -m 0755 "$BAK/apimain" "$DEST_DIR/apimain"; fi
if [ -f "$BAK/data/rustdeskapi.db" ]; then cp -a "$BAK/data/rustdeskapi.db" "$DEST_DIR/data/rustdeskapi.db"; fi

echo "[3/3] 启动服务"
if has_systemd; then
  systemctl start "$SERVICE"
  sleep 2
  systemctl is-active --quiet "$SERVICE" && echo "回滚完成，服务 active" || echo "[WARN] 服务未启动，请检查日志"
else
  echo "未检测到 systemd，请手动启动 $DEST_DIR/apimain"
fi
