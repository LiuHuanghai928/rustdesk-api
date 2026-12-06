#!/usr/bin/env bash
# 回滚到最近一次备份：优先按时间戳找最新的 apimain.bak.*
set -euo pipefail
DEST_DIR="/opt/rustdesk-api"
DEST_BIN="${DEST_DIR}/apimain"
SERVICE="rustdesk-api"

LATEST="$(ls -1t "${DEST_BIN}".bak.* 2>/dev/null | head -1 || true)"
if [ -z "${LATEST}" ]; then
  echo "没有找到备份文件 ${DEST_BIN}.bak.*"
  exit 1
fi

echo "回滚到 ${LATEST}"
systemctl stop "${SERVICE}"
cp -a "${LATEST}" "${DEST_BIN}"
systemctl start "${SERVICE}"
sleep 2
systemctl is-active "${SERVICE}" && echo "已回滚并启动"
echo "注意：新版新建的 5 张表对旧版本无副作用，无需回滚数据库。"
