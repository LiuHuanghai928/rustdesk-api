#!/usr/bin/env bash
# RustDesk API Server —— 策略同步 / 访问控制 版本升级脚本
# 用法：
#   sudo ./install.sh              # 升级并重启
#   sudo ./install.sh --no-restart # 只替换二进制
#   sudo DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh
#   sudo ./rollback.sh             # 回滚到上一个备份
set -euo pipefail

DEST_DIR="${DEST_DIR:-/opt/rustdesk-api}"
SERVICE="${SERVICE:-rustdesk-api}"
DEST_BIN="${DEST_DIR}/apimain"
DB_FILE="${DB_FILE:-${DEST_DIR}/data/rustdeskapi.db}"
TS="$(date +%Y%m%d%H%M%S)"
SRC_BIN="$(cd "$(dirname "$0")" && pwd)/apimain"

[ -f "${SRC_BIN}" ] || { echo "缺少同目录下的 apimain 二进制"; exit 1; }
[ -d "${DEST_DIR}" ] || { echo "未找到 ${DEST_DIR}，本脚本只用于已部署 apimain 的环境"; exit 1; }

has_systemd() { command -v systemctl >/dev/null 2>&1 && [ "${SERVICE}" != "none" ]; }

echo "[1/5] 备份当前二进制与数据库"
[ -f "${DEST_BIN}" ] && cp -a "${DEST_BIN}" "${DEST_BIN}.bak.${TS}"
[ -f "${DB_FILE}" ] && cp -a "${DB_FILE}" "${DB_FILE}.bak.${TS}"
echo "     ${DEST_BIN}.bak.${TS}"
echo "     ${DB_FILE}.bak.${TS}"

if has_systemd; then
  echo "[2/5] 停服务 ${SERVICE}"
  systemctl stop "${SERVICE}"
else
  echo "[2/5] 未检测到 systemd 或 SERVICE=none，跳过停服"
fi

echo "[3/5] 替换二进制"
install -m 0755 "${SRC_BIN}" "${DEST_BIN}"

if [ "${1:-}" = "--no-restart" ]; then
  echo "[4/5] 按参数要求不重启，手动执行： systemctl start ${SERVICE}"
  exit 0
fi

if has_systemd; then
  echo "[4/5] 启动服务"
  systemctl start "${SERVICE}"
  sleep 3
  systemctl is-active "${SERVICE}" || { echo "启动失败，请执行 sudo ./rollback.sh"; exit 1; }
else
  echo "[4/5] 跳过启停，请手动启动 apimain"
fi

echo "[5/5] 自检"
curl -s -X POST "http://127.0.0.1:21114/api/heartbeat" \
  -H 'Content-Type: application/json' -d '{}' >/dev/null && echo "     心跳接口可达" || echo "     心跳接口未响应（检查端口/服务）"
if has_systemd; then
  journalctl -u "${SERVICE}" -n 20 --no-pager | grep -iE "migrate|strategy|error" || true
fi

cat <<EOF

完成。新增表：strategies / strategy_links / access_rules / sys_settings / audit_alarms
策略默认关闭（policy_version=0，心跳返回空对象，对现网无影响）。
启用步骤见 strategy-sync.md
回滚： sudo ./rollback.sh
EOF
