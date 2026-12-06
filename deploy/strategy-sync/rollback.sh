#!/usr/bin/env bash
# 回滚到最近一次备份：优先按时间戳找最新的 apimain.bak.*
set -euo pipefail
DEST_DIR="${DEST_DIR:-/opt/rustdesk-api}"
SERVICE="${SERVICE:-rustdesk-api}"
DEST_BIN="${DEST_DIR}/apimain"

has_systemd() { command -v systemctl >/dev/null 2>&1 && [ "${SERVICE}" != "none" ]; }

LATEST="$(ls -1t "${DEST_BIN}".bak.* 2>/dev/null | head -1 || true)"
if [ -z "${LATEST}" ]; then
  echo "没有找到备份文件 ${DEST_BIN}.bak.*"
  exit 1
fi

echo "回滚到 ${LATEST}"
if has_systemd; then
  systemctl stop "${SERVICE}"
fi
cp -a "${LATEST}" "${DEST_BIN}"
chmod 0755 "${DEST_BIN}"
if has_systemd; then
  systemctl start "${SERVICE}"
  sleep 2
  systemctl is-active "${SERVICE}" && echo "已回滚并启动"
else
  echo "已回滚，请手动重启 apimain"
fi
echo "注意：新版新建的 5 张表对旧版本无副作用，无需回滚数据库。"
