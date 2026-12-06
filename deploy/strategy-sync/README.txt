# 策略同步 & 设备级访问控制 · 服务端安装包
# ============================================

发布版本：1.1.16-strategy9
下载地址：https://github.com/LiuHuanghai928/rustdesk-api/releases

本目录是「纯 OSS 补 Pro 能力」的服务端部分：不买 Pro、不改客户端，
用官方客户端已有的心跳策略通道下发 config_options，并用 id-whitelist 做设备级访问控制。

包内文件
--------
  apimain                         改过的 RustDesk API 服务端二进制（linux/amd64，静态）
  install.sh                      备份旧二进制与数据库 -> 换二进制 -> 装页面 -> 重启 -> 自检
  rollback.sh                     回滚二进制与数据库
  strategy.html                   策略配置页（单文件，原生 JS）
  strategy-sync.md                方案说明（能力来源、下发键、合并顺序、验证用例）
  install-admin-frontend.sh       管理端前端（含左侧菜单「策略同步」）安装脚本
  rollback-admin-frontend.sh      前端回滚

快速安装 / 升级
---------------
  cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
  cd rustdesk-api-strategy
  DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh ./apimain

装完验证
--------
  systemctl status rustdesk-api --no-pager
  curl -s http://127.0.0.1:21114/api/version
  curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:21114/_admin/strategy.html

两个入口，同一套页面
--------------------
1) 后台菜单（推荐）：http://<你的域名>:21114/_admin/#/  ->  左侧「系统设置」 -> 「策略同步」
   需要先装 admin-frontend.tgz（见 deploy/admin-frontend/README.md），
   页面会自动复用后台登录态，无需二次登录。
2) 独立页：http://<你的域名>:21114/_admin/strategy.html
   直接用后台账号密码登录换 token，或粘贴 api-token；带 ?embed=1 时自动收起头部。

使用要点
--------
- 先建一条策略并勾选「全局默认」，再按需绑定到账号 / 设备分组 / 单设备。
- 配置项 JSON 的键名就是客户端原生 config_options；页面「插入配置键…」下拉
  和「键中文说明（对照表）」里列了 33 个可用键及中文含义。
- 开关类写 "Y"/"N"；写 "" 表示该项回落客户端默认；不写的键完全不动。
- enforce 模式每次心跳都下发，客户端本地改回来 15 秒内被弹回；lazy 只下发一次。
- 访问控制写 allow_all=0 + 允许的账号/设备 ID，保存后回显生效的 id-whitelist，
  被拒的连接以 kind=10 记入「告警」。

回滚
----
  cd /opt/rustdesk-api && ./rollback.sh
