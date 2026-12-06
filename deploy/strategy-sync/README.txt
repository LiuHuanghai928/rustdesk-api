# 策略同步 & 设备级访问控制 · 服务端安装包
# ============================================

发布版本：1.1.16-strategy9
发布页　：https://github.com/LiuHuanghai928/rustdesk-api/releases/tag/v1.1.16-strategy9
全部发布：https://github.com/LiuHuanghai928/rustdesk-api/releases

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
  README.txt                      本文件

注意：包内不含前端产物 admin-frontend.tgz（需 Node 22 构建，体积大）。
      只装本包 = 后端 + 独立页；左侧菜单需要另行装一次前端，见下文。

Release 上的 11 个资产怎么选
---------------------------
  rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz   14.5 MB  完整包（本包，含脚本与页面）← 推荐
  rustdesk-api_1.1.16_amd64.deb / rustdesk-api-1.1.16-1.x86_64.rpm    系统包，装到 /opt/rustdesk-api
  linux-amd64/arm64/armv7l.tar.gz、windows-amd64.zip                   多架构原生包（CI 出，前端为上游原版，无策略菜单）
  rustdesk-api-server_1.1.16-strategy9_{amd64,arm64,armhf}.deb        多架构 deb（同上，无策略菜单）
  SHA256SUMS                                                         完整包的校验清单

下载与校验
----------
  curl -LO https://github.com/LiuHuanghai928/rustdesk-api/releases/download/v1.1.16-strategy9/rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
  curl -LO https://github.com/LiuHuanghai928/rustdesk-api/releases/download/v1.1.16-strategy9/SHA256SUMS
  sha256sum -c SHA256SUMS --ignore-missing
  # 完整包 sha256 = 47847fb6bd87f05dba84d42b5f78f478afe1390e6ebb00fb9eced5e4e55c8b94

安装 / 升级
-----------
  # 已有部署（升级）：
  cd /root && tar xzf rustdesk-api-strategy-1.1.16-strategy9-linux-amd64.tar.gz
  cd rustdesk-api-strategy
  DEST_DIR=/opt/rustdesk-api SERVICE=rustdesk-api ./install.sh ./apimain

  # 首次部署（全新）：
  #   先按仓库 README 4.2 建目录、写 conf/config.yaml、首启拿初始密码、建 systemd，
  #   再把 apimain 与 strategy.html 放进去；直接跑 install.sh 拿不到初始密码。

装前端（要后台左侧菜单时）
--------------------------
  ./install-admin-frontend.sh /root/admin-frontend.tgz
  # 没有 tgz 时二选一：
  #   a) 用仓库 deploy/admin-frontend/ 的补丁在 Node 22 下构建
  #   b) 从已装好的机器取：cd /opt/rustdesk-api/resources/admin && tar czf /root/admin-frontend.tgz .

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
