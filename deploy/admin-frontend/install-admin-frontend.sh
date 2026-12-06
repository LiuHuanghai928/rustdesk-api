#!/usr/bin/env bash
# 安装管理端前端产物（含「策略同步」菜单）
# 用法: ./install-admin-frontend.sh <admin-frontend.tgz> [资源目录]
set -euo pipefail

TGZ="${1:?用法: install-admin-frontend.sh <admin-frontend.tgz> [资源目录]}"
RES="${2:-/opt/rustdesk-api/resources}"
STAMP="$(date +%Y%m%d-%H%M%S)"

[ -f "$TGZ" ] || { echo "找不到安装包: $TGZ"; exit 1; }
[ -d "$RES/admin" ] || { echo "找不到现有管理端目录: $RES/admin"; exit 1; }

rm -rf "$RES/admin.new"
mkdir -p "$RES/admin.new"
tar xzf "$TGZ" -C "$RES/admin.new"

if [ ! -f "$RES/admin.new/index.html" ]; then
  echo "包里没有 index.html，疑似打错目录（应打 dist 里的内容）；已中止"
  rm -rf "$RES/admin.new"
  exit 1
fi

# 保留策略页面
[ -f "$RES/admin/strategy.html" ] && cp -a "$RES/admin/strategy.html" "$RES/admin.new/strategy.html"

# 补齐旧静态资源，避免浏览器缓存旧 index.html 时白屏
( cd "$RES/admin" && find static -type f 2>/dev/null ) | while read -r f; do
  if [ ! -f "$RES/admin.new/$f" ]; then
    mkdir -p "$RES/admin.new/$(dirname "$f")"
    cp -a "$RES/admin/$f" "$RES/admin.new/$f"
  fi
done

mv "$RES/admin" "$RES/admin.bak-$STAMP"
mv "$RES/admin.new" "$RES/admin"
chown -R root:root "$RES/admin" 2>/dev/null || true
chmod 755 "$RES/admin"

echo "已安装。备份目录: $RES/admin.bak-$STAMP"
echo "验证: curl -s -o /dev/null -w '%{http_code}\\n' http://127.0.0.1:21114/_admin/"
echo "回滚: cd $RES && ./rollback-admin-frontend.sh"
