#!/usr/bin/env bash
# 回滚管理端前端到最近一次备份
# 用法: ./rollback-admin-frontend.sh [资源目录]
set -euo pipefail

RES="${1:-/opt/rustdesk-api/resources}"
LATEST=$(ls -d "$RES"/admin.bak-* 2>/dev/null | sort | tail -1 || true)

[ -n "$LATEST" ] || { echo "没有找到 admin.bak-* 备份"; exit 1; }

STAMP=$(date +%Y%m%d-%H%M%S)
[ -d "$RES/admin" ] && mv "$RES/admin" "$RES/admin.broken-$STAMP"
mv "$LATEST" "$RES/admin"

echo "已回滚到 $LATEST"
echo "（被替换下来的目录保留为 $RES/admin.broken-$STAMP）"
